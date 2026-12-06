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
// Go translation of SonarJS rules/S5845/unit.test.ts (and rules/S5845/fixtures/*)
// at commit 7d097df4.
//
// DIVERGENCES:
//   - The TS "does not report without type information" case
//     (NoTypeCheckingRuleTester) is not ported: tsgolint always provides type
//     information, so the same code (`expect(title).toBe(count)`, string vs number)
//     is reported here.
//   - The default TS RuleTester cases run against tsgolint's shared
//     internal/rules/fixtures (file.ts, tsconfig.json: strict, lib es2015/es2017/
//     esnext/DOM, types []). No package.json there declares a test framework, so
//     every case relies on its explicit imports, as the TS cases do.
//   - The JavaScript cases run against this package's fixtures/ directory
//     (placeholder.js, tsconfig.json and package.json copied verbatim from the TS
//     fixtures). The package.json dependency `jasmine-node` makes the global
//     `expect(...)` of the valid JS case a jasmine assertion, as in TS (the case
//     stays valid because `date` is monkey-patched).
//   - No @types/vitest, @types/chai, cypress or @types/node declarations are
//     provided (the TS test environment may resolve them from node_modules): the
//     rule matches `expect`, `cy`, `assert`, `should` by name and resolves imports
//     through the AST scope model, so it does not need them. Imported values whose
//     module cannot be resolved are typed `any` by the checker, which only matters
//     for the `vi.fn` valid case (still valid: `any` is indeterminate).
//   - Errors carry the messageId only, as in the TS cases.

package no_incompatible_assertion_types

import (
	"path"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// jsFixturesDir is this package's fixtures/ directory (TS: S5845/fixtures).
func jsFixturesDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return path.Join(path.Dir(filename), "fixtures")
}

func TestNoIncompatibleAssertionTypes(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoIncompatibleAssertionTypesRule, []rule_tester.ValidTestCase{
		{Code: `
            import { expect, test } from 'vitest';

            test('matching types', () => {
              const count: number = 1;
              const title: string = '1';
              const enabled: boolean = true;

              expect(title).toBe(String(count));
              expect(enabled).toEqual(true);
            });
          `},
		{Code: `
            import { expect } from 'vitest';

            const count = 42;
            const title = 'ready';
            expect(count).toBe(42);
            expect(title).toBe('other');
          `},
		{Code: `
            import { expect } from 'vitest';

            const value: string | number = Math.random() > 0.5 ? 'hello' : 42;
            expect(value).toBe(42);
            expect(value).toBe('hello');
          `},
		{Code: `
            import { expect } from 'vitest';

            const actual: number | string = Math.random() > 0.5 ? 1 : 'hello';
            const expected: boolean | string = Math.random() > 0.5 ? true : 'world';
            expect(actual).toBe(expected);
          `},
		{Code: `
            import { expect } from 'vitest';

            const result: any = readValue();
            const value: unknown = readValue();
            expect(result).toBe(42);
            expect(value).toEqual('ready');
          `},
		{Code: `
            import { expect } from 'vitest';

            declare function readValue(): any;

            let value: number = 1;
            value = readValue();
            expect(value).toBe('1');
          `},
		{Code: `
            import { expect } from 'vitest';

            declare function readValue(): any;

            let value: number = 1;

            function mutate() {
              value = readValue();
            }

            mutate();
            expect(value).toBe('1');
          `},
		{Code: `
            import { expect } from 'vitest';

            declare function readValue(): any;

            let user: { id: number } = { id: 1 };
            user = readValue();
            expect(user.id).toBe('1');
          `},
		{Code: `
            import { expect } from 'vitest';

            function same<T>(actual: T, expected: number) {
              expect(actual).toBe(expected);
            }
          `},
		{Code: `
            import { expect } from 'vitest';

            const user = { id: 1, name: 'Alice' };
            expect(user).toStrictEqual({ id: 1, name: 'Alice' });
          `},
		{Code: `
            import { expect, vi } from 'vitest';

            const mockedNumber = vi.fn((): number => 1);
            mockedNumber.mockReturnValue(undefined as never);
            expect(mockedNumber()).toBe(undefined);
          `},
		{Code: `
            import { expect } from 'vitest';

            expect(null).toBe(true);
          `},
		{Code: `
            import assert from 'node:assert/strict';

            const startedAt: Date = new Date();
            assert.strictEqual(startedAt, 1);
          `},
		{Code: `
            import assert from 'node:assert';

            const count = 1;
            const title = '1';
            assert.equal(count, title);
            assert.notEqual(count, title);
          `},
		{Code: `
            import assert from 'node:assert';

            const count: number = 1;
            const title: string = '1';
            assert.deepEqual(count, title);
            assert.notDeepEqual(count, title);
          `},
		{Code: `
            import assert from 'node:assert';
            import assertStrict from 'node:assert/strict';

            const count: number = 1;
            const title: string = '1';
            assert.deepEqual(count, title);
            assertStrict.ok(count);
          `},
		{Code: `
            import 'cypress';
            import assert from 'node:assert';

            const count: number = 1;
            const title: string = '1';
            assert.deepEqual(count, title);
          `},
		{Code: `
            import { assert } from 'chai';

            const price = 19.99;
            assert.equal(price, '19.99');
          `},
		{Code: `
            import { expect } from 'chai';

            const version: number = 3;
            expect(version).to.equal(3);
          `},
		{Code: `
            import { expect } from 'chai';

            let messageErrorValue = false;

            try {
              throw 'boo!';
            } catch (e) {
              messageErrorValue = e;
            }

            expect(messageErrorValue).to.equal('boo!');
          `},
		{Code: `
            import { expect } from 'vitest';

            const id: number = 123;
            const otherId: number = 123;
            const name: string = '123';

            expect(id).toEqual(otherId);
            expect(name).toStrictEqual('123');
          `},
		{Code: `
            import assert from 'node:assert';

            const port: number = 8080;
            const portCopy: number = 8080;

            assert.deepStrictEqual(port, portCopy);
          `},
		{Code: `
            import { expect } from 'chai';

            const versionText: string = '3';

            expect(versionText).to.deep.equal('3');
            expect(versionText).to.eql('3');
          `},
		{Code: `
            import 'cypress';

            const count: number = 1;
            const otherCount: number = 1;

            cy.wrap(count).should('deep.equal', otherCount);
            cy.wrap(count).should('not.deep.equal', 2);
          `},
		{Code: `
            import 'chai/register-should';

            const timeout: number = 1000;
            timeout.should.equal(1000);
          `},
		{Code: `
            import { expect } from 'vitest';

            const value = 1;
            expect(value).toBeTruthy();
          `},
		// intersection type is not classifiable to a primitive family — stay silent
		{Code: `
            import { expect } from 'vitest';

            type UserId = number & { readonly _brand: unique symbol };
            const id = 1 as UserId;
            expect(id).toBe('hello');
          `},
		// void return type maps to 'undefined', which is conservative — stay silent
		{Code: `
            import { expect } from 'vitest';

            function reset(): void {}
            expect(reset()).toBe(true);
          `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
            import { expect, test } from 'vitest';

            test('assertions on dissimilar types', () => {
              const count: number = 1;
              const title: string = '1';
              const enabled: boolean = true;

              expect(title).toBe(count);
              expect(enabled).not.toEqual('true');
            });
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import assert from 'node:assert/strict';
            import test from 'node:test';

            test('assertions on dissimilar types', () => {
              const count: number = 1;
              const title: string = '1';
              const enabled: boolean = true;

              assert.deepEqual(count, title);
              assert.notDeepEqual(enabled, 1);
              assert.deepStrictEqual(count, title);
              assert.notDeepStrictEqual(enabled, 1);
            });
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            const id: number = 123;
            const name: string = '123';
            const score: number = 10;
            const scoreText: string = '10';

            expect(id).toEqual(name);
            expect(score).toStrictEqual(scoreText);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            function getCount(): number {
              return 1;
            }

            expect(getCount()).toBe('1');
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            let value: number | string = 1;
            value = 'ready';

            expect(value).toBe(true);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            let value: number | string;

            if (Math.random() > 0.5) {
              value = 'ready';
            } else {
              value = 1;
            }

            if (typeof value === 'string') {
              expect(value).toBe(true);
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            let user: { id: string } | { id: number };

            if (Math.random() > 0.5) {
              user = { id: 'ready' };
            } else {
              user = { id: 1 };
            }

            if (typeof user.id === 'string') {
              expect(user.id).toBe(true);
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            const token: symbol = Symbol('token');
            expect(token).toBe(1);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { assert } from 'chai';

            const quantity: number = 2;
            const quantityText: string = '2';
            const inStock: boolean = true;

            assert.deepEqual(quantity, quantityText);
            assert.notDeepEqual(inStock, 1);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'chai';

            const version: number = 3;
            const versionText: string = '3';
            const deprecated: boolean = false;

            expect(version).to.deep.equal(versionText);
            expect(deprecated).to.eql(version);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import 'chai/register-should';

            const timeout: number = 1000;
            const timeoutText: string = '1000';

            timeout.should.deep.equal(timeoutText);
            timeout.should.deep.equal('1000');
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from '@playwright/test';

            const pageTitle: string = 'Home';
            const expectedCount: number = 1;
            expect(pageTitle).toBe(expectedCount);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import 'cypress';

            const id: number = 1;
            const idText: string = '1';
            cy.wrap(id).should('deep.equal', idText);
            cy.wrap(true).should('deep.equal', id);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import 'cypress';

            const count: number = 1;
            const label: string = '1';
            cy.wrap(count).should('not.deep.equal', label);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            const big: bigint = 1n;
            const count: number = 1;
            expect(big).toBe(count);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';

            const token: symbol = Symbol('token');
            const name: string = 'token';
            expect(token).toBe(name);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
	})
}

// reports assertions comparing incompatible types in JavaScript files when type
// checking is available
func TestNoIncompatibleAssertionTypesJavaScript(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(jsFixturesDir(), "tsconfig.json", t, &NoIncompatibleAssertionTypesRule, []rule_tester.ValidTestCase{
		{Code: `
            var date = new Date(0);
            date.toISOString = function () {
              return 1;
            };

            expect(date.toJSON()).toBe(1);
          `, FileName: "placeholder.js"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
            import { expect } from 'vitest';

            /** @type {number} */
            const count = 1;
            /** @type {string} */
            const title = '1';

            expect(count).toBe(title);
          `,
			FileName: "placeholder.js",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "incompatibleStaticTypes"},
			},
		},
	})
}
