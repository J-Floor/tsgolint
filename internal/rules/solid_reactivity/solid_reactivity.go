// Go port of eslint-plugin-solid's reactivity rule (MIT License, Copyright (c)
// 2021 Josh Wilson). It reports reactive values (props, signals, memos, stores)
// that are read outside a tracked scope, and misuse of them: reassignment,
// uncalled signals, expressions where a function is needed, async tracked
// scopes and stale captures.
//
// Scope questions use the checker's symbols where ESLint used its scope
// manager; index.go collects the references. The ESTree view of the tree is in
// esview.go. The traversal keeps the listener order of the original rule:
// function enter runs before the JSX For/Index handling, a call's tracked
// scopes come before its sync callbacks, and a declarator's reactive
// assignment comes before its tracked scopes. Reports are buffered and emitted
// in source order at the end of the file, as ESLint sorts its messages.
package solid_reactivity

import (
	"sort"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// SolidReactivityOptions mirrors schema.json. SolidVersion and ModuleSources
// stand in for settings.solid.version and settings.solid.moduleSources, which
// ESLint reads from the config.
type SolidReactivityOptions struct {
	CustomReactiveFunctions []string                  `json:"customReactiveFunctions,omitempty"`
	SolidVersion            solid_shared.SolidVersion `json:"solidVersion,omitempty"`
	ModuleSources           []string                  `json:"moduleSources,omitempty"`
}

// messages is the upstream messages table.
var messages = map[string]string{
	"noWrite":                       "The reactive variable '{{name}}' should not be reassigned or altered directly.",
	"untrackedReactive":             "The reactive variable '{{name}}' should be used within JSX, a tracked scope (like createEffect), or inside an event handler function, or else changes will be ignored.",
	"expectedFunctionGotExpression": "The reactive variable '{{name}}' should be wrapped in a function for reactivity. This includes event handler bindings on native elements, which are not reactive like other JSX props.",
	"badSignal":                     "The reactive variable '{{name}}' should be called as a function when used in {{where}}.",
	"badUnnamedDerivedSignal":       "This function should be passed to a tracked scope (like createEffect) or an event handler because it contains reactivity, or else changes will be ignored.",
	"shouldDestructure":             "For proper analysis, array destructuring should be used to capture the {{nth}}result of this function call.",
	"shouldAssign":                  "For proper analysis, a variable should be used to capture the result of this function call.",
	"noAsyncTrackedScope":           "This tracked scope should not be async. Solid's reactivity only tracks synchronously.",
	"readAfterAwait":                "The reactive variable '{{name}}' is read after this computation suspends (at an 'await' or 'yield'), so changes to it won't be tracked. Read it before the first 'await' and store the result in a variable.",
	"staleCapture":                  "'{{captured}}' captures the value of the reactive variable '{{name}}' at setup, but a returned function reads the capture later — it will never update. Call '{{name}}' inside the returned function instead, or prefix '{{captured}}' with 'initial'/'default'/'static' if a one-time snapshot is intended.",
	"providerValue":                 "A context provider reads its 'value' prop only once, when it is created, so the reactive variable '{{name}}' will not stay up to date here. Pass the signal, memo, or store itself (or an object containing them) instead of reading it in JSX.",
}

func message(id string, data map[string]string) rule.RuleMessage {
	text := messages[id]
	for key, value := range data {
		text = strings.ReplaceAll(text, "{{"+key+"}}", value)
	}
	return rule.RuleMessage{Id: id, Description: text}
}

// trackedScope is one node allowed to hold reactivity.
type trackedScope struct {
	node   *ast.Node
	expect string // "function", "called-function" or "expression"
}

// scopeItem is one entry of the function stack.
type scopeItem struct {
	node          *ast.Node
	trackedScopes []trackedScope
	unnamed       []*ast.Node // nameless derived signals, in insertion order
	hasJSX        bool
}

// reactiveVar is a signal, memo, props or store, with the references still to
// be analysed.
type reactiveVar struct {
	sym       *ast.Symbol
	refs      []reference
	declScope *ast.Node
}

type pendingReport struct {
	pos  int
	emit func()
}

type suspensionEntry struct {
	taint int
	ok    bool
}

// reactivity holds one file's state.
type reactivity struct {
	ctx                     rule.RuleContext
	file                    *ast.SourceFile
	idx                     *index
	v2                      bool
	matchesCustom           func(string) bool
	stack                   []*scopeItem
	signals                 []*reactiveVar
	props                   []*reactiveVar
	syncCallbacks           map[*ast.Node]bool
	asyncTrackedScopes      map[*ast.Node]bool
	suspensionCache         map[*ast.Node]suspensionEntry
	providerValueContainers map[*ast.Node]bool
	pending                 []pendingReport
}

var SolidReactivityRule = rule.Rule{
	Name: "solid-reactivity",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[SolidReactivityOptions](options, "solid-reactivity")
		r := &reactivity{
			ctx:                     ctx,
			file:                    ctx.SourceFile,
			v2:                      opts.SolidVersion >= 2,
			matchesCustom:           createNameMatcher(opts.CustomReactiveFunctions),
			syncCallbacks:           map[*ast.Node]bool{},
			asyncTrackedScopes:      map[*ast.Node]bool{},
			suspensionCache:         map[*ast.Node]suspensionEntry{},
			providerValueContainers: map[*ast.Node]bool{},
		}
		r.idx = newIndex(ctx.SourceFile, ctx.TypeChecker, opts.ModuleSources)
		// The program scope exists before any node is visited.
		r.pushScope(ctx.SourceFile.AsNode())

		listeners := rule.RuleListeners{
			ast.KindJsxExpression:            func(n *ast.Node) { r.checkForTrackedScopes(n) },
			ast.KindJsxSpreadAttribute:       func(n *ast.Node) { r.checkForTrackedScopes(n) },
			ast.KindNewExpression:            func(n *ast.Node) { r.checkForTrackedScopes(n) },
			ast.KindTaggedTemplateExpression: func(n *ast.Node) { r.checkForTrackedScopes(n) },
			ast.KindCallExpression: func(n *ast.Node) {
				r.checkForTrackedScopes(n)
				r.checkForSyncCallbacks(n)
				r.checkCallResultCaptured(n)
			},
			ast.KindVariableDeclaration: func(n *ast.Node) {
				if init := n.Initializer(); init != nil {
					r.checkForReactiveAssignment(n.Name(), init)
					r.checkForTrackedScopes(n)
				}
			},
			ast.KindBinaryExpression: func(n *ast.Node) {
				if !ast.IsAssignmentExpression(n, false) {
					return
				}
				binary := n.AsBinaryExpression()
				left := unparen(binary.Left)
				if left.Kind != ast.KindPropertyAccessExpression && left.Kind != ast.KindElementAccessExpression {
					r.checkForReactiveAssignment(left, unparen(binary.Right))
				}
				r.checkForTrackedScopes(n)
			},
			ast.KindJsxElement:            func(n *ast.Node) { r.markJSX() },
			ast.KindJsxSelfClosingElement: func(n *ast.Node) { r.markJSX() },
			ast.KindJsxFragment:           func(n *ast.Node) { r.markJSX() },
			ast.KindEndOfFile:             func(n *ast.Node) { r.onProgramExit() },
		}
		for _, kind := range []ast.Kind{ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration,
			ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor} {
			listeners[kind] = func(n *ast.Node) {
				r.onFunctionEnter(n)
				r.onJSXFunctionChild(n)
			}
			listeners[rule.ListenerOnExit(kind)] = func(n *ast.Node) { r.onFunctionExit(n) }
		}
		return listeners
	},
}

// ---- scope stack ----------------------------------------------------------

func (r *reactivity) currentScope() *scopeItem { return r.stack[len(r.stack)-1] }

func (r *reactivity) parentScope() *scopeItem {
	if len(r.stack) < 2 {
		return nil
	}
	return r.stack[len(r.stack)-2]
}

func (r *reactivity) pushScope(node *ast.Node) {
	r.stack = append(r.stack, &scopeItem{node: node})
}

func (r *reactivity) popScope() {
	r.stack = r.stack[:len(r.stack)-1]
}

// pushSignal adds a variable's references to the signal list.
func (r *reactivity) pushSignal(sym *ast.Symbol, declScope *ast.Node) {
	if sym == nil {
		return
	}
	r.signals = append(r.signals, &reactiveVar{sym: sym, refs: r.idx.refsOf(sym), declScope: declScope})
}

// pushUniqueSignal adds a signal, or merges its declaration scope when it is
// already listed.
func (r *reactivity) pushUniqueSignal(sym *ast.Symbol, declScope *ast.Node) {
	for _, s := range r.signals {
		if s.sym == sym {
			s.declScope = r.findDeepestDeclarationScope(s.declScope, declScope)
			return
		}
	}
	r.pushSignal(sym, declScope)
}

func (r *reactivity) pushProps(sym *ast.Symbol, declScope *ast.Node) {
	if sym == nil {
		return
	}
	r.props = append(r.props, &reactiveVar{sym: sym, refs: r.idx.refsOf(sym), declScope: declScope})
}

// findDeepestDeclarationScope returns the deeper of two nested scope nodes.
func (r *reactivity) findDeepestDeclarationScope(a, b *ast.Node) *ast.Node {
	if a == b {
		return a
	}
	for i := len(r.stack) - 1; i >= 0; i-- {
		node := r.stack[i].node
		if a == node || b == node {
			return node
		}
	}
	return a
}

// isReferenceInCurrentScope: the nearest function of the reference, skipping
// sync callbacks, is the current scope.
func (r *reactivity) isReferenceInCurrentScope(ref reference) bool {
	parentFunction := findParent(ref.identifier, isProgramOrFunctionNode)
	for parentFunction != nil && isFunctionNode(parentFunction) && r.syncCallbacks[parentFunction] {
		parentFunction = findParent(parentFunction, isProgramOrFunctionNode)
	}
	return parentFunction == r.currentScope().node
}

// consumeReferences visits the references in the current scope of a reactive
// list, then drops them from the list, as ESLint's consume*InScope does.
// Variables pushed while visiting are visited too.
func (r *reactivity) consumeReferences(list *[]*reactiveVar, visit func(ref reference, declScope *ast.Node)) {
	for i := 0; i < len(*list); i++ {
		variable := (*list)[i]
		var inScope, notInScope []reference
		for _, ref := range variable.refs {
			if r.isReferenceInCurrentScope(ref) {
				inScope = append(inScope, ref)
			} else {
				notInScope = append(notInScope, ref)
			}
		}
		for _, ref := range inScope {
			visit(ref, variable.declScope)
		}
		variable.refs = notInScope
	}
	kept := (*list)[:0]
	for _, variable := range *list {
		if len(variable.refs) != 0 {
			kept = append(kept, variable)
		}
	}
	*list = kept
}

// ---- reporting ------------------------------------------------------------

func (r *reactivity) report(node *ast.Node, id string, data map[string]string) {
	msg := message(id, data)
	pos := solid_shared.Range(r.file, node).Pos()
	r.pending = append(r.pending, pendingReport{pos: pos, emit: func() { r.ctx.ReportNode(node, msg) }})
}

func (r *reactivity) reportRange(rng core.TextRange, id string, data map[string]string) {
	msg := message(id, data)
	r.pending = append(r.pending, pendingReport{pos: rng.Pos(), emit: func() { r.ctx.ReportRange(rng, msg) }})
}

// onProgramExit is the Program:exit of the original: the top-level scope is
// analysed, then the buffered reports are emitted in source order.
func (r *reactivity) onProgramExit() {
	r.onFunctionExit(r.file.AsNode())
	sort.SliceStable(r.pending, func(i, j int) bool { return r.pending[i].pos < r.pending[j].pos })
	for _, p := range r.pending {
		p.emit()
	}
	r.pending = nil
}

func (r *reactivity) warnShouldDestructure(node *ast.Node, nth string) {
	data := map[string]string{"nth": ""}
	if nth != "" {
		data["nth"] = nth + " "
	}
	r.report(node, "shouldDestructure", data)
}

func (r *reactivity) warnShouldAssign(node *ast.Node) {
	r.report(node, "shouldAssign", nil)
}

// ---- functions ------------------------------------------------------------

func (r *reactivity) markJSX() {
	if len(r.stack) > 0 {
		r.currentScope().hasJSX = true
	}
}

// markPropsOnCondition treats the one plain parameter of a function as props
// when the condition holds. Render props and template-literal callbacks are not
// components.
func (r *reactivity) markPropsOnCondition(node *ast.Node, cond func(props *ast.Node) bool) {
	params := esParams(node)
	if len(params) != 1 || params[0] == nil {
		return
	}
	typ, _ := esParentOf(node)
	if typ == "JSXExpressionContainer" || typ == "TemplateLiteral" {
		return
	}
	if cond(params[0]) {
		if sym := r.idx.identifierVariable(params[0]); sym != nil {
			r.pushProps(sym, node)
		}
	}
}

func (r *reactivity) onFunctionEnter(node *ast.Node) {
	if isFunctionNode(node) {
		if r.syncCallbacks[node] {
			// Sync callbacks (Array#forEach and certain primitives) open no scope.
			return
		}
		r.markPropsOnCondition(node, func(props *ast.Node) bool {
			return isPropsByName(props.Text())
		})
	}
	r.pushScope(node)
}

// onFunctionExit analyses one function scope as it is left.
func (r *reactivity) onFunctionExit(node *ast.Node) {
	if isFunctionNode(node) {
		r.markPropsOnCondition(node, func(props *ast.Node) bool {
			if isPropsByName(props.Text()) || !r.currentScope().hasJSX {
				return false
			}
			name, ok := functionName(node)
			return ok && name != "" && !lowerCaseStart.MatchString(name)
		})
	}
	if isFunctionNode(node) && r.syncCallbacks[node] {
		return
	}

	taint, tainted := r.suspensionTaint(node)
	isReadAfterSuspension := func(id *ast.Node) bool {
		return tainted && solid_shared.Range(r.file, id).Pos() >= taint
	}

	r.consumeReferences(&r.signals, func(ref reference, declScope *ast.Node) {
		identifier := ref.identifier
		if ref.write {
			r.report(identifier, "noWrite", map[string]string{"name": identifier.Text()})
			return
		}
		if identifier.Kind != ast.KindIdentifier {
			return
		}
		parent := esParent(identifier)
		if parent == nil {
			return
		}
		reportBadSignal := func(where string) {
			r.report(identifier, "badSignal", map[string]string{"name": identifier.Text(), "where": where})
		}
		typ := esType(parent)
		switch {
		case typ == "CallExpression" ||
			(typ == "ArrayExpression" && esType(esParent(parent)) == "CallExpression"):
			// Calling the signal, or passing an array of signals to a call.
			if isReadAfterSuspension(identifier) {
				r.report(identifier, "readAfterAwait", map[string]string{"name": identifier.Text()})
			} else {
				r.handleTrackedScopes(identifier, declScope)
			}
		case typ == "TemplateLiteral":
			reportBadSignal("template literals")
		case typ == "BinaryExpression" && arithmeticOrComparison(parent):
			reportBadSignal("arithmetic or comparisons")
		case typ == "UnaryExpression" && signOperator(parent):
			reportBadSignal("unary expressions")
		case typ == "MemberExpression" && isComputedMember(parent) && unparen(argumentExpression(parent)) == identifier:
			reportBadSignal("property accesses")
		case typ == "JSXExpressionContainer" && !r.hasFunctionTrackedScope(identifier):
			element := esParent(parent)
			if isJSXElementOrFragment(element) ||
				(!r.v2 && esType(element) == "JSXAttribute" && isDOMAttribute(element)) {
				reportBadSignal("JSX")
			}
		}
	})

	r.consumeReferences(&r.props, func(ref reference, declScope *ast.Node) {
		identifier := ref.identifier
		if ref.write {
			r.report(identifier, "noWrite", map[string]string{"name": identifier.Text()})
			return
		}
		parent := esParent(identifier)
		if parent == nil {
			return
		}
		typ := esType(parent)
		switch {
		case typ == "MemberExpression" && unparen(parent.Expression()) == identifier:
			if assign := esParent(parent); esType(assign) == "AssignmentExpression" && unparen(assign.AsBinaryExpression().Left) == parent {
				// Writing to props or a store directly.
				r.report(identifier, "noWrite", map[string]string{"name": identifier.Text()})
			} else if name, ok := memberName(parent); ok && initialPrefixRegex.MatchString(name) {
				// `props.initialCount`: the user chose a one-time read; do nothing.
			} else if isReadAfterSuspension(identifier) {
				r.report(identifier, "readAfterAwait", map[string]string{"name": identifier.Text()})
			} else {
				r.handleTrackedScopes(identifier, declScope)
			}
		case identifier.Kind == ast.KindIdentifier && (typ == "AssignmentExpression" || typ == "VariableDeclarator"):
			if typ == "AssignmentExpression" && unparen(parent.AsBinaryExpression().Right) == identifier &&
				unparen(parent.AsBinaryExpression().Left).Kind == ast.KindPropertyAccessExpression {
				// `this.state = state` stores the proxy itself, not a snapshot.
			} else {
				r.handleTrackedScopes(identifier, declScope)
			}
		}
	})

	// Nameless derived signals must match a tracked scope of this function.
	for _, node := range r.currentScope().unnamed {
		if !r.isTracked(node) {
			r.reportRange(r.functionHeadRange(node), "badUnnamedDerivedSignal", nil)
		}
	}

	r.popScope()
}

// isTracked: the node falls under a tracked scope of the current function.
func (r *reactivity) isTracked(node *ast.Node) bool {
	for _, ts := range r.currentScope().trackedScopes {
		if r.matchTrackedScope(ts, node) {
			return true
		}
	}
	return false
}

// hasFunctionTrackedScope: the identifier is itself a function or called-function tracked scope.
func (r *reactivity) hasFunctionTrackedScope(identifier *ast.Node) bool {
	for _, ts := range r.currentScope().trackedScopes {
		if ts.node == identifier && (ts.expect == "function" || ts.expect == "called-function") {
			return true
		}
	}
	return false
}

// matchTrackedScope: the node falls under the tracked scope, by its expectation.
func (r *reactivity) matchTrackedScope(ts trackedScope, node *ast.Node) bool {
	switch ts.expect {
	case "function", "called-function":
		return node == ts.node
	case "expression":
		return r.matchesAsExpression(ts, node)
	}
	return false
}

// matchesAsExpression is matchTrackedScope with the expectation forced to expression.
func (r *reactivity) matchesAsExpression(ts trackedScope, node *ast.Node) bool {
	return findInScope(node, r.currentScope().node, func(n *ast.Node) bool { return n == ts.node }) != nil
}

// suspensionTaint is getSuspensionTaint: the source position after which reads
// in an async tracked scope are no longer tracked.
func (r *reactivity) suspensionTaint(fn *ast.Node) (int, bool) {
	if !isFunctionNode(fn) || !r.asyncTrackedScopes[fn] {
		return 0, false
	}
	if cached, ok := r.suspensionCache[fn]; ok {
		return cached.taint, cached.ok
	}
	var suspension *ast.Node
	var find func(n *ast.Node) bool
	find = func(n *ast.Node) bool {
		if n != fn.Body() && isFunctionNode(n) {
			return false
		}
		if n.Kind == ast.KindAwaitExpression || n.Kind == ast.KindYieldExpression {
			suspension = n
			return true
		}
		found := false
		n.ForEachChild(func(child *ast.Node) bool {
			if !found && find(child) {
				found = true
			}
			return false
		})
		return found
	}
	find(fn.Body())
	entry := suspensionEntry{}
	if suspension != nil {
		entry = suspensionEntry{ok: true, taint: suspension.End()}
		for ancestor := esParent(suspension); ancestor != nil && ancestor != fn; ancestor = esParent(ancestor) {
			switch ancestor.Kind {
			case ast.KindForStatement, ast.KindWhileStatement, ast.KindDoStatement:
				entry.taint = solid_shared.Range(r.file, ancestor).Pos()
			case ast.KindForOfStatement, ast.KindForInStatement:
				entry.taint = solid_shared.Range(r.file, ancestor.Statement()).Pos()
			}
		}
	}
	r.suspensionCache[fn] = entry
	return entry.taint, entry.ok
}

// onJSXFunctionChild: a function that is the child of a JSX element is the
// callback of <For> or <Index>, whose parameters are signals.
func (r *reactivity) onJSXFunctionChild(node *ast.Node) {
	if !isFunctionNode(node) {
		return
	}
	container := node.Parent
	if container == nil || container.Kind != ast.KindJsxExpression {
		return
	}
	element := container.Parent
	if element == nil || element.Kind != ast.KindJsxElement {
		return
	}
	opening := element.AsJsxElement().OpeningElement.AsNode()
	tagName := opening.TagName()
	if tagName == nil || tagName.Kind != ast.KindIdentifier {
		return
	}
	name := tagName.Text()
	params := esParams(node)
	if r.idx.matchImportOne(tagName, "For", name) {
		// In Solid 2.0 the parameters of <For> depend on `keyed`.
		itemIsSignal := false
		indexIsSignal := true
		if keyed := keyedAttribute(opening); keyed != nil && keyed.Initializer() != nil && keyed.Initializer().Kind == ast.KindJsxExpression {
			value := unparen(keyed.Initializer().Expression())
			if value != nil && value.Kind == ast.KindFalseKeyword {
				itemIsSignal = true
				indexIsSignal = false
			} else if !(value != nil && value.Kind == ast.KindTrueKeyword) {
				// A key function: both parameters are accessors.
				itemIsSignal = true
			}
		}
		if itemIsSignal && len(params) >= 1 && params[0] != nil {
			if item := r.idx.identifierVariable(params[0]); item != nil {
				r.pushSignal(item, r.currentScope().node)
			}
		}
		if indexIsSignal && len(params) == 2 && params[1] != nil {
			if index := r.idx.identifierVariable(params[1]); index != nil {
				r.pushSignal(index, r.currentScope().node)
			}
		}
	} else if r.idx.matchImportOne(tagName, "Index", name) && len(params) >= 1 && params[0] != nil {
		if item := r.idx.identifierVariable(params[0]); item != nil {
			r.pushSignal(item, r.currentScope().node)
		}
	}
}

// keyedAttribute is the `keyed` attribute of an opening element, if any.
func keyedAttribute(opening *ast.Node) *ast.Node {
	for _, attribute := range jsxAttributesOf(opening) {
		if name, ok := jsxAttrName(attribute); ok && name == "keyed" {
			return attribute
		}
	}
	return nil
}

// ---- call results and reactive assignments --------------------------------

// checkCallResultCaptured analyses a call whose result is not captured by a
// variable directly: the call of a primitive passed to a wrapper is analysed as
// if assigned where the wrapper's result is captured (#190).
func (r *reactivity) checkCallResultCaptured(node *ast.Node) {
	parent := ignoreTransparentWrappers(esParent(node), true)
	typ := esType(parent)
	if typ == "AssignmentExpression" || typ == "VariableDeclarator" || typ == "ReturnStatement" {
		return
	}
	if typ == "ArrowFunctionExpression" && unparen(parent.Body()) == node {
		return
	}
	if typ == "CallExpression" && containsArgument(parent, node) {
		outer := parent
		outerParent := ignoreTransparentWrappers(esParent(outer), true)
		for esType(outerParent) == "CallExpression" && containsArgument(outerParent, outer) {
			outer = outerParent
			outerParent = ignoreTransparentWrappers(esParent(outer), true)
		}
		switch esType(outerParent) {
		case "VariableDeclarator":
			r.checkForReactiveAssignment(outerParent.Name(), node)
		case "AssignmentExpression":
			if left := unparen(outerParent.AsBinaryExpression().Left); left.Kind != ast.KindPropertyAccessExpression && left.Kind != ast.KindElementAccessExpression {
				r.checkForReactiveAssignment(left, node)
			}
		}
		return
	}
	r.checkForReactiveAssignment(nil, node)
}

// checkForReactiveAssignment marks the variables a primitive returns as
// reactive. id is the binding or assignment target, or nil.
func (r *reactivity) checkForReactiveAssignment(id *ast.Node, init *ast.Node) {
	init = ignoreTransparentWrappers(init, false)
	if init == nil || esType(init) != "CallExpression" || calleeOf(init).Kind != ast.KindIdentifier {
		return
	}
	callee := calleeOf(init)
	name := callee.Text()
	args := callArguments(init)
	idOrInit := func() *ast.Node {
		if id != nil {
			return id
		}
		return init
	}
	m := func(names ...string) bool { return r.idx.matchImport(callee, names, name) }
	switch {
	case m("createSignal", "useTransition", "createOptimistic"):
		if signal := r.idx.nthDestructuredVariable(id, 0); signal != nil {
			r.pushSignal(signal, r.currentScope().node)
		} else {
			r.warnShouldDestructure(idOrInit(), "first")
		}
	case m("createMemo", "createSelector"):
		if memo := r.idx.returnedVariable(id); memo != nil {
			r.pushSignal(memo, r.currentScope().node)
		} else {
			r.warnShouldAssign(idOrInit())
		}
	case m("createStore", "createOptimisticStore"):
		if store := r.idx.nthDestructuredVariable(id, 0); store != nil {
			r.pushProps(store, r.currentScope().node)
		} else {
			r.warnShouldDestructure(idOrInit(), "first")
		}
	case m("mergeProps", "merge", "omit"):
		if merged := r.idx.returnedVariable(id); merged != nil {
			r.pushProps(merged, r.currentScope().node)
		} else {
			r.warnShouldAssign(idOrInit())
		}
	case m("splitProps"):
		// splitProps can return an unbounded array of props variables.
		if id != nil && id.Kind == ast.KindArrayBindingPattern {
			var vars []*ast.Symbol
			for i := range patternElements(id) {
				if v := r.idx.nthDestructuredVariable(id, i); v != nil {
					vars = append(vars, v)
				}
			}
			if len(vars) == 0 {
				r.warnShouldDestructure(id, "")
			}
			for _, v := range vars {
				r.pushProps(v, r.currentScope().node)
			}
		} else if vars := r.idx.returnedVariable(id); vars != nil {
			// Returned as an array: treat that as a props object.
			r.pushProps(vars, r.currentScope().node)
		}
	case m("createResource"):
		if resourceReturn := r.idx.nthDestructuredVariable(id, 0); resourceReturn != nil {
			r.pushProps(resourceReturn, r.currentScope().node)
		}
	case m("createMutable", "createProjection"):
		if mutable := r.idx.returnedVariable(id); mutable != nil {
			r.pushProps(mutable, r.currentScope().node)
		}
	case m("mapArray"):
		if len(args) > 1 && isFunctionNode(args[1]) {
			if params := esParams(args[1]); len(params) >= 2 && params[1] != nil {
				if indexSignal := r.idx.identifierVariable(params[1]); indexSignal != nil {
					r.pushSignal(indexSignal, r.currentScope().node)
				}
			}
		}
	case m("indexArray"):
		if len(args) > 1 && isFunctionNode(args[1]) {
			if params := esParams(args[1]); len(params) >= 1 && params[0] != nil {
				if valueSignal := r.idx.identifierVariable(params[0]); valueSignal != nil {
					r.pushSignal(valueSignal, r.currentScope().node)
				}
			}
		}
	}
}
