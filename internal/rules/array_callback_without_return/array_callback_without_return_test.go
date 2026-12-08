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
// Go translation of SonarJS rules/S3796/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Cases where the TS test gives only an error count or a line check the
//     message id (and line); the full location is checked through the snapshot.
//   - The DefaultParserRuleTester block runs without type information in SonarJS,
//     so the rule returns no listener. tsgolint always has types: its first case
//     stays valid, and its second case (a block-bodied callback without return,
//     "issue not raised because no types are available") is a Go-only invalid
//     case on a JavaScript file (repro.js, tsconfig.checkJs.json).

package array_callback_without_return

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestArrayCallbackWithoutReturn(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ArrayCallbackWithoutReturnRule, []rule_tester.ValidTestCase{
		{Code: `
      const arr = [];
      arr.map(x => x*2)`},
		{Code: `
      const obj = {};
      obj.map(function () {})`},
		{Code: `
      const arr = [];
      arr.forEach(function () {});
      `},
		{Code: `
      const arr = [];
      const mapper = someVar ? function () {} : function (x) {return x + 1};
      arr.map(mapper)`},
		{Code: `
      var myArray = [1, 2];

      var result = myArray.map(async (element) => { await doSomething(element); });
      var result = myArray.map(async function(element) { await doSomething(element); });

      var asyncFunc = async (element) => { await doSomething(element); }
      async function anotherAsyncFunc (element) { await doSomething(element); }

      var result = myArray.map(asyncFunc);
      var result = myArray.map(anotherAsyncFunc);`},
		{Code: `
      Array.from(a);
      Array.from(a, b);
      Array.from(a, function(){return 42;});

      Array.isArray(function(){});
      Array.isArray(a, function(){});`},
		{Code: `
      const arr = []
      arr["foo"](function() {})`},
		{Code: `
      function someFunc(callback) {
        callback();
      }
      const arr = [someFunc];
      const some = 0;
      arr[some](function() {console.log("hello there!")});`},
		// [w/o types]
		{Code: `
      let arr = [];
      arr.map(x => x + 1);`, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      const arr = [];
      arr.map(function(x) { x*2 })`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 15, EndLine: 3, EndColumn: 23},
			},
		},
		{
			Code: `
      const myArray = [];
      myArray.every(function(){}); // Noncompliant
      myArray.filter(function(){}); // Noncompliant
      myArray.find(function(){}); // Noncompliant
      myArray.findIndex(function(){}); // Noncompliant
      myArray.map(function(){}); // Noncompliant
      myArray.reduce(function(){}); // Noncompliant
      myArray.reduceRight(function(){}); // Noncompliant
      myArray.some(function(){}); // Noncompliant
      myArray.sort(function(){}); // Noncompliant
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
			},
		},
		{
			Code: `
      const arr = [];
      const mapper = function () {};
      arr.map(mapper)`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 4, Column: 15, EndLine: 4, EndColumn: 21},
			},
		},
		{
			Code: `
      var myArray = [1, 2];

      var obj = {
        badCallback : function() {},
        goodCallback : function() { return something; }
      };

      myArray.map(obj.goodCallback);
      myArray.map(obj.badCallback);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 10},
			},
		},
		{
			Code: `
      var myArray = [1, 2];

      var callbackProvider = function() {
        return function() {};
      };

      myArray.map(callbackProvider);  // OK

      myArray.map(callbackProvider());`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 10},
			},
		},
		{
			Code: `
      Array.from(a, () => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, Column: 24, EndLine: 2, EndColumn: 26},
			},
		},
		{
			Code: `
      var myArray = [1, 2];
      myArray.findLast(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 26, EndLine: 3, EndColumn: 28},
			},
		},
		{
			Code: `
      var myArray = [1, 2];
      myArray.findLastIndex(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 31, EndLine: 3, EndColumn: 33},
			},
		},
		{
			Code: `
      var myArray = [1, 2];
      myArray.toSorted(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 26, EndLine: 3, EndColumn: 28},
			},
		},
		{
			Code: `
      var myArray = [1, 2];
      myArray.flatMap(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 25, EndLine: 3, EndColumn: 27},
			},
		},
		{
			Code: `
      var myArray = new Int8Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Uint8Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Uint8ClampedArray([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Int16Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Uint16Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Int32Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Uint32Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Float32Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new Float64Array([1, 2]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new BigInt64Array([1n, 2n]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = new BigUint64Array([1n, 2n]);
      myArray.every(x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 23, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      var myArray = [1, 2];
      myArray["every"](x => {}); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 26, EndLine: 3, EndColumn: 28},
			},
		},
		// [w/o types], Go-only: reported with types.
		{
			Code: `
      let arr = [];
      arr.map(x => { x + 1;})`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 17, EndLine: 3, EndColumn: 19},
			},
		},
	})
}
