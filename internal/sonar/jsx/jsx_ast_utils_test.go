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
// Go translation of the tests of npm `jsx-ast-utils-x` 0.1.0 (tag v0.1.0, commit
// e43e103a31138d7e6c0dcdcdca1ad1e85dfc0057): __tests__/src/elementType.spec.js,
// getProp.spec.js, getPropLiteralValue-babelparser.spec.js and
// getPropValue-babelparser.spec.js, for the symbols ported in jsx_ast_utils.go, plus
// Go-only tests of UnescapeStringLiteralText, ParseInt and the JS value model.
//
// DIVERGENCES:
//   - The upstream tests parse with Babel (`estree` plugin); here the code is parsed by
//     typescript-go and the helpers read typescript-estree-shaped trees. The cases that
//     need Babel-only syntax are not ported: bind expressions (`::this.handleClick`,
//     `foo::bar`), Flow type casts, the "should return undefined when not provided with
//     a JSXAttribute" / "unknown node type" cases (they pass a non-attribute / a
//     hand-built node), the `ignoreCase: false` getProp cases (option not ported),
//     the Flow-parser spec files, and the import.meta case of getPropLiteralValue
//     (kept as a plain member expression test).
//   - The upstream `assert.equal` is loose: `void x` and `typeof x` expect `undefined`
//     in getLiteralPropValue but the extractor returns null (`undefined` becomes
//     `null` there); null is asserted here.
//   - `(bar!)!`, `(bar!.bar)!` and `(bar!.bar.bar!)!` (Babel sets
//     `extra.parenthesized`, typescript-estree does not): the parenthesised forms
//     render without parentheses (`bar!!`, `bar!.bar!`, `bar!.bar.bar!!`).
//   - A function value is the string "function" here (JS gives `'function'` for
//     `typeof` only, the upstream asserts `typeof actual`); an object is its list of own
//     keys (`{bar,baz}`); the Identifier cases for String, Array, Date, Number, Object
//     and Math assert the builtin kind.
//   - JSXEmptyExpression as a prop value ('children' of `<div>{/* c */}</div>`) is not
//     an attribute and is not ported.

package jsx

import (
	"fmt"
	"math"
	"strconv"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// propCase is `extractProp(code)` + the expected repr of getLiteralPropValue and getPropValue.
type propCase struct {
	code string
	want string
}

func fooValues(t *testing.T, cases []propCase, get func(*Attribute) Value) {
	t.Helper()
	lines := make([]string, len(cases))
	for i, c := range cases {
		lines[i] = c.code + ";"
	}
	got := statementElements(t, repeatLines(lines), func(ctx rule.RuleContext, opening *ast.Node) string {
		return repr(get(GetProp(Attributes(opening), "foo")))
	})
	want := make([]string, len(cases))
	for i, c := range cases {
		want[i] = c.want
	}
	if len(got) != len(want) {
		t.Fatalf("got %d results %q, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%s: got %s, want %s", cases[i].code, got[i], want[i])
		}
	}
}

func TestGetLiteralPropValue(t *testing.T) {
	fooValues(t, []propCase{
		{`<div foo />`, `true`},
		{`<div foo="bar" />`, `"bar"`},
		{`<div foo={"bar"} />`, `"bar"`},
		{`<div foo={1} />`, `1`},
		{`<div foo="true" />`, `true`},
		{`<div foo="TrUE" />`, `true`},
		{`<div foo="false" />`, `false`},
		{`<div foo="FaLsE" />`, `false`},
		{`<div foo={null} />`, `"null"`},
		{`<div foo={<bar />} />`, `null`},
		{`<div foo={bar} />`, `null`},
		{`<div foo={undefined} />`, `undefined`},
		{`<div foo={abc?.def} />`, `null`},
		{"<div foo={`bar ${baz}`} />", `"bar {baz}"`},
		{"<div foo={`bar ${undefined}`} />", `"bar undefined"`},
		{"<div foo={noop`bar ${baz}`} />", `"bar {baz}"`},
		{"<div foo={noop`bar ${undefined}`} />", `"bar undefined"`},
		{`<div foo={ () => { return "bar"; }} />`, `null`},
		{`<div foo={ function() { return "bar"; } } />`, `null`},
		{`<div foo={bar && baz} />`, `null`},
		{`<div foo={bar || baz} />`, `null`},
		{`<div foo={bar.baz} />`, `null`},
		{`<div foo={bar()} />`, `null`},
		{`<div foo={-42} />`, `-42`},
		{`<div foo={+42} />`, `42`},
		{`<div foo={!bar} />`, `false`},
		{`<div foo={~bar} />`, `-1`},
		{`<div foo={delete x} />`, `true`},
		{`<div foo={void x} />`, `null`},
		{`<div foo={typeof x} />`, `null`},
		{`<div foo={this} />`, `null`},
		{`<div foo={bar ? baz : bam} />`, `null`},
		{`<div foo={1 == "1"} />`, `null`},
		{`<div foo={ { bar: "baz" } } />`, `null`},
		{`<div foo={new Bar()} />`, `null`},
		{`<div foo={["bar", 42, null]} />`, `["bar",42]`},
		{`<div foo={[]} />`, `[]`},
		{`<div foo={import.meta.env.whyIsThisNotOnProcess} />`, `null`},
		{`<div foo={bar!} />`, `null`},
		{`<div foo={(bar!)!} />`, `null`},
		{`<div foo={bar as any} />`, `null`},
		{`<a foo={this.props.href!}>Download</a>`, `null`},
	}, GetLiteralPropValue)
}

func TestGetLiteralPropValueNaN(t *testing.T) {
	// The upstream asserts Number.isNaN on the result.
	cases := []string{`<div foo={-bar} />`, `<div foo={+bar} />`, `<div foo={++bar} />`, `<div foo={--bar} />`, `<div foo={bar++} />`, `<div foo={bar--} />`}
	for _, c := range cases {
		got := statementElements(t, c+";\n", func(ctx rule.RuleContext, opening *ast.Node) string {
			v := GetLiteralPropValue(GetProp(Attributes(opening), "foo"))
			if v.Type == ValueNumber && math.IsNaN(v.Number) {
				return "NaN"
			}
			return repr(v)
		})
		assertResults(t, got, []string{"NaN"})
	}
}

func TestGetPropValue(t *testing.T) {
	fooValues(t, []propCase{
		{`<div foo />`, `true`},
		{`<div foo="bar" />`, `"bar"`},
		{`<div foo={"bar"} />`, `"bar"`},
		{`<div foo={1} />`, `1`},
		{`<div foo="true" />`, `true`},
		{`<div foo="false" />`, `false`},
		{`<div foo={<bar />} />`, `"<bar />"`},
		{`<div foo={<bar><baz />foo</bar>} />`, `"<bar><baz />foo</bar>"`},
		{`<div foo={<></>} />`, `"<></>"`},
		{`<div foo={<><div />abc</>} />`, `"<><div />abc</>"`},
		{`<div foo={bar} />`, `"bar"`},
		{`<div foo={undefined} />`, `undefined`},
		{`<div foo={String} />`, `function`},
		{`<div foo={Array} />`, `function`},
		{`<div foo={Date} />`, `function`},
		{`<div foo={Infinity} />`, `Infinity`},
		{`<div foo={Math} />`, `object([object Math])`},
		{`<div foo={Number} />`, `function`},
		{`<div foo={Object} />`, `function`},
		{"<div foo={`bar ${baz}`} />", `"bar {baz}"`},
		{"<div foo={`bar ${undefined}`} />", `"bar undefined"`},
		{"<div foo={`bar ${baz()}`} />", `"bar {CallExpression}"`},
		{"<div foo={`bar ${<baz />}`} />", `"bar "`},
		{"<div foo={noop`bar ${baz}`} />", `"bar {baz}"`},
		{"<div foo={noop`bar ${undefined}`} />", `"bar undefined"`},
		{"<div foo={noop`bar ${baz()}`} />", `"bar {CallExpression}"`},
		{"<div foo={noop`bar ${<baz />}`} />", `"bar "`},
		{`<div foo={ () => { return "bar"; }} />`, `function`},
		{`<div foo={ function() { return "bar"; } } />`, `function`},
		{`<div foo={bar && baz} />`, `"baz"`},
		{`<div foo={undefined && undefined} />`, `undefined`},
		{`<div foo={bar || baz} />`, `"bar"`},
		{`<div foo={undefined || baz} />`, `"baz"`},
		{`<div foo={undefined || undefined} />`, `undefined`},
		{`<div foo={bar ?? baz} />`, `"bar"`},
		{`<div foo={undefined ?? baz} />`, `"baz"`},
		{`<div foo={undefined ?? undefined} />`, `undefined`},
		{`<div foo={null ?? undefined} />`, `undefined`},
		{`<div foo={undefined ?? null} />`, `null`},
		{`<div foo={null ?? null} />`, `null`},
		{`<div foo={bar.baz} />`, `"bar.baz"`},
		{`<div foo={bar?.baz} />`, `"bar?.baz"`},
		{`<div foo={bar.baz?.(quux)} />`, `"bar.baz?.(quux)"`},
		{`<div foo={bar()} />`, `"bar()"`},
		{`<div foo={bar.call()} />`, `"bar.call()"`},
		{`<div foo={-42} />`, `-42`},
		{`<div foo={+42} />`, `42`},
		{`<div foo={!bar} />`, `false`},
		{`<div foo={~bar} />`, `-1`},
		{`<div foo={delete x} />`, `true`},
		{`<div foo={void x} />`, `undefined`},
		{`<div foo={typeof x} />`, `undefined`},
		{`<div foo={this} />`, `"this"`},
		{`<div foo={bar ? baz : bam} />`, `"baz"`},
		{`<div foo={undefined ? baz : bam} />`, `"bam"`},
		{`<div foo={(1 > 2) ? baz : bam} />`, `"bam"`},
		{`<div foo={1 == "1"} />`, `true`},
		{`<div foo={1 == bar} />`, `false`},
		{`<div foo={1 != "2"} />`, `true`},
		{`<div foo={1 != "1"} />`, `false`},
		{`<div foo={1 === 1} />`, `true`},
		{`<div foo={1 === "1"} />`, `false`},
		{`<div foo={1 !== "1"} />`, `true`},
		{`<div foo={1 !== 1} />`, `false`},
		{`<div foo={1 < 2} />`, `true`},
		{`<div foo={1 < 0} />`, `false`},
		{`<div foo={1 > 0} />`, `true`},
		{`<div foo={1 > 2} />`, `false`},
		{`<div foo={1 <= 1} />`, `true`},
		{`<div foo={1 <= 0} />`, `false`},
		{`<div foo={1 >= 1} />`, `true`},
		{`<div foo={1 >= 2} />`, `false`},
		{`<div foo={1 << 2} />`, `4`},
		{`<div foo={1 >> 2} />`, `0`},
		{`<div foo={2 >>> 1} />`, `1`},
		{`<div foo={1 + 1} />`, `2`},
		{`<div foo={1 - 1} />`, `0`},
		{`<div foo={10 * 10} />`, `100`},
		{`<div foo={10 / 2} />`, `5`},
		{`<div foo={10 % 3} />`, `1`},
		{`<div foo={10 | 1} />`, `11`},
		{`<div foo={10 ^ 1} />`, `11`},
		{`<div foo={10 & 1} />`, `0`},
		{`<div foo={foo in bar} />`, `false`},
		{`<div foo={{} instanceof Object} />`, `true`},
		{`<div foo={"bar" instanceof Baz} />`, `false`},
		{`<div foo={ { bar: "baz" } } />`, `{bar}`},
		{`<div foo={{bar: "baz", ...{baz: "bar", foo: {...{bar: "meh"}}}}} />`, `{bar,baz,foo}`},
		{`<div foo={{ pathname: manageRoute, state: {...data}}} />`, `{pathname,state}`},
		{`<div foo={new Bar()} />`, `{}`},
		{`<div foo={["bar", 42, , null]} />`, `["bar",42,undefined,null]`},
		{`<div foo={[...this.props.params, bar]} />`, `[undefined,"bar"]`},
		{`<div foo={[]} />`, `[]`},
		{`<div foo={foo = bar} />`, `"foo = bar"`},
		{`<div foo={foo += bar} />`, `"foo += bar"`},
		{`<div foo={bar!} />`, `"bar!"`},
		{`<div foo={(bar!)!} />`, `"bar!!"`},
		{`<div foo={bar as any} />`, `"bar"`},
		{`<div foo={bar!.bar} />`, `"bar!.bar"`},
		{`<div foo={bar()!.bar} />`, `"bar()!.bar"`},
		{`<div foo={bar!.bar!} />`, `"bar!.bar!"`},
		{`<div foo={bar.bar!} />`, `"bar.bar!"`},
		{`<div foo={bar.bar.bar!} />`, `"bar.bar.bar!"`},
		{`<div foo={bar!.bar.bar!} />`, `"bar!.bar.bar!"`},
		{`<div foo={(bar!.bar)!} />`, `"bar!.bar!"`},
		{`<div foo={(bar as Bar).baz!} />`, `"bar.baz!"`},
		{`<div foo={(bar.bar)!} />`, `"bar.bar!"`},
		{`<div foo={(bar!.bar.bar!)!} />`, `"bar!.bar.bar!!"`},
		{`<a foo={this.props.href!}>Download</a>`, `"this.props.href!"`},
		{`<Link foo={data![0].url} />`, `"data![0].url"`},
		{`<img foo={images?.footer as string} />`, `"images?.footer"`},
	}, GetPropValue)
}

func TestGetPropValueNestedFragments(t *testing.T) {
	// getPropValue.spec.js 'supports a prop value containing nested fragments'.
	code := "<Hello\n  role=\"checkbox\"\n  foo={<>\n    <div>Hello</div>\n    <>\n      <div>There</div>\n    </>\n  </>}\n/>;\n"
	got := statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		return GetPropValue(GetProp(Attributes(opening), "foo")).String()
	})
	assertResults(t, got, []string{"<>\n    <div>Hello</div>\n    <>\n      <div>There</div>\n    </>\n  </>"})
}

func TestElementType(t *testing.T) {
	// elementType.spec.js (the argument-validation cases pass non-nodes and are not ported).
	code := repeatLines([]string{
		`<div />;`, `<Slider />;`, `<UX.Slider />;`, `<UX:Slider />;`, `<UX.Slider.Blue.Light />;`,
		`<this.Component />;`, `<>foo</>;`,
		"<Hello\n  role=\"checkbox\"\n  frag={\n    <>\n      <div>Hello</div>\n      <>\n        <div>There</div>\n      </>\n    </>\n  }\n/>;",
	})
	got := collect(t, code, openingKinds, func(ctx rule.RuleContext, opening *ast.Node) (string, bool) {
		if ElementOf(opening).Parent.Kind != ast.KindExpressionStatement {
			return "", false
		}
		return ElementType(opening), true
	})
	// `<>foo</>` is a JsxFragment, not an opening element, so it has no result here:
	// the JS elementType('<>') case concerns JSXOpeningFragment, which no SonarJS
	// helper passes.
	assertResults(t, got, []string{"div", "Slider", "UX.Slider", "UX:Slider", "UX.Slider.Blue.Light", "this.Component", "Hello"})
}

func TestGetProp(t *testing.T) {
	// getProp.spec.js (case-sensitive cases not ported: option not ported).
	cases := []struct{ code, prop, want string }{
		{`<div />`, "id", "none"},
		{`<div id="foo" />`, "id", "id"},
		{`<div {...{ id: "foo" }} />`, "ID", "id=literal:foo"},
		{`<div {...{ id }} />`, "id", "id=expression:id"},
		{`<div {...{ key }} />`, "key", "none"},
		{`<div {...props} />`, "id", "none"},
		{`<div {...{ ...props }} />`, "id", "none"},
		{`<div ID="foo" />`, "id", "ID"},
		{`<div {...{ id: "foo" }} />`, "id", "id=literal:foo"},
		{`<div {...{ 'id': "foo" }} />`, "id", "none"},
		{`<div {...{ [id]: "foo" }} />`, "id", "id=literal:foo"},
		{`<div {...{ id() {} }} />`, "id", "id=expression:id() {}"},
		{`<div a="1" {...{ id: 5 }} id="x" />`, "id", "id=literal:5"},
		{`<div aria-hidden />`, "aria-hidden", "aria-hidden=null"},
		{`<div xlink:href="x" />`, "xlink:href", "xlink:href"},
		{`<div a={<b />} />`, "a", "a=expression:<b />"},
		{`<div a=<b /> />`, "a", "a=element"},
	}
	for _, c := range cases {
		got := statementElements(t, c.code+";\n", func(ctx rule.RuleContext, opening *ast.Node) string {
			attr := GetProp(Attributes(opening), c.prop)
			if attr == nil {
				return "none"
			}
			name := ""
			if attr.Node.Kind == ast.KindJsxAttribute {
				name = PropName(attr.Node)
			} else {
				name = propertyKeyIdentifier(attr.Node).Text()
			}
			switch attr.Value.Kind {
			case AttributeValueNull:
				if c.want == name+"=null" {
					return c.want
				}
				return name
			case AttributeValueLiteral:
				if attr.Node.Kind == ast.KindJsxAttribute {
					return name
				}
				return name + "=literal:" + literalValue(attr.Value.Node).String()
			case AttributeValueExpression:
				return name + "=expression:" + nodeText(ctx, attr.Value.Node)
			}
			return name + "=element"
		})
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s: got %q, want %q", c.code, got, c.want)
		}
	}
}

func TestUnescapeStringLiteralText(t *testing.T) {
	// Go-only (typescript-estree has no unit test for the helper in isolation).
	cases := map[string]string{
		"a &amp; b":         "a & b",
		"&lt;&gt;&quot;":    "<>\"",
		"&#65;&#x42;&#X43;": "AB&#X43;",
		"&nbsp;":            " ",
		"&unknown;":         "&unknown;",
		"&#1114112;":        "&#1114112;",
		"&#99999999999999;": "&#99999999999999;",
		"&amp":              "&amp",
		"&amp;amp;":         "&amp;",
		"no entity":         "no entity",
		"&euro;&hearts;":    "€♥",
		"&#0;":              "\x00",
		"&constructor;":     "&constructor;",
	}
	for in, want := range cases {
		if got := UnescapeStringLiteralText(in); got != want {
			t.Errorf("UnescapeStringLiteralText(%q) = %q, want %q", in, got, want)
		}
	}
	if len(xhtmlEntities) != 253 {
		t.Errorf("entity table has %d entries, want 253", len(xhtmlEntities))
	}
}

func TestJsxAttributeStringEntitiesAreDecoded(t *testing.T) {
	// typescript-estree decodes entities in a JSX attribute string, not in {"..."}.
	code := repeatLines([]string{
		`<div foo="a &amp; b" />;`,
		`<div foo={"a &amp; b"} />;`,
		`<div foo='&#x41;&lt;' />;`,
		`<div {...{ foo: "&amp;" }} />;`,
	})
	got := statementElements(t, code, func(ctx rule.RuleContext, opening *ast.Node) string {
		return repr(GetLiteralPropValue(GetProp(Attributes(opening), "foo")))
	})
	assertResults(t, got, []string{`"a & b"`, `"a &amp; b"`, `"A<"`, `"&amp;"`})
}

func TestParseInt(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"2", "2"}, {" 3", "3"}, {"4abc", "4"}, {"abc", "NaN"}, {"", "NaN"}, {"-5", "-5"}, {"+6", "6"},
		{"0x10", "16"}, {"0XfF", "255"}, {"0x", "NaN"}, {"1.9", "1"}, {"1e3", "1"}, {"null", "NaN"}, {"true", "NaN"},
		{" 7", "7"}, {"99999999999999999999", "100000000000000000000"}, {"-0", "0"}, {"undefined", "NaN"},
	}
	for _, c := range cases {
		got := ParseInt(c.in)
		s := "NaN"
		if !math.IsNaN(got) {
			s = numberValue(got).String()
		}
		if s != c.want {
			t.Errorf("ParseInt(%q) = %s, want %s", c.in, s, c.want)
		}
	}
}

func TestValueModel(t *testing.T) {
	// Go-only: JS String() / Boolean() / equality of the value model.
	strs := map[string]Value{
		"undefined": undefinedValue, "null": nullValue, "true": boolValue(true), "NaN": numberValue(math.NaN()),
		"-0": numberValue(math.Copysign(0, -1)), "1e+21": numberValue(1e21), "1,2": arrayValue([]Value{numberValue(1), numberValue(2)}),
		",a,": arrayValue([]Value{nullValue, stringValue("a"), undefinedValue}), "": arrayValue(nil),
		"[object Object]": {Type: ValueObject}, "function": {Type: ValueFunction},
	}
	for want, v := range strs {
		got := v.String()
		if want == "-0" {
			want = "0"
		}
		if got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
	truthy := []struct {
		v    Value
		want bool
	}{
		{undefinedValue, false}, {nullValue, false}, {stringValue(""), false}, {stringValue("false"), true},
		{numberValue(0), false}, {numberValue(math.NaN()), false}, {numberValue(-1), true}, {arrayValue(nil), true},
		{Value{Type: ValueObject}, true},
	}
	for _, c := range truthy {
		if c.v.Truthy() != c.want {
			t.Errorf("Truthy(%s) = %v", repr(c.v), !c.want)
		}
	}
	if !looseEquals(numberValue(1), stringValue("1")) || looseEquals(nullValue, numberValue(0)) || !looseEquals(nullValue, undefinedValue) ||
		!looseEquals(arrayValue([]Value{numberValue(1)}), numberValue(1)) || strictEquals(numberValue(1), stringValue("1")) {
		t.Error("equality semantics")
	}
	if got := numberValue(toNumber(stringValue(" 12 "))).String(); got != "12" {
		t.Errorf("ToNumber(' 12 ') = %s", got)
	}
	if got := toInt32(4294967297); got != 1 {
		t.Errorf("toInt32(2^32+1) = %d", got)
	}
	if got := strconv.Itoa(int(toInt32(-1.5))); got != "-1" {
		t.Errorf("toInt32(-1.5) = %s", got)
	}
}

func TestReviewFixes(t *testing.T) {
	// Go-only: fix round 1 (method/accessor values, TSInstantiationExpression,
	// `a?.b!`, builtin object identity).
	fooValues(t, []propCase{
		{`<div {...{ foo() {} }} />`, `function`},
		{`<div {...{ get foo() { return 1; } }} />`, `function`},
		{`<div foo={a && b<string>} />`, `"b"`},
		{`<div foo={a?.b!} />`, `"a?.b"`},
		{`<div foo={a?.b!!} />`, `"a?.b"`},
		{`<div foo={Math === Math} />`, `true`},
		{`<div foo={Math === Object} />`, `false`},
		{`<div foo={Math == {}} />`, `false`},
	}, GetPropValue)
	if !GetPropValueTruthyForSpreadMethod(t) {
		t.Error("method in spread is not truthy")
	}
}

func GetPropValueTruthyForSpreadMethod(t *testing.T) bool {
	got := statementElements(t, "<div {...{ foo() {} }} />;\n", func(ctx rule.RuleContext, opening *ast.Node) string {
		return fmt.Sprint(GetPropValue(GetProp(Attributes(opening), "foo")).Truthy())
	})
	return len(got) == 1 && got[0] == "true"
}
