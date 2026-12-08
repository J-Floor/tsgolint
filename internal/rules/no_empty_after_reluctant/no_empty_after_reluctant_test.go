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
// Go translation of SonarJS rules/S6019/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test uses DefaultParserRuleTester (no types); the rule does not
//     depend on types, so the cases run unchanged with the typed RuleTester.
//   - TS cases without a message-independent id use the Go message ids
//     "fixReluctantQuantifier" / "removeReluctance"; the text is checked by the
//     snapshot.

package no_empty_after_reluctant

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoEmptyAfterReluctant(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoEmptyAfterReluctantRule, []rule_tester.ValidTestCase{
		{Code: `
      /a*?x/;
      /a*?[abc]/;
      /|x|a*x/;
      `},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `/a*?$/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeReluctance", Line: 1, Column: 2, EndLine: 1, EndColumn: 5}},
		},
		{Code: `/a*?x?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "fixReluctantQuantifier"}}},
		{Code: `/a*?x*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "fixReluctantQuantifier"}}},
		{Code: `/a{5,25}?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "fixReluctantQuantifier"}}},
		{
			Code: `/a*?|a*?x?/`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "fixReluctantQuantifier", Column: 2},
				{MessageId: "fixReluctantQuantifier", Column: 6},
			},
		},
		{Code: `/a+?(x)?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "fixReluctantQuantifier"}}},
		{Code: `/foo_a+?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "fixReluctantQuantifier"}}},
	})
}
