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
// Go translation of SonarJS rules/S5257/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5257/javascript
//
// DIVERGENCES:
//   - The TS rule uses messageId "noLayoutTable"; the Go rule keeps that id.
//   - ESTree `JSXOpeningElement` is a JsxOpeningElement or a JsxSelfClosingElement
//     (a self-closing element is reported over its whole range, as in ESTree).

package no_table_as_layout

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/jsx"
)

var NoTableAsLayoutRule = rule.Rule{
	Name: "no-table-as-layout",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		check := func(node *ast.Node) {
			if jsx.IsPresentationTable(ctx, node) {
				ctx.ReportNode(node, rule.RuleMessage{
					Id:          "noLayoutTable",
					Description: "Replace this layout table with a CSS layout.",
				})
			}
		}
		return rule.RuleListeners{
			ast.KindJsxOpeningElement:     check,
			ast.KindJsxSelfClosingElement: check,
		}
	},
}
