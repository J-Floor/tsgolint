// Port of J-OS's mustUseResult.js (over @ninoseki/eslint-plugin-neverthrow's
// must-use-result, MIT). Reports a Result, or a Promise, array or tuple of
// Results, that the code drops: a statement, a `void`, a return whose caller
// discards it, a .then callback that ignores it, or a Promise resolver that
// hands it on to nobody. The consumers option names the functions that
// really read a Result; a call counts only when the checker resolves it to
// the declaration in the named file.
package must_use_result

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const messageText = "This Result is dropped. Return it, unwrap() it at the handler edge, or check isErr() / match(). Never _unsafeUnwrap."

// resultMethods are the methods that make a type a Result.
var resultMethods = []string{"mapErr", "map", "andThen", "orElse", "match", "unwrapOr"}

// handledMethods end a Result's chain: calling one of them handles the Result.
var handledMethods = []string{"match", "unwrapOr", "_unsafeUnwrap", "_unsafeUnwrapErr"}

type consumerFile struct {
	file  string
	names []string
}

// builtInConsumers is the consumer every package shares, added to the option.
var builtInConsumers = []consumerFile{{file: "packages/result/index.ts", names: []string{"ignore"}}}

var MustUseResultRule = rule.Rule{
	Name: "must-use-result",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[MustUseResultOptions](options, "must-use-result")
		c := newChecker(ctx, opts)
		base := &baseCheck{c: c}
		processBase := func(node *ast.Node) { base.processSelector(node, false) }
		return rule.RuleListeners{
			ast.KindCallExpression:      processBase,
			ast.KindNewExpression:       processBase,
			ast.KindAwaitExpression:     processBase,
			ast.KindExpressionStatement: c.checkExpressionStatement,
			ast.KindArrowFunction:       c.checkArrowFunction,
			ast.KindReturnStatement:     c.checkReturnStatement,
		}
	},
}

// ruleChecker holds one file's rule state: the type checker, the consumers and a
// cache of each variable's references.
type ruleChecker struct {
	ctx          rule.RuleContext
	tc           *checker.Checker
	consumers    []consumerFile
	resolverFile string
	references   map[*ast.Symbol][]*ast.Node
	// inProgress holds the declarations whose references are being followed, so
	// declarations that only read each other end the walk.
	inProgress map[*ast.Node]bool
}

func newChecker(ctx rule.RuleContext, opts MustUseResultOptions) *ruleChecker {
	consumers := append([]consumerFile{}, builtInConsumers...)
	for file, names := range opts.Consumers {
		consumers = append(consumers, consumerFile{file: file, names: names})
	}
	return &ruleChecker{
		ctx:          ctx,
		tc:           ctx.TypeChecker,
		consumers:    consumers,
		resolverFile: opts.ResolverFile,
		references:   map[*ast.Symbol][]*ast.Node{},
		inProgress:   map[*ast.Node]bool{},
	}
}

// --- tree helpers -----------------------------------------------------------

// unparen skips ParenthesizedExpression, which ESTree does not have.
func unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// esParent is the parent as ESTree sees it: parentheses are skipped.
func esParent(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	parent := node.Parent
	for parent != nil && parent.Kind == ast.KindParenthesizedExpression {
		parent = parent.Parent
	}
	return parent
}

// containsNode reports whether one of the list's nodes, parentheses removed, is node.
func containsNode(list *ast.NodeList, node *ast.Node) bool {
	if list == nil {
		return false
	}
	for _, element := range list.Nodes {
		if unparen(element) == node {
			return true
		}
	}
	return false
}

func identifierText(node *ast.Node) (string, bool) {
	if node == nil || node.Kind != ast.KindIdentifier {
		return "", false
	}
	return node.AsIdentifier().Text, true
}

// propertyName is the name of `obj.name`, and false for any other access.
func propertyName(member *ast.Node) (string, bool) {
	if member == nil || member.Kind != ast.KindPropertyAccessExpression {
		return "", false
	}
	return identifierText(member.AsPropertyAccessExpression().Name())
}

func isFunctionNode(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindMethodDeclaration,
		ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

// isFunctionBoundary is isFunctionNode plus the function declaration, which
// ESTree's enclosing-function walk stops at as well.
func isFunctionBoundary(node *ast.Node) bool {
	return isFunctionNode(node) || (node != nil && node.Kind == ast.KindFunctionDeclaration)
}

// scopeOwner is the scope that holds a declaration or a node, as ESLint's
// scope manager sees it. With hoistVar, a `var` lives in its function.
func scopeOwner(node *ast.Node, hoistVar bool) *ast.Node {
	for cur := node; cur != nil; cur = esParent(cur) {
		switch cur.Kind {
		case ast.KindSourceFile, ast.KindClassStaticBlockDeclaration:
			return cur
		case ast.KindBlock:
			if !hoistVar && !isFunctionBoundary(cur.Parent) && (cur.Parent == nil || cur.Parent.Kind != ast.KindClassStaticBlockDeclaration) {
				return cur
			}
		case ast.KindForStatement, ast.KindForInStatement, ast.KindForOfStatement,
			ast.KindCaseBlock, ast.KindCatchClause:
			if !hoistVar {
				return cur
			}
		}
		if isFunctionBoundary(cur) {
			return cur
		}
	}
	return nil
}

// isVarHoisted: the declaration is `var`, so it lives in its function scope.
// `using` and `await using` are block-scoped like let and const.
func isVarHoisted(declaration *ast.Node) bool {
	list := declaration.Parent
	return list == nil || list.Flags&ast.NodeFlagsBlockScoped == 0
}

// --- types ------------------------------------------------------------------

func (c *ruleChecker) typeOf(node *ast.Node) *checker.Type {
	return c.tc.GetTypeAtLocation(unparen(node))
}

func constituents(t *checker.Type) []*checker.Type {
	return utils.UnionTypeParts(t)
}

func isVoidType(t *checker.Type) bool {
	return utils.IsTypeFlagSet(t, checker.TypeFlagsVoid)
}

// isResultType: some member of the type's apparent type has every result method.
func (c *ruleChecker) isResultType(t *checker.Type) bool {
	for _, member := range constituents(checker.Checker_getApparentType(c.tc, t)) {
		all := true
		for _, method := range resultMethods {
			if checker.Checker_getPropertyOfType(c.tc, member, method) == nil {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

func (c *ruleChecker) isResultLike(node *ast.Node) bool {
	return node != nil && c.isResultType(c.typeOf(node))
}

func (c *ruleChecker) isListType(t *checker.Type) bool {
	return checker.Checker_isArrayType(c.tc, t) || checker.IsTupleType(t)
}

// carriesResult: the awaited type is a Result, or an array or tuple of them.
func (c *ruleChecker) carriesResult(t *checker.Type) bool {
	awaited := checker.Checker_getAwaitedType(c.tc, t)
	if awaited == nil {
		awaited = t
	}
	candidates := []*checker.Type{awaited}
	for _, member := range constituents(awaited) {
		if c.isListType(member) {
			candidates = append(candidates, checker.Checker_getTypeArguments(c.tc, member)...)
		}
	}
	for _, candidate := range candidates {
		if c.isResultType(candidate) {
			return true
		}
	}
	return false
}

// returnsNothing: void, Promise<void> or a union of them.
func (c *ruleChecker) returnsNothing(t *checker.Type) bool {
	for _, member := range constituents(t) {
		if isVoidType(member) {
			continue
		}
		awaited := checker.Checker_getAwaitedType(c.tc, member)
		if awaited == nil {
			awaited = member
		}
		if !isVoidType(awaited) {
			return false
		}
	}
	return true
}

// returnIsDiscarded: every contextual signature of the function returns nothing.
func (c *ruleChecker) returnIsDiscarded(fn *ast.Node) bool {
	contextual := checker.Checker_getContextualType(c.tc, fn, checker.ContextFlagsNone)
	if contextual == nil {
		return false
	}
	var signatures []*checker.Signature
	for _, member := range constituents(contextual) {
		signatures = append(signatures, utils.GetCallSignatures(c.tc, member)...)
	}
	if len(signatures) == 0 {
		return false
	}
	for _, signature := range signatures {
		if !c.returnsNothing(checker.Checker_getReturnTypeOfSignature(c.tc, signature)) {
			return false
		}
	}
	return true
}

// --- symbols and references -------------------------------------------------

// symbolOf is the variable an identifier refers to. A shorthand property
// `{ result }` refers to the variable, not the property.
func (c *ruleChecker) symbolOf(identifier *ast.Node) *ast.Symbol {
	if parent := identifier.Parent; parent != nil && ast.IsShorthandPropertyAssignment(parent) {
		return checker.Checker_GetShorthandAssignmentValueSymbol(c.tc, parent)
	}
	return c.tc.GetSymbolAtLocation(identifier)
}

// referencesOf returns the identifiers that refer to the variable declared by
// declaration, within the scope that holds it. The declaring name is left out.
func (c *ruleChecker) referencesOf(declaration *ast.Node) []*ast.Node {
	name := declaration.AsVariableDeclaration().Name()
	symbol := c.tc.GetSymbolAtLocation(name)
	if symbol == nil {
		return nil
	}
	if refs, ok := c.references[symbol]; ok {
		return refs
	}
	var refs []*ast.Node
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		if node.Kind == ast.KindIdentifier && node != name && c.symbolOf(node) == symbol {
			refs = append(refs, node)
		}
		node.ForEachChild(visit)
		return false
	}
	if owner := scopeOwner(declaration, isVarHoisted(declaration)); owner != nil {
		owner.ForEachChild(visit)
	}
	c.references[symbol] = refs
	return refs
}

// --- which calls consume a Result -------------------------------------------

func (c *ruleChecker) isResolver(callee *ast.Node) bool {
	if c.resolverFile == "" || callee.Kind != ast.KindIdentifier {
		return false
	}
	symbol := c.tc.GetSymbolAtLocation(callee)
	if symbol == nil || symbol.ValueDeclaration == nil {
		return false
	}
	declaration := symbol.ValueDeclaration
	return ast.IsParameterDeclaration(declaration) &&
		strings.HasSuffix(ast.GetSourceFileOfNode(declaration).FileName(), "/"+c.resolverFile)
}

func (c *ruleChecker) isConsumer(call *ast.Node) bool {
	if c.isResolver(unparen(call.AsCallExpression().Expression)) {
		return true
	}
	signature := c.tc.GetResolvedSignature(call)
	if signature == nil || signature.Declaration() == nil {
		return false
	}
	declaration := signature.Declaration()
	name, ok := identifierText(declaration.Name())
	if !ok {
		return false
	}
	fileName := ast.GetSourceFileOfNode(declaration).FileName()
	for _, consumer := range c.consumers {
		if !strings.HasSuffix(fileName, "/"+consumer.file) {
			continue
		}
		for _, n := range consumer.names {
			if n == name {
				return true
			}
		}
	}
	return false
}

// isConsumerCall: the node is a consumer call, or an await of one.
func (c *ruleChecker) isConsumerCall(node *ast.Node) bool {
	call := node
	if node.Kind == ast.KindAwaitExpression {
		call = unparen(node.AsAwaitExpression().Expression)
	}
	return call != nil && call.Kind == ast.KindCallExpression && c.isConsumer(call)
}

// isHandedOn: the node is an argument of a consumer call, possibly through a
// conditional's branches.
func (c *ruleChecker) isHandedOn(node *ast.Node) bool {
	parent := esParent(node)
	if parent != nil && parent.Kind == ast.KindConditionalExpression && unparen(parent.AsConditionalExpression().Condition) != node {
		return c.isHandedOn(parent)
	}
	return parent != nil && parent.Kind == ast.KindCallExpression &&
		containsNode(parent.AsCallExpression().Arguments, node) &&
		c.isConsumer(parent)
}

// --- .then ------------------------------------------------------------------

// isThenned: the node is the receiver of .then(callback) and the callback
// takes the Result.
func (c *ruleChecker) isThenned(node *ast.Node) bool {
	member := esParent(node)
	if member == nil || member.Kind != ast.KindPropertyAccessExpression || unparen(member.AsPropertyAccessExpression().Expression) != node {
		return false
	}
	if name, _ := propertyName(member); name != "then" {
		return false
	}
	call := esParent(member)
	if call == nil || call.Kind != ast.KindCallExpression {
		return false
	}
	arguments := call.AsCallExpression().Arguments
	if arguments == nil || len(arguments.Nodes) == 0 {
		return false
	}
	return c.callbackTakesResult(unparen(arguments.Nodes[0]))
}

// callbackTakesResult: a named handler takes a parameter; an inline one uses
// its first parameter. A pattern, default or rest parameter counts as taking it.
func (c *ruleChecker) callbackTakesResult(callback *ast.Node) bool {
	var parameters []*ast.Node
	switch callback.Kind {
	case ast.KindArrowFunction:
		parameters = callback.AsArrowFunction().Parameters.Nodes
	case ast.KindFunctionExpression:
		parameters = callback.AsFunctionExpression().Parameters.Nodes
	default:
		for _, signature := range utils.GetCallSignatures(c.tc, c.typeOf(callback)) {
			if len(signature.Parameters()) > 0 {
				return true
			}
		}
		return false
	}
	if len(parameters) == 0 {
		return false
	}
	parameter := parameters[0].AsParameterDeclaration()
	if !ast.IsIdentifier(parameter.Name()) || parameter.Initializer != nil || parameter.DotDotDotToken != nil {
		return true
	}
	name := parameter.Name()
	symbol := c.tc.GetSymbolAtLocation(name)
	if symbol == nil {
		return false
	}
	used := false
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		if node.Kind == ast.KindIdentifier && node != name && c.symbolOf(node) == symbol {
			used = true
		}
		if !used {
			node.ForEachChild(visit)
		}
		return used
	}
	callback.ForEachChild(visit)
	return used
}

// --- the base plugin --------------------------------------------------------

type baseCheck struct {
	c *ruleChecker
}

// report reports a Result the code drops, unless a consumer or .then takes it.
func (b *baseCheck) report(node *ast.Node) {
	c := b.c
	if c.isHandedOn(node) || c.isConsumerCall(node) || c.isThenned(node) {
		return
	}
	c.ctx.ReportNode(node, ruleMessage())
}

// processSelector returns true when the Result at node is dropped. A reference
// (isRef) is only asked, never reported.
func (b *baseCheck) processSelector(node *ast.Node, isRef bool) bool {
	c := b.c
	parent := esParent(node)
	if parent != nil && isTypeWrapper(parent) {
		return false
	}
	if parent != nil && isIgnoredParent(parent) {
		return false
	}
	if !c.isResultLike(node) {
		return false
	}
	if node.Kind == ast.KindCallExpression && parent != nil && parent.Kind == ast.KindAwaitExpression {
		return false
	}
	if b.isHandledResult(node) {
		return false
	}
	if b.isInsideSafeTryYield(node) {
		return false
	}
	if isCheckedResult(node) {
		return false
	}
	if isReturned(node) {
		return false
	}
	if c.enclosingResultCall(node) != nil {
		return false
	}
	if b.handleAssignation(node) {
		return false
	}
	if !isRef {
		b.report(node)
	}
	return true
}

// typeWrapperKind: the kind is a TypeScript-only expression wrapper (`x as T`,
// `x!`, `x satisfies T`, `<T>x`). skipTypeWrappers climbs through these.
func typeWrapperKind(kind ast.Kind) bool {
	switch kind {
	case ast.KindAsExpression, ast.KindNonNullExpression, ast.KindSatisfiesExpression, ast.KindTypeAssertionExpression:
		return true
	}
	return false
}

// isTypeWrapper: the parent is a TypeScript-only use of the node, which the JS
// rule treats as a use: a wrapper, an `implements`/`extends` clause, or `typeof`.
func isTypeWrapper(parent *ast.Node) bool {
	return typeWrapperKind(parent.Kind) ||
		parent.Kind == ast.KindExpressionWithTypeArguments || parent.Kind == ast.KindTypeQuery
}

// isIgnoredParent: a class or method declaration, or a class property, does not
// use the Result it holds. tsgo has no ChainExpression node, so `holder?.get()`
// is the call itself here: `class A { f = holder?.get(); }` and an optional
// call passed to a consumer are treated like their non-optional forms. That is
// more lenient than the JS rule, whose ChainExpression wrapper hid the parent.
func isIgnoredParent(parent *ast.Node) bool {
	switch parent.Kind {
	case ast.KindClassDeclaration, ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindPropertyDeclaration:
		return true
	}
	return false
}

// isHandledResult: a handled method is called on the node, or on a chain it
// starts, or it is awaited into one.
func (b *baseCheck) isHandledResult(node *ast.Node) bool {
	member := esParent(node)
	if member != nil && (member.Kind == ast.KindPropertyAccessExpression || member.Kind == ast.KindElementAccessExpression) {
		name, _ := propertyName(member)
		call := esParent(member)
		methodIsCalled := call != nil && call.Kind == ast.KindCallExpression && unparen(call.AsCallExpression().Expression) == member
		if name != "" && methodIsCalled && containsString(handledMethods, name) {
			return true
		}
		if parent := esParent(member); parent != nil && parent.Kind != ast.KindExpressionStatement {
			return b.isHandledResult(parent)
		}
	}
	if node.Kind == ast.KindAwaitExpression {
		return b.isHandledResult(unparen(node.AsAwaitExpression().Expression))
	}
	return false
}

func containsString(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// isInsideSafeTryYield: the node is `yield* node` in a generator that is passed to safeTry.
func (b *baseCheck) isInsideSafeTryYield(node *ast.Node) bool {
	current := node
	foundDelegate := false
	for {
		parent := esParent(current)
		if parent == nil {
			return false
		}
		if parent.Kind == ast.KindYieldExpression && unparen(parent.AsYieldExpression().Expression) == current {
			if parent.AsYieldExpression().AsteriskToken == nil {
				return false
			}
			foundDelegate = true
		}
		if isFunctionBoundary(parent) {
			return foundDelegate && parent.Kind == ast.KindFunctionExpression &&
				parent.AsFunctionExpression().AsteriskToken != nil &&
				b.isPassedToSafeTry(parent)
		}
		current = parent
	}
}

// isPassedToSafeTry: the function is an argument of safeTry, or is bound to a
// const that is.
func (b *baseCheck) isPassedToSafeTry(fn *ast.Node) bool {
	passed := b.unwrapBindChain(fn)
	if isSafeTryArgument(passed) {
		return true
	}
	declaration := esParent(passed)
	if declaration == nil || declaration.Kind != ast.KindVariableDeclaration ||
		unparen(declaration.AsVariableDeclaration().Initializer) != passed || !ast.IsIdentifier(declaration.AsVariableDeclaration().Name()) {
		return false
	}
	// `await using` carries the Const bit too, so Using must be excluded explicitly.
	if list := declaration.Parent; list == nil || list.Flags&ast.NodeFlagsConst == 0 || list.Flags&ast.NodeFlagsUsing != 0 {
		return false
	}
	for _, ref := range b.c.referencesOf(declaration) {
		if isSafeTryArgument(b.unwrapBindChain(ref)) {
			return true
		}
	}
	return false
}

func isSafeTryArgument(node *ast.Node) bool {
	call := esParent(node)
	return call != nil && call.Kind == ast.KindCallExpression &&
		containsNode(call.AsCallExpression().Arguments, node) &&
		isSafeTryCallee(unparen(call.AsCallExpression().Expression))
}

func isSafeTryCallee(callee *ast.Node) bool {
	if callee.Kind == ast.KindIdentifier {
		return callee.AsIdentifier().Text == "safeTry"
	}
	name, _ := propertyName(callee)
	return name == "safeTry"
}

// skipTypeWrappers climbs through `as`, `!`, `satisfies` and `<T>` wrappers.
func skipTypeWrappers(node *ast.Node) *ast.Node {
	current := node
	for {
		parent := esParent(current)
		if parent == nil || !typeWrapperKind(parent.Kind) {
			return current
		}
		current = parent
	}
}

// unwrapBindChain climbs through `.bind(...)` calls and type wrappers.
func (b *baseCheck) unwrapBindChain(node *ast.Node) *ast.Node {
	current := skipTypeWrappers(node)
	for call := bindCall(current); call != nil; call = bindCall(current) {
		current = skipTypeWrappers(call)
	}
	return current
}

// bindCall is the call of `node.bind(...)`, or nil.
func bindCall(node *ast.Node) *ast.Node {
	member := esParent(node)
	if member == nil {
		return nil
	}
	var isBind bool
	switch member.Kind {
	case ast.KindPropertyAccessExpression:
		name, _ := propertyName(member)
		isBind = name == "bind" && unparen(member.AsPropertyAccessExpression().Expression) == node
	case ast.KindElementAccessExpression:
		argument := member.AsElementAccessExpression().ArgumentExpression
		isBind = argument != nil && argument.Kind == ast.KindStringLiteral &&
			argument.AsStringLiteral().Text == "bind" && unparen(member.AsElementAccessExpression().Expression) == node
	}
	if !isBind {
		return nil
	}
	call := esParent(member)
	if call == nil || call.Kind != ast.KindCallExpression || unparen(call.AsCallExpression().Expression) != member {
		return nil
	}
	return call
}

// isCheckedResult: the node is the receiver of a called isOk or isErr.
func isCheckedResult(node *ast.Node) bool {
	if node.Kind != ast.KindIdentifier {
		return false
	}
	member := esParent(node)
	if member == nil || member.Kind != ast.KindPropertyAccessExpression {
		return false
	}
	name, _ := propertyName(member)
	call := esParent(member)
	return (name == "isOk" || name == "isErr") && call != nil && call.Kind == ast.KindCallExpression
}

// isReturned: the node flows into an arrow's body or a return statement before
// any block ends it.
func isReturned(node *ast.Node) bool {
	for current := node; current != nil; current = esParent(current) {
		switch current.Kind {
		case ast.KindArrowFunction, ast.KindReturnStatement:
			return true
		case ast.KindBlock, ast.KindSourceFile:
			return false
		}
	}
	return false
}

// enclosingResultCall: the node is an element of an array that is an argument
// of a call whose result is a Result.
func (c *ruleChecker) enclosingResultCall(node *ast.Node) *ast.Node {
	array := esParent(node)
	if array == nil || array.Kind != ast.KindArrayLiteralExpression || !containsNode(array.AsArrayLiteralExpression().Elements, node) {
		return nil
	}
	call := esParent(array)
	if call == nil || call.Kind != ast.KindCallExpression || !containsNode(call.AsCallExpression().Arguments, array) {
		return nil
	}
	if !c.isResultLike(call) {
		return nil
	}
	return call
}

// assignedDeclaration is the nearest enclosing `const x = ...` (or let, var)
// whose initializer is a Result, within the same block.
func (c *ruleChecker) assignedDeclaration(node *ast.Node) *ast.Node {
	for current := node; current != nil; current = esParent(current) {
		if current.Kind == ast.KindVariableDeclaration {
			declaration := current.AsVariableDeclaration()
			if declaration.Initializer != nil && c.isResultLike(declaration.Initializer) && ast.IsIdentifier(declaration.Name()) {
				return current
			}
		}
		if current.Kind == ast.KindBlock || current.Kind == ast.KindSourceFile {
			return nil
		}
	}
	return nil
}

// handleAssignation: the node's variable is used, through at least one
// reference that is handled.
// A declaration already being followed is a cycle (`var a = x ? r : b; var b = a;`):
// nothing outside the cycle reads it, so the cycle is not a use and it reports as
// not handled.
func (b *baseCheck) handleAssignation(node *ast.Node) bool {
	declaration := b.c.assignedDeclaration(node)
	if declaration == nil {
		return false
	}
	// ESLint looks the variable up in the node's own scope only.
	if scopeOwner(node, false) != scopeOwner(declaration, isVarHoisted(declaration)) {
		return false
	}
	if b.c.inProgress[declaration] {
		return false
	}
	b.c.inProgress[declaration] = true
	defer delete(b.c.inProgress, declaration)
	for _, ref := range b.c.referencesOf(declaration) {
		if !b.processSelector(ref, true) {
			return true
		}
	}
	return false
}

// --- the discarded-result checks ---------------------------------------------

func ruleMessage() rule.RuleMessage {
	return rule.RuleMessage{Id: "mustUseResult", Description: messageText}
}

// reportDiscard reports a dropped expression, unless a consumer takes it.
func (c *ruleChecker) reportDiscard(node *ast.Node) {
	if !c.isConsumerCall(node) {
		c.ctx.ReportNode(node, ruleMessage())
	}
}

func (c *ruleChecker) checkReturned(expression *ast.Node, enclosing *ast.Node) {
	if isFunctionNode(enclosing) && !c.isHandedOn(expression) &&
		c.carriesResult(c.typeOf(expression)) && c.returnIsDiscarded(enclosing) {
		c.reportDiscard(expression)
	}
}

func (c *ruleChecker) checkExpressionStatement(node *ast.Node) {
	expression := unparen(node.AsExpressionStatement().Expression)
	if expression.Kind == ast.KindBinaryExpression && ast.IsAssignmentOperator(expression.AsBinaryExpression().OperatorToken.Kind) {
		return
	}
	dropped := expression
	if expression.Kind == ast.KindVoidExpression {
		dropped = unparen(expression.AsVoidExpression().Expression)
	}
	t := c.typeOf(dropped)
	if !c.isResultType(t) && c.carriesResult(t) {
		c.reportDiscard(dropped)
	}
}

// checkArrowFunction covers `() => void x`, which drops x, and an expression
// body that a discarding callback returns.
func (c *ruleChecker) checkArrowFunction(node *ast.Node) {
	body := node.AsArrowFunction().Body
	if body.Kind == ast.KindBlock {
		return
	}
	body = unparen(body)
	if body.Kind != ast.KindVoidExpression {
		c.checkReturned(body, node)
		return
	}
	argument := unparen(body.AsVoidExpression().Expression)
	if c.carriesResult(c.typeOf(argument)) {
		c.reportDiscard(argument)
	}
}

func (c *ruleChecker) checkReturnStatement(node *ast.Node) {
	expression := node.AsReturnStatement().Expression
	if expression == nil {
		return
	}
	c.checkReturned(unparen(expression), enclosingFunction(node))
}

func enclosingFunction(node *ast.Node) *ast.Node {
	for current := esParent(node); current != nil; current = esParent(current) {
		if isFunctionBoundary(current) {
			return current
		}
	}
	return nil
}
