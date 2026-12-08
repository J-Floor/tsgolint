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
// Go translation of SonarJS rules/S1479/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Options: the TS `options: [N]` array is passed as the single value `N`
//     (tsgolint passes one options object); the array form is also accepted and
//     covered by the UnmarshalJSON branches.
//   - The TS test code is run with DefaultParserRuleTester (no types). The rule
//     does not use types, so the typed tester runs the same cases unchanged.
//   - The TS `data` (numSwitchCases, maxSwitchCases) is checked through the
//     message description in the snapshot; the Go error checks the messageId and
//     the range.

package max_switch_cases

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestMaxSwitchCases(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &MaxSwitchCasesRule, []rule_tester.ValidTestCase{
		{Code: `switch(i) {
      case 1:
        f();
      case 2:
        g();
    }`},
		// default branch is excluded
		{Code: `switch(i) {
      case 1:
        f();
      case 2:
        g();
      default:
        console.log("foo");
    }`, Options: 2},
		// empty branches are not counted
		{Code: `switch(i) {
      case 1:
      case 2:
        g();
      case 3:
        console.log("foo");
    }`, Options: 2},
		// empty switch statement
		{Code: `switch(i) {}`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `switch(i) {
        case 1:
          f();
        case 2:
          g();
      }`,
			Options: 1,
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reduceNumberOfNonEmptySwitchCases", Line: 1, Column: 1, EndLine: 1, EndColumn: 7}},
		},
	})
}
