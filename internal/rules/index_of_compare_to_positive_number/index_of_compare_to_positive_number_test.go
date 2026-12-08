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
// Go translation of SonarJS rules/S2692/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Cases where the TS test gives only an error count check the message id;
//     the location is checked through the snapshot.

package index_of_compare_to_positive_number

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestIndexOfCompareToPositiveNumber(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &IndexOfCompareToPositiveNumberRule, []rule_tester.ValidTestCase{
		{Code: `a.indexOf("str", 1) > 0;`},
		{Code: `a.indexOf("str") > -1;`},
		{Code: `"str".indexOf("str") > 0;`},
		{Code: `[].indexOf(a) >= 0;`},
		{Code: `(new Array()).indexOf(a) >= 0;`},
		// Go-only: an optional call is an ESTree ChainExpression.
		{Code: `declare const xs: string[] | undefined; xs?.indexOf("str") > 0;`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `[].indexOf("str") > 0;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "considerIncludes", Line: 1, Column: 1, EndLine: 1, EndColumn: 22},
			},
		},
		{
			Code:   `[].indexOf(a) > 0;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "considerIncludes"}},
		},
		{
			Code:   `(new Array()).indexOf(a) > 0;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "considerIncludes"}},
		},
		// Go-only: parentheses and a hexadecimal zero.
		{
			Code:   `const xs = ["a"]; (xs.indexOf("a")) > (0x0);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "considerIncludes", Line: 1, Column: 19, EndLine: 1, EndColumn: 44}},
		},
	})
}
