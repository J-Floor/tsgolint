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
// Go translation of SonarJS rules/helpers/table.ts (master @ 7d097df4).
//
// Ported symbols: TableCell (TableCell), computeGrid (ComputeGrid); private:
// TableCellInternal, MAX_ROW_SPAN, MAX_COL_SPAN, KNOWN_TABLE_STRUCTURE_ELEMENTS,
// computeSpan, rowSpan, colSpan, getHeaders, getID, createTableCell, extractRows.
// Consumers among S1101, S5256, S5257, S5260: ComputeGrid and TableCell (S5256,
// S5260).
//
// DIVERGENCES:
//   - ComputeGrid returns (grid, ok): ok=false is TS null (unknown table structure);
//     an empty grid is (empty, true), as `[]`.
//   - TableCell.Headers is nil for `undefined`. TableCell.ID plus HasID model
//     `id?: string` (HasID false is undefined; an empty string is distinct).
//   - TableCell.Node is a KindJsxElement or KindJsxSelfClosingElement node (ESTree
//     JSXElement). `rows` hold *tableCellInternal because computeGrid mutates a cell's
//     `rowSpan` in place (`currentCell.rowSpan--`) and the same cell is reached from
//     `columns` on later rows.
//   - `Number.parseInt(String(...))` is ParseInt (jsx_ast_utils.go); spans are float64
//     as in JS (NaN, and values up to 1000 / 65534 after clamping).
//   - `String(headerVal).split(/\s+/)` is splitWhitespace: like JS it does not trim, so
//     a leading or trailing whitespace run gives an empty string in the list.
//   - internalNodeId numbering restarts at 0 in every (recursive) extractRows call for
//     thead/tbody/tfoot/fragments, exactly as in TS, so ids of different sections can
//     collide.
//   - A JSXSpreadChild (`{...x}`, a JsxExpression with a dot-dot-dot token) is neither
//     a container nor an element: extractRows ignores it, extractRow returns null.

package jsx

import (
	"math"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// TableCell is the TS `TableCell`.
type TableCell struct {
	IsHeader bool
	// Headers is `headers?: string[]`; nil is undefined.
	Headers []string
	// ID and HasID are `id?: string`.
	ID    string
	HasID bool
	// Node is the JSXElement of the cell.
	Node           *ast.Node
	InternalNodeID int
}

type tableCellInternal struct {
	TableCell
	rowSpan float64
}

const (
	maxRowSpan = 65534
	maxColSpan = 1000
)

func isKnownTableStructureElement(name string) bool {
	return name == "thead" || name == "tbody" || name == "tfoot"
}

func computeSpan(tree *ast.Node, spanKey string) float64 {
	span := 1.0
	spanAttr := GetProp(Attributes(OpeningElement(tree)), spanKey)
	if spanAttr != nil {
		span = ParseInt(GetLiteralPropValue(spanAttr).String())
	}
	return span
}

func rowSpan(tree *ast.Node) float64 {
	value := computeSpan(tree, "rowspan")
	// Special case: 0 is valid for rowspan (means span all remaining rows)
	if value == 0 {
		return 0
	}
	if value < 1 {
		value = 1
	}
	if value > maxRowSpan {
		value = maxRowSpan
	}
	return value
}

func colSpan(tree *ast.Node) float64 {
	value := computeSpan(tree, "colspan")
	if value < 1 {
		value = 1
	} else if value > maxColSpan {
		value = maxColSpan
	}
	return value
}

func getHeaders(tree *ast.Node) []string {
	headers := GetProp(Attributes(OpeningElement(tree)), "headers")
	if headers != nil {
		headerVal := GetLiteralPropValue(headers)
		if headerVal.Truthy() && jsTrim(headerVal.String()) != "" {
			return splitWhitespace(headerVal.String())
		}
	}
	return nil
}

func getID(tree *ast.Node) (string, bool) {
	id := GetProp(Attributes(OpeningElement(tree)), "id")
	if id != nil {
		return GetLiteralPropValue(id).String(), true
	}
	return "", false
}

func createTableCell(internalCell *tableCellInternal) TableCell {
	// Drop rowSpan from the cell
	return internalCell.TableCell
}

// extractRows returns the rows of a JSXElement or JSXFragment; ok=false is TS null.
func extractRows(ctx rule.RuleContext, tree *ast.Node) ([][]*tableCellInternal, bool) {
	var rows [][]*tableCellInternal
	internalNodeCount := 0
	unknownTableStructure := false
	getElementType := GetElementType(ctx)

	extractRow := func(tree *ast.Node) ([]*tableCellInternal, bool) {
		row := []*tableCellInternal{}
		for _, child := range Children(tree) {
			if IsJsxEmptyExpression(child) || child.Kind == ast.KindJsxText {
				// Skip comment
				continue
			}
			isTdOrTh := false
			if IsJsxElement(child) {
				if name := OpeningElement(child).TagName(); name.Kind == ast.KindIdentifier {
					isTdOrTh = name.Text() == "td" || name.Text() == "th"
				}
			}
			if !isTdOrTh {
				return nil, false
			}
			colSpanValue := colSpan(child)
			rowSpanValue := rowSpan(child)
			if math.IsNaN(colSpanValue) || math.IsNaN(rowSpanValue) {
				return nil, false
			}
			headers := getHeaders(child)
			id, hasID := getID(child)
			isHeader := OpeningElement(child).TagName().Text() == "th"
			for i := 0; float64(i) < colSpanValue; i++ {
				row = append(row, &tableCellInternal{
					rowSpan: rowSpanValue,
					TableCell: TableCell{
						IsHeader:       isHeader,
						Headers:        headers,
						ID:             id,
						HasID:          hasID,
						Node:           child,
						InternalNodeID: internalNodeCount,
					},
				})
			}
			internalNodeCount++
		}
		return row, true
	}

	handleInternalStructure := func(tree *ast.Node) {
		extractedRows, ok := extractRows(ctx, tree)
		if !ok {
			unknownTableStructure = true
		} else if len(extractedRows) > 0 {
			rows = append(rows, extractedRows...)
		}
	}

	for _, child := range Children(tree) {
		switch {
		case IsJsxElement(child):
			childType := strings.ToLower(getElementType(OpeningElement(child)))
			if childType == "tr" {
				if extractedRow, ok := extractRow(child); ok {
					rows = append(rows, extractedRow)
				} else {
					unknownTableStructure = true
				}
			} else if childType == "table" {
				// skip
			} else if isKnownTableStructureElement(childType) {
				handleInternalStructure(child)
			} else if !IsHtmlElement(child) {
				unknownTableStructure = true
			}
		case IsJsxExpressionContainer(child) && !IsJsxEmptyExpression(child):
			unknownTableStructure = true
		case child.Kind == ast.KindJsxFragment:
			handleInternalStructure(child)
		}
	}
	if unknownTableStructure {
		return nil, false
	}
	return rows, true
}

// ComputeGrid is `computeGrid(context, tree)` for a JSXElement: the cells of a table
// laid out in a grid, with row and column spans expanded; ok=false is TS null (unknown
// table structure).
func ComputeGrid(ctx rule.RuleContext, tree *ast.Node) ([][]TableCell, bool) {
	rows, ok := extractRows(ctx, tree)
	if !ok {
		return nil, false
	}
	if len(rows) == 0 {
		return [][]TableCell{}, true
	}
	nbColumns := len(rows[0])
	columns := make([]*tableCellInternal, nbColumns)
	row := 0
	result := [][]TableCell{}
	for row < len(rows) {
		resultRow := []TableCell{}
		indexInRow := 0
		// Checks if any of the cells in the current row that is added was used from the incoming rows[row]
		usedCurrentRow := false
		// Checks if row was built entirely out of columns with rowSpan == 0
		onlyMaxRowSpan := true
		for column := 0; column < nbColumns; column++ {
			if columns[column] == nil {
				if indexInRow == len(rows[row]) {
					// We have reached the end of the current row from the table definition
					continue
				}
				columns[column] = rows[row][indexInRow]
				indexInRow++
				usedCurrentRow = true
			}
			currentCell := columns[column]
			if currentCell == nil {
				continue
			}
			resultRow = append(resultRow, createTableCell(currentCell))
			if currentCell.rowSpan > 0 {
				// Mark that there is at least one cell that is not built entirely out of columns with rowSpan == 0
				onlyMaxRowSpan = false
				currentCell.rowSpan--
				if currentCell.rowSpan == 0 {
					columns[column] = nil
				}
			}
		}
		if onlyMaxRowSpan {
			// If the row was built entirely out of columns with rowSpan == 0, we finish the construction
			break
		}
		result = append(result, resultRow)
		if usedCurrentRow {
			// Increment the row index only if we used any of the cells from the incoming rows[row]
			row++
		}
	}
	return result, true
}
