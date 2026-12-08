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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/module.test.ts
// (master @ 7d097df4): the `getCurrentFileModuleReferences` and `isGlobalShadowed`
// suites. isRequire has no TS helper test; its case is Go-only.
//
// DIVERGENCES:
//   - The TS `collectModuleReferences` returns a Set compared with toEqual; Go
//     compares the sorted []string.
//   - The TS "collects literal module references" case runs with espree (JavaScript,
//     ecmaVersion latest); Go runs it as file.ts (the code is valid TypeScript).
//   - getShadowing runs as file.ts; the TS `ecmaVersion: 'latest'` espree case has the
//     same scopes. `require` and `define` are not declared by any lib, so they are
//     not defined variables.

package sonar

import (
	"fmt"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func collectModuleReferences(t *testing.T, code string) []string {
	t.Helper()
	var references []string
	got := collectTS(t, code, []ast.Kind{ast.KindEndOfFile}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		return strings.Join(GetCurrentFileModuleReferences(ctx), ","), true
	})
	if len(got) != 1 {
		t.Fatalf("expected one end-of-file visit, got %d", len(got))
	}
	if got[0] != "" {
		references = strings.Split(got[0], ",")
	}
	return references
}

func TestGetCurrentFileModuleReferences(t *testing.T) {
	t.Run("collects literal module references throughout a file", func(t *testing.T) {
		imports := collectModuleReferences(t, `
        import value from 'static-import';
        export { value } from 'named-export';
        export * from 'all-export';
        require('standalone-require');
        function load() {
          return import('nested-dynamic').then(module => module.default);
        }
        function useLoader(require) {
          require('shadowed-require');
        }
      `)
		assertResults(t, imports, []string{"all-export", "named-export", "nested-dynamic", "standalone-require", "static-import"})
	})
	t.Run("collects inline type-only import references in TypeScript", func(t *testing.T) {
		imports := collectModuleReferences(t, `
        type Props = import('inline-type-import').ComponentProps<'div'>;
        type Local = import('./local-types').Thing;
      `)
		assertResults(t, imports, []string{"./local-types", "inline-type-import"})
	})
	t.Run("handles AST nodes with very large child arrays", func(t *testing.T) {
		values := strings.Repeat("0,", 199_999) + "0"
		imports := collectModuleReferences(t, fmt.Sprintf("const values = [%s]; require('large-array-import');", values))
		assertResults(t, imports, []string{"large-array-import"})
	})
	// Go-only: the other reference forms of the documented list.
	t.Run("collects every documented form", func(t *testing.T) {
		imports := collectModuleReferences(t, `
        const lodash = require('r-assign');
        const partition = require('r-member').partition;
        const dyn = import('d-assign');
        async function f() { const awaited = await import('d-await'); }
        import eq = require('i-equals');
        export * as ns from 'e-ns';
        export const local = 1;
        require(dynamicName);
        require('too', 'many');
        import('d-' + suffix);
      `)
		assertResults(t, imports, []string{"d-assign", "d-await", "e-ns", "i-equals", "r-assign", "r-member"})
	})
}

func getShadowing(t *testing.T, code string, name string) []string {
	t.Helper()
	return collectTS(t, code, []ast.Kind{ast.KindCallExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if IsIdentifier(Callee(node), name) {
			return fmt.Sprint(isGlobalShadowed(ctx, node, name)), true
		}
		return "", false
	})
}

func TestIsGlobalShadowed(t *testing.T) {
	t.Run("returns false for the global require", func(t *testing.T) {
		assertResults(t, getShadowing(t, "require('lodash');", "require"), []string{"false"})
	})
	t.Run("returns true for a require parameter", func(t *testing.T) {
		assertResults(t, getShadowing(t, "function load(require) { require('lodash'); }", "require"), []string{"true"})
	})
	t.Run("returns false for the global define", func(t *testing.T) {
		assertResults(t, getShadowing(t, "define(['a'], function (a) {});", "define"), []string{"false"})
	})
	t.Run("returns true for a locally declared define", func(t *testing.T) {
		assertResults(t, getShadowing(t, "function define(factory) { return factory; } define(['a'], function (a) {});", "define"), []string{"true"})
	})
}

// Go-only: IsRequire is `require(<one argument>)`.
func TestIsRequire(t *testing.T) {
	got := collectTS(t, `
require('a');
require();
require('a', 'b');
foo('a');
a.require('a');
require(...x);
new Foo('a');
`, []ast.Kind{ast.KindCallExpression}, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		return nodeText(ctx, node) + ": " + fmt.Sprint(IsRequire(node)), true
	})
	assertResults(t, got, []string{
		"require('a'): true",
		"require(): false",
		"require('a', 'b'): false",
		"foo('a'): false",
		"a.require('a'): false",
		"require(...x): true",
	})
}
