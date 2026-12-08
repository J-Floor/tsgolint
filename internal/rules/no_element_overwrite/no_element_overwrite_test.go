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
// Go translation of SonarJS rules/S4143/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Message id: the TS expects \`sonarRuntime\` in the settings.sonarRuntime case;
//     Go always uses \`verifyIntendedIndex\`. Secondary locations and message data
//     (index, line) are not asserted by the Go rule tester; they are checked
//     through the snapshot.
//   - Only the locations the TS gives are asserted (first invalid case).

package no_element_overwrite

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoElementOverwriteRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoElementOverwriteRule, []rule_tester.ValidTestCase{
		// Go-only: a parenthesised optional-chain callee is an ESTree ChainExpression.
		{Code: `const a = {b: new Map()};
(a?.b.set)(1, 2);
(a?.b.set)(1, 3);`},
		{
			Code: `
      fruits[1] = "banana";
      fruits[2] = "apple";`,
		},
		{
			Code: `
      fruits[1] = "banana";
      vegerables[1] = "tomato";`,
		},
		{
			Code: `
      fruits[1] = "banana";
      console.log("Hello");
      fruits[1] = "apple"; // FN`,
		},
		{
			Code: `
      fruits[1] = "banana";
      foo(fruits);
      fruits[1] = "apple";`,
		},
		{
			Code: `
      fruits[1] = "banana";
      if (cond) {
        fruits[1] = "apple";
      }`,
		},
		{
			Code: `
      fruits[2] = "orange";
      fruits[2] = fruits[2] + ";";`,
		},
		{
			Code: `
      this.fruits[2] = "orange";
      this.fruits[2] = foo(this.fruits) + ";";`,
		},
		{
			Code: `
      this.fruits[2] = "orange";
      this.fruits[2] = foo(this.bar, this.fruits);`,
		},
		{
			Code: `
      function anotherCollection() {
        var x = [1,], y = [1, ];
        x[1] = 3;
        y[1] = x[1];
        x[1] = 43; // Compliant
      }`,
		},
		{
			Code: `
      function indexChanges() {
        var nums = [];
        var i = 1;
        nums[i++] = 42;
        nums[i++] = 43;
        i += 1;
        nums[i] = 2;
        i += 1;
        nums[i] = 2;
      }`,
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      fruits[1] = "banana";
      fruits[1] = "apple";`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex", Line: 3, Column: 7, EndLine: 3, EndColumn: 26},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
      fruits[1] = "banana";
    //^^^^^^^^^^^^^^^^^^^^>
      fruits[1] = "apple";
    //^^^^^^^^^^^^^^^^^^^`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
      fruits[1] = "banana";
      fruits[2] = "orange";
      fruits[1] = "apple";`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
      this.fruits[1] = "banana";
      this.fruits[1] = "apple";`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
      this.fruits[1] = "banana";
      this.fruits[1] = foo(this.bar);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
      for (var i = 0; i < 10; i++) {
        fruits[i] = "melon";
        fruits[i] = "pear";
        fruits[i++] = "another";
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
        myMap.set("key", 1);
        myMap.set("key", 2);
        myMap.clear();
        myMap.set("key", 1);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
        mySet.add(1);
        mySet.add(2);
        mySet.add(3);
        mySet.add(2);
        mySet.clear();
        mySet.add(2);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
      function switchTest(kind) {
        var result = [];
        switch (kind) {
          case 1:
            result[1] = 1;
            result[1] = 2;
            break;
          case 2:
            result[2] = 1;
            result[2] = 2;
            break;
        }
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
				{MessageId: "verifyIntendedIndex"},
			},
		},
		{
			Code: `
        fruits[''] = "banana";
        fruits[''] = "apple";`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "verifyIntendedIndex"},
			},
		},
	})
}
