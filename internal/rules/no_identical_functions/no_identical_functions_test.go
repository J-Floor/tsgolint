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
// Go translation of SonarJS rules/S4144/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test uses NoTypeCheckingRuleTester; the code needs no types, so every case
//     runs in the shared typed tester (file.ts).
//   - `errors: [message(a, b)]` is a case error with the message id `identicalFunctions`,
//     `Line` = b and `EndLine` = b. The Go tester compares message ids, not texts; the
//     line in the message text is checked through the snapshot.
//   - `encodedMessage` (settings sonarRuntime) has no counterpart: the secondary location
//     ("Original implementation", 2:17-2:20) is a labeled range checked through the
//     snapshot. `column` / `endColumn` of the TS secondary location are 0-based/1-based
//     as in the SonarJS encoding.
//   - `options: [n]` is `OptionsFromJSON("[n]")`.
//   - The cases' explanatory comments are not carried over.

package no_identical_functions

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func opts(json string) any {
	return rule_tester.OptionsFromJSON[NoIdenticalFunctionsOptions](json)
}

func message(duplicationLine int) rule_tester.InvalidTestCaseError {
	return rule_tester.InvalidTestCaseError{MessageId: "identicalFunctions", Line: duplicationLine, EndLine: duplicationLine}
}

func at(line, column, endColumn int) rule_tester.InvalidTestCaseError {
	return rule_tester.InvalidTestCaseError{MessageId: "identicalFunctions", Line: line, Column: column, EndColumn: endColumn}
}

func TestNoIdenticalFunctionsRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoIdenticalFunctionsRule, []rule_tester.ValidTestCase{
		{
			// different body
			Code: `
      function foo() {
        console.log("Hello");
        console.log("World");
        return 42;
      }

      function bar() {
        if (x) {
          console.log("Hello");
        }
        return 42;
      }`,
		},
		{
			// few lines
			Code: `
      function foo() {
        console.log("Hello");
        return 42;
      }

      function bar() {
        console.log("Hello");
        return 42;
      }`,
		},
		{
			Code: `
      let foo = (a, b) => {
        [
          a,
          b
        ]
      }

      let bar = (a, b) => (
        [
          a,
          b
        ]
      )
      `,
		},
		{
			Code: `
      class Foo {
        foo() {
          console.log("Hello");
          console.log("World");
          return 42;
        }
        bar() {
          console.log("Hello");
          console.log("World");
          return 42;
        }
      }`,
			Options: opts("[4]"),
		},
	}, []rule_tester.InvalidTestCase{
		{
			// basic case
			Code: `
      function foo() {
        console.log("Hello");
        console.log("World");
        return 42;
      }

      function bar() {
        console.log("Hello");
        console.log("World");
        return 42;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{message(8)},
		},
		{
			// different kinds of functions
			Code: `
      function foo() {
        console.log("Hello");
        console.log("World");
        return 42;
      }

      let funcExpression = function () { // Noncompliant
        console.log("Hello");
        console.log("World");
        return 42;
      }

      let arrowFunction = () => { // Noncompliant
        console.log("Hello");
        console.log("World");
        return 42;
      }

      class A {
        constructor() { // Noncompliant
          console.log("Hello");
          console.log("World");
          return 42;
        }

        method() { // Noncompliant
          console.log("Hello");
          console.log("World");
          return 42;
        }

        set setter(p) { // Noncompliant
          console.log("Hello");
          console.log("World");
          return 42;
        }

        get getter() { // Noncompliant
          console.log("Hello");
          console.log("World");
          return 42;
        }
      }

      async function asyncFunction() { // Noncompliant
        console.log("Hello");
        console.log("World");
        return 42;
      }

      let asyncExpression = async function () { // Noncompliant
        console.log("Hello");
        console.log("World");
        return 42;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				message(8),
				message(14),
				at(21, 9, 20),  // constructor
				at(27, 9, 15),  // method
				at(33, 13, 19), // setter
				at(39, 13, 19), // getter
				at(46, 22, 35), // async declaration
				at(52, 35, 43), // async expression
			},
		},
		{
			Code: `
        function foo(a, b) {
          a += b; b -= a; return {
            b
          };
        }
        function bar(a, b) {
          a += b; b -= a; return {
            b
          };
        }
      `,
			Options: opts("[3]"),
			Errors:  []rule_tester.InvalidTestCaseError{message(7)},
		},
		{
			Code: `
        function foo(a) {
          try {
            return a;
          } catch {
            return 2 * a;
          }
        }
        function bar(a) {
          try {
            return a;
          } catch {
            return 2 * a;
          }
        }
      `,
			Options: opts("[3]"),
			Errors:  []rule_tester.InvalidTestCaseError{message(9)},
		},
		{
			Code: `
        class Foo {
          foo() {
            console.log("Hello");
            console.log("World");
            return 42;
          }
          bar() {
            console.log("Hello");
            console.log("World");
            return 42;
          }
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{message(8)},
		},
		{
			Code: `
        const foo = () => {
          console.log("Hello");
          console.log("World");
          return 42;
        };
        const bar = () => {
          console.log("Hello");
          console.log("World");
          return 42;
        };
      `,
			Errors: []rule_tester.InvalidTestCaseError{message(7)},
		},
	})
}
