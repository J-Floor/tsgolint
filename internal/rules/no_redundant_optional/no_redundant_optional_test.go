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
// Go translation of SonarJS rules/S4782/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Cases of the default SonarJS RuleTester run against tsgolint's shared
//     fixtures (tsconfig.json: strict, no exactOptionalPropertyTypes). Cases that
//     SonarJS runs against rules/S4782/fixtures/<dir>/tsconfig.json run against
//     the copies in ./fixtures, with FileName "<dir>/index.ts" and TSConfig
//     "<dir>/tsconfig.json".
//   - fixtures/strict-null-checks/tsconfig.json uses `"module": "esnext",
//     "moduleResolution": "bundler"` instead of `"moduleResolution": "node"`:
//     typescript-go (TS 7) no longer accepts node10 resolution, and the rule
//     tester fails on tsconfig errors. Both resolve `fake-lib` and `react` from
//     fixtures/strict-null-checks/node_modules through package.json `types`.
//   - The NoTypeCheckingRuleTester cases are skipped: tsgolint always provides
//     type information, and the TS rule returns {} without it.
//   - "loose-mode suggestions preserve accepted inputs": the SonarJS test builds
//     its own program (strictNullChecks false / true, exactOptionalPropertyTypes
//     false), checks the number of reports, and type-checks a proof that the
//     suggestion keeps the accepted values. The Go port runs each input against
//     fixtures/no-strict-null-checks and fixtures/strict-null-checks and asserts
//     the report count and the suggestion output (computed by hand from the rule's
//     fix logic). The type-level proof is not ported.
//   - Secondary locations are not asserted by the Go rule tester (they are written
//     to the snapshot); they are kept as comments in the SonarJS encoding
//     (line:column-endLine:endColumn, 1-based lines, 0-based columns).
//   - The cases' explanatory comments are not carried over.

package no_redundant_optional

import (
	"path"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// localFixturesRootDir is ./fixtures (the copies of rules/S4782/fixtures).
func localFixturesRootDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return path.Join(path.Dir(filename), "fixtures")
}

func TestNoRedundantOptionalRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoRedundantOptionalRule, []rule_tester.ValidTestCase{
		// RuleTester: Optional property declarations should not use both '?' and 'undefined' syntax
		{
			Code: `
          interface Person {
            name: string;
            address: string | undefined;
            pet?: string;
          }
          class Car {
            propWithoutType?;
            brand: string;
            insurance: (undefined | string);
            color?: string;
          }
          interface T {
            p?: undefined;
          }
          type IntersectionBaseObject = {
            specificAttribute?: string;
            otherAttribute: number;
            aThirdAttribute: boolean;
          };
          type WithoutSpecificAttribute = Omit<IntersectionBaseObject, 'specificAttribute'> & {
            specificAttribute?: undefined;
          };`,
		},
		{
			Code: `
            type StringOrNumber = string | number;
            interface Example {
              attribute?: StringOrNumber;
            };
            type UndefinedAlias = undefined;
            interface Example2 {
              attribute?: UndefinedAlias;
            };
            `,
		},
		{
			Code: `
            type A = string;
            type B = A;
            type C = B;
            interface Example {
              attribute?: C;
            };
            type D = undefined;
            type E = D;
            type F = E;
            interface Example2 {
              attribute?: F;
            };
            `,
		},
		{
			Code: `
            type Recursive = string | Recursive;
            interface Example {
              attribute?: Recursive;
            };`,
		},
		{
			Code: `
            type Box<T> = T;
            interface Example {
              attribute?: Box<string>;
            };
            type BoxU<T> = T;
            interface Example2 {
              attribute?: BoxU<undefined>;
            };`,
		},
		{
			Code: `interface T {
              required: string | undefined;
              nullable?: string | null;
              anything?: any;
              unknown?: unknown;
            }
            declare function f(p?: string | undefined): void;
            type Callback = (p?: string | undefined) => void;
            class C { method(p?: string | undefined): void {} }`,
		},
		// NoTypeCheckingRuleTester: S4782 requires compiler options even for syntactic cases
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this case reports here.
		{
			Code: `
          interface T {
            p?: string;
          }`,
			Skip: true,
		},
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this case reports here.
		{
			Code: `
          interface T {
            p?: undefined;
          }`,
			Skip: true,
		},
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this case reports here.
		{
			Code: `
          type MaybeString = string | undefined;
          interface T {
            p?: MaybeString;
          }`,
			Skip: true,
		},
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this case reports here.
		{
			Code: `interface T { p?: string | undefined; }`,
			Skip: true,
		},
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this case reports here.
		{
			Code: `class T { p?: string | (number | undefined); }`,
			Skip: true,
		},
	}, []rule_tester.InvalidTestCase{
		// RuleTester: Optional property declarations should not use both '?' and 'undefined' syntax
		// settings: {"sonarRuntime":true}
		{
			Code: `
          interface Person {
            name: string;
            address?: string | undefined;
          }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				// secondary: 4:31-4:40
				{MessageId: "redundantUndefinedType", Line: 4, Column: 20, EndLine: 4, EndColumn: 21, Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `
          interface Person {
            name: string;
            address?: string;
          }`},
				}},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
          class Person {
            address?: (string | (undefined | number));
            name: string;
          }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				// secondary: 3:33-3:42
				{MessageId: "redundantUndefinedType", Line: 3, EndLine: 3, Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `
          class Person {
            address?: (string | number);
            name: string;
          }`},
				}},
			},
		},
		{
			Code: `interface T { p?: undefined | number; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: number | undefined; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: (undefined | number); }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: undefined | number | string; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number | string; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: number | undefined | string; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number | string; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: number | string | undefined; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number | string; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: number | (string | undefined); }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number | string; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: (undefined) | number; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: number; }`},
				}},
			},
		},
		{
			Code: `interface T { p?: Map<string, number | undefined> | undefined; }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: Map<string, number | undefined>; }`},
				}},
			},
		},
		// NoTypeCheckingRuleTester: S4782 requires compiler options even for syntactic cases
	})
}

func TestNoRedundantOptionalRuleWithFixtures(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(localFixturesRootDir(), "tsconfig.json", t, &NoRedundantOptionalRule, []rule_tester.ValidTestCase{
		// RuleTester: S4782 reports syntactic cases with exact optional properties disabled
		{
			Code: `interface T { p?: string; }
          const omitted: T = {};
          const explicitUndefined: T = { p: undefined };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		// RuleTester: S4782 reports alias-based undefined types with strictNullChecks
		{
			Code: `type Shared = string | undefined;
            interface Example { attribute?: Exclude<Shared, undefined>; }`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            type StringOrNumber = string | number;
            interface Example {
              attribute?: StringOrNumber;
            };
            type UndefinedAlias = undefined;
            interface Example2 {
              attribute?: UndefinedAlias;
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            type A = string;
            type B = A;
            type C = B;
            interface Example {
              attribute?: C;
            };
            type D = undefined;
            type E = D;
            type F = E;
            interface Example2 {
              attribute?: F;
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeUndefinedUnion } from 'fake-lib';
            interface Example {
              attribute?: FakeUndefinedUnion;
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeExternalProperties } from 'fake-lib';
            interface Example {
              attribute?: FakeExternalProperties['optional'];
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code:     "\n            import type { FakeExternalProperties } from 'fake-lib';\n            interface Example {\n              attribute?: FakeExternalProperties[`optional`];\n            };\n            ",
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeExternalRecord } from 'fake-lib';
            interface Example {
              attribute?: FakeExternalRecord['anyKey'];
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type * as React from 'react';
            interface MarkObj {
              label?: React.ReactNode;
            }
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeUndefinedUnion } from 'fake-lib';
            interface Example {
              attribute?: FakeUndefinedUnion | string;
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeMaybeRef } from 'fake-lib';
            interface Example {
              attribute?: FakeMaybeRef<string>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeMaybeRef, FakeUndefinedUnion } from 'fake-lib';
            interface Example {
              attribute?: FakeMaybeRef<FakeUndefinedUnion>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeNullableWrapper } from 'fake-lib';
            interface Example {
              attribute?: FakeNullableWrapper<Map<string, number | undefined>>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            import type { FakeNullableWrapper } from 'fake-lib';
            interface Example {
              attribute?: FakeNullableWrapper<Array<string | undefined>>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
		},
		// RuleTester: S4782 does not report alias-based undefined types when strictNullChecks is disabled
		{
			Code: `
            type MaybeString = string | undefined;
            interface Example {
              attribute?: MaybeString;
            };`,
			FileName: `no-strict-null-checks/index.ts`,
			TSConfig: `no-strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            type StringOrUndefined = string | undefined;
            interface Example {
              attribute?: StringOrUndefined;
            };`,
			FileName: `no-strict-null-checks/index.ts`,
			TSConfig: `no-strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            type NumberOrUndefined = number | undefined;
            interface Example {
              attribute?: string | NumberOrUndefined;
            };`,
			FileName: `no-strict-null-checks/index.ts`,
			TSConfig: `no-strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            type NumberOrUndefined = number | undefined;
            type Attribute = string | NumberOrUndefined;
            interface Example {
              attribute?: Attribute;
            };`,
			FileName: `no-strict-null-checks/index.ts`,
			TSConfig: `no-strict-null-checks/tsconfig.json`,
		},
		{
			Code: `
            type Maybe<T> = T | undefined;
            interface Example {
              attribute?: Maybe<string>;
            };`,
			FileName: `no-strict-null-checks/index.ts`,
			TSConfig: `no-strict-null-checks/tsconfig.json`,
		},
		// RuleTester: S4782 detects local undefined aliases with TypeScript 6 defaults
		{
			Code:     `interface Example { attribute?: string; }`,
			FileName: `implicit-strict/index.ts`,
			TSConfig: `implicit-strict/tsconfig.json`,
		},
		// RuleTester: S4782 preserves exact optional property types
		{
			Code:     `interface T { p?: string | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `interface Evidence { assessedAt: string; }
          interface T { p?: Evidence['assessedAt'] | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `type Text = string;
          class T { p?: Text | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `interface T {
            p?: string | (number | undefined);
            nullable?: string | null | undefined;
            onlyUndefined?: undefined;
            nullOrUndefined?: null | undefined;
            anything?: any;
          }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `type MaybeText = string | undefined;
          interface T {
            p?: MaybeText;
            values?: Map<string, string | undefined> | undefined;
          }
          declare function f(p?: MaybeText | undefined): void;
          type Callback = (p?: MaybeText | undefined) => void;`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `interface T { p?: string | undefined; }
          const omitted: T = {};
          const presentUndefined: T = { p: undefined };
          const presentString: T = { p: 'value' };
          // @ts-expect-error The value must still be a string or undefined.
          const invalid: T = { p: 42 };`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `declare const source: { value?: string };
          interface T { p?: typeof source.value | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		{
			Code: `declare const source: { value?: string };
          type Value = typeof source.value;
          interface T { p?: Value | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
		},
		// loose-mode suggestions preserve accepted inputs (strictNullChecks false:
		// no report when the other constituents are all `never`)
		{
			Code:     `export interface T { p?: never | undefined; }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
		},
		{
			Code:     `type Empty = never; export interface T { p?: Empty | undefined; }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
		},
		{
			Code:     `export interface T { p?: (string & number) | undefined; }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
		},
		{
			Code:     `type Empty = never; export interface T { p?: never | (Empty | undefined); }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
		},
	}, []rule_tester.InvalidTestCase{
		// RuleTester: S4782 reports syntactic cases with exact optional properties disabled
		{
			Code: `interface T { p?: string | undefined; }
          const omitted: T = {};
          const explicitUndefined: T = { p: undefined };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: string; }
          const omitted: T = {};
          const explicitUndefined: T = { p: undefined };`},
				}},
			},
		},
		{
			Code:     `interface T { p?: string | undefined; }`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: string; }`},
				}},
			},
		},
		{
			Code: `type MaybeText = string | undefined;
          class T { p?: undefined | MaybeText; }`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Consider removing the redundant 'undefined' type."
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type MaybeText = string | undefined;
          class T { p?: MaybeText; }`},
				}},
			},
		},
		// RuleTester: S4782 reports alias-based undefined types with strictNullChecks
		{
			Code: `
            interface LocalProperties {
              optional?: string;
            }
            interface Example {
              attribute?: LocalProperties['optional'];
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'LocalProperties['optional']' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            interface LocalIndexed {
              [key: string]: string | undefined;
            }
            interface Example {
              attribute?: LocalIndexed['anyKey'];
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'LocalIndexed['anyKey']' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            import type { FakeExternalProperties } from 'fake-lib';
            type Key = 'optional';
            interface Example {
              attribute?: FakeExternalProperties[Key];
            };
            `,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'FakeExternalProperties[Key]' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            import type { FakeUndefinedUnion } from 'fake-lib';
            type LocalUndefinedUnion = number | undefined;
            interface Example {
              attribute?: FakeUndefinedUnion | LocalUndefinedUnion;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'FakeUndefinedUnion | LocalUndefinedUnion' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            import type { FakeUndefinedUnion } from 'fake-lib';
            type LocalAlias = FakeUndefinedUnion;
            interface Example {
              attribute?: LocalAlias;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'LocalAlias' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `type StringOrUndefined = string | undefined;
            interface Example {
              attribute?: StringOrUndefined;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'StringOrUndefined' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `type NumberOrUndefined = number | undefined;
            interface Example {
              attribute?: string | NumberOrUndefined;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'string | NumberOrUndefined' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            type NumberOrUndefined = number | undefined;
            type Attribute = string | NumberOrUndefined;
            interface Example {
              attribute?: Attribute;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'Attribute' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            type Maybe<T> = T | undefined;
            interface Example {
              attribute?: Maybe<string>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'Maybe<string>' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            type Recursive<T> = T | Recursive<T>[];
            type RecursiveUndefined = Recursive<string | undefined>;
            interface Example {
              attribute?: RecursiveUndefined;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'RecursiveUndefined' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            import type { FakeMaybeRef } from 'fake-lib';
            interface Example {
              attribute?: FakeMaybeRef<string | undefined>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'FakeMaybeRef<string | undefined>' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            import type { FakeMaybeRef } from 'fake-lib';
            type Status = 'idle' | 'loading';
            interface Example {
              attribute?: FakeMaybeRef<Status | undefined>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'FakeMaybeRef<Status | undefined>' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		{
			Code: `
            type NullableWrap<T> = T | undefined;
            interface Example {
              attribute?: NullableWrap<Map<string, number | undefined>>;
            };`,
			FileName: `strict-null-checks/index.ts`,
			TSConfig: `strict-null-checks/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "The type annotation 'NullableWrap<Map<string, number | undefined>>' includes 'undefined'. Use a type without 'undefined' here, keeping '?'."
				{MessageId: "undefinedInAnnotation"},
			},
		},
		// RuleTester: S4782 does not report alias-based undefined types when strictNullChecks is disabled
		// RuleTester: S4782 detects local undefined aliases with TypeScript 6 defaults
		{
			Code: `type MaybeString = string | undefined;
            interface Example { attribute?: MaybeString; }`,
			FileName: `implicit-strict/index.ts`,
			TSConfig: `implicit-strict/tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "undefinedInAnnotation"},
			},
		},
		// RuleTester: S4782 preserves exact optional property types
		{
			Code: `declare const source: { value?: string | undefined };
          interface T { p?: typeof source.value | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `declare const source: { value?: string | undefined };
          interface T { p?: typeof source.value; }`},
				}},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `type Value = string | undefined;
          interface T { p?: Value | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type Value = string | undefined;
          interface T { p?: Value; }`},
				}},
			},
		},
		{
			Code: `interface ColorDetails { localizedNames?: string[]; }
          interface T { p?: ColorDetails['localizedNames'] | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Line: 2, Column: 62, EndColumn: 71, Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface ColorDetails { localizedNames?: string[]; }
          interface T { p?: ColorDetails['localizedNames']; }`},
				}},
			},
		},
		{
			Code: `interface Evidence { validUntil?: string | undefined; }
          interface T { readonly p?: Evidence['validUntil'] | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface Evidence { validUntil?: string | undefined; }
          interface T { readonly p?: Evidence['validUntil']; }`},
				}},
			},
		},
		{
			Code: `type MaybeText = string | undefined;
          class T { p?: undefined | MaybeText; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type MaybeText = string | undefined;
          class T { p?: MaybeText; }`},
				}},
			},
		},
		{
			Code: `type MaybeText = string | undefined;
          interface T { p?: number | (MaybeText | undefined); }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type MaybeText = string | undefined;
          interface T { p?: number | MaybeText; }`},
				}},
			},
		},
		{
			Code: `type MaybeText = string | undefined;
          interface T { p?: number | undefined | MaybeText; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type MaybeText = string | undefined;
          interface T { p?: number | MaybeText; }`},
				}},
			},
		},
		{
			Code:     `interface T { p?: undefined | string | undefined; }`,
			FileName: `index.ts`,
			TSConfig: `tsconfig.json`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Remove this redundant 'undefined' type annotation."
				{MessageId: "redundantUndefined", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `interface T { p?: string | undefined; }`},
				}},
			},
		},
		// loose-mode suggestions preserve accepted inputs (strictNullChecks false)
		{
			Code:     `export interface T { p?: string | undefined; }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: string; }`},
				}},
			},
		},
		{
			Code:     `export interface T { p?: never | string | undefined; }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: never | string; }`},
				}},
			},
		},
		{
			Code:     `export interface T { p?: never | undefined | undefined; }`,
			FileName: "no-strict-null-checks/index.ts",
			TSConfig: "no-strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: never | undefined; }`},
				}},
			},
		},
		// loose-mode suggestions preserve accepted inputs (strictNullChecks true)
		{
			Code:     `export interface T { p?: string | undefined; }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: string; }`},
				}},
			},
		},
		{
			Code:     `export interface T { p?: never | undefined; }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: never; }`},
				}},
			},
		},
		{
			Code:     `type Empty = never; export interface T { p?: Empty | undefined; }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type Empty = never; export interface T { p?: Empty; }`},
				}},
			},
		},
		{
			Code:     `export interface T { p?: (string & number) | undefined; }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: string & number; }`},
				}},
			},
		},
		{
			Code:     `type Empty = never; export interface T { p?: never | (Empty | undefined); }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `type Empty = never; export interface T { p?: never | Empty; }`},
				}},
			},
		},
		{
			Code:     `export interface T { p?: never | string | undefined; }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: never | string; }`},
				}},
			},
		},
		{
			Code:     `export interface T { p?: never | undefined | undefined; }`,
			FileName: "strict-null-checks/index.ts",
			TSConfig: "strict-null-checks/tsconfig.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantUndefinedType", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "removeUndefined", Output: `export interface T { p?: never | undefined; }`},
				}},
			},
		},
	})
}
