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
// Go translation of SonarJS rules/S6035/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value
// (`\\b` there is `\b` here; `\d` there is `d`, `\u1234` and `\u{12345}` there are
// the characters themselves).
//
// DIVERGENCES:
//   - The TS test uses DefaultParserRuleTester (no types); the rule does not
//     depend on types, so the cases run unchanged with the typed RuleTester.
//   - The message text is checked by the rule tester's snapshot.

package single_character_alternation

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestSingleCharacterAlternation(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &SingleCharacterAlternationRule, []rule_tester.ValidTestCase{
		{Code: `const str = 'abc123';`},
		{Code: `const str = /[abc]/;`},
		{Code: `const re = /ab|cd/;`},
		{Code: `const re = /a|\b|c/;`},
		{Code: `const re = /^|$/;`},
		{Code: `const re = /|/;`},
		{Code: `/(s)*/`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
          const re = /a|b|c/;
                   //^^^^^^^
        `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2, EndLine: 2, Column: 23, EndColumn: 28}},
		},
		{
			Code:   `const re = /a|(b|c)/;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 15, EndColumn: 20}},
		},
		{Code: `const re = /abcd|(e|f)gh/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /(a|b|c)*/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /(?:a|b)/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /a(?=b|c)/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /a(?!b|c)/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /(?<=a|b)c/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /(?<!a|b)c/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /d|x/;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `const re = /ሴ|𒍅/u;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
	})
}
