// Tracked-scope classification, stale-capture analysis and the ESTree helpers
// for the reactivity port. Each function keeps the shape of the upstream one it
// ports; the comments name the behaviour that is not obvious from the code.
package solid_reactivity

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
)

// handleTrackedScopes inspects one reference of a reactive variable: it must
// sit in a tracked scope, or else the reactivity is reported (declared here) or
// pushed to the enclosing function as a derived signal (declared above).
func (r *reactivity) handleTrackedScopes(identifier *ast.Node, declarationScope *ast.Node) {
	currentScopeNode := r.currentScope().node
	for _, ts := range r.currentScope().trackedScopes {
		if r.matchTrackedScope(ts, identifier) {
			return
		}
	}
	matchedExpression := false
	for _, ts := range r.currentScope().trackedScopes {
		if r.matchesAsExpression(ts, identifier) {
			matchedExpression = true
			break
		}
	}

	if declarationScope == currentScopeNode {
		// Report the member expression for props and stores, the call for
		// signals, and the identifier otherwise.
		var parentMember *ast.Node
		if p := esParent(identifier); esType(p) == "MemberExpression" {
			parentMember = p
			for esType(esParent(parentMember)) == "MemberExpression" {
				parentMember = esParent(parentMember)
			}
		}
		var parentCall *ast.Node
		if p := esParent(identifier); esType(p) == "CallExpression" {
			parentCall = p
		}
		inProviderValue := findParent(identifier, func(n *ast.Node) bool { return r.providerValueContainers[n] }) != nil
		node := identifier
		if parentMember != nil {
			node = parentMember
		} else if parentCall != nil {
			node = parentCall
		}
		name := identifier.Text()
		if parentMember != nil {
			name = solid_shared.Text(r.file, parentMember)
		}
		id := "untrackedReactive"
		if inProviderValue {
			id = "providerValue"
		} else if matchedExpression {
			id = "expectedFunctionGotExpression"
		}
		r.report(node, id, map[string]string{"name": name})
		return
	}

	// Declared above this function: the function becomes a derived signal.
	parent := r.parentScope()
	if parent == nil || !isFunctionNode(currentScopeNode) {
		return
	}
	r.checkStaleCapture(identifier)

	pushUnnamed := func() {
		for _, n := range parent.unnamed {
			if n == currentScopeNode {
				return
			}
		}
		parent.unnamed = append(parent.unnamed, currentScopeNode)
	}

	if r.isDirectlyReturned(currentScopeNode) {
		// An accessor handed to the caller: the caller decides where it lands.
	} else if currentScopeNode.Kind == ast.KindFunctionDeclaration {
		if vars := r.idx.declaredVariables(currentScopeNode); len(vars) > 0 {
			r.pushUniqueSignal(vars[0], declarationScope)
		} else {
			pushUnnamed()
		}
	} else if declarator := esParent(currentScopeNode); esType(declarator) == "VariableDeclarator" {
		if vars := r.idx.declaredVariables(declarator); len(vars) > 0 {
			r.pushUniqueSignal(vars[0], declarationScope)
		} else {
			pushUnnamed()
		}
	} else if typ, _ := r.effectivePropertyParent(currentScopeNode); typ == "Property" {
		// Unsafe to follow object properties: ignored, as upstream does.
	} else {
		pushUnnamed()
	}
}

// isDirectlyReturned: the function is the argument of a return, or the body of an arrow.
func (r *reactivity) isDirectlyReturned(fn *ast.Node) bool {
	parent := esParent(fn)
	if esType(parent) == "ReturnStatement" {
		return true
	}
	return esType(parent) == "ArrowFunctionExpression" && unparen(parent.Body()) == fn
}

// effectivePropertyParent is the parent of a function, looking through the
// conditional and logical wrappers that only decide whether the function is
// used (#235). Functions in a conditional's test are called, so they are not
// looked through.
func (r *reactivity) effectivePropertyParent(fn *ast.Node) (string, *ast.Node) {
	child := fn
	typ, parent := esParentOf(fn)
	for parent != nil {
		switch {
		case typ == "ConditionalExpression" && child != unparen(parent.AsConditionalExpression().Condition):
		case typ == "LogicalExpression" && child == unparen(parent.AsBinaryExpression().Right):
		default:
			return typ, parent
		}
		child = parent
		typ, parent = esParentOf(parent)
	}
	return typ, parent
}

// checkStaleCapture reports a signal called at setup whose value is captured in
// a variable that a returned function reads later.
func (r *reactivity) checkStaleCapture(identifier *ast.Node) bool {
	call := esParent(identifier)
	if esType(call) != "CallExpression" || unparen(calleeOf(call)) != identifier {
		return false
	}
	// Walk up through expressions to the declarator, never past a statement or a function.
	child := call
	for {
		p := esParent(child)
		if p == nil || esType(p) == "VariableDeclarator" || isFunctionNode(p) || statementSuffix(esType(p)) {
			break
		}
		child = p
	}
	declarator := esParent(child)
	if esType(declarator) != "VariableDeclarator" || unparen(declarator.Initializer()) != child {
		return false
	}
	currentScopeNode := r.currentScope().node
	for _, captured := range r.idx.declaredVariables(declarator) {
		// The initial/default/static naming convention opts into a one-time snapshot.
		if initialPrefixRegex.MatchString(captured.Name) {
			continue
		}
		for _, ref := range r.idx.refsOf(captured) {
			if r.isCapturedInReturnedFunction(ref.identifier, currentScopeNode) {
				r.report(call, "staleCapture", map[string]string{"name": identifier.Text(), "captured": captured.Name})
				return true
			}
		}
	}
	return false
}

// isCapturedInReturnedFunction: node sits in a nested function that escapes the
// boundary through a return (directly, inside returned JSX or objects, or as a
// declared closure that is returned).
func (r *reactivity) isCapturedInReturnedFunction(node *ast.Node, boundary *ast.Node) bool {
	var outermost *ast.Node
	cursor := node
	for cursor != nil && cursor != boundary {
		if isFunctionNode(cursor) {
			outermost = cursor
		}
		cursor = esParent(cursor)
	}
	if cursor == nil || outermost == nil {
		return false
	}
	child := outermost
	parent := esParent(child)
	for parent != nil && child != boundary {
		if esType(parent) == "ReturnStatement" {
			return true
		}
		// A callback passed to a call runs during the computation, where the capture is fresh (#223).
		if esType(parent) == "CallExpression" || esType(parent) == "NewExpression" {
			return false
		}
		if isFunctionNode(parent) {
			if parent == boundary && esType(child) == "BlockStatement" && r.isDeclaredClosureReturned(outermost, boundary) {
				return true
			}
			// Only an expression body is an implicit return (#250).
			return parent == boundary && esType(parent) == "ArrowFunctionExpression" &&
				unparen(parent.Body()) == child && esType(child) != "BlockStatement"
		}
		child = parent
		parent = esParent(child)
	}
	return false
}

// isDeclaredClosureReturned: the function is declared as a variable or a
// function declaration, and one of the names is returned.
func (r *reactivity) isDeclaredClosureReturned(closure *ast.Node, boundary *ast.Node) bool {
	var decl *ast.Node
	if closure.Kind == ast.KindFunctionDeclaration {
		decl = closure
	} else if p := esParent(closure); esType(p) == "VariableDeclarator" && unparen(p.Initializer()) == closure {
		decl = p
	}
	if decl == nil {
		return false
	}
	for _, sym := range r.idx.declaredVariables(decl) {
		for _, ref := range r.idx.refsOf(sym) {
			if r.isReferenceReturned(ref.identifier, boundary) {
				return true
			}
		}
	}
	return false
}

// isReferenceReturned: a return statement is above node, before any call or function.
func (r *reactivity) isReferenceReturned(node *ast.Node, boundary *ast.Node) bool {
	cursor := esParent(node)
	for cursor != nil && cursor != boundary {
		if esType(cursor) == "ReturnStatement" {
			return true
		}
		if esType(cursor) == "CallExpression" || esType(cursor) == "NewExpression" || isFunctionNode(cursor) {
			return false
		}
		cursor = esParent(cursor)
	}
	return false
}

// pushTrackedScope records a node as a tracked scope of the current function.
// An async or generator function there is async-tracked (allowed to read until
// its first await) or reported.
func (r *reactivity) pushTrackedScope(node *ast.Node, expect string, allowAsync bool) {
	node = unparen(node)
	if node == nil {
		return
	}
	cs := r.currentScope()
	cs.trackedScopes = append(cs.trackedScopes, trackedScope{node: node, expect: expect})
	if expect != "called-function" && isFunctionNode(node) && (isAsyncFunction(node) || isGeneratorFunction(node)) {
		if allowAsync {
			r.asyncTrackedScopes[node] = true
		} else if isAsyncFunction(node) {
			r.report(node, "noAsyncTrackedScope", nil)
		}
	}
}

// permissivelyTrackNode tracks every function, or signal-like identifier,
// inside an expression as a called function, without descending into them.
func (r *reactivity) permissivelyTrackNode(root *ast.Node) {
	var walk func(n *ast.Node)
	walk = func(n *ast.Node) {
		traced := r.trace(n)
		parent := esParent(traced)
		if isFunctionNode(traced) ||
			(esType(traced) == "Identifier" && esType(parent) != "MemberExpression" &&
				!(esType(parent) == "CallExpression" && unparen(calleeOf(parent)) == traced)) ||
			// A memo accessor, traced to the call that made it, is treated like a signal.
			(esType(traced) == "CallExpression" && calleeOf(traced).Kind == ast.KindIdentifier &&
				r.idx.matchImport(calleeOf(traced), []string{"createMemo", "createSelector", "children", "createProjection"}, calleeOf(traced).Text())) {
			r.pushTrackedScope(n, "called-function", false)
			return
		}
		n.ForEachChild(func(child *ast.Node) bool {
			walk(child)
			return false
		})
	}
	walk(root)
}

// checkForTrackedScopes marks the tracked scopes an expression opens: event
// handlers, `use:` directives, effect and memo callbacks, and so on.
func (r *reactivity) checkForTrackedScopes(node *ast.Node) {
	switch esType(node) {
	case "JSXExpressionContainer":
		r.checkJSXExpressionContainer(node)
	case "JSXSpreadAttribute":
		// <div {...props.nestedProps} />: {...props} is already ignored.
		r.pushTrackedScope(node.Expression(), "expression", false)
	case "NewExpression":
		callee := unparen(node.Expression())
		args := callArguments(node)
		if callee.Kind == ast.KindIdentifier && len(args) > 0 && args[0] != nil {
			switch callee.Text() {
			case "IntersectionObserver", "MutationObserver", "PerformanceObserver", "ReportingObserver", "ResizeObserver":
				// Observer callbacks may poll the current value.
				r.pushTrackedScope(args[0], "called-function", false)
			}
		}
	case "CallExpression":
		r.checkCallExpression(node)
	case "VariableDeclarator":
		r.checkDeclaratorTrackedScopes(node)
	case "AssignmentExpression":
		left := unparen(node.AsBinaryExpression().Left)
		right := unparen(node.AsBinaryExpression().Right)
		if (left.Kind == ast.KindPropertyAccessExpression || left.Kind == ast.KindElementAccessExpression) &&
			memberPropertyIdentifier(left) != nil && isFunctionNode(right) &&
			onKeyRegex.MatchString(memberPropertyIdentifier(left).Text()) {
			// ref.oninput = () => {...}: a manually attached event handler.
			r.pushTrackedScope(right, "called-function", false)
		}
	case "TaggedTemplateExpression":
		template := node.AsTaggedTemplateExpression().Template
		if template == nil || template.Kind != ast.KindTemplateExpression {
			return
		}
		for _, span := range template.AsTemplateExpression().TemplateSpans.Nodes {
			expression := unparen(span.AsTemplateSpan().Expression)
			if !isFunctionNode(expression) {
				continue
			}
			// css`color: ${props => props.color}`: a called function.
			r.pushTrackedScope(expression, "called-function", false)
			for _, param := range esParams(expression) {
				if param != nil && isPropsByName(param.Text()) {
					if variable := r.idx.identifierVariable(param); variable != nil {
						r.pushProps(variable, r.currentScope().node)
					}
				}
			}
		}
	}
}

// checkJSXExpressionContainer classifies a JSX expression by the attribute or
// child it sits in.
func (r *reactivity) checkJSXExpressionContainer(node *ast.Node) {
	expression := unparen(node.Expression())
	parent := esParent(node)
	if esType(parent) == "JSXAttribute" {
		attr := parent
		opening := esParent(attr)
		name, plainName := jsxAttrName(attr)
		if solid_shared.Text(r.file, attr.Name()) != "" && strings.HasPrefix(solid_shared.Text(r.file, attr.Name()), "on") &&
			esType(opening) == "JSXOpeningElement" && isIdentifierTag(opening) && isDOMElementName(tagText(opening)) {
			// Event handlers are called functions: reactive reads inside are fine.
			r.pushTrackedScope(expression, "called-function", false)
			return
		}
		if attr.Name().Kind == ast.KindJsxNamespacedName && jsxNamespace(attr) == "use" && isFunctionNode(expression) {
			r.pushTrackedScope(expression, "called-function", false)
			return
		}
		if plainName && name == "value" && esType(opening) == "JSXOpeningElement" && r.isProviderElementName(opening.TagName()) {
			// Providers read `value` once, when created: record the container for the specific message.
			r.providerValueContainers[node] = true
			return
		}
		if plainName && strings.HasPrefix(name, "static") && len(name) > len("static") && name[len("static")] >= 'A' && name[len("static")] <= 'Z' &&
			esType(opening) == "JSXOpeningElement" && isIdentifierTag(opening) && !isDOMElementName(tagText(opening)) {
			// A `static` prop on a component is deliberately not reactive.
			return
		}
		if plainName && name == "ref" && isFunctionNode(expression) {
			// Callback refs run when the element is created: called functions.
			r.pushTrackedScope(expression, "called-function", false)
			return
		}
	}
	if isJSXElementOrFragment(parent) && isFunctionNode(expression) {
		r.pushTrackedScope(expression, "function", false)
		return
	}
	r.pushTrackedScope(expression, "expression", false)
}

// checkCallExpression classifies a call's arguments: callbacks of Solid
// primitives, callbacks of known DOM and timer APIs, and arguments of custom
// hooks.
func (r *reactivity) checkCallExpression(node *ast.Node) {
	callee := calleeOf(node)
	args := callArguments(node)
	arg := func(i int) *ast.Node {
		if i < len(args) {
			return args[i]
		}
		return nil
	}
	m := func(names ...string) bool { return r.idx.matchImport(callee, names, callee.Text()) }
	switch callee.Kind {
	case ast.KindIdentifier:
		arg0, arg1 := arg(0), arg(1)
		name := callee.Text()
		switch {
		case m("createMemo", "children", "createEffect", "createRenderEffect", "createDeferred", "createComputed",
			"createSelector", "mapArray", "indexArray", "observable", "createTrackedEffect", "isPending", "latest",
			"resolve", "deep", "repeat", "createErrorBoundary", "createLoadingBoundary", "createRevealOrder",
			"dynamic", "dynamicComponent", "until"):
			// createMemo, dynamic and friends may take an async function in Solid 2.0.
			r.pushTrackedScope(arg0, "function", r.idx.matchImport(callee, []string{"createMemo", "createDeferred", "dynamic", "dynamicComponent"}, name))
			if m("createErrorBoundary", "createLoadingBoundary") && arg1 != nil {
				r.pushTrackedScope(arg1, "called-function", false)
			}
			if m("createEffect") && isFunctionNode(arg1) {
				// createEffect(compute, effect): the second function runs untracked.
				r.pushTrackedScope(arg1, "called-function", false)
			}
		case m("untrack") && arg0 != nil:
			r.pushTrackedScope(arg0, "called-function", false)
		case m("createResource"):
			arg1IsFunction := arg1 != nil && isFunctionNode(r.trace(arg1))
			if arg1IsFunction {
				r.pushTrackedScope(arg0, "function", false)
				r.pushTrackedScope(arg1, "called-function", false)
			} else if arg0 != nil {
				r.pushTrackedScope(arg0, "called-function", false)
			}
		case m("mergeProps", "merge"):
			for _, a := range node.Arguments() {
				if a.Kind == ast.KindSpreadElement {
					continue
				}
				if isFunctionNode(r.trace(unparen(a))) {
					r.pushTrackedScope(a, "function", false)
				}
			}
		case m("createSignal", "createStore", "createProjection", "createOptimistic", "createOptimisticStore") && isFunctionNode(arg0):
			r.pushTrackedScope(arg0, "function", true)
		case m("onMount", "onCleanup", "onError", "onSettled", "onFlush", "action") || timerName(name):
			r.pushTrackedScope(arg0, "called-function", false)
		case m("on"):
			if arg0 != nil {
				if arg0.Kind == ast.KindArrayLiteralExpression {
					for _, element := range arg0.AsArrayLiteralExpression().Elements.Nodes {
						if element.Kind != ast.KindOmittedExpression && element.Kind != ast.KindSpreadElement {
							r.pushTrackedScope(element, "function", false)
						}
					}
				} else {
					r.pushTrackedScope(arg0, "function", false)
				}
			}
			if arg1 != nil {
				// Dependencies are known, so the function may be async.
				r.pushTrackedScope(arg1, "called-function", false)
			}
		case m("createStore") && arg0 != nil && arg0.Kind == ast.KindObjectLiteralExpression:
			for _, property := range arg0.AsObjectLiteralExpression().Properties.Nodes {
				if property.Kind == ast.KindGetAccessor && isFunctionNode(property) {
					r.pushTrackedScope(property, "function", false)
				}
			}
		case m("runWithOwner"):
			if arg1 != nil && r.runWithOwnerIsTracked(arg0) {
				r.pushTrackedScope(arg1, "function", false)
			}
		case useOrCreateRegex.MatchString(name) || r.matchesCustom(name):
			// Custom hooks may or may not track their arguments: treat every argument as possibly tracked.
			for _, a := range node.Arguments() {
				r.permissivelyTrackNode(a)
			}
		case r.isInsideTrackedScopeOfParent():
			// An unknown call inside a tracked scope: its function arguments run there or later.
			for _, a := range node.Arguments() {
				if isFunctionNode(a) {
					r.pushTrackedScope(a, "called-function", false)
				}
			}
		}
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		property := memberPropertyIdentifier(callee)
		object := unparen(callee.Expression())
		if property == nil {
			return
		}
		name := property.Text()
		switch {
		case name == "addEventListener" && len(args) >= 2:
			r.pushTrackedScope(args[1], "called-function", false)
		case object.Kind == ast.KindIdentifier && (object.Text() == "window" || object.Text() == "globalThis" || object.Text() == "self") && timerName(name):
			if arg0 := arg(0); arg0 != nil {
				r.pushTrackedScope(arg0, "called-function", false)
			}
		case name == "then" || name == "catch" || name == "finally":
			// Promise callbacks run after the current tick: they may poll values.
			for _, a := range node.Arguments() {
				if a.Kind != ast.KindSpreadElement {
					r.pushTrackedScope(a, "called-function", false)
				}
			}
		case useOrCreateRegex.MatchString(name) || r.matchesCustom(name):
			for _, a := range node.Arguments() {
				r.permissivelyTrackNode(a)
			}
		}
	}
}

// timerName: a timer global, which calls its callback later.
func timerName(name string) bool {
	switch name {
	case "setInterval", "setTimeout", "setImmediate", "requestAnimationFrame", "requestIdleCallback":
		return true
	}
	return false
}

// isInsideTrackedScopeOfParent: the current function is itself a tracked scope of its parent.
func (r *reactivity) isInsideTrackedScopeOfParent() bool {
	parent := r.parentScope()
	if parent == nil {
		return false
	}
	for _, ts := range parent.trackedScopes {
		if (ts.expect == "function" || ts.expect == "called-function") && ts.node == r.currentScope().node {
			return true
		}
	}
	return false
}

// runWithOwnerIsTracked: runWithOwner(owner, fn) is a tracked scope unless the
// owner comes from a getOwner() call outside a tracked scope.
func (r *reactivity) runWithOwnerIsTracked(owner *ast.Node) bool {
	if owner == nil || owner.Kind != ast.KindIdentifier {
		return true
	}
	sym := r.idx.resolve(owner)
	decl := variableDefinition(sym)
	if decl == nil || esType(decl) != "VariableDeclarator" {
		return true
	}
	init := unparen(decl.Initializer())
	if init == nil || esType(init) != "CallExpression" || calleeOf(init).Kind != ast.KindIdentifier ||
		!r.idx.matchImport(calleeOf(init), []string{"getOwner"}, calleeOf(init).Text()) {
		return true
	}
	ownerFunction := findParent(decl, isProgramOrFunctionNode)
	scopeStackIndex := -1
	for i, item := range r.stack {
		if item.node == ownerFunction {
			scopeStackIndex = i
			break
		}
	}
	if scopeStackIndex >= 1 {
		tracked := false
		for _, ts := range r.stack[scopeStackIndex-1].trackedScopes {
			if ts.expect == "function" && ts.node == ownerFunction {
				tracked = true
				break
			}
		}
		if !tracked {
			return false
		}
	}
	return scopeStackIndex != 0
}

// checkDeclaratorTrackedScopes: a createReactive track function is a tracked
// scope at each call site, and its callback is a called function.
func (r *reactivity) checkDeclaratorTrackedScopes(node *ast.Node) {
	init := unparen(node.Initializer())
	if init == nil || esType(init) != "CallExpression" || calleeOf(init).Kind != ast.KindIdentifier {
		return
	}
	if !r.idx.matchImport(calleeOf(init), []string{"createReactive", "createReaction"}, calleeOf(init).Text()) {
		return
	}
	if track := r.idx.returnedVariable(node.Name()); track != nil {
		for _, ref := range r.idx.refsOf(track) {
			if ref.isReadOnly() && esType(esParent(ref.identifier)) == "CallExpression" &&
				unparen(calleeOf(esParent(ref.identifier))) == ref.identifier {
				if arg0 := callArguments(esParent(ref.identifier)); len(arg0) > 0 {
					r.pushTrackedScope(arg0[0], "function", false)
				}
			}
		}
	}
	if args := callArguments(init); len(args) > 0 && isFunctionNode(args[0]) {
		r.pushTrackedScope(args[0], "called-function", false)
	}
}

// isProviderElementName: a context provider element, `<X.Provider>`, `<XProvider>`, or a createContext() value.
func (r *reactivity) isProviderElementName(name *ast.Node) bool {
	if name == nil {
		return false
	}
	switch name.Kind {
	case ast.KindIdentifier:
		return strings.HasSuffix(name.Text(), "Provider") || r.isCreatedContext(name)
	case ast.KindPropertyAccessExpression:
		return name.Name().Text() == "Provider"
	}
	return false
}

// isCreatedContext: the name resolves to a `createContext()` call.
func (r *reactivity) isCreatedContext(name *ast.Node) bool {
	def := variableDefinition(r.idx.resolve(name))
	if def == nil || def.Kind != ast.KindVariableDeclaration {
		return false
	}
	init := unparen(def.Initializer())
	return init != nil && esType(init) == "CallExpression" && calleeOf(init).Kind == ast.KindIdentifier &&
		r.idx.matchImport(calleeOf(init), []string{"createContext"}, calleeOf(init).Text())
}

// trace follows a variable to the node that defines it, as trace() in
// eslint-plugin-solid's utils: a function, class or import, or the initializer of
// a constant (or never-reassigned) variable.
func (r *reactivity) trace(node *ast.Node) *ast.Node {
	if node == nil || node.Kind != ast.KindIdentifier {
		return node
	}
	sym := r.idx.resolve(node)
	def := variableDefinition(sym)
	if def == nil {
		return node
	}
	switch def.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindClassDeclaration, ast.KindClassExpression,
		ast.KindImportSpecifier, ast.KindImportClause, ast.KindNamespaceImport:
		return def
	case ast.KindVariableDeclaration:
		readOnly := true
		for _, ref := range r.idx.refsOf(sym) {
			if !ref.isReadOnly() {
				readOnly = false
				break
			}
		}
		if (ast.IsVarConst(def) || readOnly) && def.Name() != nil && def.Name().Kind == ast.KindIdentifier && def.Initializer() != nil {
			return r.trace(unparen(def.Initializer()))
		}
	}
	return node
}

// ---- helpers over the ESTree view ------------------------------------------

// calleeOf is the callee of a call or new expression, without parentheses.
func calleeOf(node *ast.Node) *ast.Node {
	return unparen(node.Expression())
}

// callArguments are the arguments of a call, without parentheses.
func callArguments(node *ast.Node) []*ast.Node {
	args := node.Arguments()
	out := make([]*ast.Node, len(args))
	for i, a := range args {
		out[i] = unparen(a)
	}
	return out
}

// containsArgument: node is one of the call's arguments.
func containsArgument(call *ast.Node, node *ast.Node) bool {
	for _, a := range callArguments(call) {
		if a == node {
			return true
		}
	}
	return false
}

// memberPropertyIdentifier is the property of a member access when it is an
// identifier, as ESTree's property.type === "Identifier" sees it. A computed
// access `a[b]` has the expression `b` as its property.
func memberPropertyIdentifier(member *ast.Node) *ast.Node {
	var property *ast.Node
	if member.Kind == ast.KindPropertyAccessExpression {
		property = member.Name()
	} else {
		property = unparen(argumentExpression(member))
	}
	if property != nil && property.Kind == ast.KindIdentifier {
		return property
	}
	return nil
}

// isPlainPropertyAccessKind: a non-computed member access.
func isPlainPropertyAccessKind(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindPropertyAccessExpression
}

// isComputedMember: an element access, which ESTree marks computed.
func isComputedMember(member *ast.Node) bool {
	return member.Kind == ast.KindElementAccessExpression
}

// memberName is the identifier name of a member access, when it has one.
func memberName(member *ast.Node) (string, bool) {
	if property := memberPropertyIdentifier(member); property != nil {
		return property.Text(), true
	}
	return "", false
}

// propertyName is the name of a non-computed member access's property.
func propertyName(member *ast.Node) string {
	name, _ := memberName(member)
	return name
}

// objectOf is the object of a member access, without parentheses.
func objectOf(member *ast.Node) *ast.Node {
	return unparen(member.Expression())
}

// isPlainPropertyAccess: a non-computed member access whose object is an expression.
func isPlainPropertyAccess(node *ast.Node) bool {
	return node.Kind == ast.KindPropertyAccessExpression
}

// arithmeticOrComparison: the binary operators on which an uncalled signal makes no sense.
func arithmeticOrComparison(binary *ast.Node) bool {
	switch binary.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindLessThanToken, ast.KindLessThanEqualsToken, ast.KindGreaterThanToken, ast.KindGreaterThanEqualsToken,
		ast.KindLessThanLessThanToken, ast.KindGreaterThanGreaterThanToken, ast.KindGreaterThanGreaterThanGreaterThanToken,
		ast.KindPlusToken, ast.KindMinusToken, ast.KindAsteriskToken, ast.KindSlashToken, ast.KindPercentToken,
		ast.KindAsteriskAsteriskToken, ast.KindBarToken, ast.KindCaretToken, ast.KindAmpersandToken, ast.KindInKeyword:
		return true
	}
	return false
}

// signOperator: a unary `-`, `+` or `~`.
func signOperator(unary *ast.Node) bool {
	switch unary.AsPrefixUnaryExpression().Operator {
	case ast.KindMinusToken, ast.KindPlusToken, ast.KindTildeToken:
		return true
	}
	return false
}

// isJSXElementOrFragment: the ESTree JSXElement or JSXFragment.
func isJSXElementOrFragment(node *ast.Node) bool {
	typ := esType(node)
	return typ == "JSXElement" || typ == "JSXFragment"
}

// jsxAttributesOf are the attributes of an opening element.
func jsxAttributesOf(opening *ast.Node) []*ast.Node {
	attributes := opening.Attributes()
	if attributes == nil {
		return nil
	}
	return attributes.Properties()
}

// jsxAttrName is the name of a JSX attribute when it is a plain identifier.
func jsxAttrName(attr *ast.Node) (string, bool) {
	name := attr.Name()
	if name != nil && name.Kind == ast.KindIdentifier {
		return name.Text(), true
	}
	return "", false
}

// jsxNamespace is the namespace of a namespaced JSX attribute name, or "".
func jsxNamespace(attr *ast.Node) string {
	name := attr.Name()
	if name == nil || name.Kind != ast.KindJsxNamespacedName {
		return ""
	}
	return name.AsJsxNamespacedName().Namespace.Text()
}

// isIdentifierTag: the opening element's tag is a plain identifier (ESTree JSXIdentifier).
func isIdentifierTag(opening *ast.Node) bool {
	tag := opening.TagName()
	return tag != nil && tag.Kind == ast.KindIdentifier
}

// tagText is the source text of an opening element's tag name.
func tagText(opening *ast.Node) string {
	return opening.TagName().Text()
}

// isDOMAttribute: the attribute belongs to a DOM element (a lowercase tag).
func isDOMAttribute(attr *ast.Node) bool {
	opening := esParent(attr)
	return esType(opening) == "JSXOpeningElement" && isIdentifierTag(opening) && isDOMElementName(tagText(opening))
}
