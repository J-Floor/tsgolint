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
// Go translation of SonarJS rules/S4624/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester; the rule uses no type information,
//     so the cases run unchanged on the default file (file.ts).
//   - Cases are Go interpreted string literals (backticks are plain characters in
//     them), not raw strings. The TS `\n` escapes are Go `\n` escapes.
//   - The last invalid case has no line/column in TS, so it checks the message id only.

package no_nested_template_literals

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoNestedTemplateLiterals(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoNestedTemplateLiteralsRule, []rule_tester.ValidTestCase{
		{Code: "let nestedMessage = `${count} ${color}`;"},
		{Code: "let message = `I have ${color ? nestedMessage : count} apples`;"},
		{Code: "let message = `I have \n${color ? `${count} ${color}` : count} \napples`;"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: "let message = `I have ${color ? `${x ? `indeed 0` : count} ${color}` : count} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 33, EndColumn: 69},
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 40, EndColumn: 50},
			},
		},
		{
			Code: "let message = `I have ${color ? `${count} ${color}` : count} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 33, EndColumn: 52},
			},
		},
		{
			Code: "let message = `I have ${color ? `${x ? `indeed ${0}` : count} ${color}` : count} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 33, EndColumn: 72},
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 40, EndColumn: 53},
			},
		},
		{
			Code: "function tag(strings, ...keys) {console.log(strings[2]);}\n" +
				"let message1 = tag`I have ${color ? `${count} ${color}` : count} apples`;\n" +
				"let message2 = tag`I have ${color ? tag`${count} ${color}` : count} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals", Line: 2, EndLine: 2, Column: 37, EndColumn: 56},
				{MessageId: "nestedTemplateLiterals", Line: 3, EndLine: 3, Column: 40, EndColumn: 59},
			},
		},
		{
			Code: "let message = `I have ${color ? `${count} ${color}` : `this is ${count}`} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 33, EndColumn: 52},
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 55, EndColumn: 73},
			},
		},
		{
			Code: "let message = `I have ${`${count} ${color}`} ${`this is ${count}`} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 25, EndColumn: 44},
				{MessageId: "nestedTemplateLiterals", Line: 1, EndLine: 1, Column: 48, EndColumn: 66},
			},
		},
		{
			Code: "let message = `I have \n${color ? `${count} ${color}` : count} apples`;",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nestedTemplateLiterals"},
			},
		},
	})
}
