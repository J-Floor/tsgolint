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
// Go-only tests: SonarJS has no TS helper test for isTypeAlias (rules/helpers/type.ts;
// the only caller is rules/S6564), findFirstMatchingAncestor / ancestorsChain
// (ancestor.ts), collectionConstructor / writingMethods (collection.ts) or the
// numbers.ts functions (the S1244 rule test covers them through the rule).
//
// DIVERGENCES:
//   - isTypeAlias: shadowing by a type parameter is detected by walking the reference's
//     ancestors (see type.go), not through scopes; function, class and mapped-type
//     parameters are asserted. `infer X` shadowing in the true branch of a
//     conditional type is not detected and not asserted.

package sonar

import (
	"fmt"
	"slices"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func TestIsTypeAlias(t *testing.T) {
	code := `
import type { Imported } from 'x';
type Alias = string;
interface Iface {}
type Generic<T> = T;
class Klass {}
const v1: Alias = '';
const v2: Iface = {};
const v3: Generic<string> = '';
const v4: Missing = 1;
const v5: Imported = 1;
const v6: ns.Alias = '';
const v7: Klass = new Klass();
function f() { type Local = number; const v8: Local = 1; }
const v9: Alias[] = [];
function g<Alias>(x: Alias) {}
class C<Alias> { m(y: Alias) {} }
type M = { [Alias in string]: Alias };
`
	got := collectTS(t, code, []ast.Kind{ast.KindTypeReference}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if node.Parent.Kind == ast.KindTypeAliasDeclaration {
			return "", false
		}
		return nodeText(ctx, node) + ": " + fmt.Sprint(IsTypeAlias(ctx, node)), true
	})
	assertResults(t, got, []string{
		"Alias: true",
		"Iface: false",
		"Generic<string>: false",
		"Missing: false",
		"Imported: false",
		"ns.Alias: false",
		"Klass: false",
		"Local: true",
		"Alias: true",
		"Alias: false",
		"Alias: false",
		"Alias: false",
	})
}

func TestAncestorsChain(t *testing.T) {
	code := `function f() { const a = [1]; }`
	got := collectTS(t, code, []ast.Kind{ast.KindNumericLiteral}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		kinds := func(chain []*ast.Node) string {
			s := ""
			for _, n := range chain {
				s += n.Kind.String() + ";"
			}
			return s
		}
		matched := FindFirstMatchingAncestor(node, func(a *ast.Node) bool { return a.Kind == ast.KindFunctionDeclaration })
		none := FindFirstMatchingAncestor(node, func(a *ast.Node) bool { return a.Kind == ast.KindClassDeclaration })
		local := FindFirstMatchingLocalAncestor(node, func(a *ast.Node) bool { return a.Kind == ast.KindSourceFile })
		return kinds(AncestorsChain(node)) + "|" + kinds(AncestorsChain(node, ast.KindVariableStatement, ast.KindBlock)) + "|" +
			nodeText(ctx, matched) + "|" + fmt.Sprint(none == nil) + "|" + fmt.Sprint(local == nil), true
	})
	assertResults(t, got, []string{
		"KindArrayLiteralExpression;KindVariableDeclaration;KindVariableDeclarationList;KindVariableStatement;KindBlock;KindFunctionDeclaration;KindSourceFile;" +
			"|KindArrayLiteralExpression;KindVariableDeclaration;KindVariableDeclarationList;KindVariableStatement;" +
			"|function f() { const a = [1]; }|true|true",
	})
}

func TestCollectionLists(t *testing.T) {
	if !slices.Equal(CollectionConstructor, []string{"Array", "Map", "Set", "WeakSet", "WeakMap"}) {
		t.Errorf("CollectionConstructor = %q", CollectionConstructor)
	}
	want := []string{"copyWithin", "fill", "pop", "push", "reverse", "set", "shift", "sort", "splice", "unshift", "add", "clear", "delete"}
	if !slices.Equal(WritingMethods, want) {
		t.Errorf("WritingMethods = %q", WritingMethods)
	}
}

func TestIsExactlyRepresentableAsBinaryFraction(t *testing.T) {
	for raw, want := range map[string]bool{
		"0.5":         true,
		"0.25":        true,
		"0.125":       true,
		"0.75":        true,
		"1.5":         true,
		"2.0":         true,
		"1":           true,
		"0":           true,
		"0.0":         true,
		"100":         true,
		".5":          true,
		"5.":          true,
		"0.1":         false,
		"0.2":         false,
		"0.3":         false,
		"1.1":         false,
		"0.15":        false,
		"1e3":         true,
		"1e+3":        true,
		"5e-1":        true,
		"1e-1":        false,
		"25e-2":       true,
		"125e-3":      true,
		"1.25e1":      true,
		"1.5e-1":      false,
		"":            false,
		".":           false,
		"e5":          false,
		"1E3":         false,
		"0x10":        false,
		"1_0":         false,
		"1e":          false,
		"abc":         false,
		"1e-99999999": false,
		"1e99999999":  true,
		"00.50":       true,
		"1e-0":        true,
		"0e-5":        true,
	} {
		if got := IsExactlyRepresentableAsBinaryFraction(raw); got != want {
			t.Errorf("IsExactlyRepresentableAsBinaryFraction(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestIsExactlyRepresentableIntegerDivision(t *testing.T) {
	for _, c := range []struct {
		left, right float64
		want        bool
	}{
		{1, 2, true},
		{1, 4, true},
		{3, 8, true},
		{1, 3, false},
		{1, 10, false},
		{6, 3, true},
		{6, 4, true},
		{6, 5, false},
		{5, 10, true},
		{-1, 2, true},
		{1, -4, true},
		{-1, -3, false},
		{0, 3, true},
		{3, 0, false},
		{0, 0, false},
		{1.5, 2, false},
		{1, 2.5, false},
		{9007199254740991, 2, true},
		{9007199254740992, 2, false},
		{1, 9007199254740991, false},
	} {
		if got := IsExactlyRepresentableIntegerDivision(c.left, c.right); got != c.want {
			t.Errorf("IsExactlyRepresentableIntegerDivision(%v, %v) = %v, want %v", c.left, c.right, got, c.want)
		}
	}
}
