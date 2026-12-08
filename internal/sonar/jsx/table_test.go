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
// Go-only tests of ComputeGrid and IsHtmlElement (helpers/table.ts and
// helpers/isHtmlElement.ts have no SonarJS unit test; they are covered there through
// the S5256 / S5260 rule tests).
//
// DIVERGENCES:
//   - A grid is rendered as rows separated by "/", each cell as `H` (th) or `d` (td),
//     optionally followed by `#id` and `[headers]` (comma-joined, so an empty header
//     entry shows as an empty field) and, where marked, `@internalNodeId`.

package jsx

import (
	"fmt"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func renderGrid(grid [][]TableCell, withIDs bool) string {
	rows := make([]string, len(grid))
	for r, row := range grid {
		var sb strings.Builder
		for _, cell := range row {
			if cell.IsHeader {
				sb.WriteString("H")
			} else {
				sb.WriteString("d")
			}
			if cell.HasID {
				sb.WriteString("#" + cell.ID)
			}
			if cell.Headers != nil {
				sb.WriteString("[" + strings.Join(cell.Headers, ",") + "]")
			}
			if withIDs {
				sb.WriteString(fmt.Sprintf("@%d", cell.InternalNodeID))
			}
		}
		rows[r] = sb.String()
	}
	return strings.Join(rows, "/")
}

func TestComputeGrid(t *testing.T) {
	cases := []struct {
		code    string
		want    string
		withIDs bool
	}{
		{`<table><tr><th /><th /></tr><tr><td /><td /></tr></table>`, "HH/dd", false},
		{`<table><thead><tr><th /></tr></thead><tbody><tr><td /></tr></tbody><tfoot><tr><td /></tr></tfoot></table>`, "H/d/d", false},
		{`<table><tr><td colSpan="2" /></tr></table>`, "dd", false},
		{`<table><tr><td colspan="2" /><td /></tr><tr><td /><td /><td /></tr></table>`, "ddd/ddd", false},
		{`<table><tr><th rowSpan="2" /><td /></tr><tr><td /></tr></table>`, "Hd/Hd", false},
		{`<table><tr><td colSpan="3000" /></tr></table>`, strings.Repeat("d", 1000), false},
		{`<table><tr><td colSpan="0" /></tr></table>`, "d", false},
		{`<table><tr><td colSpan="-4" /></tr></table>`, "d", false},
		{`<table><tr><td colSpan="x" /></tr></table>`, "null", false},
		{`<table><tr><td colSpan /></tr></table>`, "null", false},
		{`<table><tr><td rowSpan="x" /></tr></table>`, "null", false},
		{`<table><tr><td colSpan={2} /></tr></table>`, "dd", false},
		{`<table><tr><td colSpan={n} /></tr></table>`, "null", false},
		{`<table><tr><td rowSpan="2" /></tr></table>`, "d", false},
		{`<table><tr><th rowSpan="0" /></tr></table>`, "", false},
		{`<table><tr /></table>`, "", false},
		{`<table></table>`, "", false},
		{`<table>{rows}</table>`, "null", false},
		{`<table><Foo /></table>`, "null", false},
		{`<table><tr><td />{x}</tr></table>`, "null", false},
		{`<table><tr><td />text</tr></table>`, "d", false},
		{`<table><tr>{/* c */}<td />{}</tr></table>`, "d", false},
		{`<table>{/* c */}<tr><td /></tr></table>`, "d", false},
		{`<table><><tr><td /></tr></></table>`, "d", false},
		{`<table><caption /><colgroup /><tr><td /></tr></table>`, "d", false},
		{`<table><div><tr><td /></tr></div></table>`, "", false},
		{`<table><Tr><Td /></Tr></table>`, "null", false},
		{`<table><Tr><td /></Tr></table>`, "d", false},
		{`<table><table><tr><td /></tr></table><tr><th /></tr></table>`, "H", false},
		{`<table><tr><th id="a" /><td headers=" a  b " /></tr></table>`, "H#ad[,a,b,]", false},
		{`<table><tr><th id /><td id={x} /><td id={null} /><td id="TRUE" /></tr></table>`, "H#true" + "d#null" + "d#null" + "d#true", false},
		{`<table><tr><td headers="" /><td headers="false" /><td headers="a" /><td headers={x} /></tr></table>`, "ddd[a]d", false},
		{`<table><tbody><tr><td /><td /></tr></tbody><tbody><tr><td /><td /></tr></tbody></table>`, "d@0d@1/d@0d@1", true},
		{`<table><tr><td /><td /></tr><tr><td /></tr></table>`, "dd/d", false},
		{`<table><tr><td {...{ colSpan: 2 }} /></tr></table>`, "dd", false},
		{`<table><tr><td {...props} /></tr></table>`, "d", false},
		{`<table><tr><td><table><tr><td /><td /></tr></table></td></tr></table>`, "d", false},
		{`<table><tr><th /></tr>{/* c */}</table>`, "H", false},
		{`<table><tr><td colSpan="2" rowSpan="2" /></tr><tr /></table>`, "dd/dd", false},
	}
	for _, c := range cases {
		got := collect(t, c.code+";\n", []ast.Kind{ast.KindJsxElement}, func(ctx rule.RuleContext, element *ast.Node) (string, bool) {
			if element.Parent.Kind != ast.KindExpressionStatement {
				return "", false
			}
			grid, ok := ComputeGrid(ctx, element)
			if !ok {
				return "null", true
			}
			if grid == nil {
				return "NIL-GRID", true
			}
			return renderGrid(grid, c.withIDs), true
		})
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: got %q, want %q", c.code, got, c.want)
		}
	}
}

func TestIsHtmlElement(t *testing.T) {
	code := repeatLines([]string{
		`<div />;`, `<Div />;`, `<a.b />;`, `<svg:rect />;`, `<custom-el />;`, `<table />;`, `<this />;`, `<search />;`, `<acronym></acronym>;`,
	})
	got := collect(t, code, []ast.Kind{ast.KindJsxElement, ast.KindJsxSelfClosingElement}, func(ctx rule.RuleContext, element *ast.Node) (string, bool) {
		if element.Parent.Kind != ast.KindExpressionStatement {
			return "", false
		}
		return fmt.Sprint(IsHtmlElement(element)), true
	})
	assertResults(t, got, []string{"true", "false", "false", "false", "false", "true", "false", "true", "true"})
	if len(htmlTagNames) != 149 {
		t.Errorf("htmlTagNames has %d entries, want 149", len(htmlTagNames))
	}
}
