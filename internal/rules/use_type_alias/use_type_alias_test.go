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
// Go translation of SonarJS rules/S4323/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS expectations carry the message and secondary locations as JSON
//     (sonarRuntime). The Go cases check the message id and the primary range;
//     the secondary locations ("Following occurrence.") are checked through the
//     snapshot.
//   - The TS cases without locations keep only the message id.

package use_type_alias

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUseTypeAliasRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &UseTypeAliasRule, []rule_tester.ValidTestCase{
		{
			Code: `type MyType = string | null | number;`,
		},
		{
			Code: `
      type MyType = string | null | number;
      const another: MyType | undefined = "";`,
		},
		{
			Code: `
      let x: number | string;
      let y: number | string;
      let z: number | string; // this fine because only 2 types in the union`,
		},
		{
			Code: `
      interface A {
        name: string;
        a: number;
      }

      interface B {
        name: string;
        b: number;
      }

      interface C {
        name: string;
        b: number;
      }`,
		},
		{
			Code: `
      // ok, ignore usage inside type alias
      type Alias = number | number[] | undefined;
      function one(x: number | number[] | undefined) {}
      function two(x: number | number[] | undefined) {}`,
		},
		{
			Code: `
      let x: number | string | undefined;
      let y: number | string | undefined;
      let z: number | String | undefined; // this fine because case-sensitive`,
		},
		{
			Code: `
      let x: T | null | undefined;
      let y: T | null | undefined;
      let z: T | null | undefined; `,
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      function foo(x: string | null | number) {}
      const bar: string | null | number = null;
      function zoo(): string | null | number {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unionType", Line: 2, Column: 23, EndLine: 2, EndColumn: 45},
			},
		},
		{
			Code: `
      function foo(x: string & null & number) {}
      const bar: string & null & number = null;
      function zoo(): string & null & number {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "intersectionType", Line: 2, Column: 23, EndLine: 2, EndColumn: 45},
			},
		},
		{
			Code: `
      let x: string | null | number;
      let y: number | string | null ;
      let z:   null  |number|     string  ;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unionType"},
			},
		},
		{
			Code: `
      let x: string & null & number;
      let y: number & string & null ;
      let z:   null  &number&     string  ;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "intersectionType"},
			},
		},
		{
			Code: `
      let x: A | B | C;
      let y: A | B | C;
      let z: A | B | C;
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unionType"},
			},
		},
	})
}
