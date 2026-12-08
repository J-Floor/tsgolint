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
// Go translation of SonarJS rules/S1940/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1940/javascript
//
// DIVERGENCES:
//   - The unary operand and the binary operands are unparenthesised
//     (ESTree has no ParenthesizedExpression), so `!((x == 1))` matches and
//     `(a) == 1` is inverted as `a != 1`, as getText on the ESTree operand does.
//   - The ESTree `UnaryExpression` parent test covers `!`, `-`, `+`, `~`,
//     `typeof`, `void` and `delete`; `++x` / `--x` are ESTree UpdateExpression
//     and do not count. Parent parentheses are skipped.
//   - Only comparison operators are in the table, so the ESTree BinaryExpression
//     check (not logical / assignment / comma) is implicit but kept.
//   - Message ids are the TS ones; the description of `useOppositeOperator` has
//     the operator interpolated.

package no_inverted_boolean_check

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var invertedOperators = map[ast.Kind]string{
	ast.KindEqualsEqualsToken:            "!=",
	ast.KindExclamationEqualsToken:       "==",
	ast.KindEqualsEqualsEqualsToken:      "!==",
	ast.KindExclamationEqualsEqualsToken: "===",
	ast.KindGreaterThanToken:             "<=",
	ast.KindLessThanToken:                ">=",
	ast.KindGreaterThanEqualsToken:       "<",
	ast.KindLessThanEqualsToken:          ">",
}

func buildUseOppositeOperatorMessage(invertedOperator string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useOppositeOperator",
		Description: "Use the opposite operator (" + invertedOperator + ") instead.",
	}
}

func buildSuggestOperationInversionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestOperationInversion",
		Description: "Invert inner operation (apply if NaN is not expected)",
	}
}

var NoInvertedBooleanCheckRule = rule.Rule{
	Name: "no-inverted-boolean-check",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindPrefixUnaryExpression: func(node *ast.Node) {
				visitUnaryExpression(node, ctx)
			},
		}
	},
}

// isESTreeUnaryExpression is ESTree `type === 'UnaryExpression'`.
func isESTreeUnaryExpression(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindPrefixUnaryExpression:
		switch node.AsPrefixUnaryExpression().Operator {
		case ast.KindPlusPlusToken, ast.KindMinusMinusToken:
			return false
		}
		return true
	case ast.KindTypeOfExpression, ast.KindVoidExpression, ast.KindDeleteExpression:
		return true
	}
	return false
}

func visitUnaryExpression(unaryExpression *ast.Node, ctx rule.RuleContext) {
	unary := unaryExpression.AsPrefixUnaryExpression()
	if unary.Operator != ast.KindExclamationToken {
		return
	}
	condition := sonar.Unparen(unary.Operand)
	if !sonar.IsESTreeBinaryExpression(condition) {
		return
	}
	binary := condition.AsBinaryExpression()
	invertedOperator, ok := invertedOperators[binary.OperatorToken.Kind]
	if !ok {
		return
	}
	left := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, sonar.Unparen(binary.Left), false)
	right := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, sonar.Unparen(binary.Right), false)
	start, end := "", ""
	if parent := sonar.GetParent(ctx, unaryExpression); parent != nil && isESTreeUnaryExpression(parent) {
		start, end = "(", ")"
	}
	ctx.ReportNodeWithSuggestions(unaryExpression, buildUseOppositeOperatorMessage(invertedOperator), func() []rule.RuleSuggestion {
		return []rule.RuleSuggestion{{
			Message: buildSuggestOperationInversionMessage(),
			FixesArr: []rule.RuleFix{
				rule.RuleFixReplace(ctx.SourceFile, unaryExpression, start+left+" "+invertedOperator+" "+right+end),
			},
		}}
	})
}
