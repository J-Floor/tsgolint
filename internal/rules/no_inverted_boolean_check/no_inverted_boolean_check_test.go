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
// Go translation of SonarJS rules/S1940/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS `data: { invertedOperator }` is not checked by the Go tester; the
//     operator is visible in each case's suggestion output.

package no_inverted_boolean_check

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoInvertedBooleanCheck(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoInvertedBooleanCheckRule, []rule_tester.ValidTestCase{
		{Code: `if (!x) {}`},
		{Code: `if (x == 1) {}`},
		{Code: `if (!(x + 1)) {}`},
		{Code: `if (+(x == 1)) {}`},
		{Code: `!x ? 2 : 3`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `if (!(x == 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Line: 1, EndLine: 1, Column: 5, EndColumn: 14, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x != 1) {}`}}}},
		},
		{
			Code:   `if (!(x != 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x == 1) {}`}}}},
		},
		{
			Code:   `if (!(x === 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x !== 1) {}`}}}},
		},
		{
			Code:   `if (!(x !== 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x === 1) {}`}}}},
		},
		{
			Code:   `if (!(x > 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x <= 1) {}`}}}},
		},
		{
			Code:   `if (!(x < 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x >= 1) {}`}}}},
		},
		{
			Code:   `if (!(x >= 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x < 1) {}`}}}},
		},
		{
			Code:   `if (!(x <= 1)) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `if (x > 1) {}`}}}},
		},
		{
			Code:   `!(x != 1) ? 1 : 2`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `x == 1 ? 1 : 2`}}}},
		},
		{
			Code:   `foo(!(x === 1))`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `foo(x !== 1)`}}}},
		},
		{
			Code:   `let foo = !(x <= 4)`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `let foo = x > 4`}}}},
		},
		{
			Code:   `let foo = !!(a < b)`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useOppositeOperator", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestOperationInversion", Output: `let foo = !(a >= b)`}}}},
		},
	})
}
