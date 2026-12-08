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
// Go translation of SonarJS rules/S4624/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4624/javascript
//
// DIVERGENCES:
//   - The TS selector `TemplateLiteral TemplateLiteral` matches an ESTree
//     TemplateLiteral that has a TemplateLiteral ancestor at any depth. Here the
//     listener runs on both tsgo kinds that are ESTree TemplateLiteral
//     (NoSubstitutionTemplateLiteral and TemplateExpression) and tests the ancestor
//     with sonar.FindFirstMatchingAncestor(node, sonar.IsTemplateLiteral).
//   - A tagged template's template is an ESTree TemplateLiteral child of the
//     TaggedTemplateExpression, so it is checked as a template (not the tag).
//   - Template literal types (tsgo TemplateLiteralType) are ESTree
//     TSTemplateLiteralType, not TemplateLiteral, and are not listened to.
//   - tsgo TemplateSpan nodes, which ESTree does not have, sit between a
//     TemplateExpression and its embedded expressions. The ancestor walk passes
//     through them; they never match the predicate.

package no_nested_template_literals

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildNestedTemplateLiteralsMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "nestedTemplateLiterals",
		Description: "Refactor this code to not use nested template literals.",
	}
}

var NoNestedTemplateLiteralsRule = rule.Rule{
	Name: "no-nested-template-literals",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		checkTemplateLiteral := func(node *ast.Node) {
			// 'TemplateLiteral TemplateLiteral': some ancestor is a TemplateLiteral.
			if sonar.FindFirstMatchingAncestor(node, sonar.IsTemplateLiteral) != nil && sonar.IsOnEnclosingTemplateDelimiterLine(node) {
				ctx.ReportNode(node, buildNestedTemplateLiteralsMessage())
			}
		}

		return rule.RuleListeners{
			ast.KindNoSubstitutionTemplateLiteral: checkTemplateLiteral,
			ast.KindTemplateExpression:            checkTemplateLiteral,
		}
	},
}
