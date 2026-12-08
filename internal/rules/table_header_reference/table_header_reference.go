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
// Go translation of SonarJS rules/S5260/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5260/javascript
//
// DIVERGENCES:
//   - The TS rule reports with inline messages (no messageId); the Go rule uses the
//     rule-local message ids "referencesOtherHeader" and "noReference".
//   - `JSXElement` is a JsxElement or a JsxSelfClosingElement (jsx.IsJsxElement).
//   - `computeGrid` returning null is `ok == false` of jsx.ComputeGrid.
//   - `grid[0].length` and `row[idx]` on a shorter row: the TS `row[idx]` is undefined
//     and removed by `.filter(Boolean)`; Go checks the index against len(row).
//   - TS Sets are Go map[string]struct{}; the Map of block infos keeps insertion order
//     through a slice of keys, as JS Map iteration does.

package table_header_reference

import (
	"fmt"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/jsx"
)

type stringSet map[string]struct{}

type blockInfo struct {
	minRow int
	maxRow int
	minCol int
	maxCol int
	cell   jsx.TableCell
}

var TableHeaderReferenceRule = rule.Rule{
	Name: "table-header-reference",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		verifyHeaderReferences := func(tree *ast.Node) {
			grid, ok := jsx.ComputeGrid(ctx, tree)
			if !ok || len(grid) == 0 {
				// Unknown table structures as well as empty tables should be considered valid
				return
			}
			rowHeaders := make([]stringSet, len(grid))
			for idx := range grid {
				ids := stringSet{}
				for _, cell := range grid[idx] {
					if cell.IsHeader && cell.HasID && cell.ID != "" {
						ids[cell.ID] = struct{}{}
					}
				}
				rowHeaders[idx] = ids
			}
			colHeaders := make([]stringSet, len(grid[0]))
			for idx := range colHeaders {
				ids := stringSet{}
				for _, row := range grid {
					if idx >= len(row) {
						continue
					}
					cell := row[idx]
					if cell.IsHeader && cell.HasID && cell.ID != "" {
						ids[cell.ID] = struct{}{}
					}
				}
				colHeaders[idx] = ids
			}
			allHeaders := stringSet{}
			for _, s := range rowHeaders {
				for id := range s {
					allHeaders[id] = struct{}{}
				}
			}
			for _, s := range colHeaders {
				for id := range s {
					allHeaders[id] = struct{}{}
				}
			}

			for _, info := range compileBlockInfo(grid) {
				cell := info.cell
				if len(cell.Headers) == 0 {
					continue
				}
				actualHeaders := stringSet{}
				for c := info.minCol; c < len(colHeaders) && c <= info.maxCol; c++ {
					for id := range colHeaders[c] {
						actualHeaders[id] = struct{}{}
					}
				}
				for r := info.minRow; r < len(rowHeaders) && r <= info.maxRow; r++ {
					for id := range rowHeaders[r] {
						actualHeaders[id] = struct{}{}
					}
				}
				for _, header := range cell.Headers {
					if _, found := actualHeaders[header]; !found {
						if _, other := allHeaders[header]; other {
							ctx.ReportNode(cell.Node, rule.RuleMessage{
								Id:          "referencesOtherHeader",
								Description: fmt.Sprintf("id \"%s\" in \"headers\" references the header of another column/row.", header),
							})
						} else {
							ctx.ReportNode(cell.Node, rule.RuleMessage{
								Id:          "noReference",
								Description: fmt.Sprintf("id \"%s\" in \"headers\" does not reference any <th> header.", header),
							})
						}
					}
				}
			}
		}

		check := func(node *ast.Node) {
			elementType := jsx.GetElementType(ctx)(jsx.OpeningElement(node))
			if elementType == "table" {
				verifyHeaderReferences(node)
			}
		}
		return rule.RuleListeners{
			ast.KindJsxElement:            check,
			ast.KindJsxSelfClosingElement: check,
		}
	},
}

// compileBlockInfo extracts an alternative representation of the blocks making up the table. Takes into account that a single block can
// span more than just a 1x1 cell thanks to the "rowspan" and "colspan" attributes. Each block is assigned an internal
// number during computation. Afterward, for each block, we compute its position in the resulting table.
// The result is in Map insertion order.
func compileBlockInfo(grid [][]jsx.TableCell) []*blockInfo {
	internalNodeToPositions := map[int]*blockInfo{}
	var order []*blockInfo
	for row, element := range grid {
		for col, cell := range element {
			if cell.Headers == nil {
				continue
			}
			oldValue, exists := internalNodeToPositions[cell.InternalNodeID]
			if !exists {
				info := &blockInfo{minRow: row, maxRow: row, minCol: col, maxCol: col, cell: cell}
				internalNodeToPositions[cell.InternalNodeID] = info
				order = append(order, info)
			} else {
				oldValue.maxRow = row
				oldValue.maxCol = col
			}
		}
	}
	return order
}
