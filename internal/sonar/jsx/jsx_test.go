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
// Go translation of packages/analysis/tests/jsts/rules/helpers/jsx.test.ts (master @
// 7d097df4: someRenderedJsxDescendant), plus Go-only tests of GetConditionalBranchRoot,
// IsArgumentOfRenderingCall, GetStaticText, GetJsxShortCircuitNodes, IsJsxIdentifierNamed
// and IsJsxElementNamed, none of which has a TS test.
//
// DIVERGENCES:
//   - The TS test registers a throw-away rule reporting every `Container` element that
//     has a rendered `Target` descendant (pruned at `Boundary`); here every case is one
//     expression statement and the result per `Container` is the boolean the helper
//     returns (the valid / invalid split of the TS test is the expected boolean).
//   - The TS invalid case `{(<Target /> as JSX.Element)}` needs the TSX parser; it is run
//     as written (a .tsx file).

package jsx

import (
	"fmt"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func visitElements(t *testing.T, code string, visit func(ctx rule.RuleContext, element *ast.Node) (string, bool)) []string {
	t.Helper()
	return collect(t, code, []ast.Kind{ast.KindJsxElement, ast.KindJsxSelfClosingElement}, visit)
}

func TestSomeRenderedJsxDescendant(t *testing.T) {
	cases := []struct {
		code string
		want bool
	}{
		// valid
		{`<Container renderTarget={() => <Target />} />`, false},
		{`<Container><Widget renderTarget={() => <Target />} /></Container>`, false},
		{`<Container>{() => <Target />}</Container>`, false},
		{`<Container>{items.forEach(item => <Target key={item} />)}</Container>`, false},
		{`<Container>{items['map'](item => <Target key={item} />)}</Container>`, false},
		{`<Container><Boundary><Target /></Boundary></Container>`, false},
		// invalid
		{`<Container><Target /></Container>`, true},
		{`<Container><><Target /></></Container>`, true},
		{`<Container>{condition && <Target />}</Container>`, true},
		{`<Container>{condition ? <Target /> : null}</Container>`, true},
		{`<Container>{[<Target key="target" />]}</Container>`, true},
		{`<Container>{items.map(item => <Target key={item} />)}</Container>`, true},
		{`<Container>{items.flatMap(item => { if (item) return <Target key={item} />; return []; })}</Container>`, true},
		{`<Container>{(<Target /> as JSX.Element)}</Container>`, true},
		// Go-only
		{`<Container>{items?.map(item => <Target key={item} />)}</Container>`, true},
		{`<Container>{(items?.map)(item => <Target key={item} />)}</Container>`, false},
		{`<Container>{a || <Target />}</Container>`, true},
		{`<Container>{a ?? <Target />}</Container>`, true},
		{`<Container>{cond && cond2 && <Target />}</Container>`, true},
		{`<Container>{a && b}{[null, , <Target />]}</Container>`, true},
		{`<Container>{items.map(function (item) { switch (item) { case 1: return <Target />; } })}</Container>`, true},
		{`<Container>{items.map(item => (<Target />))}</Container>`, true},
		{`<Container>{items.map(item => item ? <Target /> : <Other />)}</Container>`, true},
		{`<Container title={<Target />} />`, false},
		{`<Container>{/* c */}{...x}</Container>`, false},
	}
	for _, c := range cases {
		got := visitElements(t, c.code+";\n", func(ctx rule.RuleContext, element *ast.Node) (string, bool) {
			if !IsJsxElementNamed(element, "Container") {
				return "", false
			}
			return fmt.Sprint(SomeRenderedJsxDescendant(element,
				func(d *ast.Node) bool { return IsJsxElementNamed(d, "Target") },
				func(d *ast.Node) bool { return IsJsxElementNamed(d, "Boundary") })), true
		})
		if len(got) != 1 || got[0] != fmt.Sprint(c.want) {
			t.Errorf("%s: got %q, want %v", c.code, got, c.want)
		}
	}
}

func TestGetConditionalBranchRoot(t *testing.T) {
	cases := []struct {
		code string
		want string
	}{
		{`const x = cond ? <A /> : <B />;`, "ConditionalExpression"},
		{`const x = cond ? <B /> : <A />;`, "ConditionalExpression"},
		{`const x = cond ? (<A />) : null;`, "ConditionalExpression"},
		{`const x = cond && <A />;`, "BinaryExpression"},
		{`const x = cond || <A />;`, "BinaryExpression"},
		{`const x = cond ?? <A />;`, "BinaryExpression"},
		{`const x = <A /> && cond;`, "none"},
		{`function f() { if (c) return <A />; }`, "IfStatement"},
		{`function f() { if (c) { return <B />; } else return <A />; }`, "IfStatement"},
		{`function f() { switch (x) { case 1: return <A />; default: return <B />; } }`, "SwitchStatement"},
		{`function f() { switch (x) { case 1: case 2: return <B />; default: return <A />; } }`, "SwitchStatement"},
		{`const x = [<A />];`, "none"},
		{`const x = f(<A />);`, "none"},
		{`const x = cond ? f(<A />) : null;`, "ConditionalExpression"},
	}
	for _, c := range cases {
		got := visitElements(t, c.code+"\n", func(ctx rule.RuleContext, element *ast.Node) (string, bool) {
			if !IsJsxElementNamed(element, "A") {
				return "", false
			}
			// The climb S1101's resolveScope does: the first ESTree ancestor for which
			// the node is a branch.
			node := element
			for {
				parent := sonar.GetParent(ctx, node)
				if parent == nil {
					return "none", true
				}
				if root := GetConditionalBranchRoot(parent, node); root != nil {
					return strings.TrimPrefix(root.Kind.String(), "Kind"), true
				}
				if parent.Kind == ast.KindArrowFunction || parent.Kind == ast.KindFunctionDeclaration {
					return "none", true
				}
				node = parent
			}
		})
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: got %q, want %s", c.code, got, c.want)
		}
	}
}

func TestIsArgumentOfRenderingCall(t *testing.T) {
	code := repeatLines([]string{
		`items.map(i => 1);`,
		`items.flatMap(function (i) { return 1; });`,
		`items.forEach(i => 1);`,
		`items?.map(i => 1);`,
		`(items?.map)(i => 1);`,
		`items['map'](i => 1);`,
		`foo(i => 1);`,
		`items.map((i => 1));`,
		`x = () => 1;`,
		`items.map(a, i => 1);`,
		`items.map(a => 1, 2);`,
		`items.map?.(i => 1);`,
		`items.#map(i => 1);`,
		`foo(map(i => 1));`,
	})
	got := collect(t, code, []ast.Kind{ast.KindArrowFunction, ast.KindFunctionExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		return fmt.Sprint(IsArgumentOfRenderingCall(node)), true
	})
	assertResults(t, got, []string{"true", "true", "false", "true", "false", "false", "false", "true", "false", "true", "true", "true", "false", "false"})
}

func TestGetStaticText(t *testing.T) {
	code := repeatLines([]string{
		`<a foo />;`, `<a foo="a" />;`, `<a foo={"a"} />;`, `<a foo={1} />;`, `<a foo={undefined} />;`, `<a foo={} />;`,
		`<a foo={x} />;`, "<a foo={`a`} />;", "<a foo={`a${b}`} />;", `<a foo=<b /> />;`, `<a foo={true} />;`,
		`<a foo={null} />;`, `<a foo="&amp;" />;`, `<a foo={<b />} />;`, `<a foo={(("a"))} />;`, `<a foo={{}} />;`,
		`<a {...{ foo: 7 }} />;`, `<a {...{ foo: "a" }} />;`, `<a foo=<></> />;`,
	})
	got := statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		attribute := GetProp(Attributes(opening), "foo")
		text, ok := GetStaticText(attribute.Value)
		if !ok {
			return "undefined"
		}
		return fmt.Sprintf("%q", text)
	})
	assertResults(t, got, []string{`""`, `"a"`, `"a"`, `"1"`, `""`, `""`, `undefined`, `"a"`, `undefined`, `""`, `""`, `""`, `"&"`, `undefined`, `"a"`, `undefined`, `""`, `"a"`, `""`})
}

func TestGetJsxShortCircuitNodes(t *testing.T) {
	code := repeatLines([]string{
		`<p>{a && b && c}</p>;`,
		`<p>{a && (b || c)}</p>;`,
		`<p>{a ? b : c && d}</p>;`,
		`x = a && b;`,
		`<p>{(a && b) as X}</p>;`,
		`<p>{a || b}</p>;`,
		`<p>{a && (b ? c : d)}</p>;`,
	})
	got := collect(t, code, []ast.Kind{ast.KindBinaryExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if !sonar.IsLogicalExpression(node) {
			return "", false
		}
		nodes, ok := GetJsxShortCircuitNodes(node)
		if !ok {
			return "null", true
		}
		texts := make([]string, len(nodes))
		for i, n := range nodes {
			texts[i] = nodeText(ctx, n)
		}
		return "[" + strings.Join(texts, "|") + "]", true
	})
	assertResults(t, got, []string{
		"[a && b|a && b && c]", "null", // a && b && c: outer, then the inner `a && b`
		"null", "null", // a && (b || c): outer (operator mismatch), inner `b || c` (parent is a logical)
		"null",     // c && d under a ternary
		"null",     // x = a && b
		"[a && b]", // (a && b) as X in a container
		"[a || b]", // a || b
		"null",     // a && (b ? c : d): the conditional operand breaks the chain
	})
}

func TestIsJsxIdentifierNamed(t *testing.T) {
	code := repeatLines([]string{`<a />;`, `<a.b />;`, `<a:b />;`, `<Foo />;`, `<this />;`, `<></>;`})
	got := statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		name := opening.TagName()
		return fmt.Sprint(IsJsxIdentifierNamed(name), IsJsxIdentifierNamed(name, "a", "b"), IsJsxElementNamed(ElementOf(opening), "Foo"), IsJsxIdentifierNamed(nil))
	})
	assertResults(t, got, []string{"true true false false", "false false false false", "false false false false", "true false true false", "false false false false"})
}

func TestJsxAdapters(t *testing.T) {
	code := "<div a=\"1\" {...b}>\n  text {/* c */}{x}{...y}<i /></div>;\n<br />;\n"
	got := collect(t, code, []ast.Kind{ast.KindJsxElement, ast.KindJsxSelfClosingElement}, func(ctx rule.RuleContext, element *ast.Node) (string, bool) {
		if element.Parent.Kind != ast.KindExpressionStatement {
			return "", false
		}
		opening := OpeningElement(element)
		parts := []string{fmt.Sprint(IsJsxElement(element), IsJsxOpeningElement(opening), len(Attributes(opening)), ElementOf(opening) == element)}
		for _, child := range Children(element) {
			switch {
			case child.Kind == ast.KindJsxText:
				parts = append(parts, fmt.Sprintf("text%q", JsxTextValue(child)))
			case IsJsxEmptyExpression(child):
				parts = append(parts, "empty")
			case IsJsxExpressionContainer(child):
				parts = append(parts, "container")
			case child.Kind == ast.KindJsxExpression:
				parts = append(parts, "spread")
			default:
				parts = append(parts, "element")
			}
		}
		return strings.Join(parts, " "), true
	})
	assertResults(t, got, []string{"true true 2 true text\"\\n  text \" empty container spread element", "true true 0 true"})
}
