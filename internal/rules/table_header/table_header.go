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
// Go translation of SonarJS rules/S5256/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5256/javascript
//
// DIVERGENCES:
//   - The TS rule reports with an inline `message` (no messageId); the Go rule uses
//     the rule-local message id "message".
//   - `JSXElement` is a JsxElement or a JsxSelfClosingElement (jsx.IsJsxElement);
//     `tree.children` is jsx.Children (empty for a self-closing element).
//   - `computeGrid` returning null is `ok == false` of jsx.ComputeGrid.

package table_header

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/jsx"
)

// isReusableWrapperComponent detects reusable table wrapper components that receive
// children via props spread. Returns true if the table has no JSX children AND has a
// JSXSpreadAttribute.
func isReusableWrapperComponent(tree *ast.Node) bool {
	hasNoChildren := len(jsx.Children(tree)) == 0
	hasSpreadAttribute := false
	for _, attr := range jsx.Attributes(jsx.OpeningElement(tree)) {
		if attr.Kind == ast.KindJsxSpreadAttribute {
			hasSpreadAttribute = true
			break
		}
	}
	return hasNoChildren && hasSpreadAttribute
}

var TableHeaderRule = rule.Rule{
	Name: "table-header",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		checkValidTable := func(tree *ast.Node) bool {
			grid, ok := jsx.ComputeGrid(ctx, tree)
			if !ok {
				// Unknown table structure, dont raise issue
				return true
			}
			if len(grid) == 0 {
				return false
			}
			for _, row := range grid {
				allHeader := true
				for _, cell := range row {
					if !cell.IsHeader {
						allHeader = false
						break
					}
				}
				if allHeader {
					return true
				}
			}
			for col := 0; col < len(grid[0]); col++ {
				allHeaderOrShort := true
				for _, row := range grid {
					if !(col >= len(row) || row[col].IsHeader) {
						allHeaderOrShort = false
						break
					}
				}
				if allHeaderOrShort {
					return true
				}
			}
			return false
		}
		check := func(node *ast.Node) {
			tree := node
			openingElement := jsx.OpeningElement(tree)
			elementType := jsx.GetElementType(ctx)(openingElement)
			if elementType == "table" {
				if jsx.IsPresentationTable(ctx, openingElement) {
					return
				}
				if jsx.GetHiddenState(openingElement, ctx) != jsx.HiddenStateVisible {
					return
				}
				// Skip reusable wrapper components: tables with no children and spread props
				// where table structure is provided via props.children at usage sites
				if isReusableWrapperComponent(tree) {
					return
				}
				if !checkValidTable(tree) {
					ctx.ReportNode(node, rule.RuleMessage{
						Id:          "message",
						Description: "Add a valid header row or column to this \"<table>\".",
					})
				}
			}
		}
		return rule.RuleListeners{
			ast.KindJsxElement:            check,
			ast.KindJsxSelfClosingElement: check,
		}
	},
}
