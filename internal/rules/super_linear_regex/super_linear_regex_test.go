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
// Go translation of SonarJS rules/S8786/unit.test.ts (master @ 7d097df4).
// The TS cases that are not String.raw are JS template literals, so their code is
// the cooked value (`\\r` there is `\r` here; `\s` there is `s`; `\u200c` and
// `\\x09` are the characters / escapes as JS would see them).
//
// DIVERGENCES:
//   - The TS test uses NoTypeCheckingRuleTester; the rule does not depend on types,
//     so the cases run unchanged with the typed RuleTester.
//   - The message text is checked by the rule tester's snapshot.

package super_linear_regex

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func line(n int) rule_tester.InvalidTestCaseError {
	return rule_tester.InvalidTestCaseError{MessageId: "message", Line: n}
}

func TestSuperLinearRegex(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &SuperLinearRegexRule, []rule_tester.ValidTestCase{
		{Code: `
      /a|b|c/;
      /x*x*/;
      /a*(ab)*/;
      /x*|x*/;
      /a*b*/;
      /^a+b/;
      /(a+)+$/;
      `},
		{Code: `/\p{EMod}/u;`},
	}, []rule_tester.InvalidTestCase{
		{Code: `/a+b/`, Errors: []rule_tester.InvalidTestCaseError{line(1)}},
		{Code: `/([^,]*,)*/`, Errors: []rule_tester.InvalidTestCaseError{line(1)}},
		{Code: `new RegExp('x*$');`, Errors: []rule_tester.InvalidTestCaseError{line(1)}},
		{Code: `/\s*$/`, Errors: []rule_tester.InvalidTestCaseError{line(1)}},
		{Code: `/.*.*X/`, Errors: []rule_tester.InvalidTestCaseError{line(1)}},
		{
			Code: `
      protocol.trim().split(/ *, */);
      var matcher = /.+\@.+\..+/;
      enclosure = /[{[].*\/.*[}\]]$/;
      f.replace(/\/+$/, '');
      regex = /^(?:\r\n|\n|\r)+|(?:\r\n|\n|\r)+$/g;
      /^[s` + "‌" + `]+|[s` + "‌" + `]+$/;
      str.replace(/s*$/, '');
      str.replace(/^s+|s+$/g, '');
      const entryPattern1 = /^(.)(.*?)\t(.*?)\t(.*?)\t(.*?)\u000d\u000a$/
      const match = /^data:(?<type>.*?),(?<data>.*?)(?:#(?<hash>.*))?$/.exec(urlString);
      `,
			Errors: []rule_tester.InvalidTestCaseError{line(2), line(3), line(4), line(5), line(6), line(7), line(8), line(9), line(10), line(11)},
		},
		{Code: `new RegExp('[\x09\x0A]*$');`, Errors: []rule_tester.InvalidTestCaseError{line(1)}},
	})
}
