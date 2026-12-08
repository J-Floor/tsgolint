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
// Go translation of SonarJS rules/S6323/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals; the Go raw strings hold their cooked
// values (TS source `\\n` is the two characters `\n` in the Go raw string).
//
// DIVERGENCES:
//   - The TS DefaultParserRuleTester (untyped, JS parser) cases run through the
//     typed RuleTester on file.ts; none depends on type information.
//   - Typed mode also enables the string-regex-method branch
//     (isStringRegexMethodCall), which the untyped TS test never ran.
//   - Message texts are checked by the rule tester's snapshots, not by the
//     MessageId assertions.

package no_empty_alternatives

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoEmptyAlternatives(t *testing.T) {
	t.Parallel()
	one := func(l, c, ec int) []rule_tester.InvalidTestCaseError {
		return []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: l, EndLine: l, Column: c, EndColumn: ec}}
	}
	n := func(k int) []rule_tester.InvalidTestCaseError {
		errs := make([]rule_tester.InvalidTestCaseError, k)
		for i := range errs {
			errs[i] = rule_tester.InvalidTestCaseError{MessageId: "message"}
		}
		return errs
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoEmptyAlternativesRule, []rule_tester.ValidTestCase{
		{Code: `/a/`},
		{Code: `/()/`},
		{Code: `/(?:)/`},
		{Code: `/a|b/`},
		{Code: `/a|b|c/`},
		// exception when used to make group optional
		{Code: `/(a|)/,/(?:a|)/`},
	}, []rule_tester.InvalidTestCase{
		{Code: `/|/`, Errors: append(one(1, 2, 3), one(1, 2, 3)...)},
		{Code: `/a|/`, Errors: one(1, 3, 4)},
		{Code: `/|a/`, Errors: one(1, 2, 3)},
		{Code: `/a|b|/`, Errors: n(1)},
		{Code: `/a||b/`, Errors: n(1)},
		{Code: `/||/`, Errors: n(3)},
		{Code: `/(|)/`, Errors: n(1)},
		{Code: `/(?:|)/;`, Errors: n(1)},
		{Code: `/(a|)?/`, Errors: n(1)},
		{Code: `/(a|)*/`, Errors: n(1)},
		{Code: `/(a|){1,3}/`, Errors: n(1)},
		{Code: `new RegExp('|')`, Errors: append(one(1, 13, 14), one(1, 13, 14)...)},
		{Code: `new RegExp('a\n(|)')`, Errors: one(1, 18, 19)},
	})
}
