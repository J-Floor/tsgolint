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
// Go translation of SonarJS rules/S4030/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - SonarJS runs NoTypeCheckingRuleTester (no type information); tsgolint always
//     has types. The rule does not use them, so every expectation is unchanged.
//   - The rule tester checks message ids and positions only; the message text is
//     recorded in the snapshot.
//   - Go-only precision: the typed-declarator case (nok4) and the extra cases at the
//     end assert EndColumn, which the TS helper does not check; the end column follows
//     the typescript-estree Identifier range (includes the type annotation).
//   - `invalidTest(code)` expects one issue on the line containing '// Noncompliant'
//     (line and endLine only, no columns), as in the TS helper.

package no_unused_collection

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoUnusedCollection(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoUnusedCollectionRule, []rule_tester.ValidTestCase{
		{Code: `
      function okUnused() {
          let x = [1, 2];
      }
      function ok1() {
          let x = [];
          return x;
      }

      function ok2() {
          let x = [1, 2];
          console.log(x[0]);
      }
      function ok3() {
        let x = [1, 2], y: number;
        y = x[1];
      }

      function ok4() {
          let x = [1, 2];
          x.forEach(element => console.log(element));
      }

      function ok5() {
          let x = [1, 2];
          for (let i in x) {
              console.log(i);
          }
      }

      function ok6() {
          let x = [1, 2];
          x = x.concat(3, 4);
      }

      function ok7() {
          let x = [1, 2];
          x.concat(3, 4);
      }

      function ok8() {
          let x = [1, 2];
          function foo() {return x;}
          let y = foo();
          y.push(1);
          return x;
      }`},
		{Code: `
      function parameterUpdated(p) {
          p.push(1);
      }

      function propertyUpdated() {
          let a = {x};
          a.x.push(1);
          return a;
      }

      export const EXPORTED_ARRAY = [];

      function ok9() {
          let x = [1, 2];
          x = EXPORTED_ARRAY;
          x.push(1);
      }

      function ok10() {
          let {x} = {x: EXPORTED_ARRAY};
          x.push(1);
      }

      function ok11() {
          const foo = [ [1, 2],  [3, 4]];
          for (const bar of foo) {
              bar.push(42);
          }
          return foo;
      }

      function ok12() {
        const foo = [ [1, 2],  [3, 4]];
        let bar: number[];
        for (bar of foo) {
            bar.push(42);
        }
        return foo;
      }
      export class Foo {
        myArray: string[] = [];
        fn() {
          this.myArray.push(""); // OK for properties
        }
      }`},
		{Code: `
      function nok() {
        let array = new Uint16Array(2); // FN
        array[1] = 43;
      }

      function ok(buffer) {
          let bufferView = new Uint16Array(buffer);
          bufferView[1] = 43;
      }`},
		{Code: `var subgoups = [], sub; //both are compliant
        subgroups.push(sub = []); //sub is used here
        sub.push(node);
        return subgroups;
      `},
		{Code: `
        let array = [];
        for (let i in array) {  // used here
          console.log(i);
        }`},
		{Code: `
        export const array = [];

        array.push(1);
      `},
		{Code: `export const collection = new Map()`},
		{Code: `
        const a = {foo: false};
        const xs = [a];
        xs[0].foo = true;
      `},
	}, []rule_tester.InvalidTestCase{
		{Code: `
      function nok() {
        let x = [1, 2];
        x.push(1);
        x = [];
        x[1] = 42;
        x[2] += 42;
        x.pop();
        x.reverse();
          }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 3, Column: 13, EndLine: 3, EndColumn: 14}}},
		{Code: `function nok2() {
          let arrayConstructor = new Array(); // Noncompliant
          arrayConstructor[1] = 42;
      }
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		{Code: `function nok3() {
          let arrayWithoutNew = Array(); // Noncompliant
          arrayWithoutNew[1] = 42;
      }
      `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		{Code: `function nok4() {
          let x: number[]; // Noncompliant
          x = new Array();
          x[1] = 42;
      }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, Column: 15, EndLine: 2, EndColumn: 26}}},
		{Code: `function nok41() {
        let x; // Noncompliant
        x = [];
        x.push("a");
    }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		{Code: `function nok5() {
          let myMap = new Map(); // Noncompliant
          myMap.set(1, "foo1");
          myMap.clear();
      }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		{Code: `function nok6() {
          let mySet = new Set(); // Noncompliant
          mySet.add("foo1");
          mySet.delete("foo1");
          mySet = new Set();
      }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		{Code: `function nok7() {
          let mySet = new WeakSet(); // Noncompliant
          mySet.add({});
          mySet.delete({});
      }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		{Code: `function nestedFunctionInVarDeclaration() {
        var x = [], // Noncompliant
            f = function() {
              x = [];
            }
        x.push();
      }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, EndLine: 2}}},
		// Go-only: typed declarator with initializer; the range spans the annotation.
		{Code: `function typed() {
  let y: string[] = [];
  y.push("a");
}`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 2, Column: 7, EndLine: 2, EndColumn: 18}}},
		// Go-only: module-scope `let` collection (module scope is analysed).
		{Code: `let top = [];
top.push(1);
export {};`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 1, Column: 5, EndLine: 1, EndColumn: 8}}},
		// Go-only: a JSDoc @type in a JS file is reparsed into the declaration's
		// Type (before the name); the reported range must stay on the name.
		{Code: "function f() {\n  /** @type {number[]} */\n  const arr = [];\n  arr.push(1);\n}\n", FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "unusedCollection", Line: 3, Column: 9, EndLine: 3, EndColumn: 12}}},
	})
}
