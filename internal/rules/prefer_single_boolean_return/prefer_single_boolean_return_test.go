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
// Go translation of SonarJS rules/S1126/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - `desc:` of a suggestion is expressed as the `messageId` it comes from:
//     'Replace with single return statement' is `suggest`, the "!!" cast one is
//     `suggestCast` and the one without cast is `suggestBoolean`.
//   - The DefaultParserRuleTester cases run on the shared `file.ts` with the typed
//     rule tester; the rule does not use types.
//   - Go-only cases (not in unit.test.ts): comments inside empty containers and inside the
//     test, and JSX text that looks like a comment. They mirror what the TS
//     `getAllComments` based check gives (no suggestions for a real comment).
//   - Where the TS gives `suggestions: []`, the Go case has no `Suggestions`
//     (the tester then requires zero suggestions).

package prefer_single_boolean_return

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPreferSingleBooleanReturn(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PreferSingleBooleanReturnRule, []rule_tester.ValidTestCase{
		{Code: `
        function foo() {
          if (something) {
            return true;
          } else if (something) {
            return false;
          } else {
            return true;
          }
        }
      `},
		{Code: ` 
        //validator pattern https://github.com/SonarSource/eslint-plugin-sonarjs/issues/330
        function foo() {
          if (something) {
            return false;
          } 
          if (something2) {
            return false;
          }
          if (something3) {
            return false;
          }
          return true;
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            return x;
          } else {
            return false;
          }
        }
      `},
		{Code: `
        function foo(y) {
          if (something) {
            return true;
          } else {
            return foo;
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            doSomething();
          } else {
            return true;
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            doSomething();
            return true;
          } else {
            return false;
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            return;
          } else {
            return true;
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            return true;
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            return foo(true);
          } else {
            return foo(false);
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            var x;
          } else {
            return false;
          }
        }
      `},
		{Code: `
        function foo() {
          if (something) {
            function f() {}
            return false;
          } else {
            return true;
          }
        }
      `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        function foo() {
          if (something) {
            return true;
          } else {
            return false;
          }

          if (something) {
            return false;
          } else {
            return true;
          }

          if (something) return true;
          else return false;

          if (something) {
            return true;
          } else {
            return true;
          }
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Line:      3,
					Column:    11,
					EndLine:   7,
					EndColumn: 12,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
        function foo() {
          return !!(something);

          if (something) {
            return false;
          } else {
            return true;
          }

          if (something) return true;
          else return false;

          if (something) {
            return true;
          } else {
            return true;
          }
        }
      `},
						{MessageId: "suggestBoolean", Output: `
        function foo() {
          return something;

          if (something) {
            return false;
          } else {
            return true;
          }

          if (something) return true;
          else return false;

          if (something) {
            return true;
          } else {
            return true;
          }
        }
      `},
					},
				},
				{
					MessageId: "replaceIfThenElseByReturn",
					Line:      9,
					Column:    11,
					EndLine:   13,
					EndColumn: 12,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggest", Output: `
        function foo() {
          if (something) {
            return true;
          } else {
            return false;
          }

          return !(something);

          if (something) return true;
          else return false;

          if (something) {
            return true;
          } else {
            return true;
          }
        }
      `},
					},
				},
				{
					MessageId: "replaceIfThenElseByReturn",
					Line:      15,
					Column:    11,
					EndLine:   16,
					EndColumn: 29,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
        function foo() {
          if (something) {
            return true;
          } else {
            return false;
          }

          if (something) {
            return false;
          } else {
            return true;
          }

          return !!(something);

          if (something) {
            return true;
          } else {
            return true;
          }
        }
      `},
						{MessageId: "suggestBoolean", Output: `
        function foo() {
          if (something) {
            return true;
          } else {
            return false;
          }

          if (something) {
            return false;
          } else {
            return true;
          }

          return something;

          if (something) {
            return true;
          } else {
            return true;
          }
        }
      `},
					},
				},
				{
					MessageId: "replaceIfThenElseByReturn",
					Line:      18,
					Column:    11,
					EndLine:   22,
					EndColumn: 12,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
        function foo() {
          if (something) {
            return true;
          } else {
            return false;
          }

          if (something) {
            return false;
          } else {
            return true;
          }

          if (something) return true;
          else return false;

          return !!(something);
        }
      `},
						{MessageId: "suggestBoolean", Output: `
        function foo() {
          if (something) {
            return true;
          } else {
            return false;
          }

          if (something) {
            return false;
          } else {
            return true;
          }

          if (something) return true;
          else return false;

          return something;
        }
      `},
					},
				},
			},
		},
		{
			Code: `
        function fn() {
          if (foo) {
            if (something) {
              return true
            }
            return false
          }

          if (bar) {
            if (something) {
              return false
            }
            return true
          }

          if (baz) {
            if (something) {
              return false
            }
          }
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Line:      4,
					Column:    13,
					EndLine:   6,
					EndColumn: 14,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
        function fn() {
          if (foo) {
            return !!(something);
          }

          if (bar) {
            if (something) {
              return false
            }
            return true
          }

          if (baz) {
            if (something) {
              return false
            }
          }
        }
      `},
						{MessageId: "suggestBoolean", Output: `
        function fn() {
          if (foo) {
            return something;
          }

          if (bar) {
            if (something) {
              return false
            }
            return true
          }

          if (baz) {
            if (something) {
              return false
            }
          }
        }
      `},
					},
				},
				{
					MessageId: "replaceIfThenElseByReturn",
					Line:      11,
					Column:    13,
					EndLine:   13,
					EndColumn: 14,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggest", Output: `
        function fn() {
          if (foo) {
            if (something) {
              return true
            }
            return false
          }

          if (bar) {
            return !(something);
          }

          if (baz) {
            if (something) {
              return false
            }
          }
        }
      `},
					},
				},
			},
		},
		{
			Code: `
function foo() {
  if (bar()) {
    if (baz()) {
      return true;
    } else {
      return false;
    }
  }
  return qux();
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
function foo() {
  if (bar()) {
    return !!(baz());
  }
  return qux();
}`},
						{MessageId: "suggestBoolean", Output: `
function foo() {
  if (bar()) {
    return baz();
  }
  return qux();
}`},
					},
				},
			},
		},
		{
			Code: `
function foo() {
  if (bar()) {
    if (baz()) {
      return true;
    }
    return false;
  }
  return qux();
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
function foo() {
  if (bar()) {
    return !!(baz());
  }
  return qux();
}`},
						{MessageId: "suggestBoolean", Output: `
function foo() {
  if (bar()) {
    return baz();
  }
  return qux();
}`},
					},
				},
			},
		},
		{
			Code: `
function foo() {
  if (!bar()) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggest", Output: `
function foo() {
  return !bar();
}`},
					},
				},
			},
		},
		{
			Code: `
function foo() {
  if (bar() > 0) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggest", Output: `
function foo() {
  return bar() > 0;
}`},
					},
				},
			},
		},
		{
			Code: `
function foo() {
  if (baz() > 0) {
    return false;
  } else {
    return true;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggest", Output: `
function foo() {
  return !(baz() > 0);
}`},
					},
				},
			},
		},
		{
			Code: `
function foo() {
  if (baz()) {
    return false;
  } else {
    return true;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggest", Output: `
function foo() {
  return !(baz());
}`},
					},
				},
			},
		},
		{
			Code: `
function foo(condition) {
  if (condition) {
    // important comment
    return false;
  } else {
    return true;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(condition) {
  if (condition) {
    return false;
  } else {
    // important comment
    return true;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(condition) {
  if (condition) {
    return false;
  }
  // important comment
  return true;
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if (c.some(() => { /* c */ })) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if ([ /* c */ ].includes(c)) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if (({ /* c */ }).a) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if (c /* c */ && c) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if (c(() => { if (c) { /* c */ } })) {
    return true;
  } else {
    return false;
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if (<a>{/* c */}</a>) {
    return true;
  } else {
    return false;
  }
}`,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn"},
			},
		},
		{
			Code: `
function foo(c) {
  if (<a>// x</a>) {
    return true;
  } else {
    return false;
  }
}`,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceIfThenElseByReturn",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestCast", Output: `
function foo(c) {
  return !!(<a>// x</a>);
}`},
						{MessageId: "suggestBoolean", Output: `
function foo(c) {
  return <a>// x</a>;
}`},
					}},
			},
		},
	})
}
