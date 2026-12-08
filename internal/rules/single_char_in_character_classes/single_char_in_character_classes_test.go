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
// Go translation of SonarJS rules/S6397/cb.test.ts (master @ 7d097df4),
// fixture cb.fixture.ts (one invalid case holding the whole file).
//
// DIVERGENCES:
//   - The message text is checked by the rule tester's snapshot.

package single_char_in_character_classes

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const cbFixture = `let valid = [
  {
    regex: /a[bc]d/,
  },
  {
    regex: /[0-1]/,
  },
  {
    regex: /[^abc]/,
  },
  {
    regex: /[^a]/,
  },
  {
    regex: /[[]/,
  },
  {
    regex: /[{]/,
  },
  {
    regex: /[(]/,
  },
  {
    regex: /[.]/,
  },
  {
    regex: /[?]/,
  },
  {
    regex: /[+]/,
  },
  {
    regex: /[*]/,
  },
  {
    regex: /[$]/,
  },
  {
    regex: /[^]/,
  },
  {
    regex: /[\\]/,
  },
  {
    regex: /[$\w]/,
  },
  {
    regex: /[1-2[3]4-5]/,
  },
];

let invalid = [
  {
    regex: /a[b]d/, // Noncompliant {{Replace this character class by the character itself.}}
    //       ^^^
  },
  {
    regex: /[0]/, // Noncompliant {{Replace this character class by the character itself.}}
    //      ^^^
  },
  {
    regex: /[\w]/, // Noncompliant {{Replace this character class by the character itself.}}
    //      ^^^^
  },
  {
    regex: /[\u2028]/, // Noncompliant {{Replace this character class by the character itself.}}
    //      ^^^^^^^^
  },
  {
    regex: /[\^]/, // Noncompliant {{Replace this character class by the character itself.}}
    //      ^^^^
  },
];
`

func TestSingleCharInCharacterClasses(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &SingleCharInCharacterClassesRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: cbFixture,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue", Line: 54, EndLine: 54, Column: 14, EndColumn: 17},
				{MessageId: "issue", Line: 58, EndLine: 58, Column: 13, EndColumn: 16},
				{MessageId: "issue", Line: 62, EndLine: 62, Column: 13, EndColumn: 17},
				{MessageId: "issue", Line: 66, EndLine: 66, Column: 13, EndColumn: 21},
				{MessageId: "issue", Line: 70, EndLine: 70, Column: 13, EndColumn: 17},
			},
		},
	})
}
