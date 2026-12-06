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
// Go translation of SonarJS rules/S6959/unit.test.ts and S6959/cb.test.ts + cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information), which
//     exercises the untyped branch. tsgolint always has types; those cases run on a
//     JavaScript file (repro.js, tsconfig.checkJs.json) through the typed branch,
//     with unchanged expectations.
//   - The comment-based fixture is one invalid case holding the whole fixture, with
//     one error per `// Noncompliant` marker; its compliant lines are covered by the
//     exact error count. The expected message is checked through the snapshot.

package reduce_initial_value

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestReduceInitialValue(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ReduceInitialValueRule, []rule_tester.ValidTestCase{
		{Code: `xs.reduce((acc, x) => acc + x);`, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
		{Code: `[1,2,3].reduce((acc, x) => acc + x, 0);`, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
		{Code: `const xs = [1,2,3]; xs.reduce((acc, x) => acc + x, 0);`, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:     `[1,2,3].reduce((acc, x) => acc + x);`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code:     `const xs = [1,2,3]; xs.reduce((acc, x) => acc + x);`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		// cb.fixture.ts
		{
			Code: `function noncompliant(xs: number[]) {
    return xs.reduce((acc, x) => acc + x); // Noncompliant {{Add an initial value to this "reduce()" call.}}
//            ^^^^^^
}

function compliant(xs: number[]) {
    return xs.reduce((acc, x) => acc + x, 0); // Compliant
}

function coverage(x: any) {
    x.m();
    x.reduce();
    x.reduce(42);
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				// {{Add an initial value to this "reduce()" call.}}
				{MessageId: "message", Line: 2, Column: 15, EndLine: 2, EndColumn: 21},
			},
		},
	})
}
