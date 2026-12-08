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
// Test harness shared by the unit tests of package sonar. There is no TS source: the
// SonarJS helper tests drive ESLint's Linter with a throw-away rule, and this file
// does the same with a throw-away tsgolint rule run through rule_tester.
//
// DIVERGENCES:
//   - Every case is run as a rule_tester "valid" case (the throw-away rule reports
//     nothing), so no snapshot file is written; expectations are checked in the
//     listener and by the caller after the run.

package sonar

import (
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// The shared JavaScript fixture used by ported ESLint-with-espree cases.
const (
	javaScriptFileName = "repro.js"
	javaScriptTSConfig = "./tsconfig.checkJs.json"
)

// collect parses code (as file.ts unless fileName is given) and calls visit for
// every node of one of the given kinds; the returned strings are what visit
// returned (when ok).
func collect(t *testing.T, code string, fileName string, tsconfig string, kinds []ast.Kind, visit func(ctx rule.RuleContext, node *ast.Node) (string, bool)) []string {
	t.Helper()
	var results []string
	r := rule.Rule{
		Name: "sonar-helper-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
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
			[]rule_tester.ValidTestCase{{Code: code, FileName: fileName, TSConfig: tsconfig}}, nil)
	})
	return results
}

func collectTS(t *testing.T, code string, kinds []ast.Kind, visit func(ctx rule.RuleContext, node *ast.Node) (string, bool)) []string {
	t.Helper()
	return collect(t, code, "", "", kinds, visit)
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
	if len(got) != len(want) {
		t.Fatalf("got %d results %q, want %d %q", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("result %d: got %q, want %q", i, got[i], want[i])
		}
	}
}
