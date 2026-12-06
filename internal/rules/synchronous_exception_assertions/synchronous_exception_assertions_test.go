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
// Go translation of SonarJS rules/S9072/unit.test.ts (and rules/S9072/fixtures/*)
// at commit 7d097df4.
//
// DIVERGENCES:
//   - fixtures/tsconfig.json uses `"moduleResolution": "bundler"` instead of
//     `"Node"`: typescript-go removed node10 resolution (it reports a removed-option
//     diagnostic). No test resolves a real module, so the cases are unaffected.
//   - The TS "does not report without type information" case
//     (DefaultParserRuleTester) is ported as an ordinary typed valid case: tsgolint
//     always has types. It stays valid because `parseConfig` is undeclared, so the
//     actual value is typed as the error type (any), which is never reported.
//   - No vitest / @jest/globals / bun:test declarations are provided: `expect`,
//     `test`, `it`, `beforeEach` are recognised through their import / require
//     bindings (AST scope model), not through types. A bare global `expect`
//     (valid case without import) stays unresolved, as in TS.
//   - Errors carry the messageId and suggestions as in the TS cases; `data` is
//     not checked by rule_tester (it is part of the message text and snapshots).

package synchronous_exception_assertions

import (
	"path"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

// fixturesDir is this package's fixtures/ directory (TS: S9072/fixtures).
func fixturesDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return path.Join(path.Dir(filename), "fixtures")
}

// reports non-callable values and explicit async callbacks
func TestSynchronousExceptionAssertions(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &SynchronousExceptionAssertionsRule, []rule_tester.ValidTestCase{
		{Code: `
            import { expect } from 'vitest';
            function makeCallback(): () => void { return () => {}; }
            expect(makeCallback()).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            const value: any = 42;
            expect(value).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            const value: unknown = 42;
            expect(value).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            function check<T>(value: T) { expect(value).toThrow(); }
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            expect(Promise.resolve(42)).rejects.toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            expect(Promise.resolve(42)).rejects.not.toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            declare const value: (() => void) | string;
            expect(value).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            declare const value: object;
            expect(value).custom.toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import type { expect } from 'vitest';
            declare const value: object;
            expect(value).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            declare const value: object;
            expect(value).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect as importedExpect } from 'vitest';
            function expect(value: object) { return { toThrow() {} }; }
            expect({}).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            declare const value: object;
            expect(() => value).toThrowError();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            declare const value: object;
            expect(value)['toThrow']();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            expect(async function* stream() { yield 1; }).toThrow();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            declare const value: object;
            expect(value).toThrow().foo();
          `, FileName: "index.ts"},
		{Code: `
            import { expect } from 'vitest';
            declare const value: object;
            expect(value).not().toThrow();
          `, FileName: "index.ts"},
		// does not report without type information (see DIVERGENCES)
		{Code: `
            import { expect } from 'vitest';
            expect(parseConfig()).toThrow();
          `, FileName: "index.ts"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
            import { expect } from 'vitest';
            declare const value: object;
            expect(value, 'must throw').toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            function parseConfig(input: string): object { return {}; }
            expect(parseConfig('input')).toThrow(SyntaxError);
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect } from 'vitest';
            function parseConfig(input: string): object { return {}; }
            expect(() => parseConfig('input')).toThrow(SyntaxError);
          `},
				}},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            function parseConfig(input: string): object { return {}; }
            expect(parseConfig('input')).toThrowError(SyntaxError);
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect } from 'vitest';
            function parseConfig(input: string): object { return {}; }
            expect(() => parseConfig('input')).toThrowError(SyntaxError);
          `},
				}},
			},
		},
		{
			Code: `
            import { expect } from 'bun:test';
            function parseConfig(input: string): object { return {}; }
            expect(parseConfig('input')).toThrowError(SyntaxError);
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect } from 'bun:test';
            function parseConfig(input: string): object { return {}; }
            expect(() => parseConfig('input')).toThrowError(SyntaxError);
          `},
				}},
			},
		},
		{
			Code: `
            import { expect as check } from 'vitest';
            function parseConfig(): object { return {}; }
            check(parseConfig()).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect as check } from 'vitest';
            function parseConfig(): object { return {}; }
            check(() => parseConfig()).toThrow();
          `},
				}},
			},
		},
		{
			Code: `
            import * as vitest from 'vitest';
            declare const value: object;
            vitest.expect(value).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable"},
			},
		},
		{
			Code: `
            const { expect } = require('vitest');
            declare const value: object;
            expect(value).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable"},
			},
		},
		{
			Code: `
            declare const value: object;
            require('vitest').expect(value).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            function parseConfig(): string | number { return ''; }
            expect(parseConfig()).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect } from 'vitest';
            function parseConfig(): string | number { return ''; }
            expect(() => parseConfig()).toThrow();
          `},
				}},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            function loadUser(): Promise<void> { return Promise.resolve(); }
            expect(loadUser()).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            function loadUser(): Promise<void> | object { return Promise.resolve(); }
            expect(loadUser()).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            function parseConfig(input: string): object { return {}; }
            expect(parseConfig('input')).not.toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect } from 'vitest';
            function parseConfig(input: string): object { return {}; }
            expect(() => parseConfig('input')).not.toThrow();
          `},
				}},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            class Config {}
            expect(new Config()).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonCallable", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "wrapInCallback", Output: `
            import { expect } from 'vitest';
            class Config {}
            expect(() => new Config()).toThrow();
          `},
				}},
			},
		},
		{
			Code: `
            import { expect } from 'bun:test';
            expect(async () => { throw new Error('failure'); }).toThrow();
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback"},
			},
		},
		{
			Code: `
            import { expect, test } from 'vitest';
            test('rejects', async () => {
              expect(async () => { throw new Error('failure'); }).toThrow('failure');
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "useRejectionAssertion", Output: `
            import { expect, test } from 'vitest';
            test('rejects', async () => {
              await expect((async () => { throw new Error('failure'); })()).rejects.toThrow('failure');
            });
          `},
				}},
			},
		},
		{
			Code: `
            import { expect, test } from 'vitest';
            test('rejects', async () => {
              expect(async () => { throw new Error('failure'); }).toThrowError('failure');
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "useRejectionAssertion", Output: `
            import { expect, test } from 'vitest';
            test('rejects', async () => {
              await expect((async () => { throw new Error('failure'); })()).rejects.toThrowError('failure');
            });
          `},
				}},
			},
		},
		{
			Code: `
            import { expect, test } from '@jest/globals';
            test('rejects', async () => {
              expect(async () => { throw new Error('failure'); }).not.toThrow(Error);
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "useRejectionAssertion", Output: `
            import { expect, test } from '@jest/globals';
            test('rejects', async () => {
              await expect((async () => { throw new Error('failure'); })()).rejects.not.toThrow(Error);
            });
          `},
				}},
			},
		},
		{
			Code: `
            import { beforeEach, expect } from 'bun:test';
            beforeEach(async () => {
              expect(async function loadUser() { throw new Error('failure'); }).not.toThrow(Error);
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "useRejectionAssertion", Output: `
            import { beforeEach, expect } from 'bun:test';
            beforeEach(async () => {
              await expect((async function loadUser() { throw new Error('failure'); })()).rejects.not.toThrow(Error);
            });
          `},
				}},
			},
		},
		{
			Code: `
            import { expect, test } from 'vitest';
            test.skip('rejects', async () => {
              expect(async () => { throw new Error('failure'); }).toThrow('failure');
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "useRejectionAssertion", Output: `
            import { expect, test } from 'vitest';
            test.skip('rejects', async () => {
              await expect((async () => { throw new Error('failure'); })()).rejects.toThrow('failure');
            });
          `},
				}},
			},
		},
		{
			Code: `
            import { expect, it } from 'vitest';
            it.skip('rejects', async () => {
              expect(async () => { throw new Error('failure'); }).toThrow('failure');
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
					{MessageId: "useRejectionAssertion", Output: `
            import { expect, it } from 'vitest';
            it.skip('rejects', async () => {
              await expect((async () => { throw new Error('failure'); })()).rejects.toThrow('failure');
            });
          `},
				}},
			},
		},
		{
			Code: `
            import { expect, test } from 'vitest';
            test('rejects', async () => {
              function check() {
                expect(async () => { throw new Error('failure'); }).toThrow();
              }
              check();
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback"},
			},
		},
		{
			Code: `
            import { expect, test } from 'vitest';
            test('rejects', () => {
              expect(async () => { throw new Error('failure'); }).toThrow();
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback"},
			},
		},
		{
			Code: `
            import { expect } from 'bun:test';
            function test(name: string, callback: () => Promise<void>) {
              callback();
            }
            test('rejects', async () => {
              expect(async () => { throw new Error('failure'); }).toThrow();
            });
          `,
			FileName: "index.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncCallback"},
			},
		},
	})
}
