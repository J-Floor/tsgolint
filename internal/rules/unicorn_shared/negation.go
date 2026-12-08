// Go port of eslint-plugin-unicorn's precedence and negation helpers (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_shared

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
)

// PrecedenceUnary is the precedence of unary operators and `await`.
const PrecedenceUnary = 16

// PrecedenceCall is the precedence of calls and optional chains.
const PrecedenceCall = 18

var binaryPrecedence = map[ast.Kind]int{
	ast.KindBarToken:                               6,
	ast.KindCaretToken:                             7,
	ast.KindAmpersandToken:                         8,
	ast.KindEqualsEqualsToken:                      9,
	ast.KindExclamationEqualsToken:                 9,
	ast.KindEqualsEqualsEqualsToken:                9,
	ast.KindExclamationEqualsEqualsToken:           9,
	ast.KindLessThanToken:                          10,
	ast.KindLessThanEqualsToken:                    10,
	ast.KindGreaterThanToken:                       10,
	ast.KindGreaterThanEqualsToken:                 10,
	ast.KindInKeyword:                              10,
	ast.KindInstanceOfKeyword:                      10,
	ast.KindLessThanLessThanToken:                  11,
	ast.KindGreaterThanGreaterThanToken:            11,
	ast.KindGreaterThanGreaterThanGreaterThanToken: 11,
	ast.KindPlusToken:                              12,
	ast.KindMinusToken:                             12,
	ast.KindAsteriskToken:                          13,
	ast.KindSlashToken:                             13,
	ast.KindPercentToken:                           13,
	ast.KindAsteriskAsteriskToken:                  15,
}

// GetPrecedence is getPrecedence: a higher number binds tighter. It maps the
// typescript-go kinds onto the ESTree node types the table is written for.
func GetPrecedence(node *ast.Node) int {
	switch node.Kind {
	case ast.KindBinaryExpression:
		operator := node.AsBinaryExpression().OperatorToken.Kind
		switch {
		case operator == ast.KindCommaToken:
			return 0
		case operator == ast.KindBarBarToken, operator == ast.KindQuestionQuestionToken:
			return 4
		case operator == ast.KindAmpersandAmpersandToken:
			return 5
		case ast.IsAssignmentOperator(operator):
			return 1
		}
		if precedence, ok := binaryPrecedence[operator]; ok {
			return precedence
		}
		return 20
	case ast.KindArrowFunction, ast.KindYieldExpression:
		return 1
	case ast.KindConditionalExpression:
		return 3
	case ast.KindAsExpression, ast.KindSatisfiesExpression:
		return 10
	case ast.KindAwaitExpression, ast.KindTypeAssertionExpression, ast.KindNonNullExpression,
		ast.KindTypeOfExpression, ast.KindVoidExpression, ast.KindDeleteExpression:
		return PrecedenceUnary
	case ast.KindPrefixUnaryExpression:
		return PrecedenceUnary
	case ast.KindPostfixUnaryExpression:
		return 17
	case ast.KindCallExpression:
		return PrecedenceCall
	case ast.KindNewExpression:
		return 19
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if IsOptionalChain(node) {
			return PrecedenceCall
		}
	}
	return 20
}

// IsOptionalChain: the node is part of an optional chain (ESTree's ChainExpression).
func IsOptionalChain(node *ast.Node) bool {
	return node.Flags&ast.NodeFlagsOptionalChain != 0
}

// ShouldAddParenthesesToUnaryArgument is shouldAddParenthesesToUnaryExpressionArgument for `!`.
func ShouldAddParenthesesToUnaryArgument(node *ast.Node) bool {
	node = Unparen(node)
	if GetPrecedence(node) < PrecedenceUnary {
		return true
	}
	switch node.Kind {
	case ast.KindPostfixUnaryExpression, ast.KindNonNullExpression, ast.KindTypeAssertionExpression:
		return true
	case ast.KindPrefixUnaryExpression:
		operator := node.AsPrefixUnaryExpression().Operator
		return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken
	}
	return false
}

// ExpressionText is getExpressionText: the node's text, in parentheses when
// needed. Redundant parentheses go, unless they hold a comment.
func ExpressionText(file *ast.SourceFile, node *ast.Node, needsParentheses bool) string {
	inner := Unparen(node)
	innerRange := TrimmedRange(file, inner)
	if inner != node {
		outerRange := TrimmedRange(file, node)
		if HasCommentBetween(file, outerRange.Pos(), outerRange.End(), innerRange.Pos(), innerRange.End()) {
			return TrimmedText(file, node)
		}
	}
	text := TrimmedText(file, inner)
	if needsParentheses {
		return "(" + text + ")"
	}
	return text
}

// NegatedExpressionText is getNegatedExpressionText: `foo` becomes `!foo`, `a || b` becomes `!(a || b)`.
func NegatedExpressionText(file *ast.SourceFile, node *ast.Node) string {
	return "!" + ExpressionText(file, node, ShouldAddParenthesesToUnaryArgument(node))
}

// NegatedConditionText is getNegatedConditionText: `!a` gives `a`, anything else is negated.
func NegatedConditionText(file *ast.SourceFile, node *ast.Node) string {
	inner := Unparen(node)
	if inner.Kind == ast.KindPrefixUnaryExpression && inner.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken {
		operand := inner.AsPrefixUnaryExpression().Operand
		operatorRange := TrimmedRange(file, inner)
		operatorEnd := operatorRange.Pos() + 1
		argumentStart := TrimmedRange(file, Unparen(operand)).Pos()
		if HasCommentInRange(file, core.NewTextRange(operatorEnd, argumentStart)) {
			return strings.TrimSpace(file.Text()[operatorEnd:operatorRange.End()])
		}
		return TrimmedText(file, operand)
	}
	return NegatedExpressionText(file, node)
}
