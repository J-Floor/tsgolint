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
// Go translation of SonarJS rules/S6328/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value:
// `\d`, `\s` and `\w` there are plain `d`, `s` and `w`, which is what the Go raw
// strings below contain.
//
// DIVERGENCES:
//   - The second TS block ("reports nothing without types", DefaultParserRuleTester
//     without type information) is not ported: tsgolint always has type
//     information, so `isRequiredParserServices` is always true.
//   - Message texts are checked by the rule tester's snapshots, not by the
//     MessageId assertions.

package existing_groups

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestExistingGroups(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ExistingGroupsRule, []rule_tester.ValidTestCase{
		{Code: `replace()`},
		{Code: `'str'.replace()`},
		{Code: `'str'[replace]()`},
		{Code: `'str'.search()`},
		{Code: `[].replace()`},
		{Code: `'str'.replaceAll(/(d+)/, '$1')`},
		{Code: `'str'.replace(/(d+)/, '$1')`},
		{Code: `'str'.replace(/(d+)s(d+)/, '$1, $2, $1')`},
		{Code: `'str'.replace(/(?<first>w+)/, '$<first>')`},
		{Code: `'str'.replace(/(?<first>w+)s(?<second>w+)/, '$<first>, $<second>, $<first>')`},
		{Code: `'str'.replace(/(d+)s(?<first>w+)/, '$1, $<first>')`},
		{Code: `'str'.replace(/(?<abc123_>w+)/, '$<abc123_>')`},
		{Code: `'str'.replace(/str/, 'abc')`},
		{Code: `'str'.replace(/str/, substr)`},
		{Code: `'str'.replace(pattern, 'abc')`},
		{Code: `'str'.replace(new RegExp('(d+)'), '$1')`},
		{Code: `'str'.replace(new RegExp('(d'), '$1')`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `'str'.replaceAll(/(d+)/, '$0')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 26}},
		},
		{
			Code:   `'str'.replace(/(d+)/, '$0')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 23}},
		},
		{
			Code:   `'str'.replace(/(d+)/, '$2')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 23}},
		},
		{
			// Referencing non-existing groups: $0, $3.
			Code:   `'str'.replace(/(d+)s(d+)/, '$0 $1 $2 $3')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 28}},
		},
		{
			// Referencing non-existing group: $<second>.
			Code:   `'str'.replace(/(?<first>w+)/, '$<second>')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 31}},
		},
		{
			// Referencing non-existing groups: $<third>, $<fourth>.
			Code:   `'str'.replace(/(?<first>w+)s(?<second>w+)/, '$<first> $<third> $<second> $<fourth>')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 45}},
		},
		{
			// Referencing non-existing groups: $0, $<second>.
			Code:   `'str'.replace(/(?<first>w+)/, '$0 $<first> $<second>')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 31}},
		},
		{
			Code:   `'str'.replaceAll(new RegExp('(d+)'), '$0')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 1, Column: 38}},
		},
		{
			Code: `
        const pattern = '(d+)';
        'str'.replaceAll(new RegExp(pattern), '$0')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup", Line: 3, Column: 47}},
		},
		{
			Code: `
        const pattern = /(d+)/;
        'str'.replaceAll(pattern, '$0')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "nonExistingGroup"}},
		},
	})
}
