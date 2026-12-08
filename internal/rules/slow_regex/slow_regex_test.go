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
// Go translation of SonarJS rules/S5852/unit.test.ts (master @ 7d097df4).
// The TS cases that are not String.raw are JS template literals, so their code is
// the cooked value (`\\r` there is `\r` here; `\s` there is `s`; `\u200c` and
// `\\x09` are the characters / escapes as JS would see them).
//
// DIVERGENCES:
//   - The TS test uses NoTypeCheckingRuleTester; the rule does not depend on types,
//     so the cases run unchanged with the typed RuleTester.
//   - The message text is checked by the rule tester's snapshot.

package slow_regex

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestSlowRegex(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &SlowRegexRule, []rule_tester.ValidTestCase{
		{Code: `
      /a|b|c/;
      /x*x*/;
      /a*(ab)*/;
      /x*|x*/;
      /a*b*/;
      `},
		{Code: `/\p{EMod}/u;`},
		// Polynomial-only (super-linear, non-exponential) - reported by S8786 instead
		{Code: `
      /([^,]*,)*/;
      new RegExp('x*$');
      `},
		// Polynomial-only real-world patterns - reported by S8786 instead
		{Code: `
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
      `},
		{Code: `new RegExp('[\x09\x0A]*$');`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `/(a+)+$/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 1, EndColumn: 9}},
		},
		{
			Code:   `text.replace(/\033\[(\d+)*m/g, '');`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1}},
		},
	})
}
