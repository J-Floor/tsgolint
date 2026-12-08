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
// Go translation of SonarJS rules/S2692/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2692/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so the
//     isRequiredParserServices guard always passes.
//   - Operands are unparenthesised (ESTree has no ParenthesizedExpression). An
//     operand that ends an optional chain (`a?.indexOf(x)`) or a callee such as
//     `(a?.indexOf)(x)` is an ESTree ChainExpression, so it does not match.
//   - `node.value === 0` reads a NumericLiteral through jsnum.FromString of its
//     normalised text, so `0x0` and `0.0` count; a BigInt `0n` is not a number
//     and does not.
//   - As in TS, `computed` is not checked: `a[indexOf](x) > 0` matches.

package index_of_compare_to_positive_number

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildConsiderIncludesMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "considerIncludes",
		Description: "This check ignores index 0; consider using 'includes' method to make this check safe and explicit.",
	}
}

var IndexOfCompareToPositiveNumberRule = rule.Rule{
	Name: "index-of-compare-to-positive-number",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				expression := node.AsBinaryExpression()
				if expression.OperatorToken.Kind == ast.KindGreaterThanToken &&
					isZero(sonar.Unparen(expression.Right)) &&
					isArrayIndexOfCall(ctx, sonar.Unparen(expression.Left)) {
					ctx.ReportNode(node, buildConsiderIncludesMessage())
				}
			},
		}
	},
}

func isZero(node *ast.Node) bool {
	return node.Kind == ast.KindNumericLiteral && float64(jsnum.FromString(node.Text())) == 0
}

func isArrayIndexOfCall(ctx rule.RuleContext, node *ast.Node) bool {
	if node.Kind != ast.KindCallExpression || sonar.HasChainExpressionParent(node) ||
		node.Expression().Kind == ast.KindImportKeyword {
		return false
	}
	callee := sonar.Callee(node)
	return len(node.Arguments()) == 1 &&
		sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
		sonar.IsIdentifier(sonar.MemberProperty(callee), "indexOf") &&
		sonar.IsArray(ctx, sonar.MemberObject(callee))
}
