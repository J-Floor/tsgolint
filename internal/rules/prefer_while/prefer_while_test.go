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
// Go translation of SonarJS rules/S1264/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information); the rule does
//     not use types, so the cases run unchanged on the default typed file.
//   - `output:` becomes `Output: []string{...}` (one pass of fixes).

package prefer_while

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPreferWhile(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PreferWhileRule, []rule_tester.ValidTestCase{
		{Code: `for(var i = 0; condition;) { }`},
		{Code: `for(var i = 0; condition; i++) { }`},
		{Code: `for(var i = 0;; i++) { }`},
		{Code: `for (i; condition; ) { }`},
		{Code: `for ( ; i < length; i++ ) { }`},
		{Code: `while (i < length) { }`},
		{Code: `for (a in b) { }`},
		{Code: `for (a of b) { }`},
		{Code: `for(;;) {}`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `for(;condition;) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceForWithWhileLoop", Line: 1, Column: 1, EndColumn: 4}},
			Output: []string{`while (condition) {}`},
		},
		{
			Code:   `for (;condition; ) foo();`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceForWithWhileLoop"}},
			Output: []string{`while (condition) foo();`},
		},
		{
			Code: `
        for(;i < 10;)
          doSomething();`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceForWithWhileLoop"}},
			Output: []string{`
        while (i < 10)
          doSomething();`},
		},
	})
}
