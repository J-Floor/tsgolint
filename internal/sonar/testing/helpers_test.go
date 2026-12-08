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
// Test harness shared by the unit tests of package sonartesting. There is no TS
// source: the SonarJS helper tests drive ESLint's Linter with a throw-away rule, and
// this file does the same with a throw-away tsgolint rule run through rule_tester
// (the harness of internal/sonar/helpers_test.go, which package sonartesting cannot
// import).
//
// DIVERGENCES:
//   - Every case is run as a rule_tester "valid" case (the throw-away rule reports
//     nothing), so no snapshot file is written; expectations are checked by the
//     caller after the run.
//   - Cases run as file.ts (TS: a.test.js / esprima scripts); the code of every case
//     is valid TypeScript.

package sonartesting

import (
	"slices"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// visitFunc is called for every visited node; the string it returns is recorded
// when ok.
type visitFunc func(ctx rule.RuleContext, node *ast.Node) (string, bool)

// collect parses code as file.ts (with the virtual files `files`, relative to the
// fixtures directory) and calls visit for every node of one of the given kinds, in
// document order.
func collect(t *testing.T, code string, files map[string]string, kinds []ast.Kind, newVisit func() visitFunc) []string {
	t.Helper()
	var results []string
	r := rule.Rule{
		Name: "sonar-testing-helper-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			visit := newVisit()
			listeners := rule.RuleListeners{}
			for _, kind := range kinds {
				listeners[kind] = func(node *ast.Node) {
					if result, ok := visit(ctx, node); ok {
						results = append(results, result)
					}
				}
			}
			return listeners
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &r,
			[]rule_tester.ValidTestCase{{Code: code, Files: files}}, nil)
	})
	return results
}

// collectCalls is collect for CallExpression nodes with a stateless visitor.
func collectCalls(t *testing.T, code string, files map[string]string, visit visitFunc) []string {
	t.Helper()
	return collect(t, code, files, []ast.Kind{ast.KindCallExpression}, func() visitFunc { return visit })
}

// nodeText is `sourceCode.getText(node)`.
func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	if node == nil {
		return "<nil>"
	}
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

func assertResults(t *testing.T, got []string, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// avaFiles declares `ava` as a dependency of the fixtures directory (every ava case
// of this package uses the same manifest: dependencies.go caches it per path).
var avaFiles = map[string]string{"package.json": `{ "devDependencies": { "ava": "6.0.0" } }`}
