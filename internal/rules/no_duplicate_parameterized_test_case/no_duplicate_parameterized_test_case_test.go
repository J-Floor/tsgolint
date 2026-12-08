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
// Go translation of SonarJS rules/S9078/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS tests use NoTypeCheckingRuleTester (no type information); tsgolint always
//     has types, which this rule does not use, so every case behaves the same.
//   - The TS `filename: file.ts` cases use the default file name.
//   - `data: { index: 0 }` of the TS errors is not a message placeholder: ignored.
//   - Secondary locations of the `sonarRuntime` case are not asserted by the rule
//     tester; they are checked through the snapshot (original at 3:3-3:12, additional
//     duplicate at 5:3-5:12).
//   - The second TS test (`scopes each duplicate group quickfix to its own cases`) is
//     ported in scopes_quickfix_test.go (isolated fix of diagnostics[1]). The case here
//     keeps the end-to-end behaviour with both diagnostics: Bob's removal lies inside
//     the span of Alice's two removals, so the fixer drops it in pass 1 (Alice, Bob,
//     Bob) and pass 2 removes it (Alice, Bob).
//   - tsgolint's fixer applies adjacent (touching) fixes in one pass (it skips only
//     when the previous fix end is greater than the next start); ESLint also skips
//     them when they touch.

package no_duplicate_parameterized_test_case

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoDuplicateParameterizedTestCase(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoDuplicateParameterizedTestCaseRule, []rule_tester.ValidTestCase{
		{Code: `
            import { test } from '@jest/globals';
            test.each([
              ['Alice', 'Hello, Alice!'],
              ['Bob', 'Hello, Bob!'],
              ['Carol', 'Hello, Carol!'],
            ])('greets %s', (name, expected) => expect(greet(name)).toBe(expected));
          `},
		{Code: `
            import { test } from 'vitest';
            const cases = [
              [1, 2],
              [2, 4],
            ];
            test.each(cases)('doubles %i', (value, expected) => expect(value * 2).toBe(expected));
          `},
		{Code: `
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Alice', 'admin'],
            ])(() => {});
          `},
		{Code: `
            import { test } from 'vitest';
            test.each([
              [makeUser('Alice'), 'admin'],
              [makeUser('Bob'), 'user'],
              [makeUser('Alice'), 'editor'],
            ])('handles users', (user, role) => expect(user.role).toBe(role));
          `},
		{Code: `
            import { test } from '@playwright/test';
            test.describe('users', () => {
              [
                ['Alice', 'admin'],
                ['Alice', 'admin'],
              ].forEach(([name, role]) => test(name, () => expect(role).toBeDefined()));
            });
          `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
            import { test } from '@jest/globals';
            test.each([
              ['Alice', 'Hello, Alice!'],
              ['Bob', 'Hello, Bob!'],
              ['Alice', 'Hello, Alice!'],
            ])('greets %s', (name, expected) => expect(greet(name)).toBe(expected));
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from '@jest/globals';
            test.each([
              ['Alice', 'Hello, Alice!'],
              ['Bob', 'Hello, Bob!'],
            ])('greets %s', (name, expected) => expect(greet(name)).toBe(expected));
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'], // Keep this row
              ['Alice', 'admin'],
            ])('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'], // Keep this row
            ])('handles users', () => {});
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Alice', 'admin'], // Remove this row
              ['Carol', 'editor'],
            ])('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Carol', 'editor'],
            ])('handles users', () => {});
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              // Remove this duplicate row
              ['Alice', 'admin'],
            ])('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
            ])('handles users', () => {});
          `},
		},
		{
			Code: `
            import { suite } from 'vitest';
            suite.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Alice', 'admin'],
            ])('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { suite } from 'vitest';
            suite.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
            ])('handles users', () => {});
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            const alice = { name: 'Alice' };
            const bob = { name: 'Bob' };
            test.each([
              [alice, 'Alice'],
              [bob, 'Bob'],
              [alice, 'Alice'],
            ])('handles users', (user, expected) => expect(user.name).toBe(expected));
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            const alice = { name: 'Alice' };
            const bob = { name: 'Bob' };
            test.each([
              [alice, 'Alice'],
              [bob, 'Bob'],
            ])('handles users', (user, expected) => expect(user.name).toBe(expected));
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            const runCase = () => {};
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Alice', 'admin'],
            ])('handles users', runCase);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            const runCase = () => {};
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
            ])('handles users', runCase);
          `},
		},
		{
			Code: `
            import { test } from 'bun:test';
            test.each([
              [makeGreeting('Alice'), 'Hello, Alice!'],
              [makeGreeting('Bob'), 'Hello, Bob!'],
              [makeGreeting('Alice'), 'Hello, Alice!'],
            ])('creates greetings', (greeting, expected) => expect(greeting).toBe(expected));
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'bun:test';
            test.each([
              [makeGreeting('Alice'), 'Hello, Alice!'],
              [makeGreeting('Bob'), 'Hello, Bob!'],
            ])('creates greetings', (greeting, expected) => expect(greeting).toBe(expected));
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Alice', 'admin'],
            ] as const)('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
            ] as const)('handles users', () => {});
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Alice', 'admin'],
            ] satisfies string[][])('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            test.each([
              ['Alice', 'admin'],
              ['Bob', 'user'],
            ] satisfies string[][])('handles users', () => {});
          `},
		},
		{
			Code: `
            import { test } from 'vitest';
            test.each(<string[][]>[
              ['Alice', 'admin'],
              ['Bob', 'user'],
              ['Alice', 'admin'],
            ])('handles users', () => {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}},
			Output: []string{`
            import { test } from 'vitest';
            test.each(<string[][]>[
              ['Alice', 'admin'],
              ['Bob', 'user'],
            ])('handles users', () => {});
          `},
		},
		{
			Code: `import { test } from 'vitest';
test.each([
  ['Alice'],
  ['Alice'],
  ['Alice'],
])('handles users', () => {});`,
			// settings: {"sonarRuntime":true}
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate", Line: 4}},
			Output: []string{`import { test } from 'vitest';
test.each([
  ['Alice'],
])('handles users', () => {});`},
		},
		{
			Code: `
      import { test } from 'vitest';
      test.each([
        ['Alice', 'admin'],
        ['Bob', 'user'],
        ['Alice', 'admin'],
        ['Bob', 'user'],
        ['Alice', 'admin'],
      ])('handles users', () => {});
    `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "duplicate"}, {MessageId: "duplicate"}},
			Output: []string{`
      import { test } from 'vitest';
      test.each([
        ['Alice', 'admin'],
        ['Bob', 'user'],
        ['Bob', 'user'],
      ])('handles users', () => {});
    `, `
      import { test } from 'vitest';
      test.each([
        ['Alice', 'admin'],
        ['Bob', 'user'],
      ])('handles users', () => {});
    `},
		},
	})
}
