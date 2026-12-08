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
// Go translation of SonarJS rules/S1444/unit.test.ts and S1444/cb.test.ts + cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses filename 'test.js'; the Go case uses the shared repro.js
//     (tsconfig.checkJs.json), which also does not match /\.tsx?$/i.
//   - The comment-based fixture is one invalid case holding the whole fixture, with
//     one error per `// Noncompliant` marker. Caret columns give Column/EndColumn;
//     the `fix@` / `edit@` quickfixes are Suggestions (message id "fix") whose
//     Output is the whole fixture after the edit. Expected messages are checked
//     through the snapshot.
//   - Go-only cases: computed key (reported on the inner expression, no brackets), `static #x`
//     (reported, as the TS selector has no accessibility check for it), a decorated static
//     field and `declare static`. Locations and outputs follow what the TS rule does on the ESTree.

package public_static_readonly

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPublicStaticReadonly(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PublicStaticReadonlyRule, []rule_tester.ValidTestCase{
		// unit.test.ts: should not raise issues on JavaScript files
		{
			Code: `
            class C {
              static a = 1;
              static b = 1;
            }
          `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
	}, []rule_tester.InvalidTestCase{
		// cb.fixture.ts
		{
			Code: `class C {
    public static a = 1; // Noncompliant [[qf1]] {{Make this public static property readonly.}}
//                ^
// fix@qf1 {{Add "readonly" keyword}}
// edit@qf1 [[sc=4;ec=24]] {{public static readonly a = 1;}}

    static b = 1; // Noncompliant [[qf2]] {{Make this public static property readonly.}}
//         ^
// fix@qf2 {{Add "readonly" keyword}}
// edit@qf2 [[sc=4;ec=17]] {{static readonly b = 1;}}

    static readonly c = 1; // Compliant
    private static d = 1; // Compliant
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "message", Line: 2, Column: 19, EndColumn: 20,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "fix", Output: `class C {
    public static readonly a = 1; // Noncompliant [[qf1]] {{Make this public static property readonly.}}
//                ^
// fix@qf1 {{Add "readonly" keyword}}
// edit@qf1 [[sc=4;ec=24]] {{public static readonly a = 1;}}

    static b = 1; // Noncompliant [[qf2]] {{Make this public static property readonly.}}
//         ^
// fix@qf2 {{Add "readonly" keyword}}
// edit@qf2 [[sc=4;ec=17]] {{static readonly b = 1;}}

    static readonly c = 1; // Compliant
    private static d = 1; // Compliant
}
`}},
				},
				{
					MessageId: "message", Line: 7, Column: 12, EndColumn: 13,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "fix", Output: `class C {
    public static a = 1; // Noncompliant [[qf1]] {{Make this public static property readonly.}}
//                ^
// fix@qf1 {{Add "readonly" keyword}}
// edit@qf1 [[sc=4;ec=24]] {{public static readonly a = 1;}}

    static readonly b = 1; // Noncompliant [[qf2]] {{Make this public static property readonly.}}
//         ^
// fix@qf2 {{Add "readonly" keyword}}
// edit@qf2 [[sc=4;ec=17]] {{static readonly b = 1;}}

    static readonly c = 1; // Compliant
    private static d = 1; // Compliant
}
`}},
				},
			},
		},
		// Go-only cases (not in the TS tests)
		{
			Code: `class C {
  static [k] = 1;
}
`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "message", Line: 2, Column: 11, EndColumn: 12,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "fix", Output: `class C {
  static readonly [k] = 1;
}
`}},
			}},
		},
		{
			Code: `class C {
  static #x = 1;
}
`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "message", Line: 2, Column: 10, EndColumn: 12,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "fix", Output: `class C {
  static readonly #x = 1;
}
`}},
			}},
		},
		{
			Code: `class C {
  @dec() static a = 1;
}
`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "message", Line: 2, Column: 17, EndColumn: 18,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "fix", Output: `class C {
  @dec() static readonly a = 1;
}
`}},
			}},
		},
		{
			Code: `class C {
  declare static a: number;
}
`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "message", Line: 2, Column: 18, EndColumn: 19,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "fix", Output: `class C {
  declare static readonly a: number;
}
`}},
			}},
		},
	})
}
