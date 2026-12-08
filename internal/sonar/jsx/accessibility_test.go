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
// Go translation of packages/analysis/tests/jsts/rules/helpers/accessibility.test.ts
// (master @ 7d097df4: getFirstConcreteRole, getRole, hasAccessibleNameAttribute),
// plus Go-only tests of IsPresentationTable, GetElementType(WithSettings),
// GetHiddenState, GetOwnHiddenState and HasAccessibleName, none of which has a TS test.
//
// DIVERGENCES:
//   - `parseOpeningElement(source)` parses a TSX statement and returns the opening
//     element of its JSX expression; here each case is one expression statement of a
//     TSX file, visited through statementElements.
//   - getFirstConcreteRole returns (string, bool); `toBeUndefined()` is ok=false.
//   - The jsx-a11y `settings` are an explicit A11ySettings argument (no ESLint settings
//     in tsgolint).

package jsx

import (
	"fmt"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func TestGetFirstConcreteRole(t *testing.T) {
	cases := []struct {
		in   string
		want string // "" = undefined
	}{
		// normalizes case and skips unknown or abstract fallback roles
		{"  unknown WIDGET SEPARATOR  ", "separator"},
		{"separator presentation", "separator"},
		// preserves the first concrete role and rejects unrecognized lists
		{"presentation separator", "presentation"},
		{"range slider separator", "slider"},
		{"none separator", "none"},
		{"", ""},
		{"unknown widget", ""},
		// Go-only: dpub and graphics roles, a lone abstract role, JS whitespace
		{"doc-abstract", "doc-abstract"},
		{"graphics-document", "graphics-document"},
		{"command", ""},
		{" button ", "button"},
	}
	for _, c := range cases {
		got, ok := GetFirstConcreteRole(c.in)
		if got != c.want || ok != (c.want != "") {
			t.Errorf("GetFirstConcreteRole(%q) = (%q, %v), want %q", c.in, got, ok, c.want)
		}
	}
	if len(ariaRoles) != 139 || len(concreteRoles) != 127 {
		t.Errorf("aria-query roles: %d total, %d concrete; want 139 and 127", len(ariaRoles), len(concreteRoles))
	}
}

func TestGetRole(t *testing.T) {
	code := repeatLines([]string{
		`<div role="LISTBOX" />;`, `<div role={"OPTION"} />;`, `<div />;`, `<div role={role} />;`,
		// Go-only
		`<div role />;`, `<div role="true" />;`, `<div role={` + "`Tab`" + `} />;`,
	})
	got := statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		role, ok := GetRole(opening)
		return fmt.Sprintf("%q %v", role, ok)
	})
	assertResults(t, got, []string{`"listbox" true`, `"option" true`, `"" false`, `"" false`,
		// `role` alone is true; "true" becomes a boolean; a template is "Tab" (a string).
		`"" false`, `"" false`, `"tab" true`})
}

func TestHasAccessibleNameAttribute(t *testing.T) {
	cases := []struct {
		code, name string
		want       bool
	}{
		// accepts non-empty static, dynamic, and template-literal values
		{`<img alt="Description" />`, "alt", true},
		{`<div aria-label={"Description"} />`, "aria-label", true},
		{`<div aria-labelledby={labelId} />`, "aria-labelledby", true},
		{"<div aria-label={`Description for ${name}`} />", "aria-label", true},
		// rejects absent, empty, and nullish values
		{`<div />`, "aria-label", false},
		{`<div aria-label="   " />`, "aria-label", false},
		{`<div aria-label={null} />`, "aria-label", false},
		{`<div aria-label={undefined} />`, "aria-label", false},
		{"<div aria-label={``} />", "aria-label", false},
		// Go-only
		{`<div aria-label />`, "aria-label", false},
		{"<div aria-label={`  `} />", "aria-label", false},
		{`<div aria-label={"  "} />`, "aria-label", false},
		{`<div {...{ "aria-label": "x" }} />`, "aria-label", false},
		{`<div {...{ ariaLabel: "x" }} />`, "ariaLabel", true},
		{`<div aria-label={a ? "x" : "y"} />`, "aria-label", true},
		{`<div aria-label={-1} />`, "aria-label", false},
	}
	for _, c := range cases {
		name := c.name
		got := statementElements(t, c.code+";\n", func(ctx rule.RuleContext, opening *ast.Node) string {
			return fmt.Sprint(HasAccessibleNameAttribute(Attributes(opening), name))
		})
		if len(got) != 1 || got[0] != fmt.Sprint(c.want) {
			t.Errorf("%s: got %q, want %v", c.code, got, c.want)
		}
	}
}

// visitTags calls visit for every JSXOpeningElement whose tag is name.
func visitTags(t *testing.T, code string, name string, visit func(ctx rule.RuleContext, opening *ast.Node) string) []string {
	t.Helper()
	return collect(t, code, openingKinds, func(ctx rule.RuleContext, opening *ast.Node) (string, bool) {
		if ElementType(opening) != name {
			return "", false
		}
		return visit(ctx, opening), true
	})
}

func TestIsPresentationTable(t *testing.T) {
	cases := []struct {
		code string
		want bool
	}{
		{`<table role="presentation" />`, true},
		{`<table role="none" />`, true},
		{`<table role="NONE" />`, true},
		{`<table role={"presentation"} />`, true},
		{"<table role={`none`} />", true},
		{`<table role={["none"]} />`, true},
		{`<table role={["none", null]} />`, true},
		{`<Table role="none" />`, true},
		{`<table {...{ role: "none" }} />`, true},
		{`<table role="grid" />`, false},
		{`<table />`, false},
		{`<table role />`, false},
		{`<table role={x} />`, false},
		{`<table role={undefined} />`, false},
		{`<div role="presentation" />`, false},
		{`<table role="none presentation" />`, false},
		{`<table role={["none", "x"]} />`, false},
	}
	for _, c := range cases {
		got := statementElements(t, c.code+";\n", func(ctx rule.RuleContext, opening *ast.Node) string {
			return fmt.Sprint(IsPresentationTable(ctx, opening))
		})
		if len(got) != 1 || got[0] != fmt.Sprint(c.want) {
			t.Errorf("%s: got %q, want %v", c.code, got, c.want)
		}
	}
}

func TestGetElementType(t *testing.T) {
	code := repeatLines([]string{
		`<div />;`, `<Foo.Bar />;`, `<Box as="table" />;`, `<Box as="TABLE" />;`, `<Box as={x} />;`,
		`<Heading as="h1" />;`, `<MyTable />;`,
	})
	run := func(settings A11ySettings) []string {
		return statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
			return GetElementTypeWithSettings(ctx, settings)(opening)
		})
	}
	assertResults(t, statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		return GetElementType(ctx)(opening)
	}), []string{"div", "Foo.Bar", "Box", "Box", "Box", "Heading", "MyTable"})
	assertResults(t, run(A11ySettings{PolymorphicPropName: "as"}),
		[]string{"div", "Foo.Bar", "table", "TABLE", "Box", "h1", "MyTable"})
	assertResults(t, run(A11ySettings{PolymorphicPropName: "as", PolymorphicAllowList: []string{"Box"}}),
		[]string{"div", "Foo.Bar", "table", "TABLE", "Box", "Heading", "MyTable"})
	assertResults(t, run(A11ySettings{PolymorphicPropName: "as", PolymorphicAllowList: []string{}}),
		[]string{"div", "Foo.Bar", "Box", "Box", "Box", "Heading", "MyTable"})
	assertResults(t, run(A11ySettings{Components: map[string]string{"MyTable": "table", "Box": "div"}}),
		[]string{"div", "Foo.Bar", "div", "div", "div", "Heading", "table"})
	assertResults(t, run(A11ySettings{PolymorphicPropName: "as", Components: map[string]string{"table": "grid"}}),
		[]string{"div", "Foo.Bar", "grid", "TABLE", "Box", "h1", "MyTable"})
}

func TestGetHiddenState(t *testing.T) {
	cases := []struct {
		code string
		want HiddenState
	}{
		{`<div aria-hidden="true"><a /></div>;`, HiddenStateHidden},
		{`<div aria-hidden="TRUE"><a /></div>;`, HiddenStateHidden},
		{`<div aria-hidden><a /></div>;`, HiddenStateHidden},
		{`<div aria-hidden={true}><a /></div>;`, HiddenStateHidden},
		{`<div aria-hidden={false}><a /></div>;`, HiddenStateVisible},
		{`<div aria-hidden="false"><a /></div>;`, HiddenStateVisible},
		{`<div aria-hidden={x}><a /></div>;`, HiddenStateUnknown},
		{`<div hidden><a /></div>;`, HiddenStateHidden},
		{`<div hidden="false"><a /></div>;`, HiddenStateHidden},
		{`<div hidden={false}><a /></div>;`, HiddenStateVisible},
		{`<div hidden={0}><a /></div>;`, HiddenStateVisible},
		{`<div hidden={x}><a /></div>;`, HiddenStateUnknown},
		{`<div style={{ display: 'none' }}><a /></div>;`, HiddenStateHidden},
		{`<div style={{ display: ' NONE ' }}><a /></div>;`, HiddenStateHidden},
		{`<div style={{ display: 'block' }}><a /></div>;`, HiddenStateVisible},
		{`<div style={x}><a /></div>;`, HiddenStateVisible},
		{`<div style="display: none"><a /></div>;`, HiddenStateVisible},
		{`<div aria-hidden="true"><span><p><a /></p></span></div>;`, HiddenStateHidden},
		{`<div aria-hidden="true"><span aria-hidden={x}><a /></span></div>;`, HiddenStateHidden},
		{`<div aria-hidden={x}><span><a /></span></div>;`, HiddenStateUnknown},
		{`<div aria-hidden={x}><span hidden><a /></span></div>;`, HiddenStateHidden},
		{`<div><a /></div>;`, HiddenStateVisible},
		{`<a aria-hidden="true" />;`, HiddenStateHidden},
		{`<a hidden />;`, HiddenStateHidden},
		{`<div aria-hidden="true"><a href="x" /></div>;`, HiddenStateHidden},
		{`<div title={<b aria-hidden="true"><a /></b>}><a /></div>;`, HiddenStateVisible},
		{`<div aria-hidden="true" title={<a />} />;`, HiddenStateHidden},
		{`<div aria-hidden="true">{items.map(i => <a />)}</div>;`, HiddenStateHidden},
		{`<div {...{ hidden: true }}><a /></div>;`, HiddenStateHidden},
		{`<div {...props}><a /></div>;`, HiddenStateVisible},
	}
	// `<a />` self-closing and `<a ...>` opening elements are the element under test; for
	// `title={<a />}` and the nested `<b ...><a /></b>` case the last <a> is checked.
	for _, c := range cases {
		got := visitTags(t, c.code+"\n", "a", func(ctx rule.RuleContext, opening *ast.Node) string {
			return string(GetHiddenState(opening, ctx))
		})
		if len(got) == 0 || got[len(got)-1] != string(c.want) {
			t.Errorf("%s: got %q, want %s", c.code, got, c.want)
		}
	}
	// Hidden through a resolved variable.
	got := visitTags(t, "const h = true;\nconst s = { display: 'none' };\n<div hidden={h}><a /></div>;\n<div style={s}><a /></div>;\n", "a",
		func(ctx rule.RuleContext, opening *ast.Node) string { return string(GetHiddenState(opening, ctx)) })
	assertResults(t, got, []string{"hidden", "hidden"})
}

func TestGetOwnHiddenState(t *testing.T) {
	code := repeatLines([]string{
		`<div aria-hidden="true" />;`, `<div aria-hidden={x} />;`, `<div />;`, `<div style={{display: "none"}} />;`,
		`<div hidden aria-hidden={x} />;`,
	})
	got := statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		return string(GetOwnHiddenState(Attributes(opening), ctx))
	})
	assertResults(t, got, []string{"hidden", "unknown", "visible", "hidden", "hidden"})
}

func TestHasAccessibleName(t *testing.T) {
	cases := []struct {
		code string
		want bool
	}{
		{`<svg aria-label="x"><circle /></svg>`, true},
		{`<svg aria-labelledby="x"></svg>`, true},
		{`<svg><title>Chart</title></svg>`, true},
		{`<svg><circle /><title>Chart</title></svg>`, true},
		{`<svg><title>  </title></svg>`, false},
		{`<svg><title></title></svg>`, false},
		{`<svg><title>{name}</title></svg>`, true},
		{`<svg><title>{undefined}</title></svg>`, false},
		{`<svg><title>{""}</title></svg>`, false},
		{`<svg><title>{/* c */}</title></svg>`, false},
		{`<svg><title>&nbsp;x</title></svg>`, true},
		{`<svg><g><title>Chart</title></g></svg>`, false},
		{`<svg><Title>Chart</Title></svg>`, false},
		{`<svg />`, false},
		{`<svg></svg>`, false},
	}
	for _, c := range cases {
		got := visitTags(t, c.code+";\n", "svg", func(ctx rule.RuleContext, opening *ast.Node) string {
			return fmt.Sprint(HasAccessibleName(opening))
		})
		assertResults(t, got, []string{fmt.Sprint(c.want)})
	}
}
