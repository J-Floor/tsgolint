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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/ast.test.ts
// (master @ 7d097df4): the `getReturnedExpression` and `getProperty` suites, and
// fixtures/normalObject.js, objectWithSpread.js, objectWithMutualSpread.js.
// The other helpers of this change (getPropertyWithValue, getProgramStatements,
// isElementWrite, isReferenceTo, isRequireModule, isNumberLiteral, isUndefined,
// isOnEnclosingTemplateDelimiterLine, cookTemplateLiteral,
// getStaticExpressionValue) have no TS helper test; their cases below are Go-only.
//
// DIVERGENCES:
//   - The `getProperty` fixtures are inlined as repro.js. The TS selector
//     `ExpressionStatement ObjectExpression` is an ancestor test in the listener.
//   - The verifier's `property.value.type == 'Literal'` is IsLiteral(PropertyValue(p)),
//     `toBeNull` is (nil, true) and `toBeUndefined` is (nil, false).
//   - `parser.parse('declare function factory(): void;')` is a rule_tester case; the
//     TSDeclareFunction is a bodiless FunctionDeclaration.

package sonar

import (
	"fmt"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func hasExpressionStatementAncestor(node *ast.Node) bool {
	return FindFirstMatchingAncestor(node, func(a *ast.Node) bool { return a.Kind == ast.KindExpressionStatement }) != nil
}

func getPropertyResult(ctx rule.RuleContext, node *ast.Node, key string) string {
	property, found := GetProperty(ctx, node, key)
	switch {
	case property != nil:
		return fmt.Sprintf("literal=%v", IsLiteral(PropertyValue(property)))
	case found:
		return "null"
	}
	return "undefined"
}

func TestGetProperty(t *testing.T) {
	for _, c := range []struct {
		name, code, key, want string
	}{
		{"should read property of simple object", `const items = [{ foo: true, bar: false }];
items.forEach(item => {
  item = {
    foo: false,
    bar: true,
  };
});
`, "foo", "literal=true"},
		{"should return null if key not found in simple object", `const items = [{ foo: true, bar: false }];
items.forEach(item => {
  item = {
    foo: false,
    bar: true,
  };
});
`, "baz", "null"},
		{"should read property of object with a recursive spread operator", `const items = [{ foo: true, bar: false }];
items.forEach(item => {
  item = {
    ...item,
    bar: true,
  };
});
`, "bar", "literal=true"},
		{"should read undefined of object with a recursive spread operator if key not found", `const items = [{ foo: true, bar: false }];
items.forEach(item => {
  item = {
    ...item,
    bar: true,
  };
});
`, "baz", "undefined"},
		{"should return undefined for objects whose spread operators reference each other", `// ` + "`a`" + ` and ` + "`b`" + ` spread each other, so neither object is an ancestor of the other and the
// ancestor-based recursion check cannot see the cycle: only the path-based guard stops
// ` + "`getProperty`" + ` from recursing until the stack overflows.
const a = { ...b };
const b = { ...a };
let probe;
probe = { ...a };
`, "baz", "undefined"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := collect(t, c.code, javaScriptFileName, javaScriptTSConfig, []ast.Kind{ast.KindObjectLiteralExpression},
				func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
					if !hasExpressionStatementAncestor(node) {
						return "", false
					}
					return getPropertyResult(ctx, node, c.key), true
				})
			assertResults(t, got, []string{c.want})
		})
	}
}

// Go-only: Property forms, computed keys (not checked by the TS code), a parenthesised
// object and a non-object expression.
func TestGetPropertyForms(t *testing.T) {
	code := `
const o1 = { a, "b": 1, c() {}, get d() { return 1; }, set e(v) {} };
const o2 = { [f]: 1, ['g']: 2, 7: 3 };
const o3 = { ...{ h: 1 }, i: 2 };
const o4 = { ...unknownSpread };
`
	keys := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "7", "zzz"}
	got := collectTS(t, code, []ast.Kind{ast.KindObjectLiteralExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if node.Parent.Kind == ast.KindSpreadAssignment {
			return "", false
		}
		s := ""
		for _, key := range keys {
			s += key + ":" + getPropertyResult(ctx, node, key) + ";"
		}
		return s, true
	})
	assertResults(t, got, []string{
		"a:literal=false;b:literal=true;c:literal=false;d:literal=false;e:literal=false;f:null;g:null;h:null;i:null;7:null;zzz:null;",
		"a:null;b:null;c:null;d:null;e:null;f:literal=true;g:literal=true;h:null;i:null;7:null;zzz:null;",
		"a:null;b:null;c:null;d:null;e:null;f:null;g:null;h:literal=true;i:literal=true;7:null;zzz:null;",
		"a:undefined;b:undefined;c:undefined;d:undefined;e:undefined;f:undefined;g:undefined;h:undefined;i:undefined;7:undefined;zzz:undefined;",
	})
}

// Go-only: GetProperty on something that is not an object expression is TS null.
func TestGetPropertyNotAnObject(t *testing.T) {
	got := collectTS(t, `foo(1, [2], ({ a: 1 }));
let x: number, y: number; ({ x, y } = { x: 1, y: 2 });
`, []ast.Kind{ast.KindCallExpression, ast.KindObjectLiteralExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if node.Kind == ast.KindCallExpression {
			return "call:" + getPropertyResult(ctx, node, "a") + "," + getPropertyResult(ctx, node.Arguments()[2], "a"), true
		}
		if IsDestructuringPattern(node) {
			return "pattern:" + getPropertyResult(ctx, node, "x"), true
		}
		return "", false
	})
	assertResults(t, got, []string{"call:null,literal=true", "pattern:null"})
}

func TestGetPropertyWithValue(t *testing.T) {
	code := `
const secure = false;
const base = { str: "yes", num: 42, t: true, n: null, ref: secure, shorthand: secure };
const withSecure = { secure };
`
	got := collectTS(t, code, []ast.Kind{ast.KindObjectLiteralExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		check := func(name string, key string, value any) string {
			return fmt.Sprintf("%s=%v;", name, GetPropertyWithValue(ctx, node, key, value) != nil)
		}
		if node.Parent.Kind != ast.KindVariableDeclaration || node.Parent.Name().Text() != "base" {
			return check("secure", "secure", false), true
		}
		return check("str", "str", "yes") + check("strBad", "str", "no") + check("strNum", "str", 42) +
			check("num", "num", 42) + check("numF", "num", 42.0) + check("numBad", "num", 41) +
			check("t", "t", true) + check("tBad", "t", false) + check("n", "n", nil) + check("nBad", "str", nil) +
			check("ref", "ref", false) + check("missing", "missing", "x"), true
	})
	assertResults(t, got, []string{
		"str=true;strBad=false;strNum=false;num=true;numF=true;numBad=false;t=true;tBad=false;n=true;nBad=false;ref=true;missing=false;",
		"secure=true;",
	})
}

func TestGetReturnedExpression(t *testing.T) {
	// TS: handles TypeScript declarations without a body.
	got := collectTS(t, `declare function factory(): void;`, []ast.Kind{ast.KindFunctionDeclaration},
		func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
			return nodeText(ctx, GetReturnedExpression(node)), true
		})
	assertResults(t, got, []string{"<nil>"})

	// Go-only cases.
	got = collectTS(t, `
function a() { return 1; }
const b = () => 2;
const c = () => { return (3); };
function d() { return; }
function e() { foo(); return 1; }
function f() {}
const g = { m() { return 4; } };
class K { abstract_?: number; x(): void; x() { return 5; } }
`, []ast.Kind{ast.KindFunctionDeclaration, ast.KindArrowFunction, ast.KindMethodDeclaration},
		func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
			return nodeText(ctx, GetReturnedExpression(node)), true
		})
	assertResults(t, got, []string{"1", "2", "3", "<nil>", "<nil>", "<nil>", "4", "<nil>", "5"})
}

func TestGetProgramStatements(t *testing.T) {
	code := `import a from "a";
import b = require("b");
export import c = a.c;
export { a };
export * from "x";
export default 1;
export const e1 = 1;
export function e2() {}
export class E3 {}
export type E4 = 1;
export declare namespace E5 {}
const kept1 = 1;
function kept2() {}
export = kept1;
export as namespace Foo;
`
	got := collectTS(t, code, []ast.Kind{ast.KindNamespaceExportDeclaration}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		s := ""
		for _, statement := range GetProgramStatements(ctx.SourceFile) {
			s += statement.Kind.String() + ";"
		}
		return s, true
	})
	assertResults(t, got, []string{"KindImportEqualsDeclaration;KindVariableStatement;KindFunctionDeclaration;KindExportAssignment;KindNamespaceExportDeclaration;"})
}

func TestIsElementWriteAndIsReferenceTo(t *testing.T) {
	code := `
const arr = [1];
arr[1] = 42;
arr[1] += 42;
arr.prop = 3;
arr.a.b = 3;
(arr[0]) = 1;
other[0] = 1;
arr = [];
arr;
foo(arr[0]);
`
	got := collectTS(t, code, []ast.Kind{ast.KindExpressionStatement}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		scope := GetScope(ctx, node)
		variable := scope.FindVariable("arr")
		var identifier *ast.Node
		// the reference `arr` of the statement, if any
		for _, ref := range variable.References {
			if ref.Identifier.Pos() >= node.Pos() && ref.Identifier.End() <= node.End() {
				identifier = ref.Identifier
				break
			}
		}
		if node.Kind != ast.KindExpressionStatement || identifier == nil {
			return "", false
		}
		ref := variable.References[0]
		for _, r := range variable.References {
			if r.Identifier == identifier {
				ref = r
			}
		}
		return fmt.Sprintf("%s -> %v/%v/%v", nodeText(ctx, node), IsElementWrite(node, ref, true), IsElementWrite(node, ref, false), IsReferenceTo(ref, identifier)), true
	})
	assertResults(t, got, []string{
		"arr[1] = 42; -> true/true/true",
		"arr[1] += 42; -> true/true/true",
		"arr.prop = 3; -> true/true/true",
		"arr.a.b = 3; -> true/false/true",
		"(arr[0]) = 1; -> true/true/true",
		"arr = []; -> false/false/true",
		"arr; -> false/false/true",
		"foo(arr[0]); -> false/false/true",
	})
}

func TestLiteralPredicates(t *testing.T) {
	code := `
require("lodash");
require("a", "b");
require(1);
require(null);
require(true);
require(0x10);
require(10n);
require(` + "`lodash`" + `);
require(x);
foo("lodash");
undefined;
x;
7;
"7";
7n;
`
	got := collectTS(t, code, []ast.Kind{ast.KindCallExpression, ast.KindExpressionStatement}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if node.Kind == ast.KindCallExpression {
			return nodeText(ctx, node) + ": " + fmt.Sprint(IsRequireModule(node, "lodash", "1", "null", "true", "16", "10")), true
		}
		e := node.Expression()
		if e.Kind == ast.KindCallExpression {
			return "", false
		}
		return nodeText(ctx, e) + ": undefined=" + fmt.Sprint(IsUndefined(e)) + " number=" + fmt.Sprint(IsNumberLiteral(e)), true
	})
	assertResults(t, got, []string{
		`require("lodash"): true`,
		`require("a", "b"): false`,
		`require(1): true`,
		`require(null): true`,
		`require(true): true`,
		`require(0x10): true`,
		`require(10n): true`,
		"require(`lodash`): false",
		`require(x): false`,
		`foo("lodash"): false`,
		"undefined: undefined=true number=false",
		"x: undefined=false number=false",
		"7: undefined=false number=true",
		`"7": undefined=false number=false`,
		"7n: undefined=false number=false",
	})
}

func TestStaticExpressionValue(t *testing.T) {
	code := `
const v = [
  "str", 7, 0x10, 1.50, 1e21, 10n, 0x1Fn, true, null, /re/g,
  ` + "`plain`" + `, ` + "`a${b}c`" + `, x, f(), (8),
];
const tagged = tag` + "`bad\\u{`" + `;
`
	got := collectTS(t, code, []ast.Kind{ast.KindArrayLiteralExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		s := ""
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			value, ok := GetStaticExpressionValue(element)
			s += fmt.Sprintf("[%v %q];", ok, value)
		}
		return s, true
	})
	assertResults(t, got, []string{
		`[true "str"];[true "7"];[true "16"];[true "1.5"];[true "1e+21"];[true "10"];[true "31"];[true ""];[true ""];[true ""];[true "plain"];[false ""];[false ""];[false ""];[true "8"];`,
	})
	got = collectTS(t, code, []ast.Kind{ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		value, ok := CookTemplateLiteral(node)
		return fmt.Sprintf("%v %q", ok, value), true
	})
	assertResults(t, got, []string{`true "plain"`, `false ""`, `false ""`})
}

func TestIsOnEnclosingTemplateDelimiterLine(t *testing.T) {
	code := "const a = `x ${one} y\n" +
		"  ${two}\n" +
		"  ${\n" +
		"    three\n" +
		"  } z ${four}`;\n" +
		"const outside = five;\n"
	got := collectTS(t, code, []ast.Kind{ast.KindIdentifier}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		name := node.Text()
		switch name {
		case "one", "two", "three", "four", "five":
			return name + "=" + fmt.Sprint(IsOnEnclosingTemplateDelimiterLine(node)), true
		}
		return "", false
	})
	assertResults(t, got, []string{"one=true", "two=false", "three=false", "four=true", "five=false"})
}
