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
// Go translation of SonarJS rules/S2201/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The rule tester checks messageId and positions only; the expected `data`
//     (methodName) is kept as a comment and checked through the snapshot.

package no_ignored_return

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoIgnoredReturn(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoIgnoredReturnRule, []rule_tester.ValidTestCase{
		{Code: `
      function returnIsNotIgnored() {
        var x = "abc".concat("bcd");

        if ([1, 2, 3].lastIndexOf(42)) {
          return true;
        }
      }`},
		{Code: `
      function noSupportForUserTypes() {
        class A {
          methodWithoutSideEffect() {
            return 42;
          }
        }

        (new A()).methodWithoutSideEffect(); // OK
      }`},
		{Code: `
      function unknownType(x: any) {
        x.foo();
      }`},
		{Code: `
      function computedPropertyOnDestructuring(source: any, property: string) { // OK, used as computed property name
        const { [property]: _, ...rest } = source;
        return rest;
      }`},
		{Code: `
      // "some" and "every" are sometimes used to provide early termination for loops
      // https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Array/forEach
      [1, 2, 3].some(function(el) {
        return el === 2;
      });

      [1,2,3].every(function(el) {
        return ! el !== 2;
      });
            `},
		{Code: `
      function methodsOnString() {
        // "replace" with callback is OK
        "abc".replace(/ab/, () => "");
        "abc".replace(/ab/, function() {return ""});
      }`},
		{Code: `
      function myCallBack() {}
      function methodsOnString() {
        // "replace" with callback is OK
        "abc".replace(/ab/, myCallBack);
      }`},
		// find() with assignment to outer variable exploits early-exit (FP fix)
		{Code: `
      const items: number[] = [1, 2, 3, 4, 5];
      let found: number | undefined;
      items.find(x => {
        found = x;
        return x > 3;
      });`},
		// findIndex() with assignment in if block exploits early-exit (FP fix)
		{Code: `
      interface User { id: number; name: string }
      const users: User[] = [{ id: 1, name: 'Alice' }, { id: 2, name: 'Bob' }];
      let matchedUser: User | undefined;
      users.findIndex(user => {
        if (user.name === 'Bob') {
          matchedUser = user;
          return true;
        }
        return false;
      });`},
		// find() with nested iteration and assignment: Jira ticket reproducer
		{Code: `
      interface Item { name: string; val: number }
      let found: Item | undefined;
      const haystack: { [key: string]: Item[] } = {
        a: [{ name: 'item1', val: 1 }],
        b: [{ name: 'item2', val: 2 }],
      };
      const needle = 'item2';
      Object.entries(haystack).find(([_key, arr]) => {
        found = arr.find(obj => obj.name === needle);
        return !!found;
      });`},
		// findLast() with assignment to outer variable (FP fix)
		{Code: `
      const nums: number[] = [1, 2, 3];
      let lastFound: number | undefined;
      nums.findLast(x => {
        lastFound = x;
        return x > 1;
      });`},
		// findLastIndex() with assignment to outer variable (FP fix)
		{Code: `
      const nums: number[] = [1, 2, 3];
      let lastIdx: number | undefined;
      nums.findLastIndex(x => {
        lastIdx = x;
        return x > 1;
      });`},
		// find() with assignment inside a for...of loop body (FP fix)
		{Code: `
      interface Item { match: boolean }
      interface Container { items: Item[] }
      let result: Item | undefined;
      const containers: Container[] = [];
      containers.find(x => {
        for (const item of x.items) {
          if (item.match) { result = item; return true; }
        }
        return false;
      });`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      function methodsOnMath() {
        let x = -42;
        Math.abs(x);
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'abs' }
				{MessageId: "returnValueMustBeUsed", Line: 4, EndLine: 4, Column: 9, EndColumn: 20},
			},
		},
		{
			Code: `
      function mapOnArray() {
        let arr = [1, 2, 3];
        arr.map(function(x){ });
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useForEach"},
			},
		},
		{
			Code: `
      function methodsOnArray(arr1: any[]) {
        let arr = [1, 2, 3];

        arr.slice(0, 2);

        arr1.join(",");
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'slice' }
				{MessageId: "returnValueMustBeUsed", Line: 5, Column: 9, EndLine: 5, EndColumn: 24},
				// data: { methodName: 'join' }
				{MessageId: "returnValueMustBeUsed", Line: 7, Column: 9, EndLine: 7, EndColumn: 23},
			},
		},
		{
			Code: `
      function methodsOnString() {
        let x = "abc";
        x.concat("abc");
        "abc".concat("bcd");
        "abc".concat("bcd").charCodeAt(2);
        "abc".replace(/ab/, "d");
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'concat' }
				{MessageId: "returnValueMustBeUsed", Line: 4, Column: 9, EndLine: 4, EndColumn: 24},
				// data: { methodName: 'concat' }
				{MessageId: "returnValueMustBeUsed", Line: 5, Column: 9, EndLine: 5, EndColumn: 28},
				// data: { methodName: 'charCodeAt' }
				{MessageId: "returnValueMustBeUsed", Line: 6, Column: 9, EndLine: 6, EndColumn: 42},
				// data: { methodName: 'replace' }
				{MessageId: "returnValueMustBeUsed", Line: 7, Column: 9, EndLine: 7, EndColumn: 33},
			},
		},
		{
			Code: `
      function methodsOnNumbers() {
        var num = 43 * 53;
        num.toExponential();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'toExponential' }
				{MessageId: "returnValueMustBeUsed", Line: 4, Column: 9, EndLine: 4, EndColumn: 28},
			},
		},
		{
			Code: `
      function methodsOnRegexp() {
        var regexp = /abc/;
        regexp.test("my string");
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'test' }
				{MessageId: "returnValueMustBeUsed", Line: 4, Column: 9, EndLine: 4, EndColumn: 33},
			},
		},
		// find() without assignment in callback still raises (pure callback)
		{
			Code: `
      const arr: number[] = [1, 2, 3];
      arr.find(x => x > 2);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'find' }
				{MessageId: "returnValueMustBeUsed"},
			},
		},
		// findIndex() without assignment in callback still raises (pure callback)
		{
			Code: `
      const arr: number[] = [1, 2, 3];
      arr.findIndex(x => x > 2);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'findIndex' }
				{MessageId: "returnValueMustBeUsed"},
			},
		},
		// findLast() without assignment raises as a new TP
		{
			Code: `
      const arr: number[] = [1, 2, 3];
      arr.findLast(x => x > 2);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'findLast' }
				{MessageId: "returnValueMustBeUsed"},
			},
		},
		// findLastIndex() without assignment raises as a new TP
		{
			Code: `
      const arr: number[] = [1, 2, 3];
      arr.findLastIndex(x => x > 2);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// data: { methodName: 'findLastIndex' }
				{MessageId: "returnValueMustBeUsed"},
			},
		},
	})
}
