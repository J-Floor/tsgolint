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
// Go translation of SonarJS rules/S5842/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value
// (`\\b` there is `\b` here).
//
// DIVERGENCES:
//   - The TS test uses DefaultParserRuleTester (no types); the rule does not
//     depend on types, so the cases run unchanged with the typed RuleTester.
//   - The TS cases give only "errors: 1"; each Go case has one MessageId entry.
//   - The message text is checked by the rule tester's snapshot.

package empty_string_repetition

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestEmptyStringRepetition(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &EmptyStringRepetitionRule, []rule_tester.ValidTestCase{
		{Code: `/x*|/`},
		{Code: `/x*/`},
		{Code: `/x?/`},
		{Code: `/(?:x|y)*/`},
		{Code: `/(?:x+)+/`},
		{Code: `/(?:x+)*/`},
		{Code: `/(?:x+)?/`},
		{Code: `/((x+))*/`},
	}, []rule_tester.InvalidTestCase{
		{Code: `/(?:)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:)?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:)+/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/()*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/()?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/()+/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/xyz|(?:)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:|x)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x|)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x|y*)*"/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x*|y*)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x?|y*)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x*)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x?)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x*)?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x?)?/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x*)+/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x?)+/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(x*)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/((x*))*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:x*y*)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:())*"/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(?:(?:))*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(())*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(()x*)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(()|x)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/($)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(\b)*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/((?!x))*/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
	})
}
