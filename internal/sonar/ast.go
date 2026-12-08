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
// Go translation of SonarJS rules/helpers/ast.ts (master @ 7d097df4).
// Ported symbols: FUNCTION_NODES (as IsFunctionNode), FunctionNodeType,
// functionLike (internal), isIdentifier, isTypeOnlyImport, isIfStatement,
// isMemberWithProperty, isMemberExpression (as IsMemberExpressionOf),
// isBinaryPlus, isArrayExpression, unwrapTypeScriptExpression,
// isStaticMethodCall, isMethodInvocation, isMethodCall,
// isCallingMethod, isFunctionNode, isLiteral, getUniqueWriteUsage,
// getUniqueWriteReference, getUniqueWriteUsageOrNode, getValueOfExpression,
// getLhsVariable, getVariableFromScope, getVariableFromName, resolveIdentifiers,
// resolveFromFunctionReference, resolveFunction, isStringLiteral, isRegexLiteral,
// isDotNotation, isIndexNotation, isObjectDestructuring, isStaticTemplateLiteral,
// isSimpleRawString, getSimpleRawStringValue, hasParent.
//
// DIVERGENCES:
//   - Nodes are typescript-go nodes; see CONTRACT.md for the ESTree mapping. Kind
//     predicates (Is*) test exactly the node they are given; resolvers (Get*,
//     Resolve*) skip parentheses on their input and never return a
//     ParenthesizedExpression.
//   - IsFunctionNode / FUNCTION_NODES also accept methods, accessors and
//     constructors with a body: that TS node stands for ESTree's inner
//     FunctionExpression. Bodiless declarations (ESTree TSDeclareFunction /
//     TSEmptyBodyFunctionExpression) are not function nodes.
//   - getValueOfExpression's `type` string parameter becomes a predicate
//     (e.g. sonar.IsLiteral for 'Literal'). With recursive=true, a cycle of
//     single-write aliases (`let a = b, b = a`) returns nil instead of
//     overflowing the stack as the TS code would.
//   - isMethodInvocation / isMethodCall return false for a parenthesised optional
//     chain callee such as `(a?.b)(x)`, whose ESTree callee is a ChainExpression.
//   - getUniqueWriteUsageOrNode returns nil for a nil node, where the TS code
//     throws a TypeError (`node.type` on undefined).
//   - getLhsVariable returns nil when the ESTree parent would be a ChainExpression
//     (node is the outermost link of an optional chain), as in ESTree.
//   - isRegexLiteral: ESTree sets `value` to null (so the TS predicate is false)
//     for a regex the JS engine cannot compile. Go only rejects invalid or
//     duplicated flags; an uncompilable pattern with valid flags is still a regex
//     literal.
//   - isMethodInvocation / isMemberWithProperty accept a computed member whose
//     property is an identifier (`a[b]`), exactly as the TS code does (ESTree
//     `property` is then an Identifier).
//   - getSimpleRawStringValue reads the raw text from the source file (typescript-go
//     does not store the raw text of a NoSubstitutionTemplateLiteral); the text is
//     not CRLF-normalised, like typescript-estree.

package sonar

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// FunctionNodeType stands for ESTree `FunctionDeclaration | FunctionExpression |
// ArrowFunctionExpression`; values satisfy IsFunctionNode.
type FunctionNodeType = *ast.Node

// isFunctionLikeBoundary is the Go form of `functionLike.has(node.type)`
// (FunctionDeclaration, FunctionExpression, ArrowFunctionExpression,
// MethodDefinition).
func isFunctionLikeBoundary(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	case ast.KindFunctionDeclaration:
		return node.Body() != nil
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		// ESTree: MethodDefinition (any body) or the FunctionExpression of an object
		// literal method; abstract members are TSAbstractMethodDefinition.
		return !ast.HasAbstractModifier(node)
	}
	return false
}

// IsIdentifier is the Go form of `isIdentifier(node, ...values)`.
func IsIdentifier(node *ast.Node, values ...string) bool {
	return node != nil && node.Kind == ast.KindIdentifier && (len(values) == 0 || slices.Contains(values, node.Text()))
}

// IsTypeOnlyImport is the Go form of `isTypeOnlyImport(node)`
// (`importKind === 'type'`) for an ImportDeclaration or ImportEqualsDeclaration.
func IsTypeOnlyImport(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindImportDeclaration:
		clause := node.AsImportDeclaration().ImportClause
		return clause != nil && clause.IsTypeOnly()
	case ast.KindImportEqualsDeclaration:
		return node.IsTypeOnly()
	}
	return false
}

// IsIfStatement is the Go form of `isIfStatement(node)`.
func IsIfStatement(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindIfStatement
}

// IsMemberWithProperty is the Go form of `isMemberWithProperty(node, ...values)`.
func IsMemberWithProperty(node *ast.Node, values ...string) bool {
	return IsMemberExpression(node) && IsIdentifier(MemberProperty(node), values...)
}

// IsBinaryPlus is the Go form of `isBinaryPlus(node)`.
func IsBinaryPlus(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindBinaryExpression &&
		node.AsBinaryExpression().OperatorToken.Kind == ast.KindPlusToken
}

// IsArrayExpression is the Go form of `isArrayExpression(node)`: an
// ArrayLiteralExpression that is not a destructuring target (ESTree ArrayPattern).
func IsArrayExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindArrayLiteralExpression && !IsDestructuringPattern(node)
}

func isTypeScriptExpressionWrapper(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindNonNullExpression, ast.KindAsExpression, ast.KindSatisfiesExpression, ast.KindTypeAssertionExpression:
		return true
	}
	return false
}

// UnwrapTypeScriptExpression is the Go form of `unwrapTypeScriptExpression(node)`;
// it also skips parentheses, which ESTree does not have.
func UnwrapTypeScriptExpression(node *ast.Node) *ast.Node {
	unwrapped := Unparen(node)
	for unwrapped != nil && isTypeScriptExpressionWrapper(unwrapped) {
		unwrapped = Unparen(unwrapped.Expression())
	}
	return unwrapped
}

// IsMemberExpressionOf is the Go form of
// `isMemberExpression(node, objectValue, ...propertyValue)`: an ESTree
// MemberExpression (not one wrapped in a ChainExpression) whose object and
// property are identifiers with these names. As in TS, `computed` is not checked.
// (sonar.IsMemberExpression is the ESTree type test.)
func IsMemberExpressionOf(node *ast.Node, objectValue string, propertyValue ...string) bool {
	return IsMemberExpression(node) && !HasChainExpressionParent(node) &&
		IsIdentifier(MemberObject(node), objectValue) &&
		IsIdentifier(MemberProperty(node), propertyValue...)
}

// IsStaticMethodCall is the Go form of
// `isStaticMethodCall(node, objectName, methodName)`: `objectName.methodName(...)`
// with a non-computed member callee. False for a ChainExpression callee such as
// `(a?.b)(x)`.
func IsStaticMethodCall(node *ast.Node, objectName string, methodName string) bool {
	if !isCallLike(node) {
		return false
	}
	callee := Callee(node)
	return IsMemberExpression(callee) && !HasChainExpressionParent(callee) &&
		!IsComputedMember(callee) &&
		IsIdentifier(MemberObject(callee), objectName) &&
		IsIdentifier(MemberProperty(callee), methodName)
}

func isCallLike(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression
}

// IsMethodInvocation is the Go form of
// `isMethodInvocation(callExpression, objectIdentifierName, methodName, minArgs)`.
func IsMethodInvocation(callExpression *ast.Node, objectIdentifierName string, methodName string, minArgs int) bool {
	if !isCallLike(callExpression) {
		return false
	}
	callee := Callee(callExpression)
	// `(a?.b)(x)`: the ESTree callee is a ChainExpression, not a MemberExpression.
	if !IsMemberExpression(callee) || HasChainExpressionParent(callee) {
		return false
	}
	property := MemberProperty(callee)
	return IsIdentifier(MemberObject(callee), objectIdentifierName) &&
		IsIdentifier(property, methodName) &&
		property.Kind == ast.KindIdentifier &&
		len(callExpression.Arguments()) >= minArgs
}

// IsMethodCall is the Go form of `isMethodCall(callExpr)`: the callee is a
// non-computed member access whose property is an Identifier.
func IsMethodCall(callExpr *ast.Node) bool {
	if !isCallLike(callExpr) {
		return false
	}
	callee := Callee(callExpr)
	// `(a?.b)(x)`: the parentheses end the chain, so the ESTree callee is a
	// ChainExpression, not a MemberExpression. (`a?.b(x)` stays a member callee.)
	if HasChainExpressionParent(callee) {
		return false
	}
	return callee.Kind == ast.KindPropertyAccessExpression &&
		!IsComputedMember(callee) &&
		MemberProperty(callee).Kind == ast.KindIdentifier
}

// IsCallingMethod is the Go form of `isCallingMethod(callExpr, arity, ...methodNames)`.
func IsCallingMethod(callExpr *ast.Node, arity int, methodNames ...string) bool {
	return IsMethodCall(callExpr) &&
		len(callExpr.Arguments()) == arity &&
		slices.Contains(methodNames, MemberProperty(Callee(callExpr)).Text())
}

// IsFunctionNode is the Go form of `isFunctionNode(node)` and of
// `FUNCTION_NODES.includes(node.type)`.
func IsFunctionNode(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return node.Body() != nil
	}
	return false
}

// IsLiteral is the Go form of `isLiteral(n)` (ESTree `Literal`): string, numeric,
// bigint and regex literals and the keywords true, false and null. A
// NoSubstitutionTemplateLiteral is an ESTree TemplateLiteral, not a Literal.
func IsLiteral(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral, ast.KindRegularExpressionLiteral,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return true
	}
	return false
}

// GetUniqueWriteUsage is the Go form of `getUniqueWriteUsage(context, name, node)`.
func GetUniqueWriteUsage(ctx rule.RuleContext, name string, node *ast.Node) *ast.Node {
	variable := GetVariableFromName(ctx, name, node)
	return GetUniqueWriteReference(variable)
}

// GetUniqueWriteReference is the Go form of `getUniqueWriteReference(variable)`.
func GetUniqueWriteReference(variable *Variable) *ast.Node {
	if variable != nil {
		var writeReferences []*Reference
		for _, reference := range variable.References {
			if reference.IsWrite() {
				writeReferences = append(writeReferences, reference)
			}
		}
		if len(writeReferences) == 1 && writeReferences[0].WriteExpr != nil {
			return writeReferences[0].WriteExpr
		}
	}
	return nil
}

// GetUniqueWriteUsageOrNode is the Go form of
// `getUniqueWriteUsageOrNode(context, node, recursive = false)`.
func GetUniqueWriteUsageOrNode(ctx rule.RuleContext, node *ast.Node, recursive bool) *ast.Node {
	node = Unparen(node)
	if node == nil {
		// TS: `node.type` throws on undefined; Go returns nil.
		return nil
	}
	if !recursive {
		if node.Kind == ast.KindIdentifier {
			usage := GetUniqueWriteUsage(ctx, node.Text(), node)
			if usage != nil {
				return usage
			}
			return node
		}
		return node
	}
	// Iterate instead of recursing, guarding against cycles that self-referencing
	// or mutually-referencing variables would otherwise create. Membership only.
	visited := make(map[*ast.Node]struct{})
	current := node
	for current.Kind == ast.KindIdentifier {
		if _, seen := visited[current]; seen {
			break
		}
		visited[current] = struct{}{}
		usage := GetUniqueWriteUsage(ctx, current.Text(), current)
		if usage == nil {
			return current
		}
		current = usage
	}
	return current
}

// GetValueOfExpression is the Go form of
// `getValueOfExpression(context, expr, type, recursive = false)`; isType replaces
// the ESTree type string (IsLiteral for 'Literal', IsArrayExpression for
// 'ArrayExpression', ...).
func GetValueOfExpression(ctx rule.RuleContext, expr *ast.Node, isType func(*ast.Node) bool, recursive bool) *ast.Node {
	return getValueOfExpression(ctx, expr, isType, recursive, nil)
}

func getValueOfExpression(ctx rule.RuleContext, expr *ast.Node, isType func(*ast.Node) bool, recursive bool, seen map[*ast.Node]struct{}) *ast.Node {
	if expr == nil {
		return nil
	}
	expr = Unparen(expr)
	if isType(expr) {
		return expr
	}
	if expr.Kind == ast.KindIdentifier {
		usage := GetUniqueWriteUsage(ctx, expr.Text(), expr)
		if usage != nil {
			if isType(usage) {
				return usage
			}
			if recursive {
				if seen == nil {
					seen = make(map[*ast.Node]struct{})
				}
				if _, ok := seen[expr]; ok {
					return nil
				}
				seen[expr] = struct{}{}
				return getValueOfExpression(ctx, usage, isType, true, seen)
			}
		}
	}
	return nil
}

// GetLhsVariable is the Go form of `getLhsVariable(context, node)`: for `x = 42`
// or `let x = 42`, when visiting `42` returns the variable `x`.
func GetLhsVariable(ctx rule.RuleContext, node *ast.Node) *Variable {
	parent := GetParent(ctx, node)
	if parent == nil || HasChainExpressionParent(node) {
		return nil
	}
	var formIdentifier *ast.Node
	if parent.Kind == ast.KindVariableDeclaration && parent.Name() != nil && parent.Name().Kind == ast.KindIdentifier {
		formIdentifier = parent.Name()
	} else if IsAssignmentExpression(parent) && Unparen(parent.AsBinaryExpression().Left).Kind == ast.KindIdentifier {
		formIdentifier = Unparen(parent.AsBinaryExpression().Left)
	}
	if formIdentifier != nil {
		return GetVariableFromName(ctx, formIdentifier.Text(), node)
	}
	return nil
}

// GetVariableFromScope is the Go form of `getVariableFromScope(scope, name)`.
func GetVariableFromScope(scope *Scope, name string) *Variable {
	var variable *Variable
	for variable == nil && scope != nil {
		variable = scope.FindVariable(name)
		scope = scope.Upper
	}
	return variable
}

// GetVariableFromName is the Go form of `getVariableFromName(context, name, node)`.
func GetVariableFromName(ctx rule.RuleContext, name string, node *ast.Node) *Variable {
	scope := GetScope(ctx, node)
	return GetVariableFromScope(scope, name)
}

// ResolveIdentifiers is the Go form of `resolveIdentifiers(node, acceptShorthand = false)`.
// node is typically a function ParameterDeclaration (ESTree Identifier |
// AssignmentPattern | RestElement | ObjectPattern | ArrayPattern |
// TSParameterProperty), a binding pattern or a destructuring target.
func ResolveIdentifiers(node *ast.Node, acceptShorthand bool) []*ast.Node {
	var identifiers []*ast.Node
	resolveIdentifiersAcc(node, &identifiers, acceptShorthand)
	return identifiers
}

func resolveIdentifiersAcc(node *ast.Node, identifiers *[]*ast.Node, acceptShorthand bool) {
	if node == nil {
		return
	}
	switch node.Kind {
	case ast.KindIdentifier:
		*identifiers = append(*identifiers, node)
	case ast.KindParameter:
		// AssignmentPattern -> left, RestElement -> argument, TSParameterProperty ->
		// parameter: all of them are the parameter name.
		resolveIdentifiersAcc(node.Name(), identifiers, acceptShorthand)
	case ast.KindObjectBindingPattern:
		for _, element := range node.AsBindingPattern().Elements.Nodes {
			el := element.AsBindingElement()
			if el.DotDotDotToken != nil {
				// RestElement
				resolveIdentifiersAcc(element.Name(), identifiers, acceptShorthand)
				continue
			}
			// Property; shorthand when there is no `key:` part.
			shorthand := el.PropertyName == nil
			if acceptShorthand || !shorthand {
				resolveIdentifiersAcc(element.Name(), identifiers, acceptShorthand)
			}
		}
	case ast.KindArrayBindingPattern:
		for _, element := range node.AsBindingPattern().Elements.Nodes {
			if element.Kind == ast.KindBindingElement {
				resolveIdentifiersAcc(element.Name(), identifiers, acceptShorthand)
			}
		}
	case ast.KindObjectLiteralExpression:
		if !IsDestructuringPattern(node) {
			return
		}
		for _, property := range node.AsObjectLiteralExpression().Properties.Nodes {
			switch property.Kind {
			case ast.KindPropertyAssignment:
				resolveIdentifiersAcc(assignmentTargetLeft(property.AsPropertyAssignment().Initializer), identifiers, acceptShorthand)
			case ast.KindShorthandPropertyAssignment:
				if acceptShorthand {
					resolveIdentifiersAcc(property.Name(), identifiers, acceptShorthand)
				}
			case ast.KindSpreadAssignment:
				resolveIdentifiersAcc(Unparen(property.AsSpreadAssignment().Expression), identifiers, acceptShorthand)
			}
		}
	case ast.KindArrayLiteralExpression:
		if !IsDestructuringPattern(node) {
			return
		}
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			switch element.Kind {
			case ast.KindOmittedExpression:
				continue
			case ast.KindSpreadElement:
				resolveIdentifiersAcc(Unparen(element.AsSpreadElement().Expression), identifiers, acceptShorthand)
			default:
				resolveIdentifiersAcc(assignmentTargetLeft(element), identifiers, acceptShorthand)
			}
		}
	}
}

// assignmentTargetLeft maps an element of a destructuring target to the ESTree
// node resolveIdentifiers recurses into: `x = d` (AssignmentPattern) -> x.
func assignmentTargetLeft(node *ast.Node) *ast.Node {
	target := Unparen(node)
	if target != nil && target.Kind == ast.KindBinaryExpression && target.AsBinaryExpression().OperatorToken.Kind == ast.KindEqualsToken {
		return Unparen(target.AsBinaryExpression().Left)
	}
	return target
}

// ResolveFromFunctionReference is the Go form of
// `resolveFromFunctionReference(context, functionIdentifier)`; nil for TS null.
func ResolveFromFunctionReference(ctx rule.RuleContext, functionIdentifier *ast.Node) *ast.Node {
	scopeManager := GetScopeManager(ctx)
	for _, scope := range scopeManager.Scopes {
		var reference *Reference
		for _, r := range scope.References {
			if r.Identifier == functionIdentifier {
				reference = r
				break
			}
		}
		if reference != nil && reference.Resolved != nil &&
			len(reference.Resolved.Defs) == 1 &&
			reference.Resolved.Defs[0].Type == DefinitionTypeFunctionName {
			return reference.Resolved.Defs[0].Node
		}
	}
	return nil
}

// ResolveFunction is the Go form of `resolveFunction(context, node)`; nil for TS null.
func ResolveFunction(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	node = Unparen(node)
	if node == nil {
		return nil
	}
	if IsFunctionNode(node) {
		return node
	} else if node.Kind == ast.KindIdentifier {
		return ResolveFromFunctionReference(ctx, node)
	}
	return nil
}

// IsStringLiteral is the Go form of `isStringLiteral(node)` (ESTree Literal with a
// string value).
func IsStringLiteral(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindStringLiteral
}

// IsRegexLiteral is the Go form of `isRegexLiteral(node)`.
func IsRegexLiteral(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindRegularExpressionLiteral {
		return false
	}
	text := node.Text()
	lastSlash := strings.LastIndex(text, "/")
	if lastSlash <= 0 {
		return false
	}
	return areValidRegexFlags(text[lastSlash+1:])
}

func areValidRegexFlags(flags string) bool {
	seen := make(map[rune]struct{}, len(flags))
	for _, flag := range flags {
		if !strings.ContainsRune("dgimsuyv", flag) {
			return false
		}
		if _, ok := seen[flag]; ok {
			return false
		}
		seen[flag] = struct{}{}
	}
	_, hasU := seen['u']
	_, hasV := seen['v']
	return !(hasU && hasV)
}

// IsDotNotation is the Go form of `isDotNotation(node)`: `foo.bar`.
func IsDotNotation(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindPropertyAccessExpression && node.Name().Kind == ast.KindIdentifier
}

// IsIndexNotation is the Go form of `isIndexNotation(node)`: `foo["bar"]`.
func IsIndexNotation(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindElementAccessExpression && IsStringLiteral(MemberProperty(node))
}

// IsObjectDestructuring is the Go form of `isObjectDestructuring(node)`:
// `const {a} = b` (VariableDeclaration) or `({a} = b)` (assignment).
func IsObjectDestructuring(node *ast.Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == ast.KindVariableDeclaration {
		name := node.Name()
		return name != nil && name.Kind == ast.KindObjectBindingPattern
	}
	return IsAssignmentExpression(node) && Unparen(node.AsBinaryExpression().Left).Kind == ast.KindObjectLiteralExpression
}

// IsStaticTemplateLiteral is the Go form of `isStaticTemplateLiteral(node)`: a
// template literal without `${}` (TS NoSubstitutionTemplateLiteral).
func IsStaticTemplateLiteral(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindNoSubstitutionTemplateLiteral
}

// IsSimpleRawString is the Go form of `isSimpleRawString(node)`:
// String.raw`c:\foo\bar.txt`.
func IsSimpleRawString(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindTaggedTemplateExpression {
		return false
	}
	tagged := node.AsTaggedTemplateExpression()
	tag := Unparen(tagged.Tag)
	return IsDotNotation(tag) &&
		IsIdentifier(MemberObject(tag), "String") &&
		IsIdentifier(MemberProperty(tag), "raw") &&
		IsStaticTemplateLiteral(tagged.Template)
}

// GetSimpleRawStringValue is the Go form of `getSimpleRawStringValue(node)`:
// `node.quasi.quasis[0].value.raw`. Only valid when IsSimpleRawString(node).
func GetSimpleRawStringValue(node *ast.Node) string {
	template := node.AsTaggedTemplateExpression().Template
	sourceFile := ast.GetSourceFileOfNode(template)
	text := sourceFile.Text()
	r := utils.TrimNodeTextRange(sourceFile, template)
	start := r.Pos() + 1 // after the opening backtick
	end := r.End()
	if end > start && text[end-1] == '`' {
		end--
	}
	if start > end {
		return ""
	}
	return text[start:end]
}

// HasParent is the Go form of `hasParent(node)`.
func HasParent(node *ast.Node) bool {
	return node != nil && node.Parent != nil
}
