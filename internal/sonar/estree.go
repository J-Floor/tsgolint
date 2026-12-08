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
// ESTree view over the typescript-go AST, shared by the Go translations of the
// SonarJS rules/helpers at commit 7d097df4. There is no TS source for this file:
// these accessors encode, once, how an ESTree property read by the TS helpers and
// rules (`callee`, `object`, `property`, `computed`, `init`, `parent`, the
// Literal / LogicalExpression / AssignmentExpression / SequenceExpression /
// ObjectPattern / ArrayPattern node types) is obtained from typescript-go nodes.
// See CONTRACT.md for the full mapping table.
//
// DIVERGENCES:
//   - ESTreeParent skips ParenthesizedExpression but does not synthesise the
//     ESTree ChainExpression wrapper of an optional chain; use
//     HasChainExpressionParent where the TS code would see it.
//   - Callee, MemberObject and MemberProperty return nil (JS `undefined`) for a nil
//     node or a node of the wrong kind instead of panicking; IsOptional returns
//     false.
//   - IsDestructuringPattern follows the positions tsgolint's linter treats as
//     "allow pattern" (assignment left-hand side, for-in/of initialiser, nested
//     elements, property values, spread/rest); parenthesised patterns (invalid JS)
//     are not patterns.

package sonar

import (
	"github.com/microsoft/typescript-go/shim/ast"
)

// Unparen returns node with every enclosing ParenthesizedExpression removed
// (ESTree has no parenthesis nodes). nil-safe.
func Unparen(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	return ast.SkipParentheses(node)
}

// ESTreeTypeAnnotation returns typeNode when ESTree has it as a type annotation,
// nil otherwise. In JS files typescript-go reparses a JSDoc `@type` / `@param`
// type into the declaration's Type field (flag NodeFlagsReparsed); that node lies
// in the comment, before the name, and ESTree has no annotation for it. Use it
// before extending a binding identifier's range to its type annotation.
func ESTreeTypeAnnotation(typeNode *ast.Node) *ast.Node {
	if typeNode == nil || typeNode.Flags&ast.NodeFlagsReparsed != 0 {
		return nil
	}
	return typeNode
}

// ESTreeParent returns the ESTree-equivalent parent: the first ancestor that is
// not a ParenthesizedExpression. nil for the SourceFile.
func ESTreeParent(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	parent := node.Parent
	for parent != nil && parent.Kind == ast.KindParenthesizedExpression {
		parent = parent.Parent
	}
	return parent
}

// HasChainExpressionParent reports whether, in ESTree, node would be the direct
// child of a ChainExpression, i.e. node is the outermost link of an optional chain
// (`a?.b.c` as a whole, `a?.()`).
//
// ESTree wraps the maximal chain in a single ChainExpression, so `a?.b.c` inside
// `a?.b.c?.d` is NOT a ChainExpression child (ast.IsOutermostOptionalChain would
// say it is, because `?.d` starts a new TS chain root). A link is the ESTree
// chain child only when its parent does not continue the chain with node as its
// expression. Parentheses end a chain in both ASTs (`(a?.b).c`).
func HasChainExpressionParent(node *ast.Node) bool {
	if node == nil || !ast.IsOptionalChain(node) {
		return false
	}
	parent := node.Parent
	return !(parent != nil && ast.IsOptionalChain(parent) && parent.Expression() == node)
}

// Callee is ESTree `CallExpression.callee` / `NewExpression.callee`. nil (JS
// `undefined`) when call is nil or not a CallExpression / NewExpression, where
// typescript-go's Node.Expression would panic.
func Callee(call *ast.Node) *ast.Node {
	if call == nil || (call.Kind != ast.KindCallExpression && call.Kind != ast.KindNewExpression) {
		return nil
	}
	return Unparen(call.Expression())
}

// IsMemberExpression is ESTree `node.type === 'MemberExpression'`.
func IsMemberExpression(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindPropertyAccessExpression || node.Kind == ast.KindElementAccessExpression)
}

// IsComputedMember is ESTree `MemberExpression.computed`.
func IsComputedMember(member *ast.Node) bool {
	return member != nil && member.Kind == ast.KindElementAccessExpression
}

// MemberObject is ESTree `MemberExpression.object`. nil (JS `undefined`) when
// member is nil or not a MemberExpression, where typescript-go's Node.Expression
// would panic.
func MemberObject(member *ast.Node) *ast.Node {
	if !IsMemberExpression(member) {
		return nil
	}
	return Unparen(member.Expression())
}

// MemberProperty is ESTree `MemberExpression.property`: the name (Identifier or
// PrivateIdentifier) of a PropertyAccessExpression, or the unparenthesised
// argument of an ElementAccessExpression.
func MemberProperty(member *ast.Node) *ast.Node {
	if member == nil {
		return nil
	}
	switch member.Kind {
	case ast.KindPropertyAccessExpression:
		return member.Name()
	case ast.KindElementAccessExpression:
		return Unparen(member.AsElementAccessExpression().ArgumentExpression)
	}
	return nil
}

// IsOptional is ESTree `MemberExpression.optional` / `CallExpression.optional`:
// the link itself is written with `?.`.
func IsOptional(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindPropertyAccessExpression:
		return node.AsPropertyAccessExpression().QuestionDotToken != nil
	case ast.KindElementAccessExpression:
		return node.AsElementAccessExpression().QuestionDotToken != nil
	case ast.KindCallExpression:
		return node.AsCallExpression().QuestionDotToken != nil
	}
	return false
}

// IsAssignmentExpression is ESTree `node.type === 'AssignmentExpression'`
// (`=`, compound and logical assignment operators).
func IsAssignmentExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindBinaryExpression &&
		ast.IsAssignmentOperator(node.AsBinaryExpression().OperatorToken.Kind)
}

// IsLogicalExpression is ESTree `node.type === 'LogicalExpression'` (&&, ||, ??).
func IsLogicalExpression(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindBinaryExpression {
		return false
	}
	switch node.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindAmpersandAmpersandToken, ast.KindBarBarToken, ast.KindQuestionQuestionToken:
		return true
	}
	return false
}

// IsSequenceExpression is ESTree `node.type === 'SequenceExpression'` (comma
// operator; TS nests it as left-associative BinaryExpressions).
func IsSequenceExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindBinaryExpression &&
		node.AsBinaryExpression().OperatorToken.Kind == ast.KindCommaToken
}

// IsESTreeBinaryExpression is ESTree `node.type === 'BinaryExpression'`: a TS
// BinaryExpression that is neither logical, assignment nor comma.
func IsESTreeBinaryExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindBinaryExpression &&
		!IsAssignmentExpression(node) && !IsLogicalExpression(node) && !IsSequenceExpression(node)
}

// IsTemplateLiteral is ESTree `node.type === 'TemplateLiteral'`.
func IsTemplateLiteral(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindNoSubstitutionTemplateLiteral || node.Kind == ast.KindTemplateExpression)
}

// Init is ESTree `VariableDeclarator.init` for a TS VariableDeclaration
// (parentheses skipped); nil when absent or when node is not a VariableDeclaration.
func Init(node *ast.Node) *ast.Node {
	if node == nil || node.Kind != ast.KindVariableDeclaration {
		return nil
	}
	return Unparen(node.AsVariableDeclaration().Initializer)
}

// IsDestructuringPattern reports whether an ObjectLiteralExpression or
// ArrayLiteralExpression is, in ESTree, an ObjectPattern / ArrayPattern (it is a
// destructuring assignment target). Binding patterns (ObjectBindingPattern,
// ArrayBindingPattern) are always patterns and are not handled here.
func IsDestructuringPattern(node *ast.Node) bool {
	if node == nil || (node.Kind != ast.KindObjectLiteralExpression && node.Kind != ast.KindArrayLiteralExpression) {
		return false
	}
	parent := node.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindBinaryExpression:
		expr := parent.AsBinaryExpression()
		return expr.OperatorToken.Kind == ast.KindEqualsToken && expr.Left == node
	case ast.KindForInStatement, ast.KindForOfStatement:
		return parent.AsForInOrOfStatement().Initializer == node
	case ast.KindArrayLiteralExpression:
		return IsDestructuringPattern(parent)
	case ast.KindSpreadElement:
		return parent.Parent != nil && parent.Parent.Kind == ast.KindArrayLiteralExpression && IsDestructuringPattern(parent.Parent)
	case ast.KindPropertyAssignment:
		return parent.AsPropertyAssignment().Initializer == node && IsDestructuringPattern(parent.Parent)
	case ast.KindSpreadAssignment:
		return IsDestructuringPattern(parent.Parent)
	}
	return false
}
