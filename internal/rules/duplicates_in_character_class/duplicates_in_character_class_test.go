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
// Go translation of SonarJS rules/S5869/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value
// (`\\d` there is `\d` here).
//
// DIVERGENCES:
//   - The TS test uses DefaultParserRuleTester (no types); the rule does not
//     depend on types, so the cases run unchanged with the typed RuleTester.
//   - The TS `settings: { sonarRuntime: true }` JSON-encoded message check of the
//     first invalid case becomes the primary range (line 1, columns 3-6) in the
//     test plus the secondary location (`Additional duplicate`, columns 5-6)
//     checked through the snapshot.
//   - The message text is checked by the rule tester's snapshot.

package duplicates_in_character_class

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestDuplicatesInCharacterClass(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &DuplicatesInCharacterClassRule, []rule_tester.ValidTestCase{
		{Code: `/a-z\d/`},
		{Code: `/[0-9][0-9]?/`},
		{Code: `/[xX]/`},
		{Code: `/[\s\S]/`},
		{Code: `/[\s\S]/u`},
		{Code: `/[\S\u0085\u2028\u2029]/u`},
		{Code: `/[\d\D]/`},
		{Code: `/[\d\D]/u`},
		{Code: `/[\w\W]/`},
		{Code: `/[\w\W]/u`},
		{Code: `/[\wä]/`},
		{Code: `/[äÄ]/i`},
		{Code: `/[Ä-Üä]/i`},
		{Code: `/[äÄ]/u`},
		{Code: `/[xX]/u`},
		{Code: `/[ab-z]/`},
		{Code: `/[a-Öö]/i`},
		{Code: `/[\x00\x01]]/`},
		{Code: `/[\x00-\x01\x02-\x03]]/`},
		{Code: `/[\wä]"/u`},
		{Code: `/[A-_d-{]/i`},
		{Code: `/[A-z_]/i`},
		{Code: `/[\p{IsLatin}x]/`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `/[0-99]/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 3, EndColumn: 6}},
		},
		{Code: `/[90-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[0-73-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[0-93-57]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[4-92-68]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[0-33-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[0-70-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[3-90-7]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[3-50-9]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[xxx]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[A-z_]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[A-Za-z]/i`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[A-_d]/i`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[Ä-Üä]/iu`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[a-Öö]/iu`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[  ]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[  ]/i`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[  ]iu/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[A-_D]/i`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[A-_D]iu/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[xX]/i`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[xX]/iu`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[äÄ]/iu`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\"\".]"/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\Qxx\E]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\s\Sx]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\s\Sx]/u`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\w\d]"/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\wa]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\d1]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\d1-3]/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/[\wa]/u`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
	})
}
