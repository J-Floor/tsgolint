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
// Go translation of SonarJS rules/S4158/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - SonarJS runs NoTypeCheckingRuleTester (no type information). The rule never
//     uses types, so the Go cases run unchanged on file.ts with the typed tester.
//   - Go-only cases (not in unit.test.ts) cover optional chains: `a?.map(x)` (invalid),
//     `(a?.map)(x)` and `Array?.()` (valid), which ESTree's ChainExpression makes subtle.
//   - The rule tester checks message ids and positions only; the `data`
//     (identifierName) of each error is kept as a comment.

package no_empty_collection

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoEmptyCollectionRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoEmptyCollectionRule, []rule_tester.ValidTestCase{
		{Code: `function chainParenthesised() { const a = []; (a?.map)(x); }`},
		{Code: `function chainedEmptyCtor() { const a = Array?.(); a.forEach(x); }`},
		{Code: `function okForNotEmptyInit() {
              const nonEmptyArray = [1, 2, 3];
              foo(nonEmptyArray[2]); // OK
              nonEmptyArray.forEach(item => console.log()); // OK
              for (const _ of nonEmptyArray) { console.log(); } // OK
            }`},
		{Code: `function okLatelyWritten() {
              const okLatelyWritten: number[] = [];
              okLatelyWritten.push(1);
              okLatelyWritten.forEach(item => console.log()); // OK
            }`},
		{Code: `function testCollectionContructors(){
              const notEmptyarrayConstructor = new Array(1, 2, 3);
              notEmptyarrayConstructor.forEach(item => console.log()); // Ok
            }`},
		{Code: `function parametersAreIgnore(parameterArray: number[]) {
              foo(parameterArray[1]);
            }`},
		{Code: `class MyClass {
              myArray: string [] = [];
              propertiesAreIgnored() {
                foo(this.myArray[1]); // OK
              }
            }`},
		{Code: `function arrayUsedAsArgument() {
              const array: number[] = [];
              foo(array);
              const copy = new Array(...array);
              copy.push(42);
              foo(array[1]); // OK

              return copy;
            }`},
		{Code: `function reassignment() {
              let overwrittenArray = [];
              const otherArray = [1,2,3,4];
              overwrittenArray = otherArray;
              foo(overwrittenArray[1]); // OK

              const arrayWrittenInsideArrow: number[] = [];
              foo((n: number) => arrayWrittenInsideArrow.push(n));
              foo(arrayWrittenInsideArrow[1]);  // OK

              let arrayWrittenInsideArrow2: number[] = [];
              foo((n: number) => arrayWrittenInsideArrow2 = otherArray);
              foo(arrayWrittenInsideArrow2[1]); // OK
            }`},
		{Code: `// Interface Declaration
              interface Array<T> {
                equals(array: Array<T>): boolean // OK, symbol Array is an interface declaration
              }

              // Type Alias Declaration
              type MyArrayTypeAlias = T[];
              // OK, symbol MyArrayTypeAlias is a TypeAliasDeclaration
              function isMyArrayTypeAlias(value: MyArrayTypeAlias | number): value is MyArrayTypeAlias {
                return !!(value as any).length;
              }`},
		{Code: `function arrayUsedInPropertyDeclaration() {
              const emptyArray: number[] = [];
              return {
                a: emptyArray // OK, emptyArray is used in a property declaration
              };
            }

            function arrayUsedInReturnStatement() {
              const emptyArray: number[] = [];
              return emptyArray; // OK, emptyArray is used in a return statement
            }`},
		{Code: `function writeOnAliasVariable() {
              const reassignedArray: number[] = [];
              const aliasArray = reassignedArray;
              aliasArray.push(1);

              foo(aliasArray[0]); // OK
              foo(reassignedArray[0]); // OK
            }`},
		{Code: `function assignmentEmptyArray() {
              const assignmentEmptyArray: number[] = [];
              assignmentEmptyArray[1] = 42; // ok
            }`},
		{Code: `function arrayNotInitialized() {
              let notInitializedArray!: number[];
              foo(notInitializedArray[0]); // Not reported
            }`},
		{Code: `function arrayInitializedByFunctionCall(init: () => number[]) {
                const externalInitializedArray: number[] = init();
                foo(externalInitializedArray[0]); // OK
              }`},
		{Code: `function arrayUsedInORExpression(otherArray: number[]) {
                const emptyArray: number[] = [];
                console.log(otherArray || emptyArray); // OK used in OR expression
              }`},
		{Code: `function writeWithTernaryOperator(flag: boolean) {
              const potentiallyNonEmptyArray1 : number [] = [];
              const potentiallyNonEmptyArray2: number[] = [];
              (flag ? potentiallyNonEmptyArray1 : potentiallyNonEmptyArray2).push(1);

              foo(potentiallyNonEmptyArray1[0]); // OK
              foo(potentiallyNonEmptyArray2[0]); // OK
            }`},
		{Code: `function destructuringAssignmentEmptyArray() {
              const destructuringAssignmentEmptyArray: number[] = [];
              [ , destructuringAssignmentEmptyArray[1]] = [42, 42]; // ok
              foo(destructuringAssignmentEmptyArray[1]);
            }`},
		{Code: `import { IMPORTED_ARRAY } from "./dep";
            foo(IMPORTED_ARRAY[1]); // OK`},
		{Code: `function indexWriteInInnerFunction() {
        let a = [];
        innerFunction();
        a.indexOf('x');

        function innerFunction() {
          a[0] = 42;
        }
      }`},
		{Code: `function overwritingCollectionInInnerFunction() {
        let a = [];
        innerFunction();
        a.indexOf('x');

        function innerFunction() {
          a = unknownFunction();
        }
      }`},
		{Code: `
      // Since issue-1974, order of occurrences is ignored, and parameters
      // are considered potentially nonempty, thus all reading occurrences
      // are considered meaningful.
      function parametersAreIgnored(parameterArray: number[]) {
        foo(parameterArray[1]);
        parameterArray = [];
        foo(parameterArray[1]); // FN introduced with issue-1974 to avoid FPs.
      }`},
		{Code: `
      // Analogous to parametersAreIgnored
      import {c} from 'nonemptyCollections';
      c = [];
      console.log(c[0]); // FN introduced with issue-1974 to avoid FPs
      `},
		{Code: `
      function argumentsAreNonempty() {
        console.log(arguments[0]);
      }`},
		{Code: `
      function logicalAssignmentOperators() {
        let strings = [];
        strings[0] ||= "foo!";
        if (strings[0]) {
          console.log(strings[0]);
        }
      }`},
		{Code: `
      function nullishAssignment() {
        let arr = [];
        arr[0] ??= "default";
        console.log(arr[0]);
      }`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `const array : number[] = [];
              export function testElementAccessRead() {
                console.log(array[2]);
              }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier", Line: 3, EndLine: 3, Column: 29, EndColumn: 34}, // identifierName: array
			},
		},
		{
			Code: `function testAccessorMethodsRead(otherArray: number[]) {
              const initialArray: number[] = [];
              return initialArray.concat(otherArray); // Noncompliant
            }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: initialArray
			},
		},
		{
			Code: `const array : number[] = [];
            export function testElementAccessRead() {
              console.log(array[2]);
              console.log(array[2]);
              console.log(array[2]);
              console.log(array[2]);
            }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
			},
		},
		{
			Code: `const array : number[] = [];
            function testLoopRead() {
              for (const _ of array) { // Noncompliant
              }
              for (const _ in array) { // Noncompliant
              }
            }
            function testIterationMethodsRead() {
              array.forEach(item => console.log()); // Noncompliant
              array[Symbol.iterator](); // Noncompliant
            }
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: array
			},
		},
		{
			Code: `function testCollectionContructors(){
              const arrayConstructor = new Array();
              arrayConstructor.forEach(item => console.log()); // Noncompliant

              const arrayWithoutNew = Array();
              arrayWithoutNew.map(item => console.log()); // Noncompliant

              const myMap = new Map();
              myMap.get(1); // Noncompliant

              const mySet = new Set();
              mySet.has(1); // Noncompliant
            }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: arrayConstructor
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: arrayWithoutNew
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: myMap
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: mySet
			},
		},
		{
			Code: `function compoundAssignmentEmptyArray() {
              const compoundAssignmentEmptyArray: number[] = [];
              compoundAssignmentEmptyArray[1] += 42; // Noncompliant
            }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: compoundAssignmentEmptyArray
			},
		},
		{
			Code: `function elementAccessWithoutAssignment() {
              const elementAccessWithoutAssignment: number[] = [];
              foo(elementAccessWithoutAssignment[1]); // Noncompliant
            }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: elementAccessWithoutAssignment
			},
		},
		{
			Code: `function okLatelyInitialized() {
              let arrayLatelyInitialized: number[];
              arrayLatelyInitialized = [];
              arrayLatelyInitialized.forEach(item => console.log()); // Noncompliant
            }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: arrayLatelyInitialized
			},
		},
		{
			Code: `export let exportedArray: number[] = [];
            foo(exportedArray[1]); // Can be a FP, but it's a corner case`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier"}, // identifierName: exportedArray
			},
		},
		{
			Code: `function optionalCall() { const a = []; a?.map(x); }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "reviewUsageOfIdentifier", Line: 1, EndLine: 1, Column: 41, EndColumn: 42},
			},
		},
	})
}
