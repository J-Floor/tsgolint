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
// Go translation of SonarJS rules/S4634/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test runs with NoTypeCheckingRuleTester; the rule uses no type
//     information, and the Go cases run in the typed tester with the same code.
//   - The tsgolint tester checks messages by id; the message texts and the
//     suggestion descriptions are checked through the snapshot. The TS cases that
//     only give a messageId port it as is; the others use `promiseAction`.

package prefer_promise_shorthand

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPreferPromiseShorthand(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PreferPromiseShorthandRule, []rule_tester.ValidTestCase{
		{Code: `let fulfilledPromise = new Promise(resolve => { resolve(calc(42));  console.log("foo"); });`},
		{Code: `let fulfilledPromise = Promise.resolve(42);`},
		{Code: `let fulfilledPromise = Promise.reject('fail');`},
		{Code: `
      function calc(x:number): number { return x * 2; }
      let somePromise = new Promise(() => { calc(42); }); // 0 parameters
      `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      let fulfilledPromise = new Promise(resolve => resolve(calc(42)));
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "promiseAction", Line: 2, EndLine: 2, Column: 34, EndColumn: 41,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPromiseAction", Output: `
      let fulfilledPromise = Promise.resolve(calc(42));
      `}},
				},
			},
		},
		{
			Code: `let rejectedPromise = new Promise((resolve, reject) => reject(new Error('fail')));`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId:   "promiseAction",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPromiseAction", Output: `let rejectedPromise = Promise.reject(new Error('fail'));`}},
				},
			},
		},
		{
			Code: `let rejectedPromise = new Promise((p1, p2) => p2(new Error('fail')));`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId:   "promiseAction",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPromiseAction", Output: `let rejectedPromise = Promise.reject(new Error('fail'));`}},
				},
			},
		},
		{
			Code: `new Promise(resolve => resolve(calc(42)));`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId:   "promiseAction",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPromiseAction", Output: `Promise.resolve(calc(42));`}},
				},
			},
		},
		{
			Code: `new Promise((resolve, reject) => reject(new Error('fail')));`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId:   "promiseAction",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPromiseAction", Output: `Promise.reject(new Error('fail'));`}},
				},
			},
		},
	})
}
