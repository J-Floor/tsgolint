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
// Test harness shared by the unit tests of package aws. There is no TS source: the
// SonarJS helper tests drive ESLint's Linter with a throw-away rule, and this file does
// the same with a throw-away tsgolint rule run through rule_tester.
//
// DIVERGENCES:
//   - Every case is run as a rule_tester "valid" case (reports are recorded by replacing
//     ctx.ReportNode, nothing reaches the tester), so no snapshot file is written;
//     expectations are checked by the caller after the run.

package aws

import (
	"fmt"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// runRule runs r on code (file.ts) and returns one "id@line:text" string per report
// made through ctx.ReportNode, in report order.
func runRule(t *testing.T, code string, r rule.Rule) []string {
	t.Helper()
	var results []string
	wrapped := rule.Rule{
		Name: "aws-helper-test",
		Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
			ctx.ReportNode = func(node *ast.Node, msg rule.RuleMessage) {
				text := utils.TrimNodeTextRange(ctx.SourceFile, node)
				source := ctx.SourceFile.Text()
				line := 1 + strings.Count(source[:text.Pos()], "\n")
				results = append(results, fmt.Sprintf("%s@%d:%s", msg.Id, line, source[text.Pos():text.End()]))
			}
			return r.Run(ctx, options)
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &wrapped,
			[]rule_tester.ValidTestCase{{Code: code}}, nil)
	})
	return results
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
