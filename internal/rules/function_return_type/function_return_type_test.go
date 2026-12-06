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
// Go translation of SonarJS rules/S3800/unit.test.ts and rules/S3800/cb.test.ts
// (cb.fixture.js) (master @ 7d097df4).
//
// DIVERGENCES:
//   - Secondary locations are not asserted by the Go rule tester (they are written
//     to the snapshot); they are kept as comments in the SonarJS encoding
//     (line:column-endLine:endColumn, 1-based lines, 0-based columns).
//   - The "not raised without type information" case (DefaultParserRuleTester) is
//     skipped: tsgolint always provides type information.
//   - cb.fixture.js is ported as one invalid case run as a JavaScript file
//     (tsconfig.checkJs.json); its `// Noncompliant` and `^^^<` markers become the
//     expected error and the secondary-location comments.
//   - The cases' explanatory comments are not carried over.

package function_return_type

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestFunctionReturnTypeRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &FunctionReturnTypeRule, []rule_tester.ValidTestCase{
		// DefaultParserRuleTester: Functions should always return the same type [js]
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this reports here.
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          }
          return 'str'; // not raised without type information
        }`,
			Skip: true,
		},
		// RuleTester: Functions should always return the same type [ts]
		{
			Code: `return;`,
		},
		{
			Code: `
        function foo() {
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          } else {
            return;
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          } else {
            return 24;
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return 'hello';
          } else {
            return 'world';
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return true;
          } else {
            return false;
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return { num: 42 };
          } else {
            return { str: 'hello' };
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return [1, 2, 3];
          } else {
            return [4, 5, 6];
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return function (){};
          } else {
            return function (){};
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return new Date();
          } else {
            return new Date();
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition1) {
            return 42;
          } else if (condition2) {
            return null;
          } else {
            return undefined;
          }
        }`,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          } else {
            return any();
          }
        }`,
		},
		{
			Code: `
        class A {}
        class B extends A {}
        function Factory() {
          if (condition) {
            return new A();
          } else {
            return new B();
          }
        }`,
		},
		{
			Code: `
        class A {}
        class B {}
        function Factory() {
          if (condition) {
            return new A();
          } else {
            return new B();
          }
        }`,
		},
		{
			Code: `
        /** @returns {(number|string)} - a union of number and string */
        function foo() {
          if (condition) {
            return 42;
          }
          return 'str';
        }`,
		},
		{
			Code: `
        function bar() {}
        function foo() {
          if (condition) {
            return 42;
          } else {
            return bar();
          }
        }
      `,
		},
		{
			Code: `
      function foo(value: any): Object | Array<any> {
        return value;
      }
      `,
		},
		{
			Code: `
          function createTypedArrayFactory(type, len) {
            if (type === 'float32') {
              return new Float32Array(len);
            }
            if (type === 'int16') {
              return new Int16Array(len);
            }
            if (type === 'uint8c') {
              return new Uint8ClampedArray(len);
            }
            return Array.from(Array(len));
          }
      `,
		},
		{
			Code: `
        function foo() {
          if (condition) {
            return [1, 2, 3];
          } else {
            return ['foo', 'bar', 'baz'];
          }
        }`,
		},
		{
			Code: `
        function foo() {
          return condition ? 'str' : true;
        }`,
		},
		{
			Code: `
const sanitize = () => {
  return condition ? true : 'Value should be a string';
};
`,
		},
		{
			Code: `
const sanitize = () => {
  if (condition) {
    return true;
  };

  return 'Value should be a string';
}`,
		},
		{
			Code: `
function isValidCSSColor(str) { // Compliant: single return, union from && / ||
  return str != null && typeof str === 'string' && str.match(/^#[0-9a-fA-F]{3,6}$/)
    || ['red', 'blue', 'green'].indexOf(str) >= 0;
}`,
		},
		{
			Code: `
function getLabelOrFail(type) { // Compliant: single return ternary
  return type === 'success' ? 'All good' : false;
}`,
		},
		{
			Code: `
function checkMode(mod, o, g, gid, myGid) { // Compliant: single return, bitwise ops
  return mod & o || mod & g && gid === myGid;
}`,
		},
		{
			Code: `
const sanitize = () => {
  return condition ? true : 42;
};
`,
		},
		{
			Code: `
        function foo() {
          let ret;
          if (condition) {
            ret = 42;
          } else {
            ret = 'str';
          }
          return ret;
        }`,
		},
		{
			Code: `
function commandMatch(pressed, mapped) {
  if (mapped.slice(-11) === '<character>') {
    return pressed.length > 0 ? 'full' : false;
  } else {
    return pressed === mapped ? 'full' : false;
  }
}`,
		},
		{
			Code: `
function isAssigned(node: any, container: any) {
  if (!node) {
    return false;
  }
  return !!container.check(node);
}`,
		},
		{
			Code: `
function printMemberExpression(path: any, print: any): boolean | string {
  if (!path) {
    return false;
  }
  return print(path.node);
}`,
		},
		{
			Code: `
function validateInput(value: any, externalValidate: any): boolean | string {
  if (!value) {
    return false;
  }
  if (typeof value !== 'string') {
    return true;
  }
  return externalValidate(value);
}`,
		},
		// DefaultParserRuleTester: 'Functions should always return the same type [js with type inference]'
		// Runs without type information in SonarJS (rule disabled); here it runs with types and stays valid (the only return is `this`).
		{
			Code: `
        /**
         * @param {Function|Object} supplier The object or function supplying the properties to be mixed.
         */
        function mix(supplier) {}
        mix({
          f() {
            return this;
          },
        });
        `,
		},
	}, []rule_tester.InvalidTestCase{
		// DefaultParserRuleTester: Functions should always return the same type [js]
		// RuleTester: Functions should always return the same type [ts]
		// settings: {"sonarRuntime":true}
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          }
          return 'str';
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				// secondary: 4:12-4:22 "Returns number"
				// secondary: 6:10-6:23 "Returns string"
				{MessageId: "differentReturnTypes", Line: 2, Column: 18, EndLine: 2, EndColumn: 21},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
        function foo() {
          if (condition) {
            return 42;
          }
          return { foo: 'bar' };
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				// secondary: 4:12-4:22 "Returns number"
				// secondary: 6:10-6:32 "Returns object"
				{MessageId: "differentReturnTypes", Line: 2, Column: 18, EndLine: 2, EndColumn: 21},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
        function foo() {
          if (condition1) {
            return;
          } else if (condition2) {
            return null;
          } else if (condition3) {
            return undefined;
          } else if (condition4) {
            return 42;
          } else {
            return 'str';
          }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				// secondary: 10:12-10:22 "Returns number"
				// secondary: 12:12-12:25 "Returns string"
				{MessageId: "differentReturnTypes", Line: 2, Column: 18, EndLine: 2, EndColumn: 21},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
        function fn() { return 'str'; }
        function foo() {
          if (condition) {
            return 42;
          } else {
            return fn;
          }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				// secondary: 5:12-5:22 "Returns number"
				// secondary: 7:12-7:22 "Returns function"
				{MessageId: "differentReturnTypes", Line: 3, Column: 18, EndLine: 3, EndColumn: 21},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
        function foo() {
          if (condition1) {
            return 42;
          } else if (condition2) {
            return [ 42 ];
          } else if (condition3) {
            return [ 'str' ];
          } else if (condition4) {
            return [ true ];
          } else {
            return [ { foo: 'bar' } ];
          }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				// secondary: 4:12-4:22 "Returns number"
				// secondary: 6:12-6:26 "Returns array"
				// secondary: 8:12-8:29 "Returns array"
				// secondary: 10:12-10:28 "Returns array"
				// secondary: 12:12-12:38 "Returns array"
				{MessageId: "differentReturnTypes", Line: 2, Column: 18, EndLine: 2, EndColumn: 21},
			},
		},
		{
			Code: `
        class C {
          m() {
            if (condition) {
              return 42;
            } else {
              return 'str';
            }
          }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "differentReturnTypes"},
			},
		},
		{
			Code: `
        /** @param {(number|string)} - a union of number and string */
        function foo() {
          if (condition) {
            return 42;
          }
          return 'str';
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "differentReturnTypes"},
			},
		},
		{
			Code: `
        (function () {
          if (condition) {
            return 42;
          }
          return 'str';
        })`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				{MessageId: "differentReturnTypes", Line: 2, Column: 10, EndLine: 2, EndColumn: 18},
			},
		},
		{
			Code: `
        () => {
          if (condition) {
            return 42;
          }
          return 'str';
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Refactor this function to always return the same type."
				{MessageId: "differentReturnTypes", Line: 2, Column: 12, EndLine: 2, EndColumn: 14},
			},
		},
		{
			Code: `
function getConfig() {
  if (condition) {
    return { host: 'localhost', port: 8080 };
  }
  return false;
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "differentReturnTypes"},
			},
		},
		{
			Code: `
function validate() {
  if (!this.validators) {
    return true;
  }
  var invalid = [];
  return invalid;
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "differentReturnTypes"},
			},
		},
		// DefaultParserRuleTester: 'Functions should always return the same type [js with type inference]'
		// cb.fixture.js (comment-based test)
		{
			Code: `String.prototype.foo = function() {
  if (this.length == 10)
    return this.substring(5);
  return this;
}

// necessary example to have at least 1 noncompliant case
function foo() { // Noncompliant {{Refactor this function to always return the same type.}}
    if (condition) {
      return 42;
    //^^^^^^^^^^< {{Returns number}}
    }
    return 'str';
  //^^^^^^^^^^^^^< {{Returns string}}
  }
`,
			FileName: "cb.fixture.js",
			TSConfig: "tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				// secondary: 10:6-10:16 "Returns number"
				// secondary: 13:4-13:17 "Returns string"
				{MessageId: "differentReturnTypes", Line: 8, Column: 10, EndLine: 8, EndColumn: 13},
			},
		},
	})
}
