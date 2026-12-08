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
// Go translation of SonarJS rules/S5914/unit.test.ts (master @ 7d097df4), with the
// package.json files of rules/S5914/fixtures/{cypress,jasmine,jest,mocha,no-dependency,playwright}.
//
// DIVERGENCES:
//   - Every case runs against this package's fixtures/ directory (tsconfig.json with
//     noEmit, allowJs, checkJs, include **/*). The TS unit test uses
//     NoTypeCheckingRuleTester; here type information is always available, which does not
//     influence this rule. Cases without `filename` run as the tester's default file.ts at
//     the fixtures root (which has no package.json, as in the TS where they rely on
//     explicit imports); the six `fixtures/<name>/test.js` (and `jest/test.ts`) files are
//     virtual files of the test program sitting next to the copied package.json.
//   - The TS tests give no locations, only message ids: a case error is ported as
//     {MessageId}. The `data: { matcher }` of the TS errors and suggestions cannot be
//     checked by the Go rule tester (no data field); the message texts, ranges and
//     suggestion outputs are audited through the snapshot instead.
//   - `suggestions` are ported as Suggestions (MessageId and whole-file Output). An error
//     that has no `suggestions` key in the TS expects no suggestion, which the Go tester
//     also asserts (suggestion count).

package no_trivial_assertions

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

func TestNoTrivialAssertions(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &NoTrivialAssertionsRule, []rule_tester.ValidTestCase{
		{
			FileName: "no-dependency/test.js",
			Code:     `expect(true).toBeTruthy();`,
		},
		{
			FileName: "no-dependency/test.js",
			Code:     `expect(true).to.be.true;`,
		},
		{
			FileName: "no-dependency/test.js",
			Code:     `assert(false);`,
		},
		{
			FileName: "mocha/test.js",
			Code:     `expect(true).toBeTruthy();`,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(isReady()).toBeTruthy();
          `,
		},
		// multi-write let cannot be resolved to a constant
		{
			FileName: "jest/test.js",
			Code:     `let value = true; value = false; expect(value).toBeTruthy();`,
		},
		// single-write let is not resolved either (the write may run after the read inside a callback)
		{
			Code: `
            import { expect } from 'vitest';
            let flag;
            const observer = { complete: () => { flag = true; } };
            observer.complete();
            expect(flag).toBeTruthy();
          `,
		},
		// var with a single write follows the same rule
		{
			FileName: "jest/test.js",
			Code:     `var value = true; expect(value).toBeTruthy();`,
		},
		// const with a destructuring pattern is not resolved
		{
			FileName: "jest/test.js",
			Code:     `const { value } = { value: true }; expect(value).toBeTruthy();`,
		},
		// mutually-recursive const references must not cause a stack overflow
		{
			Code: `
            import { expect } from 'vitest';
            const a = b;
            const b = a;
            expect(a).toBeTruthy();
          `,
		},
		// a read that textually precedes its `const` declaration is a temporal-dead-zone
		// violation: it throws at runtime instead of resolving to the initializer, so the
		// assertion is guaranteed to crash, not to succeed
		{
			Code: `
            import { expect } from 'vitest';
            expect(x).toBeTruthy();
            const x = true;
          `,
		},
		// function parameter has no write expression
		{
			FileName: "jest/test.js",
			Code:     `function f(x) { expect(x).toBeTruthy(); }`,
		},
		// shadowed `undefined` must not be treated as the global constant
		{
			FileName: "jest/test.js",
			Code:     `function f(undefined) { expect(undefined).toBeTruthy(); }`,
		},
		// import binding has no write expression
		{
			Code: `
            import { expect } from 'vitest';
            import { CONST } from './constants';
            expect(CONST).toBeTruthy();
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(count()).toBe(0);
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(getUser()).toEqual({ id: 1 });
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(1 + 1).toEqual(2);
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(Math.sqrt(144)).toStrictEqual(12);
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.ok(loadConfig());
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.fail("should not be called");
          `,
		},
		// `1` and `'1'` are loosely equal, so the negated `notDeepEqual` always fails
		{
			Code: `
            import assert from 'node:assert';
            assert.notDeepEqual(1, '1');
          `,
		},
		// a shadowed `assert` parameter isn't traceable back to an import, so whether it's the
		// strict or non-strict variant is unknown — deepEqual/notDeepEqual must stay unresolved
		// rather than guessing non-strict
		{
			Code: `
            import assert from 'node:assert/strict';
            function run(assert) {
              assert.deepEqual(1, '1');
            }
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.deepEqual(getValue(), {});
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.deepStrictEqual(getUser(), {});
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(Boolean(value)).toBeTruthy();
          `,
		},
		{
			Code: `
            import { expect } from 'chai';
            expect(getValue()).to.deep.equal({});
          `,
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.deepEqual(getValue(), {});
          `,
		},
		// loose equality can coerce a fresh reference to a primitive, so this is not trivially determined
		{
			Code: `
            import { assert } from 'chai';
            assert.equal([], false);
          `,
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(getValue()).should('be.true');`,
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(getValue()).should('be.null');`,
		},
		{
			Code: `
            import { expect } from '@playwright/test';
            expect(page.locator('h1')).toHaveText('Hello');
          `,
		},
		// awaited dynamic imports: non-constant actual must not be flagged
		{
			Code: `const { expect } = await import('vitest');
            expect(getValue()).toBeTruthy();`,
		},
		{
			Code: `const assert = await import('node:assert');
            assert.ok(getValue());`,
		},
		// identity comparison with primitives is meaningful — null/undefined are not fresh references
		{
			Code: `
            import { expect } from 'vitest';
            expect(getValue()).not.toBe(null);
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(getValue()).not.toBe(undefined);
          `,
		},
		// chai expect-style: actual is a function call, not constant
		{
			Code: `
            import { expect } from 'chai';
            expect(getValue()).to.be.true;
          `,
		},
		// `.true`/`isTrue`/`isFalse` are strict: a truthy-but-not-`true` (or falsy-but-not-`false`)
		// value always fails such an assertion, unlike a plain truthy/falsy check
		{
			Code: `
            import { expect } from 'chai';
            expect(1).to.be.true;
          `,
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.isTrue(1);
          `,
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.isFalse(0);
          `,
		},
		// chai should-style: actual is a function call, not constant
		{
			Code: `
            import 'chai/register-should';
            getValue().should.not.be.null;
          `,
		},
		// identity comparison with non-fresh primitives is meaningful across libraries
		{
			Code: `
            import { expect } from 'chai';
            expect(getValue()).to.equal(null);
          `,
		},
		{
			Code: `
            import 'chai/register-should';
            getValue().should.equal(undefined);
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.strictEqual(getValue(), null);
          `,
		},
		// chai expect with optional message argument
		{
			Code: `
            import { expect } from 'chai';
            expect(getValue(), 'should match').to.equal(null);
          `,
		},
		// typeof on a non-constant identifier is not a constant
		{
			Code: `
            import { expect } from 'vitest';
            expect(typeof getValue()).toBeTruthy();
          `,
		},
		// guaranteed to always fail: self-correcting, so no longer reported
		{
			Code: `
            import { expect } from 'vitest';
            expect(undefined).toBeDefined();
          `,
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(null).not.toBeNull();
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert(false);
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert(false, "should not be called");
          `,
		},
		{
			Code: `const { expect } = await import('vitest');
            expect(null).not.toBeNull();`,
		},
		{
			Code: `const assert = await import('node:assert');
            assert.ok(false);`,
		},
		// -1 is truthy, so this assertion always fails
		{
			Code: `
            import { expect } from 'vitest';
            expect(-1).toBeFalsy();
          `,
		},
		{
			Code: `
            import assert from 'node:assert/strict';
            assert.ok(false);
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.strictEqual(1, 2);
          `,
		},
		{
			Code: `
            import { expect } from 'chai';
            expect(undefined).to.exists;
          `,
		},
		// chai's `.exist` requires not-null AND not-undefined, so this always fails
		{
			Code: `
            import { expect } from 'chai';
            expect(null).to.exist;
          `,
		},
		{
			Code: `
            import assert from 'node:assert';
            const flag = false;
            assert(flag);
          `,
		},
		// the reported false-positive pattern: an intentional "unreachable code" sentinel
		{
			Code: `
            import { expect } from 'vitest';
            expect(true).toBe(false);
          `,
		},
		// strict equality uses Object.is semantics: NaN is equal to itself, so negating always fails
		{
			Code: `
            import { expect } from 'vitest';
            expect(0 / 0).not.toBe(0 / 0);
          `,
		},
		// strict equality uses Object.is semantics: -0 and 0 are distinct, so this always fails
		{
			Code: `
            import { expect } from 'vitest';
            expect(-0).toBe(0);
          `,
		},
		// node:assert's strictEqual also compares with Object.is
		{
			Code: `
            import assert from 'node:assert';
            assert.strictEqual(-0, 0);
          `,
		},
		// jasmine's toBe compares with === (unlike jest-like styles): NaN === NaN is false
		{
			FileName: "jasmine/test.js",
			Code:     `expect(0 / 0).toBe(0 / 0);`,
		},
		// a freshly-created reference is always truthy, so negating the predicate always fails
		{
			Code: `
            import { expect } from 'vitest';
            expect({}).not.toBeTruthy();
          `,
		},
		// bitwise NOT isn't in the constness-preserving allowlist
		{
			Code: `
            import { expect } from 'vitest';
            expect(~1).toBeTruthy();
          `,
		},
		// unary plus on a BigInt throws at evaluation time, so it can't be resolved
		{
			Code: `
            import { expect } from 'vitest';
            expect(+10n).toBeTruthy();
          `,
		},
		// mixing BigInt and Number throws at evaluation time
		{
			Code: `
            import { expect } from 'vitest';
            expect(1 + 10n).toBe(11);
          `,
		},
		// operators outside the supported evaluator map aren't constant-folded
		{
			Code: `
            import { expect } from 'vitest';
            expect(1 instanceof Number).toBeTruthy();
          `,
		},
		// a non-constant left operand can't be resolved
		{
			Code: `
            import { expect } from 'vitest';
            expect(getValue() + 1).toBe(5);
          `,
		},
		// a non-constant right operand can't be resolved
		{
			Code: `
            import { expect } from 'vitest';
            expect(1 + getValue()).toBe(5);
          `,
		},
	}, []rule_tester.InvalidTestCase{
		// negated comparisons of mismatched constants are guaranteed to succeed
		{
			Code: `
            import assert from 'node:assert';
            assert.notStrictEqual(1, 2);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(1).not.toBe(2);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(true).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(0).toBeFalsy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// negated predicate on a constant is guaranteed to succeed
		{
			Code: `
            import { expect } from 'vitest';
            expect(undefined).not.toBeDefined();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect({}).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(class {}).toBeDefined();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(getValue()).toBe({});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { expect } from 'vitest';
            expect(getValue()).toEqual({});
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect([]).not.toBe(getValue());
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { expect } from 'vitest';
            expect([]).not.toEqual(getValue());
          `,
						},
					},
				},
			},
		},
		{
			FileName: "jest/test.js",
			Code:     `expect(true).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "jasmine/test.js",
			Code:     `expect(true).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "jasmine/test.js",
			Code:     `expect(getValue()).toBe({});`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output:    `expect(getValue()).toEqual({});`,
						},
					},
				},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.ok("ready");
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.ok(function handler() {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.strictEqual(getValue(), {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import assert from 'node:assert';
            assert.deepStrictEqual(getValue(), {});
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.notStrictEqual(getItems(), []);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import assert from 'node:assert';
            assert.notDeepStrictEqual(getItems(), []);
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.strictEqual(getValue(), new Value());
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import assert from 'node:assert';
            assert.deepStrictEqual(getValue(), new Value());
          `,
						},
					},
				},
			},
		},
		// no suggestion: `same` is a bare call reference to an aliased import, so there's no
		// single member-name edit that would fix it without touching the import too
		{
			Code: `
            import { strictEqual as same } from 'node:assert';
            same(getValue(), {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshIdentity"},
			},
		},
		{
			Code: `
            import { expect } from 'chai';
            expect(true).to.be.true;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'chai';
            expect(true).to.be.ok;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'chai';
            expect(getValue()).to.equal({});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { expect } from 'chai';
            expect(getValue()).to.eql({});
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.ok("ready");
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// `isTrue`/`isFalse` are strict (=== true/false), unlike `ok`, which accepts any truthy/falsy value
		{
			Code: `
            import { assert } from 'chai';
            assert.isTrue(true);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.isFalse(false);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.strictEqual(getValue(), {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { assert } from 'chai';
            assert.deepEqual(getValue(), {});
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import 'chai/register-should';
            "done".should.be.ok;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import 'chai/register-should';
            getValue().should.equal({});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import 'chai/register-should';
            getValue().should.eql({});
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import 'chai/register-should';
            ({}).should.be.ok;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		{
			Code: `
            import { expect } from '@playwright/test';
            expect(true).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "playwright/test.js",
			Code:     `expect(true).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `expect(true).to.be.true;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `assert.strictEqual(getValue(), {});`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output:    `assert.deepEqual(getValue(), {});`,
						},
					},
				},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(true).should('be.true');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(null).should('be.null');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(undefined).should('be.undefined');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(false).should('not.be.ok');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(true).should('exist').and('be.true');`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
				{MessageId: "issue"},
			},
		},
		{
			FileName: "cypress/test.js",
			Code:     `cy.wrap(getValue()).should('equal', {});`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output:    `cy.wrap(getValue()).should('deep.equal', {});`,
						},
					},
				},
			},
		},
		// awaited dynamic imports are detected the same as static imports
		{
			Code: `const { expect } = await import('vitest');
            expect(true).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `const { expect } = await import('vitest');
            expect(getValue()).toBe({});`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `const { expect } = await import('vitest');
            expect(getValue()).toEqual({});`,
						},
					},
				},
			},
		},
		{
			Code: `const assert = await import('node:assert');
            assert.strictEqual(getValue(), {});`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `const assert = await import('node:assert');
            assert.deepStrictEqual(getValue(), {});`,
						},
					},
				},
			},
		},
		// unary expressions produce constant values
		{
			Code: `
            import { expect } from 'vitest';
            expect(!false).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.ok(!false);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// logical expressions produce constant values
		{
			Code: `
            import { expect } from 'vitest';
            expect(true && false).toBeFalsy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(null ?? 'x').toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// NewExpression on the actual side
		{
			Code: `
            import { expect } from 'vitest';
            expect(new Map()).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		// template literal
		{
			Code: `
            import { expect } from 'vitest';
            expect(` + "`" + `hello` + "`" + `).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// node:assert/strict module
		{
			Code: `
            import assert from 'node:assert/strict';
            assert.strictEqual(getValue(), {});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import assert from 'node:assert/strict';
            assert.deepStrictEqual(getValue(), {});
          `,
						},
					},
				},
			},
		},
		// chai assert: fresh reference on the actual side
		{
			Code: `
            import { assert } from 'chai';
            assert.notStrictEqual({}, getValue());
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { assert } from 'chai';
            assert.notDeepEqual({}, getValue());
          `,
						},
					},
				},
			},
		},
		// chai should-style with negation
		{
			Code: `
            import 'chai/register-should';
            getValue().should.not.equal({});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import 'chai/register-should';
            getValue().should.not.eql({});
          `,
						},
					},
				},
			},
		},
		// chai assert strict equality against fresh references is still trivial
		{
			Code: `
            import { assert } from 'chai';
            assert.strictEqual(getValue(), /value/);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { assert } from 'chai';
            assert.deepEqual(getValue(), /value/);
          `,
						},
					},
				},
			},
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.notStrictEqual(getItems(), new Set());
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { assert } from 'chai';
            assert.notDeepEqual(getItems(), new Set());
          `,
						},
					},
				},
			},
		},
		// chai expect with optional message argument is still analyzed
		{
			Code: `
            import { expect } from 'chai';
            expect(true, 'should be true').to.be.true;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'chai';
            expect(getValue(), 'msg').to.equal({});
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { expect } from 'chai';
            expect(getValue(), 'msg').to.eql({});
          `,
						},
					},
				},
			},
		},
		// identity comparison of two constant primitives is statically known
		{
			Code: `
            import { expect } from 'vitest';
            expect(true).toBe(true);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// strict equality uses Object.is semantics: NaN is equal to itself
		{
			Code: `
            import { expect } from 'vitest';
            expect(0 / 0).toBe(0 / 0);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// node:assert's strictEqual also compares with Object.is
		{
			Code: `
            import assert from 'node:assert';
            assert.strictEqual(0 / 0, 0 / 0);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// jasmine's toBe compares with === (unlike jest-like styles): -0 === 0 is true
		{
			FileName: "jasmine/test.js",
			Code:     `expect(-0).toBe(0);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import assert from 'node:assert';
            assert.deepEqual(1, '1');
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// negated loose comparison: `1` and `2` are loosely unequal, so `notDeepEqual` always succeeds
		{
			Code: `
            import assert from 'node:assert';
            assert.notDeepEqual(1, 2);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import 'cypress';
            import assert from 'node:assert';
            assert.deepEqual(1, '1');
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// regex literals create a fresh RegExp on each evaluation
		{
			Code: `
            import { expect } from 'vitest';
            expect(/foo/).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(getValue()).toBe(/foo/);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "freshIdentity",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "suggestDeepEquality",
							Output: `
            import { expect } from 'vitest';
            expect(getValue()).toEqual(/foo/);
          `,
						},
					},
				},
			},
		},
		// void X is always undefined
		{
			Code: `
            import { expect } from 'vitest';
            expect(void getValue()).toBeUndefined();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// typeof of a constant is constant
		{
			Code: `
            import { expect } from 'vitest';
            expect(typeof undefined).toBe('undefined');
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// chai BDD `.exist` requires not-null AND not-undefined: fresh reference predicates
		// and negated `notExists` still resolve correctly with the stricter `exists` predicate
		{
			Code: `
            import { expect } from 'chai';
            expect({}).to.exist;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "freshPredicate"},
			},
		},
		{
			Code: `
            import { assert } from 'chai';
            assert.notExists(null);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// const-bound boolean primitive (jest fixture, predicate)
		{
			FileName: "jest/test.js",
			Code:     `const value = true; expect(value).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// TypeScript-annotated const with a binary expression initializer
		{
			FileName: "jest/test.ts",
			Code:     `const limit: number = 10 + 5; expect(limit).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// const bound to a unary expression on a constant
		{
			Code: `
            import { expect } from 'vitest';
            const negated = !true;
            expect(negated).toBeFalsy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// const bound to a logical expression on constants (chai)
		{
			Code: `
            import { expect } from 'chai';
            const both = true && false;
            expect(both).to.be.false;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// const bound to a template literal without interpolation (jasmine)
		{
			FileName: "jasmine/test.js",
			Code:     `const greeting = ` + "`" + `hello` + "`" + `; expect(greeting).toBeTruthy();`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// identity comparison following a chain of consts
		{
			Code: `
            import { expect } from 'vitest';
            const a = 1;
            const b = a;
            expect(b).toBe(1);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// the same identifier appearing in both operands of the initializer's binary expression
		// must not be mistaken for a cycle
		{
			Code: `
            import { expect } from 'vitest';
            const a = 5;
            const x = a + a;
            expect(x).toBe(10);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// a read textually preceding its `const` declaration but deferred into a callback runs
		// after the declaration executes, so it's not a temporal-dead-zone violation and the
		// binding must still resolve
		{
			Code: `
            import { expect } from 'vitest';
            test('x', () => {
              expect(answer).toBe(42);
            });
            const answer = 42;
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// expected-side const with a binary expression initializer (chai)
		{
			Code: `
            import { expect } from 'chai';
            const total = 4 * 25;
            expect(100).to.equal(total);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// remaining arithmetic operators are constant-folded the same way
		{
			Code: `
            import { expect } from 'vitest';
            expect(5 - 2).toBe(3);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(10 / 2).toBe(5);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(10 % 3).toBe(1);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 ** 3).toBe(8);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// nested (in)equality operators are constant-folded the same way
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 === 2).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 !== 3).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 == '2').toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 != 3).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// relational operators are constant-folded the same way
		{
			Code: `
            import { expect } from 'vitest';
            expect(1 < 2).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 <= 2).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 > 1).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(2 >= 2).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// bitwise operators are constant-folded the same way
		{
			Code: `
            import { expect } from 'vitest';
            expect(1 << 2).toBe(4);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(8 >> 2).toBe(2);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(8 >>> 1).toBe(4);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(6 & 3).toBe(2);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(4 | 1).toBe(5);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		{
			Code: `
            import { expect } from 'vitest';
            expect(5 ^ 1).toBe(4);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// logical OR is constant-folded the same way as AND and ??
		{
			Code: `
            import { expect } from 'vitest';
            expect(0 || 5).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// unary plus coerces a resolvable operand to a number
		{
			Code: `
            import { expect } from 'vitest';
            expect(+'5').toBe(5);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// && short-circuits on a falsy left operand without needing the right one
		{
			Code: `
            import { expect } from 'vitest';
            expect(false && getValue()).toBeFalsy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// || short-circuits on a truthy left operand without needing the right one
		{
			Code: `
            import { expect } from 'vitest';
            expect(true || getValue()).toBeTruthy();
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
		// ?? short-circuits on a non-nullish left operand without needing the right one
		{
			Code: `
            import { expect } from 'vitest';
            expect(5 ?? getValue()).toBe(5);
          `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue"},
			},
		},
	})
}
