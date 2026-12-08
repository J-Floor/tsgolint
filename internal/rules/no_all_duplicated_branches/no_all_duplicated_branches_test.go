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
// Go translation of SonarJS rules/S3923/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The three TS `ruleTester.run` groups (if, switch, conditional) are merged into one run.
//   - The JSX valid case runs with Tsx: true (the TS DefaultParserRuleTester parses JSX).
//   - Go-only case: a parenthesised `?:` branch.

package no_all_duplicated_branches

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoAllDuplicatedBranches(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoAllDuplicatedBranchesRule, []rule_tester.ValidTestCase{
		{Code: `if (a) { first('const'); } else { first('var'); }`},
		{Code: `if (a) { first(); } else { second(); }`},
		{Code: `if (a) { first(); } else if (b) { first(); }`},
		{Code: `if (a) { first(); } else if (b) { second(); }`},
		{Code: `if (a) { second(); } else if (b) { first(); } else { first(); }`},
		{Code: `if (a) { first(); } else if (b) { second(); } else { first(); }`},
		{Code: `if (a) { first(); } else if (b) { first(); } else { second(); }`},
		{Code: `if (a) { first(); second(); } else { second(); first(); }`},
		{Code: `if (a) { first(); second(); } else { first(); third(); }`},
		{Code: `if (a) { first(); second(); } else { first(); }`},
		{Code: `if (a) { first(); second(); } else if (b) { first(); second(); } else { first(); third(); }`},
		{Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 2:
        case 3:
          first();
          second();
      }`},
		{Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 3:
          first();
          second();
          break;
        default:
          third();
      }`},
		{Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 2:
          first();
          second();
          break;
        default:
      }`},
		{Code: `a ? first : second;`},
		{Code: `
      function render() {
        if (a) {
          return <p>foo</p>;
        } else {
          return <p>bar</p>;
        }
      }`, Tsx: true},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `if (a) { first(); } else { first(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 1, Column: 1, EndLine: 1, EndColumn: 38}},
		},
		{
			Code:   `if (a) { first(); } else if (b) { first(); } else { first(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 1, Column: 1, EndLine: 1, EndColumn: 63}},
		},
		{
			Code:   `if (a) { first(); second(); } else { first(); second(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 1, Column: 1, EndLine: 1, EndColumn: 58}},
		},
		{
			Code:   `if (a) { first(); second(); } else if (b) { first(); second(); } else { first(); second(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 1, Column: 1, EndLine: 1, EndColumn: 93}},
		},
		{
			Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        default:
          first();
          second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 2, Column: 7, EndLine: 10, EndColumn: 8}},
		},
		{
			Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 2:
          first();
          second();
          break;
        default:
          first();
          second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 2, Column: 7, EndLine: 14, EndColumn: 8}},
		},
		{
			Code: `
      switch (a) {
        case 1:
          first();
          break;
        case 2:
          first();
          break;
        default:
          first();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 2, Column: 7, EndLine: 11, EndColumn: 8}},
		},
		{
			Code: `
      switch (a) {
        case 1:
        case 2:
          first();
          second();
          break;
        case 3:
          first();
          second();
          break;
        default:
          first();
          second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeOrEditConditionalStructure", Line: 2, Column: 7, EndLine: 15, EndColumn: 8}},
		},
		{
			Code:   `a ? first : first;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "returnsTheSameValue", Line: 1, Column: 1, EndLine: 1, EndColumn: 18}},
		},
		// Go-only: parenthesised branches.
		{
			Code:   `a ? (first) : first;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "returnsTheSameValue", Line: 1, Column: 1, EndLine: 1, EndColumn: 20}},
		},
	})
}
