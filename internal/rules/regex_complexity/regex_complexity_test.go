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
// Go translation of SonarJS rules/S5843/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Secondary locations are not asserted by the Go rule tester (they are written
//     to the snapshot and were audited there against the SonarJS `secondaryLocations`);
//     the SonarJS `message` JSON (secondaryLocations, cost) is replaced by the
//     rule-local message id "message", and the complexity text is checked through
//     the snapshot only.
//   - The TS `options: [{ threshold }]` array is the options object
//     {"threshold": n}.
//   - DefaultParserRuleTester and NoTypeCheckingRuleTester cases are run as
//     JavaScript files (repro.js, tsconfig.checkJs.json); none of them depends on
//     the absence of types. RuleTester cases use file.ts.
//   - The SonarJS secondary location of `RegExp('\r?')` is dropped (empty range);
//     the Go rule drops it the same way (see the snapshot).

package regex_complexity

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func opts(threshold string) RegexComplexityOptions {
	return rule_tester.OptionsFromJSON[RegexComplexityOptions](`{"threshold":` + threshold + `}`)
}

func TestRegexComplexityRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &RegexComplexityRule, []rule_tester.ValidTestCase{
		// Regular expressions should not be too complicated with threshold 0 [DefaultParserRuleTester]
		{
			Code: `let regex;

if (isString(regex)) {
  regex = new RegExp('^' + regex + '$');
}`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `/ /`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `/abc/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `/^abc$/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `/(?:abc)/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `/(abc)/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `/\w.u/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `RegExp('abc')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `new RegExp('abc')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     "RegExp(`abc`)",
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `RegExp('[malformed')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `RegExp(123)`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `RegExp(unknown)`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `let uninitialized; RegExp(uninitialized)`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `new Foo('abc')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `Foo('abc')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code:     `RegExp('(a|' + 'b)')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		// ... with threshold 1
		{
			Code: `
        const part1 = 'x*';
        const part2 = 'y*';
        RegExp(part1 + part2);
      `,
			Options:  opts("1"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		// ... with type information [RuleTester]
		{
			Code:    `'str'.search('abc')`,
			Options: opts("0"),
		},
		// ... with default threshold [NoTypeCheckingRuleTester]
		{
			Code:     `/ /`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code:     `/(?=abc)/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 10},
			},
		},
		{
			Code:     `RegExp('\r?');`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 8, EndLine: 1, EndColumn: 13},
			},
		},
		{
			Code:     `RegExp('\\r?');`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 8, EndLine: 1, EndColumn: 14},
			},
		},
		{
			Code:     `/(?<=abc)/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 11},
			},
		},
		{
			Code:     `/[a-z0-9]/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 11},
			},
		},
		{
			Code:     `/x*/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 5},
			},
		},
		{
			Code:     `/x{1,2}/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 9},
			},
		},
		{
			Code:     `/(?:abc)*/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code:     `/((?:abc)*)/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code:     `/((?:abc)*)?/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code:     `/a|b/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 6},
			},
		},
		{
			Code:     `/a|b|c/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 8},
			},
		},
		{
			Code:     `/(?:a|b)*/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code:     `/(?:a|b|c)*/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 13},
			},
		},
		{
			Code:     `/(foo)\1/`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 1, EndLine: 1, EndColumn: 10},
			},
		},
		{
			Code:     `RegExp('x*')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 8, EndLine: 1, EndColumn: 12},
			},
		},
		{
			Code:     `new RegExp('x*')`,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 12, EndLine: 1, EndColumn: 16},
			},
		},
		{
			Code:     "RegExp(`x*`)",
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `
        RegExp('/s*')
        `,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `
        RegExp('|/?[a-z]')
        `,
			Options:  opts("0"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code:     `RegExp('x*' + 'y*')`,
			Options:  opts("1"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code:     `RegExp('x*' + 'y*' + 'z*')`,
			Options:  opts("1"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `
        const part1 = 'x*' + 'y*';
        const part2 = 'a*' + 'b*';
        RegExp(part1 + part2);
      `,
			Options:  opts("1"),
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, Column: 23, EndLine: 2, EndColumn: 27},
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 27},
			},
		},
		{
			Code:    `'str'.search('x*')`,
			Options: opts("0"),
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, Column: 14, EndLine: 1, EndColumn: 18},
			},
		},
		{
			Code:     `/^(?:(?:31(\/|-|\.)(?:0?[13578]|1[02]))\1|(?:(?:29|30)(\/|-|\.)(?:0?[13-9]|1[0-2])\2))(?:(?:1[6-9]|[2-9]\d)?\d{2})$|^(?:29(\/|-|.)0?2\3(?:(?:(?:1[6-9]|[2-9]\d)?(?:0[48]|[2468][048]|[13579][26])|(?:(?:16|[2468][048]|[3579][26])00))))$|^(?:0?[1-9]|1\d|2[0-8])(\/|-|\.)(?:(?:0?[1-9])|(?:1[0-2]))\4(?:(?:1[6-9]|[2-9]\d)?\d{2})$/`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
	})
}
