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
// Go translation of SonarJS rules/S6353/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value
// (`\\s` there is `\s` here).
//
// DIVERGENCES:
//   - The TS test uses DefaultParserRuleTester (no types); the rule does not
//     depend on types, so the cases run unchanged with the typed RuleTester.
//   - The TS cases are bare regex statements; Go runs them verbatim.
//   - The message text is checked by the rule tester snapshot (audited against the TS messages), not by the Go case.

package concise_regex

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestConciseRegex(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ConciseRegexRule, []rule_tester.ValidTestCase{
		{Code: `/[x]/`},
		{Code: `/[12]/`},
		{Code: `/[1234]/`},
		{Code: `/[1-9abc]/`},
		{Code: `/[1-9a-bAB]/`},
		{Code: `/[1-9a-bA-Z!]/`},
		{Code: `/x?/`},
		{Code: `/x*/`},
		{Code: `/x+/`},
		{Code: `/x{2}/`},
		{Code: `/[\s\S]/`},
	}, []rule_tester.InvalidTestCase{
		{Code: `/[\s\S]/s`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/[\d\D]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/[\w\W]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/[0-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 7}}},
		{Code: `/[^0-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/[A-Za-z0-9_]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 14}}},
		{Code: `/[0-9_A-Za-z]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[^A-Za-z0-9_]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 15}}},
		{Code: `/[^0-9_A-Za-z]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/x{0,1}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/x{0,1}?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/x{0,}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 7}}},
		{Code: `/(x\w+){0}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 11}}},
		{Code: `/x{0,0}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/(x\w+){1}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 11}}},
		{Code: `/x{1,1}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/x{0,}?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/x{1,}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 7}}},
		{Code: `/x{1,}?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/x{2,2}/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 8}}},
		{Code: `/x{2,2}?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
	})
}
