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
// Go translation of SonarJS rules/S2004/unit.test.ts and rules/S2004/cb.test.ts
// (cb.fixture.ts) (master @ 7d097df4).
//
// DIVERGENCES:
//   - Secondary locations ("Nesting +1") are not asserted by the Go rule tester
//     (they are written to the snapshot); the TS unit cases assert only the number
//     of errors, so they carry one {MessageId} entry each.
//   - The cases' explanatory comments (JS-486) are not carried over.
//   - cb.fixture.ts is one invalid case with one error (line 11, columns 30-32,
//     the identifier f6); the "Nesting +1" markers are checked through the snapshot.
//   - The options array [{ threshold: 2 }] is given as the object {"threshold":2}.

package no_nested_functions

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoNestedFunctionsRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoNestedFunctionsRule, []rule_tester.ValidTestCase{
		{Code: `
      function f1() {
        function f2() {
            function f3() {

            }
        }
      }`},
		{Code: `
      function f1() {
        function f2() {
          function f3() {
            function f4() {
              function f5() {

              }
            }
          }
        }
      }`},
		{Code: `
      describe("Foo", () => {
        describe("visiting", () => {
          describe("accept()", () => {
            it("throws an exception", () => {
              expect(() => "id").toThrowError("some error");
            });
          });
        });
      });`},
		{Code: `
      describe("Suite", () => {
        beforeEach(() => {
          setup();
        });
        describe("nested", () => {
          afterEach(() => {
            cleanup();
          });
          it("works", () => {
            expect(true).toBe(true);
          });
        });
      });`},
		{Code: `
      describe.only("focused suite", () => {
        test.skip("skipped test", () => {
          it.todo("todo test", () => {
            expect(true).toBe(true);
          });
        });
      });`},
		{Code: `
      describe("Suite", () => {
        it("test", () => {
          function helper1() {
            function helper2() {
              function helper3() {
                // This is fine - only 3 levels of regular functions
              }
            }
          }
        });
      });`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        function f1() {
          function f2() {
            function f3() {
              function f4() {
                function f5() {
                  function f6() {

                  }
                }
              }
            }
          }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code: `
        function f1() {
            function f2() {
                function f3() {

                }
            }
        }`,
			Options: rule_tester.OptionsFromJSON[NoNestedFunctionsOptions](`{"threshold":2}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		// cb.fixture.ts
		{
			Code: `function f1() {
//       ^^> {{Nesting +1}}
    function f2() {
//           ^^> {{Nesting +1}}
        function f3() {
//               ^^> {{Nesting +1}}
            function f4() {
//                   ^^> {{Nesting +1}}
                function f5() {
//                       ^^> {{Nesting +1}}
                    function f6() { // Noncompliant {{Refactor this code to not nest functions more than 5 levels deep.}}
//                           ^^
                    }
                }
            }
        }
    }
}
`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 11, Column: 30, EndLine: 11, EndColumn: 32}},
		},
	})
}
