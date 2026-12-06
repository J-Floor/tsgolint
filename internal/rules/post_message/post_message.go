// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/S2819/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2819/javascript
//
// DIVERGENCES:
//   - `/window/i.test(name)` is a hand-written ASCII case-insensitive substring
//     test. A non-unicode JS regex never folds a non-ASCII character onto an
//     ASCII one, so this is the same set of names.
//   - isEventOriginalEvent reads `memberExpr.object.type` on whatever node sits
//     on the other side of a `||`/`&&`/`??` next to the event identifier. When
//     that node is not a MemberExpression (e.g. `event || fallback`), the TS rule
//     throws a TypeError and ESLint aborts the file. The Go code returns false
//     instead and goes on.
//   - ESTree ChainExpression has no TS node. Where the TS reads `.property`,
//     `.object` or `.parent` on a slot that ESTree fills with a ChainExpression
//     (the callee `(w?.postMessage)`, an operand `event?.originalEvent`, the parent
//     of `event?.origin`), the Go code detects it with
//     sonar.HasChainExpressionParent and returns what the TS returns; where the TS
//     would throw (isEventOriginalEvent on a ChainExpression), it returns false.
//     isReferenceCompared lets the outermost chain link stand for the
//     ChainExpression grandparent, whose ancestors are the same.
//   - The esquery attribute `callee.property.name` also matches a
//     PrivateIdentifier (`this.#postMessage(...)`), whose ESTree name has no `#`.
//     The Go code strips the `#` of a typescript-go PrivateIdentifier to match.
//   - `window`, `self` and `globalThis` are builtin globals from the checker (see
//     the sonar scope model), not ESLint's configured globals. The SonarJS case
//     that declares `globals: { window: 'writable' }` is ported without the
//     configuration: with the DOM lib, `window` already resolves to a global
//     variable without definitions, so the same branch of
//     isWindowAliasedToWorkerGlobal runs. Without the DOM lib, the TS rule reads
//     `scope.through` while the Go rule may find no variable either; both then
//     read `through`.
//   - tsgolint always provides type information. The SonarJS case "No issues
//     without types" (DefaultParserRuleTester) is kept as a skipped case.
//   - Files are always analysed as modules by the sonar scope model; the SonarJS
//     `sourceType` settings of two cases are dropped.

package post_message

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const (
	postMessageName      = "postMessage"
	addEventListenerName = "addEventListener"
	onMessageName        = "onmessage"
)

func buildSpecifyTargetMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "specifyTarget",
		Description: "Specify a target origin for this message.",
	}
}

func buildVerifyOriginMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "verifyOrigin",
		Description: "Verify the origin of the received message.",
	}
}

var PostMessageRule = rule.Rule{
	Name: "post-message",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					// ESTree ImportExpression, not a CallExpression
					return
				}
				callee := sonar.Callee(node)
				// `CallExpression:matches([callee.name="postMessage"], [callee.property.name="postMessage"])`
				if esqueryName(callee) == postMessageName || memberPropertyName(callee) == postMessageName {
					checkPostMessageCall(node, ctx)
				}
				// `CallExpression[callee.property.name="addEventListener"]`
				if memberPropertyName(callee) == addEventListenerName {
					checkAddEventListenerCall(node, ctx)
				}
			},
			ast.KindBinaryExpression: func(node *ast.Node) {
				if sonar.IsAssignmentExpression(node) {
					checkOnMessageAssignment(node, ctx)
				}
			},
		}
	},
}

// esqueryName is the esquery attribute `name` of an ESTree node: the name of an
// Identifier or of a PrivateIdentifier (without `#`); "" when absent.
func esqueryName(node *ast.Node) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return node.Text()
	case ast.KindPrivateIdentifier:
		return strings.TrimPrefix(node.Text(), "#")
	}
	return ""
}

// memberPropertyName is the esquery attribute `property.name` of node, reached
// through an ESTree child slot (the callee): "" when node is not a MemberExpression,
// when ESTree sees a ChainExpression there (`(w?.postMessage)(m, "*")`), or when its
// property has no name.
func memberPropertyName(node *ast.Node) string {
	if !sonar.IsMemberExpression(node) || sonar.HasChainExpressionParent(node) {
		return ""
	}
	return esqueryName(sonar.MemberProperty(node))
}

// memberObjectOrNil is ESTree `node.object` for a MemberExpression; nil
// (`undefined`) for any other node.
func memberObjectOrNil(node *ast.Node) *ast.Node {
	if !sonar.IsMemberExpression(node) {
		return nil
	}
	return sonar.MemberObject(node)
}

// memberPropertyOrNil is ESTree `node.property` for a MemberExpression; nil
// (`undefined`) for any other node.
func memberPropertyOrNil(node *ast.Node) *ast.Node {
	if !sonar.IsMemberExpression(node) {
		return nil
	}
	return sonar.MemberProperty(node)
}

// The name heuristic is only a fallback for a receiver the type checker can't resolve
// (`any`/`unknown`); a resolved type is decided positively via resolvesToDomWindow
// instead of its printed name, so an alias, an `extends Window` interface, a `Window`-constrained
// generic, or a union/intersection member is still recognized even though none of those print as
// `"Window"`. A type declaring only `postMessage` (not `frames`) is not recognized as a `Window`.
func isWindowObject(node *ast.Node, ctx rule.RuleContext) bool {
	resolvedType := sonar.GetTypeFromTreeNode(ctx, node)
	if !sonar.IsAnyOrUnknownType(resolvedType) {
		return resolvesToDomWindow(resolvedType, ctx)
	}
	return containsWindowName(node)
}

// Requires `frames` alongside `postMessage`, since `postMessage` alone is also declared by
// `Worker`, `MessagePort`, `BroadcastChannel` and `ServiceWorker`, but `frames` only by `Window`.
// Purely structural (not tied to `lib.dom.d.ts`), so `@types/web` projects keep coverage; the
// trade-off is a hand-written type declaring both members being mistaken for a `Window`.
func resolvesToDomWindow(t *checker.Type, ctx rule.RuleContext) bool {
	members := []*checker.Type{t}
	if t.Flags()&checker.TypeFlagsUnionOrIntersection != 0 {
		members = t.Types()
	}
	return slices.ContainsFunc(members, func(member *checker.Type) bool {
		return hasMember(member, postMessageName, ctx) && hasMember(member, "frames", ctx)
	})
}

// hasMember is `type.getProperty(propertyName) !== undefined`.
func hasMember(t *checker.Type, propertyName string, ctx rule.RuleContext) bool {
	return ctx.TypeChecker.GetPropertyOfType(t, propertyName) != nil
}

func checkPostMessageCall(callExpr *ast.Node, ctx rule.RuleContext) {
	callee := sonar.Callee(callExpr)
	arguments := callExpr.Arguments()
	// Window.postMessage() can take 2 or 3 arguments
	if len(arguments) != 2 && len(arguments) != 3 {
		return
	}
	targetOrigin := sonar.GetValueOfExpression(ctx, arguments[1], sonar.IsLiteral, false)
	if targetOrigin == nil || targetOrigin.Kind != ast.KindStringLiteral || targetOrigin.Text() != "*" {
		return
	}
	if callee.Kind == ast.KindIdentifier {
		ctx.ReportNode(callee, buildSpecifyTargetMessage())
	}
	if !sonar.IsMemberExpression(callee) {
		return
	}
	if isWindowObject(sonar.MemberObject(callee), ctx) {
		ctx.ReportNode(callee, buildSpecifyTargetMessage())
	}
}

func checkAddEventListenerCall(callExpr *ast.Node, ctx rule.RuleContext) {
	callee := sonar.Callee(callExpr)
	args := callExpr.Arguments()
	if !sonar.IsMemberExpression(callee) ||
		// Test the receiver itself, not the `addEventListener` method: the method's own type
		// (an overloaded signature set) is not a Window and must not decide this.
		!isWindowObject(sonar.MemberObject(callee), ctx) ||
		len(args) < 2 ||
		!isMessageTypeEvent(args[0], ctx) ||
		isWindowAliasedToWorkerGlobal(sonar.MemberObject(callee), ctx) {
		return
	}

	checkMessageListener(ctx, args[1], callee)
}

func checkOnMessageAssignment(assignment *ast.Node, ctx rule.RuleContext) {
	binary := assignment.AsBinaryExpression()
	left := sonar.Unparen(binary.Left)
	if binary.OperatorToken.Kind != ast.KindEqualsToken ||
		!sonar.IsMemberExpression(left) ||
		sonar.IsComputedMember(left) ||
		!sonar.IsIdentifier(sonar.MemberProperty(left), onMessageName) ||
		!isWindowMessageReceiver(sonar.MemberObject(left), ctx) {
		return
	}

	checkMessageListener(ctx, binary.Right, left)
}

// Unlike `isWindowObject`, which falls back to the receiver name only when the type checker
// cannot resolve the receiver (`any`/`unknown`), the receiver of an `onmessage` assignment
// must resolve to `window` or `globalThis` itself. A name-based fallback is too coarse here:
// `onmessage` is also a property of unrelated transports such as WebSocket, so an untyped
// `wsWindowChannel.onmessage` assignment would be reported without this restriction.
//
// The conditions are ordered by cost: the receiver name rejects the vast majority of `onmessage`
// assignments without touching the type checker or the scope chain, and the Worker shim lookup
// comes last so that only a receiver that is otherwise a DOM `Window` pays for it.
func isWindowMessageReceiver(node *ast.Node, ctx rule.RuleContext) bool {
	receiver := sonar.GetUniqueWriteUsageOrNode(ctx, node, true)
	if receiver.Kind != ast.KindIdentifier ||
		(receiver.Text() != "window" && receiver.Text() != "globalThis") {
		return false
	}

	onMessage := ctx.TypeChecker.GetPropertyOfType(sonar.GetTypeFromTreeNode(ctx, receiver), onMessageName)
	isDomWindow := onMessage != nil && slices.ContainsFunc(onMessage.Declarations, func(declaration *ast.Node) bool {
		sourceFile := ast.GetSourceFileOfNode(declaration)
		return sourceFile != nil && strings.HasSuffix(sourceFile.FileName(), "lib.dom.d.ts")
	})
	return isDomWindow && !isWindowAliasedToWorkerGlobal(node, ctx)
}

// Detects `window = self` / `window = global` shims, used by scripts meant to run in a Worker
// while written against browser idioms. Such a file mutates the global itself, so any shim in
// it disqualifies every `window` receiver, wherever the write sits.
//
// Types cannot answer this: with the DOM lib loaded, `self` and `window` are both
// `Window & typeof globalThis`, so the shim has to be found syntactically.
//
// The write is looked up on the `window` variable when the analysis configuration declares it as
// a global, and among the unresolved references of the enclosing scope otherwise. Only the second
// case is known to occur in practice; the first is covered so that the check does not depend on
// whether `window` happens to be declared. A locally declared `window` is ignored because it does
// not mutate the global.
func isWindowAliasedToWorkerGlobal(node *ast.Node, ctx rule.RuleContext) bool {
	variable := sonar.GetVariableFromName(ctx, "window", node)
	if variable != nil && len(variable.Defs) > 0 {
		return false
	}
	var candidates []*sonar.Reference
	if variable != nil {
		candidates = variable.References
	} else {
		candidates = sonar.GetScope(ctx, node).Through
	}
	return slices.ContainsFunc(candidates, func(reference *sonar.Reference) bool {
		return reference.IsWrite() &&
			reference.Identifier.Text() == "window" &&
			sonar.IsIdentifier(reference.WriteExpr, "self", "global")
	})
}

func checkMessageListener(ctx rule.RuleContext, listenerNode *ast.Node, reportNode *ast.Node) {
	listener := sonar.ResolveFunction(ctx, sonar.GetUniqueWriteUsageOrNode(ctx, listenerNode, false))
	if listener != nil {
		if body := sonar.Unparen(listener.Body()); body != nil && body.Kind == ast.KindCallExpression &&
			body.Expression().Kind != ast.KindImportKeyword && !sonar.HasChainExpressionParent(body) {
			listener = sonar.ResolveFunction(ctx, body)
		}
	}
	if listener == nil || len(listener.Parameters()) == 0 {
		return
	}

	event := esTreeIdentifierParam(listener.Parameters()[0])
	if event == nil {
		return
	}

	if !hasVerifiedOrigin(ctx, listener, event) {
		ctx.ReportNode(reportNode, buildVerifyOriginMessage())
	}
}

// esTreeIdentifierParam returns the name of a parameter that is an ESTree
// `Identifier` (no default value, no rest, no destructuring), else nil.
func esTreeIdentifierParam(param *ast.Node) *ast.Node {
	p := param.AsParameterDeclaration()
	name := param.Name()
	if p.DotDotDotToken != nil || p.Initializer != nil || name == nil || name.Kind != ast.KindIdentifier {
		return nil
	}
	return name
}

// Checks if event.origin or event.originalEvent.origin is verified
func hasVerifiedOrigin(ctx rule.RuleContext, listener *ast.Node, event *ast.Node) bool {
	scope := sonar.GetScopeManager(ctx).Acquire(listener, false)
	var eventVariable *sonar.Variable
	if scope != nil {
		eventVariable = scope.FindVariable(event.Text())
	}
	if eventVariable != nil {
		eventIdentifiers := make([]*ast.Node, 0, len(eventVariable.References))
		for _, e := range eventVariable.References {
			eventIdentifiers = append(eventIdentifiers, e.Identifier)
		}
		for _, reference := range eventVariable.References {
			eventRef := reference.Identifier

			if isEventOriginCompared(eventRef) || isEventOriginalEventCompared(eventRef) {
				return true
			}
			// event OR-ed with event.originalEvent
			unionEvent := findUnionEvent(eventRef, eventIdentifiers)
			if unionEvent != nil && isReferenceCompared(scope, unionEvent) {
				return true
			}
			// event.origin OR-ed with event.originalEvent.origin
			unionOrigin := findUnionOrigin(eventRef, eventIdentifiers)
			if unionOrigin != nil && isEventOriginReferenceCompared(scope, unionOrigin) {
				return true
			}
		}
	}
	return false
}

// Looks for unionEvent = event | event.originalEvent
func findUnionEvent(event *ast.Node, eventIdentifiers []*ast.Node) *ast.Node {
	logicalExpr := sonar.ESTreeParent(event)
	if !sonar.IsLogicalExpression(logicalExpr) {
		return nil
	}
	left := sonar.Unparen(logicalExpr.AsBinaryExpression().Left)
	right := sonar.Unparen(logicalExpr.AsBinaryExpression().Right)
	if (left == event && isEventOriginalEvent(right, eventIdentifiers)) ||
		(right == event && isEventOriginalEvent(left, eventIdentifiers)) {
		return extractVariableDeclaratorIfExists(logicalExpr)
	}
	return nil
}

// looks for unionOrigin = event.origin | event.originalEvent.origin
func findUnionOrigin(eventRef *ast.Node, eventIdentifiers []*ast.Node) *ast.Node {
	memberExpr := sonar.ESTreeParent(eventRef)
	// looks for event.origin in a LogicalExpr
	// (ESTree: the parent of `event?.origin` is a ChainExpression, not the LogicalExpression)
	if !(sonar.IsMemberExpression(memberExpr) && !sonar.HasChainExpressionParent(memberExpr) &&
		sonar.IsLogicalExpression(sonar.ESTreeParent(memberExpr))) {
		return nil
	}
	logicalExpr := sonar.ESTreeParent(memberExpr)
	left := sonar.Unparen(logicalExpr.AsBinaryExpression().Left)
	right := sonar.Unparen(logicalExpr.AsBinaryExpression().Right)
	if !(left == memberExpr && isEventOriginalEventOrigin(right, eventIdentifiers)) &&
		!(right == memberExpr && isEventOriginalEventOrigin(left, eventIdentifiers)) {
		return nil
	}
	return extractVariableDeclaratorIfExists(logicalExpr)
}

// checks if memberExpr is event.originalEvent.origin
func isEventOriginalEventOrigin(memberExpr *ast.Node, eventIdentifiers []*ast.Node) bool {
	// ESTree: an operand such as `event?.originalEvent.origin` is a ChainExpression,
	// whose `object` is undefined.
	if sonar.HasChainExpressionParent(memberExpr) {
		return false
	}
	subMemberExpr := memberObjectOrNil(memberExpr)
	// ESTree: the object of `(event?.originalEvent).origin` is a ChainExpression.
	if !sonar.IsMemberExpression(subMemberExpr) || sonar.HasChainExpressionParent(subMemberExpr) {
		return false
	}
	isOrigin := sonar.IsIdentifier(sonar.MemberProperty(memberExpr), "origin")
	return isEventOriginalEvent(subMemberExpr, eventIdentifiers) && isOrigin
}

// Looks for an occurrence of the provided node in an IfStatement
func isReferenceCompared(scope *sonar.Scope, identifier *ast.Node) bool {
	getGrandParent := func(node *ast.Node) *ast.Node {
		parent := sonar.ESTreeParent(node)
		if sonar.HasChainExpressionParent(parent) {
			// ESTree: the grandparent of `u` in `u?.origin` is the ChainExpression. The
			// outermost link stands for it: isInIfStatement only looks at its ancestors,
			// which are the ChainExpression's.
			return parent
		}
		return sonar.ESTreeParent(parent)
	}
	return checkReference(scope, identifier, getGrandParent)
}

// checks if a reference of identifier is
// node.identifier
func isEventOriginReferenceCompared(scope *sonar.Scope, identifier *ast.Node) bool {
	getParent := func(node *ast.Node) *ast.Node {
		return sonar.ESTreeParent(node)
	}
	return checkReference(scope, identifier, getParent)
}

func checkReference(scope *sonar.Scope, identifier *ast.Node, callback func(*ast.Node) *ast.Node) bool {
	// `scope?.variables.find(v => v.name === identifier.name)`: a declarator id that
	// is a pattern has no name and matches no variable.
	if scope == nil || identifier.Kind != ast.KindIdentifier {
		return false
	}
	identifierVariable := scope.FindVariable(identifier.Text())
	if identifierVariable == nil {
		return false
	}
	for _, reference := range identifierVariable.References {
		binaryExpressionCandidate := callback(reference.Identifier)
		if isInIfStatement(binaryExpressionCandidate) {
			return true
		}
	}
	return false
}

// checks if memberExpr is event.originalEvent
func isEventOriginalEvent(memberExpr *ast.Node, eventIdentifiers []*ast.Node) bool {
	// TS: `memberExpr.object.type` throws when memberExpr is not a MemberExpression,
	// e.g. a ChainExpression operand `event?.originalEvent` (see DIVERGENCES); Go
	// returns false.
	if !sonar.IsMemberExpression(memberExpr) || sonar.HasChainExpressionParent(memberExpr) {
		return false
	}
	object := sonar.MemberObject(memberExpr)
	isEvent := object.Kind == ast.KindIdentifier && slices.Contains(eventIdentifiers, object)
	isOriginalEvent := sonar.IsIdentifier(sonar.MemberProperty(memberExpr), "originalEvent")
	return isEvent && isOriginalEvent
}

// Extracts the identifier to which the 'node' expression is assigned to
func extractVariableDeclaratorIfExists(node *ast.Node) *ast.Node {
	parent := sonar.ESTreeParent(node)
	if parent == nil || parent.Kind != ast.KindVariableDeclaration {
		return nil
	}
	return parent.Name()
}

// Looks for an IfStatement with event.origin
func isEventOriginCompared(event *ast.Node) bool {
	memberExpr := findEventOrigin(event)
	return isInIfStatement(memberExpr)
}

// Looks for an IfStatement with event.originalEvent.origin
func isEventOriginalEventCompared(event *ast.Node) bool {
	eventOriginalEvent := findEventOriginalEvent(event)
	if eventOriginalEvent == nil || sonar.ESTreeParent(eventOriginalEvent) == nil {
		return false
	}
	// ESTree: the parent of `event?.originalEvent` (as in `(event?.originalEvent).origin`)
	// is a ChainExpression, which has no `property`.
	if sonar.HasChainExpressionParent(eventOriginalEvent) {
		return false
	}

	if !isPropertyOrigin(sonar.ESTreeParent(eventOriginalEvent)) {
		return false
	}
	return isInIfStatement(eventOriginalEvent)
}

// Returns event.origin MemberExpression, if exists
func findEventOrigin(event *ast.Node) *ast.Node {
	parent := sonar.ESTreeParent(event)
	if !sonar.IsMemberExpression(parent) {
		return nil
	}
	if isPropertyOrigin(parent) {
		return parent
	}
	return nil
}

// Checks if node has a property 'origin'
func isPropertyOrigin(node *ast.Node) bool {
	return sonar.IsIdentifier(memberPropertyOrNil(node), "origin")
}

// Returns event.originalEvent MemberExpression, if exists
func findEventOriginalEvent(event *ast.Node) *ast.Node {
	memberExpr := sonar.ESTreeParent(event)
	if !sonar.IsMemberExpression(memberExpr) {
		return nil
	}
	eventCandidate := sonar.MemberObject(memberExpr)
	originalEventIdentifierCandidate := sonar.MemberProperty(memberExpr)
	if eventCandidate == event && sonar.IsIdentifier(originalEventIdentifierCandidate, "originalEvent") {
		return memberExpr
	}
	return nil
}

// Checks if the current node is nested in an IfStatement
func isInIfStatement(node *ast.Node) bool {
	// this checks for 'undefined' and 'null', because node.parent can be 'null'
	if node == nil {
		return false
	}
	return sonar.FindFirstMatchingLocalAncestor(node, sonar.IsIfStatement) != nil
}

func isMessageTypeEvent(eventNode *ast.Node, ctx rule.RuleContext) bool {
	eventValue := sonar.GetValueOfExpression(ctx, eventNode, sonar.IsLiteral, false)
	return eventValue != nil && eventValue.Kind == ast.KindStringLiteral &&
		strings.ToLower(eventValue.Text()) == "message"
}

// containsWindowName is `WindowNameVisitor.containsWindowName(node, context)`.
func containsWindowName(root *ast.Node) bool {
	hasWindowName := false
	var visitNode func(node *ast.Node)
	visitNode = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && containsWindowIgnoreCase(node.Text()) {
			hasWindowName = true
		}
		for _, childNode := range sonar.ChildrenOf(node) {
			visitNode(childNode)
		}
	}
	visitNode(root)
	return hasWindowName
}

// containsWindowIgnoreCase is `/window/i.test(name)` (non-unicode regex: ASCII
// case folding only).
func containsWindowIgnoreCase(name string) bool {
	const pattern = "window"
	for i := 0; i+len(pattern) <= len(name); i++ {
		match := true
		for j := 0; j < len(pattern); j++ {
			c := name[i+j]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != pattern[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
