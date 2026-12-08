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
// Go translation of SonarJS rules/S6331/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value:
// `\\(\\)` is `\(\)`, `\d` is `d`, `\\u0009` is `\u0009`, and so on.
//
// DIVERGENCES:
//   - The TS DefaultParserRuleTester (untyped, JS parser) cases run through the
//     typed RuleTester on file.ts; none depends on type information.
//   - Message texts are checked by the rule tester's snapshots, not by the
//     MessageId assertions.

package no_empty_group

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoEmptyGroup(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoEmptyGroupRule, []rule_tester.ValidTestCase{
		{Code: `/\(\)/`},
		{Code: `/(a)/`},
		{Code: `/(a|)/`},
		{Code: `/(a|b)/`},
		{Code: `/(d+)/`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `/()/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 4}},
		},
		{
			Code:   `new RegExp("\u{000000000061}()")`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 29, EndColumn: 31}},
		},
		{
			Code:   `/(|)/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code:   `/(?:)/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code:   `new RegExp('')`, // parsed as /(?:)/
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			// \u0009 is unicode escape for TAB
			Code:   `new RegExp('\u0009(|)')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 19, EndColumn: 22}},
		},
		{
			Code:   `new RegExp('\t(|)')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 15, EndColumn: 18}},
		},
		{
			Code:   `new RegExp('\n(|)')`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 16, EndColumn: 18}},
		},
	})
}
