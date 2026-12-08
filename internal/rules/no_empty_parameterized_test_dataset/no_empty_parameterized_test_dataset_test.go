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
// Go translation of SonarJS rules/S8998/unit.test.ts (master @ 7d097df4) and the
// package.json of rules/S8998/fixtures/jest.
//
// DIVERGENCES:
//   - Every case runs against this package's fixtures/ directory (its own
//     tsconfig.json with noEmit, include **/*). The TS test uses
//     NoTypeCheckingRuleTester (no types); here type information is always
//     available, which does not influence this rule.
//   - Cases without `filename` use the tester's default file.ts. The `jestFixture`
//     case (`fixtures/jest/test.js`) uses FileName "jest/test.js", a virtual file
//     of the test program under fixtures/jest/package.json (jest dependency).
//   - `errors: [{ messageId }]` has no line/column in the TS test, so none is
//     given here; ranges are checked through the snapshot.

package no_empty_parameterized_test_dataset

import (
	"path"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

func fixturesDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return path.Join(path.Dir(filename), "fixtures")
}

func TestNoEmptyParameterizedTestDataset(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &NoEmptyParameterizedTestDatasetRule, []rule_tester.ValidTestCase{
		{Code: `
            import { test } from '@jest/globals';
            test.each([[1]])('case %i', value => expect(value).toBe(1));
          `},
		{Code: `
            import { suite } from 'vitest';
            const cases: number[] = [[1]];
            suite.each(cases)('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            const cases: number[] = [];
            cases.push(1);
            test.each(cases)('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            test.skip.each([])('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            test.each(getCases())('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            test.each(getCases() as unknown[])('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            const cases = [];
            const alias = cases;
            test.each(alias)('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            const cases = [];
            test.todo.each(cases)('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            test.each([])();
          `},
		{Code: `
            import { test } from 'vitest';
            function f() {
              const test = { each: () => () => {} };
              test.each([])('case %i', () => {});
            }
          `},
		{Code: `
            import { it } from 'mocha';
            it.each([])('case %i', () => {});
          `},
		{Code: `
            import { test } from 'vitest';
            function f() {
              const cases: number[] = [];
              return () => test.each(cases)('case %i', () => {});
            }
            f();
          `},
		{Code: `
            import { test } from 'vitest';
            const cases = [];
            populate();
            test.each(cases)('case %i', () => {});
            function populate() { cases.push([1]); }
          `},
		{Code: `
            import { test } from 'vitest';
            let body = () => {};
            body = getBody();
            test.each([])('case %i', body);
          `},
		{Code: `
            import { test } from 'vitest';
            test.each([[], []])('case %i', () => {});
          `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
            import { test } from 'vitest';
            test.each([] as const)('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each([] satisfies unknown[])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from '@jest/globals';
            function body() {}
            test.each([])('case %i', body);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from 'vitest';
            const body = () => {};
            test.each([])('case %i', body);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from 'bun:test';
            const body = function () {};
            test.each([])('case %i', body);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { describe, test } from 'bun:test';
            test.each([])('case %i', () => {});
            describe.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}, {MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test as bunTest } from 'bun:test';
            const cases = [];
            bunTest.each(cases)('case %i', () => {});
            cases.push(1);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            test.each([])('case %i', () => {});
          `,
			FileName: "jest/test.js",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from '@jest/globals';
            test.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { it } from 'vitest';
            it.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { describe } from 'vitest';
            describe.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test as check } from '@jest/globals';
            check.failing.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            const { test } = require('@jest/globals');
            test.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { describe } from 'vitest';
            describe.concurrent.each([])('case %i', () => {});
            describe.sequential.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}, {MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { suite } from 'vitest';
            const cases: number[] = [];
            suite.each(cases)('case %i', () => {});
            cases.push(1);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from 'vitest';
            let cases = [];
            test.each(cases)('case %i', () => {});
            cases = [[1]];
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from 'vitest';
            {
              const cases = [];
              {
                const marker = 1;
                test.each(cases)('case %i', () => marker);
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.only.each([])('case %i', () => {});
            test.concurrent.each([])('case %i', () => {});
            test.fails.each([])('case %i', () => {});
            test.sequential.each([])('case %i', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "emptyDataset"}, {MessageId: "emptyDataset"}, {MessageId: "emptyDataset"}, {MessageId: "emptyDataset"}},
		},
	})
}
