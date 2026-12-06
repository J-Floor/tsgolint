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
// Go translation of SonarJS rules/S4619/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4619/javascript
//
// DIVERGENCES:
//   - ESTree has no parentheses: `left` and `right` are read unparenthesised, so the
//     suggestion texts (`sourceCode.getText(left/right)`) drop the parentheses that
//     directly wrap an operand, as in ESLint. The replaced range is the
//     BinaryExpression itself (outer parentheses kept), as in ESLint.

package no_in_misuse

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildInMisuseMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "inMisuse",
		Description: `Use "indexOf" or "includes" (available from ES2016) instead.`,
	}
}

func buildSuggestIndexOfMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestIndexOf",
		Description: `Replace with "indexOf" method`,
	}
}

func buildSuggestIncludesMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestIncludes",
		Description: `Replace with "includes" method`,
	}
}

var NoInMisuseRule = rule.Rule{
	Name: "no-in-misuse",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			// "BinaryExpression[operator='in']"
			ast.KindBinaryExpression: func(node *ast.Node) {
				binary := node.AsBinaryExpression()
				if binary.OperatorToken.Kind != ast.KindInKeyword {
					return
				}
				left, right := sonar.Unparen(binary.Left), sonar.Unparen(binary.Right)
				if sonar.IsArray(ctx, right) && !prototypeProperty(left) && !sonar.IsNumber(ctx, left) {
					leftText := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, left, false)
					rightText := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, right, false)
					ctx.ReportNodeWithSuggestions(node, buildInMisuseMessage(), func() []rule.RuleSuggestion {
						return []rule.RuleSuggestion{
							{
								Message:  buildSuggestIndexOfMessage(),
								FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, node, rightText+".indexOf("+leftText+") > -1")},
							},
							{
								Message:  buildSuggestIncludesMessage(),
								FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, node, rightText+".includes("+leftText+")")},
							},
						}
					})
				}
			},
		}
	},
}

func prototypeProperty(expr *ast.Node) bool {
	if expr.Kind != ast.KindStringLiteral {
		return false
	}

	return slices.Contains([]string{"indexOf", "lastIndexOf", "forEach", "map", "filter", "every", "some"}, expr.Text())
}
