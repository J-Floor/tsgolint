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
// Go-only tests for testing_library.go: SonarJS has no helper unit test for
// rules/helpers/testing-library.ts (master @ 7d097df4); its behaviour is covered there
// only through the S9027 and S9153 rule tests.
//
// DIVERGENCES:
//   - Every case runs as a rule_tester "valid" case with a throw-away rule; the
//     expectations are checked after the run (same technique as sonar/helpers_test.go).

package testinglibrary

import (
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// bindingResults runs IsDirectTestingLibraryBinding on the callee of every call
// expression, in source order.
func bindingResults(t *testing.T, code, importedName string, options DirectTestingLibraryBindingOptions) []bool {
	t.Helper()
	var results []bool
	r := rule.Rule{
		Name: "testing-library-helper-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			return rule.RuleListeners{
				ast.KindCallExpression: func(node *ast.Node) {
					results = append(results, IsDirectTestingLibraryBinding(ctx, sonar.Callee(node), importedName, options))
				},
			}
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &r,
			[]rule_tester.ValidTestCase{{Code: code}}, nil)
	})
	return results
}

func importsResult(t *testing.T, code string) bool {
	t.Helper()
	var results []bool
	r := rule.Rule{
		Name: "testing-library-helper-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			return rule.RuleListeners{
				ast.KindEndOfFile: func(_ *ast.Node) {
					results = append(results, ImportsTestingLibrary(ctx))
				},
			}
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &r,
			[]rule_tester.ValidTestCase{{Code: code}}, nil)
	})
	if len(results) != 1 {
		t.Fatalf("expected one end-of-file visit, got %d", len(results))
	}
	return results[0]
}

func expectBools(t *testing.T, got, want []bool) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("call %d: got %v, want %v (all: %v)", i, got[i], want[i], got)
		}
	}
}

func TestTestingLibraryModules(t *testing.T) {
	want := []string{"@testing-library/dom", "@testing-library/react", "@testing-library/vue", "@testing-library/angular", "@testing-library/svelte"}
	if len(TestingLibraryModules) != len(want) {
		t.Fatalf("got %v", TestingLibraryModules)
	}
	for i := range want {
		if TestingLibraryModules[i] != want[i] {
			t.Errorf("module %d: got %q, want %q", i, TestingLibraryModules[i], want[i])
		}
	}
}

func TestIsDirectTestingLibraryBindingNamed(t *testing.T) {
	strict := DirectTestingLibraryBindingOptions{}
	subpath := DirectTestingLibraryBindingOptions{AllowSubpathImport: true}
	t.Run("named import from each module", func(t *testing.T) {
		for _, module := range TestingLibraryModules {
			expectBools(t, bindingResults(t, "import { screen } from '"+module+"';\nscreen();", "screen", strict), []bool{true})
		}
	})
	t.Run("aliased import uses the imported name", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import { screen as s } from '@testing-library/react';\ns();", "screen", strict), []bool{true})
		expectBools(t, bindingResults(t, "import { screen as s } from '@testing-library/react';\ns();", "other", strict), []bool{false})
		expectBools(t, bindingResults(t, "import { other as screen } from '@testing-library/react';\nscreen();", "screen", strict), []bool{false})
	})
	t.Run("other module, relative module and prefix lookalike", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import { screen } from 'other';\nscreen();", "screen", subpath), []bool{false})
		expectBools(t, bindingResults(t, "import { screen } from './x';\nscreen();", "screen", subpath), []bool{false})
		expectBools(t, bindingResults(t, "import { screen } from '@testing-library/reactive';\nscreen();", "screen", subpath), []bool{false})
	})
	t.Run("subpath imports need AllowSubpathImport", func(t *testing.T) {
		code := "import { screen } from '@testing-library/dom/dist/screen';\nscreen();"
		expectBools(t, bindingResults(t, code, "screen", strict), []bool{false})
		expectBools(t, bindingResults(t, code, "screen", subpath), []bool{true})
	})
	t.Run("default and namespace imports and require are not named imports", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import screen from '@testing-library/react';\nscreen();", "screen", subpath), []bool{false})
		expectBools(t, bindingResults(t, "import * as screen from '@testing-library/react';\nscreen();", "screen", subpath), []bool{false})
		expectBools(t, bindingResults(t, "const { screen } = require('@testing-library/react');\nscreen();", "screen", subpath), []bool{false, false})
	})
	t.Run("unresolved, shadowed and redeclared names", func(t *testing.T) {
		expectBools(t, bindingResults(t, "screen();", "screen", subpath), []bool{false})
		expectBools(t, bindingResults(t, "import { screen } from '@testing-library/react';\nfunction f(screen) { screen(); }\nscreen();", "screen", subpath), []bool{false, true})
		expectBools(t, bindingResults(t, "import { screen } from '@testing-library/react';\nvar screen;\nscreen();", "screen", subpath), []bool{false})
	})
	t.Run("parenthesised callee is unwrapped", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import { screen } from '@testing-library/react';\n(screen)();", "screen", strict), []bool{true})
	})
	t.Run("type-only named import is still an import binding", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import { type screen } from '@testing-library/react';\nscreen();", "screen", strict), []bool{true})
	})
}

func TestIsDirectTestingLibraryBindingNamespace(t *testing.T) {
	strict := DirectTestingLibraryBindingOptions{}
	ns := DirectTestingLibraryBindingOptions{AllowNamespaceImport: true}
	nsSubpath := DirectTestingLibraryBindingOptions{AllowNamespaceImport: true, AllowSubpathImport: true}
	imp := "import * as tl from '@testing-library/react';\n"
	t.Run("namespace member requires AllowNamespaceImport", func(t *testing.T) {
		expectBools(t, bindingResults(t, imp+"tl.screen();", "screen", strict), []bool{false})
		expectBools(t, bindingResults(t, imp+"tl.screen();", "screen", ns), []bool{true})
	})
	t.Run("member name must match", func(t *testing.T) {
		expectBools(t, bindingResults(t, imp+"tl.other();", "screen", ns), []bool{false})
	})
	t.Run("computed, parenthesised-chain and deeper members do not match", func(t *testing.T) {
		expectBools(t, bindingResults(t, imp+"tl['screen']();", "screen", ns), []bool{false})
		// `tl?.screen()` is a ChainExpression around the call; its callee is still a MemberExpression.
		expectBools(t, bindingResults(t, imp+"tl?.screen();", "screen", ns), []bool{true})
		// `(tl?.screen)()` has a ChainExpression callee.
		expectBools(t, bindingResults(t, imp+"(tl?.screen)();", "screen", ns), []bool{false})
		expectBools(t, bindingResults(t, imp+"tl.a.screen();", "screen", ns), []bool{false})
		expectBools(t, bindingResults(t, imp+"(tl).screen();", "screen", ns), []bool{true})
	})
	t.Run("namespace from another module or a subpath", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import * as tl from 'other';\ntl.screen();", "screen", ns), []bool{false})
		code := "import * as tl from '@testing-library/react/pure';\ntl.screen();"
		expectBools(t, bindingResults(t, code, "screen", ns), []bool{false})
		expectBools(t, bindingResults(t, code, "screen", nsSubpath), []bool{true})
	})
	t.Run("default or named import as receiver does not match", func(t *testing.T) {
		expectBools(t, bindingResults(t, "import tl from '@testing-library/react';\ntl.screen();", "screen", ns), []bool{false})
		expectBools(t, bindingResults(t, "import { tl } from '@testing-library/react';\ntl.screen();", "screen", ns), []bool{false})
	})
	t.Run("non-identifier receiver does not match", func(t *testing.T) {
		expectBools(t, bindingResults(t, imp+"this.screen();", "screen", ns), []bool{false})
		expectBools(t, bindingResults(t, imp+"f().screen();", "screen", ns), []bool{false, false})
	})
	t.Run("shadowed namespace does not match", func(t *testing.T) {
		expectBools(t, bindingResults(t, imp+"function f(tl) { tl.screen(); }\ntl.screen();", "screen", ns), []bool{false, true})
	})
}

func TestImportsTestingLibrary(t *testing.T) {
	cases := []struct {
		name string
		code string
		want bool
	}{
		{"static import", "import { screen } from '@testing-library/react';", true},
		{"subpath import", "import 'x'; import { a } from '@testing-library/dom/dist/x';", true},
		{"require call", "const tl = require('@testing-library/vue');", true},
		{"awaited dynamic import initialiser", "async function f() { const m = await import('@testing-library/svelte'); }", true},
		{"require initialiser", "const x = require('@testing-library/react');", true},
		{"bare require call", "require('@testing-library/react');", false},
		{"bare dynamic import", "import('@testing-library/svelte');", false},
		{"re-export", "export * from '@testing-library/angular';", false},
		{"unrelated modules", "import a from 'react'; import b from '@testing-library/jest-dom';", false},
		{"lookalike prefix", "import a from '@testing-library/reactive';", false},
		{"no imports", "const a = 1;", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := importsResult(t, c.code); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}
