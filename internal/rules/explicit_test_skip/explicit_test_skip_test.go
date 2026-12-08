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
// Go translation of SonarJS rules/S8968/unit.test.ts and rules/S8968/cb.test.ts
// (master @ 7d097df4), with the comment-based fixtures bun.fixture.js,
// node-test.fixture.js, playwright.fixture.js, vitest.fixture.js,
// vitest.fixture.ts, fixtures/mocha/mocha.fixture.js and
// fixtures/mocha/edge-cases.fixture.js, and the package.json files of
// fixtures/jest-and-mocha, fixtures/jest-and-playwright and fixtures/mocha.
//
// DIVERGENCES:
//   - Every case runs against this package's fixtures/ directory (its own
//     tsconfig.json with noEmit, include **/*). The TS unit tests use
//     DefaultParserRuleTester (no types); here type information is always
//     available, which does not influence this rule.
//   - Cases without `filename` use the tester's default file.ts; JavaScript
//     comment-based fixtures run as repro.js. The TS fixtures bun, node-test,
//     playwright and vitest sit outside a package; here they sit in fixtures/ which
//     has no package.json, so they rely on their explicit imports as in TS.
//     fixtures/mocha/*.js run under fixtures/mocha/package.json (mocha dependency);
//     the jest-and-mocha / jest-and-playwright cases use their package.json copies.
//     Their file names (checkout.spec.ts, reorder.spec.ts, mocha/*.fixture.js)
//     are virtual files of the test program.
//   - Each comment-based fixture is one invalid case holding the whole file, with
//     one error per `// Noncompliant` (Line = the marked line). The `[[qfN]]`
//     quickfixes are Suggestions whose Output is the whole file after the edit
//     (identical to the TS unit-test outputs); an issue without `[[qf]]` expects
//     no suggestion. The `{{message}}` texts are checked through the message id
//     (and through the snapshot).
//   - The two ports of the same case (unit test and fixture) are kept as written.

package explicit_test_skip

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

func TestExplicitTestSkip(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &ExplicitTestSkipRule, []rule_tester.ValidTestCase{
		{Code: `
import { it, expect } from '@jest/globals';
it('reorders columns', async () => {
  if (readOnlyMode) {
    return;
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`},
		{Code: `
import 'jasmine';
it('reorders columns', function () {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`},
		{Code: `
import test from 'ava';
test('reorders columns', t => {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  t.deepEqual(db.columns, ['a', 'b']);
});
`},
		{Code: `
import { test } from 'qunit';
test('reorders columns', function (assert) {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
`},
		{Code: `
it('reorders columns', function () {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`},
	}, []rule_tester.InvalidTestCase{
		{
			FileName: "jest-and-playwright/checkout.spec.ts",
			Code: `
import { test } from '@playwright/test';
test('checkout', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await page.click('#reorder');
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "playwright", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPlaywrightSkip", Output: `
import { test } from '@playwright/test';
test('checkout', async ({ page }) => {
  test.skip(readOnlyMode);
  await page.click('#reorder');
});
`}}},
			},
		},
		{
			FileName: "jest-and-mocha/reorder.spec.ts",
			Code: `
import { it } from 'mocha';
it('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "mocha", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestMochaSkip", Output: `
import { it } from 'mocha';
it('reorders columns', function () {
  if (readOnlyMode) { this.skip(); }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`}}},
			},
		},
		{
			Code: `
import { it as mochaIt } from 'mocha';
mochaIt.only('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "mocha", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestMochaSkip", Output: `
import { it as mochaIt } from 'mocha';
mochaIt.only('reorders columns', function () {
  if (readOnlyMode) { this.skip(); }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`}}},
			},
		},
		{
			Code: `
import { test } from '@playwright/test';
test('reorders columns', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await page.click('#reorder');
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "playwright", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPlaywrightSkip", Output: `
import { test } from '@playwright/test';
test('reorders columns', async ({ page }) => {
  test.skip(readOnlyMode);
  await page.click('#reorder');
});
`}}},
			},
		},
		{
			Code: `
import { test as t } from '@playwright/test';
t('reorders columns', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await page.click('#reorder');
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "playwright", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPlaywrightSkip", Output: `
import { test as t } from '@playwright/test';
t('reorders columns', async ({ page }) => {
  t.skip(readOnlyMode);
  await page.click('#reorder');
});
`}}},
			},
		},
		{
			Code: `
import test from 'node:test';
test('reorders columns', t => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nodeTest", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestNodeTestSkip", Output: `
import test from 'node:test';
test('reorders columns', t => {
  if (readOnlyMode) { t.skip(); return; }
  db.reorderColumns();
});
`}}},
			},
		},
		{
			Code: `
import test from 'node:test';
test('reorders columns', () => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nodeTest"},
			},
		},
		{
			Code: `
import { it } from 'vitest';
it('reorders columns', async ({ skip }) => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "vitest", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestVitestSkip", Output: `
import { it } from 'vitest';
it('reorders columns', async ({ skip }) => {
  if (readOnlyMode) { skip(); }
  await db.reorderColumns();
});
`}}},
			},
		},
		{
			Code: `
import { it } from 'vitest';
it('reorders columns', async ({ skip: mySkip }) => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "vitest", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestVitestSkip", Output: `
import { it } from 'vitest';
it('reorders columns', async ({ skip: mySkip }) => {
  if (readOnlyMode) { mySkip(); }
  await db.reorderColumns();
});
`}}},
			},
		},
		{
			Code: `
import { it } from 'vitest';
it('reorders columns', async (ctx) => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "vitest", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestVitestSkip", Output: `
import { it } from 'vitest';
it('reorders columns', async (ctx) => {
  if (readOnlyMode) { ctx.skip(); }
  await db.reorderColumns();
});
`}}},
			},
		},
		{
			Code: `
import { it } from 'vitest';
it('reorders columns', async () => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  await db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "vitest"},
			},
		},
		{
			Code: `
import { test } from 'bun:test';
test('reorders columns', () => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "bun", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestBunSkipIf", Output: `
import { test } from 'bun:test';
test.skipIf(readOnlyMode)('reorders columns', () => {
  db.reorderColumns();
});
`}}},
			},
		},
		{
			Code: `
import { test } from 'bun:test';
test.only('reorders columns', () => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "bun"},
			},
		},
		{
			Code: `
import { it } from 'mocha';
it('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "mocha", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestMochaSkip", Output: `
import { it } from 'mocha';
it('reorders columns', function () {
  if (readOnlyMode) { this.skip(); }
  db.reorderColumns();
});
`}}},
			},
		},
		{
			Code: `
import { it } from 'mocha';
it('reorders columns', () => {
  if (readOnlyMode) {
    return; // Noncompliant
  }
  db.reorderColumns();
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "mocha"},
			},
		},
		{
			FileName: "repro.js",
			Code: `import { test, expect } from 'bun:test';

test('reorders columns', () => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Move the condition to ` + "`" + `test.skipIf()` + "`" + ` instead of returning early.}}
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Move the condition to ` + "`" + `test.skipIf()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// del@qf1@-1
// edit@qf1@-2 {{test.skipIf(readOnlyMode)('reorders columns', () => {}}

// Bun has no in-body skip; the fix moves the condition to the declaration.
// The chained call below is invisible to this rule (see edge-cases fixture).
test.skipIf(readOnlyMode)('reorders columns', () => {
  db.reorderColumns(); // Compliant
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "bun", Line: 5, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestBunSkipIf", Output: `import { test, expect } from 'bun:test';

test.skipIf(readOnlyMode)('reorders columns', () => {
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Move the condition to ` + "`" + `test.skipIf()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// del@qf1@-1
// edit@qf1@-2 {{test.skipIf(readOnlyMode)('reorders columns', () => {}}

// Bun has no in-body skip; the fix moves the condition to the declaration.
// The chained call below is invisible to this rule (see edge-cases fixture).
test.skipIf(readOnlyMode)('reorders columns', () => {
  db.reorderColumns(); // Compliant
  expect(db.columns).toEqual(['a', 'b']);
});
`}}},
			},
		},
		{
			FileName: "repro.js",
			Code: `import test from 'node:test';
import assert from 'node:assert/strict';

test('reorders columns', t => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning early.}}
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
// fix@qf1 {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { t.skip(); return; }}}

// The message must not assume the context parameter is named ` + "`" + `t` + "`" + `.
test('reorders columns', context => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning early.}}
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
// fix@qf2 {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  if (readOnlyMode) { context.skip(); return; }}}

test('reorders columns', t => {
  if (readOnlyMode) {
    t.skip('Reordering is disabled in read-only mode'); // Compliant
    return;
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});

// node:test's static 3-argument form: ` + "`" + `test(name, { skip: cond }, fn)` + "`" + `.
test('reorders columns', { skip: readOnlyMode }, t => {
  db.reorderColumns(); // Compliant, the guard-return shape is absent here
  assert.deepEqual(db.columns, ['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nodeTest", Line: 6, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestNodeTestSkip", Output: `import test from 'node:test';
import assert from 'node:assert/strict';

test('reorders columns', t => {
  if (readOnlyMode) { t.skip(); return; }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
// fix@qf1 {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { t.skip(); return; }}}

// The message must not assume the context parameter is named ` + "`" + `t` + "`" + `.
test('reorders columns', context => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning early.}}
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
// fix@qf2 {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  if (readOnlyMode) { context.skip(); return; }}}

test('reorders columns', t => {
  if (readOnlyMode) {
    t.skip('Reordering is disabled in read-only mode'); // Compliant
    return;
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});

// node:test's static 3-argument form: ` + "`" + `test(name, { skip: cond }, fn)` + "`" + `.
test('reorders columns', { skip: readOnlyMode }, t => {
  db.reorderColumns(); // Compliant, the guard-return shape is absent here
  assert.deepEqual(db.columns, ['a', 'b']);
});
`}}},
				{MessageId: "nodeTest", Line: 19, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestNodeTestSkip", Output: `import test from 'node:test';
import assert from 'node:assert/strict';

test('reorders columns', t => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning early.}}
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
// fix@qf1 {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { t.skip(); return; }}}

// The message must not assume the context parameter is named ` + "`" + `t` + "`" + `.
test('reorders columns', context => {
  if (readOnlyMode) { context.skip(); return; }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});
// fix@qf2 {{Call the test context's ` + "`" + `skip()` + "`" + ` before returning.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  if (readOnlyMode) { context.skip(); return; }}}

test('reorders columns', t => {
  if (readOnlyMode) {
    t.skip('Reordering is disabled in read-only mode'); // Compliant
    return;
  }
  db.reorderColumns();
  assert.deepEqual(db.columns, ['a', 'b']);
});

// node:test's static 3-argument form: ` + "`" + `test(name, { skip: cond }, fn)` + "`" + `.
test('reorders columns', { skip: readOnlyMode }, t => {
  db.reorderColumns(); // Compliant, the guard-return shape is absent here
  assert.deepEqual(db.columns, ['a', 'b']);
});
`}}},
			},
		},
		{
			FileName: "repro.js",
			Code: `import { test, expect, test as pwTest } from '@playwright/test';

test('reorders columns', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  test.skip(readOnlyMode);}}

test('reorders columns', async ({ page }) => {
  test.skip(readOnlyMode, 'Reordering is disabled in read-only mode'); // Compliant
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});

// Playwright's 3-argument form: ` + "`" + `test(title, options, fn)` + "`" + `.
test('reorders columns', { tag: '@slow' }, async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  test.skip(readOnlyMode);}}

// An aliased import combined with ` + "`" + `.only` + "`" + ` is still recognized as a test case.
pwTest.only('reorders columns and focuses on this one', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf3]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf3 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf3@+1
// del@qf3
// edit@qf3@-1 {{  pwTest.skip(readOnlyMode);}}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "playwright", Line: 5, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPlaywrightSkip", Output: `import { test, expect, test as pwTest } from '@playwright/test';

test('reorders columns', async ({ page }) => {
  test.skip(readOnlyMode);
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  test.skip(readOnlyMode);}}

test('reorders columns', async ({ page }) => {
  test.skip(readOnlyMode, 'Reordering is disabled in read-only mode'); // Compliant
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});

// Playwright's 3-argument form: ` + "`" + `test(title, options, fn)` + "`" + `.
test('reorders columns', { tag: '@slow' }, async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  test.skip(readOnlyMode);}}

// An aliased import combined with ` + "`" + `.only` + "`" + ` is still recognized as a test case.
pwTest.only('reorders columns and focuses on this one', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf3]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf3 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf3@+1
// del@qf3
// edit@qf3@-1 {{  pwTest.skip(readOnlyMode);}}
`}}},
				{MessageId: "playwright", Line: 24, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPlaywrightSkip", Output: `import { test, expect, test as pwTest } from '@playwright/test';

test('reorders columns', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  test.skip(readOnlyMode);}}

test('reorders columns', async ({ page }) => {
  test.skip(readOnlyMode, 'Reordering is disabled in read-only mode'); // Compliant
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});

// Playwright's 3-argument form: ` + "`" + `test(title, options, fn)` + "`" + `.
test('reorders columns', { tag: '@slow' }, async ({ page }) => {
  test.skip(readOnlyMode);
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  test.skip(readOnlyMode);}}

// An aliased import combined with ` + "`" + `.only` + "`" + ` is still recognized as a test case.
pwTest.only('reorders columns and focuses on this one', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf3]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf3 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf3@+1
// del@qf3
// edit@qf3@-1 {{  pwTest.skip(readOnlyMode);}}
`}}},
				{MessageId: "playwright", Line: 37, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestPlaywrightSkip", Output: `import { test, expect, test as pwTest } from '@playwright/test';

test('reorders columns', async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  test.skip(readOnlyMode);}}

test('reorders columns', async ({ page }) => {
  test.skip(readOnlyMode, 'Reordering is disabled in read-only mode'); // Compliant
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});

// Playwright's 3-argument form: ` + "`" + `test(title, options, fn)` + "`" + `.
test('reorders columns', { tag: '@slow' }, async ({ page }) => {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call ` + "`" + `test.skip(condition)` + "`" + ` instead of returning early.}}
  }
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  test.skip(readOnlyMode);}}

// An aliased import combined with ` + "`" + `.only` + "`" + ` is still recognized as a test case.
pwTest.only('reorders columns and focuses on this one', async ({ page }) => {
  pwTest.skip(readOnlyMode);
  await page.click('#reorder');
  await expect(page.locator('.column')).toHaveText(['a', 'b']);
});
// fix@qf3 {{Replace with ` + "`" + `test.skip(condition)` + "`" + `.}}
// del@qf3@+1
// del@qf3
// edit@qf3@-1 {{  pwTest.skip(readOnlyMode);}}
`}}},
			},
		},
		{
			FileName: "repro.js",
			Code: `import { it, expect, it as vitestIt } from 'vitest';

it('reorders columns', async () => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call the test context's ` + "`" + `skip()` + "`" + ` instead of returning early.}}
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

it('reorders columns', async ({ skip }) => {
  if (readOnlyMode) {
    skip(); // Compliant
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// The ` + "`" + `.sequential` + "`" + ` modifier still runs the test, so the anti-pattern still applies.
it.sequential('reorders columns sequentially', async () => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call the test context's ` + "`" + `skip()` + "`" + ` instead of returning early.}}
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// An aliased import combined with ` + "`" + `.concurrent` + "`" + ` is still recognized as a test case.
vitestIt.concurrent('reorders columns concurrently', async () => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call the test context's ` + "`" + `skip()` + "`" + ` instead of returning early.}}
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "vitest", Line: 5},
				{MessageId: "vitest", Line: 22},
				{MessageId: "vitest", Line: 31},
			},
		},
		{
			FileName: "file.ts",
			Code: `import { it, expect, type TestContext } from 'vitest';

interface Db {
  reorderColumns(): Promise<void>;
  columns: string[];
}

declare const db: Db;
declare const readOnlyMode: boolean;

it('reorders columns', async (): Promise<void> => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call the test context's ` + "`" + `skip()` + "`" + ` instead of returning early.}}
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

it('reorders columns', async ({ skip }: TestContext): Promise<void> => {
  if (readOnlyMode) {
    skip(); // Compliant
  }
  await db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "vitest", Line: 13},
			},
		},
		{
			FileName: "mocha/mocha.fixture.js",
			Code: `it('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { this.skip(); }}}

it('reorders columns', function () {
  if (readOnlyMode) {
    this.skip(); // Compliant
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "mocha", Line: 3, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestMochaSkip", Output: `it('reorders columns', function () {
  if (readOnlyMode) { this.skip(); }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { this.skip(); }}}

it('reorders columns', function () {
  if (readOnlyMode) {
    this.skip(); // Compliant
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`}}},
			},
		},
		{
			FileName: "mocha/edge-cases.fixture.js",
			Code: `// if/else: not a guard clause, both branches are meant to run.
it('handles both modes', () => {
  if (readOnlyMode) {
    return;
  } else {
    db.reorderColumns();
  }
  expect(db.columns).toEqual(['a', 'b']);
});

// Unconditional return with nothing after it: nothing is being skipped over.
it('does nothing special', () => {
  if (readOnlyMode) {
    return;
  }
});

// Return with a value: usually a promise/result, not a skip attempt.
it('returns a promise', () => {
  if (readOnlyMode) {
    return Promise.resolve();
  }
  db.reorderColumns();
});

// Return inside a nested callback: not a top-level statement of the test body.
it('processes each row', () => {
  rows.forEach(row => {
    if (row.ignored) {
      return;
    }
    process(row);
  });
  expect(db.columns).toEqual(['a', 'b']);
});

// Hooks are out of scope, only it/test callbacks are checked.
beforeEach(function () {
  if (readOnlyMode) {
    return;
  }
  db.reset();
});

// Only the first of several sequential guard clauses is checked.
it('checks two prerequisites', () => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  if (!db.isConnected()) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// The ` + "`" + `specify` + "`" + ` alias is recognized like ` + "`" + `it` + "`" + `/` + "`" + `test` + "`" + `.
specify('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { this.skip(); }}}

// A test already marked ` + "`" + `.skip` + "`" + ` can never be misreported as "passed".
it.skip('reorders columns', function () {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// ` + "`" + `.only` + "`" + ` still runs normally, so the anti-pattern still applies.
it.only('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  if (readOnlyMode) { this.skip(); }}}

// Chained ` + "`" + `.skipIf(...)(...)` + "`" + ` declarations are not recognized as test cases at all.
it.skipIf(readOnlyMode)('reorders columns', () => {
  if (somethingElse) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "mocha", Line: 48},
				{MessageId: "mocha", Line: 60, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestMochaSkip", Output: `// if/else: not a guard clause, both branches are meant to run.
it('handles both modes', () => {
  if (readOnlyMode) {
    return;
  } else {
    db.reorderColumns();
  }
  expect(db.columns).toEqual(['a', 'b']);
});

// Unconditional return with nothing after it: nothing is being skipped over.
it('does nothing special', () => {
  if (readOnlyMode) {
    return;
  }
});

// Return with a value: usually a promise/result, not a skip attempt.
it('returns a promise', () => {
  if (readOnlyMode) {
    return Promise.resolve();
  }
  db.reorderColumns();
});

// Return inside a nested callback: not a top-level statement of the test body.
it('processes each row', () => {
  rows.forEach(row => {
    if (row.ignored) {
      return;
    }
    process(row);
  });
  expect(db.columns).toEqual(['a', 'b']);
});

// Hooks are out of scope, only it/test callbacks are checked.
beforeEach(function () {
  if (readOnlyMode) {
    return;
  }
  db.reset();
});

// Only the first of several sequential guard clauses is checked.
it('checks two prerequisites', () => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  if (!db.isConnected()) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// The ` + "`" + `specify` + "`" + ` alias is recognized like ` + "`" + `it` + "`" + `/` + "`" + `test` + "`" + `.
specify('reorders columns', function () {
  if (readOnlyMode) { this.skip(); }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { this.skip(); }}}

// A test already marked ` + "`" + `.skip` + "`" + ` can never be misreported as "passed".
it.skip('reorders columns', function () {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// ` + "`" + `.only` + "`" + ` still runs normally, so the anti-pattern still applies.
it.only('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant [[qf2]] {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  if (readOnlyMode) { this.skip(); }}}

// Chained ` + "`" + `.skipIf(...)(...)` + "`" + ` declarations are not recognized as test cases at all.
it.skipIf(readOnlyMode)('reorders columns', () => {
  if (somethingElse) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`}}},
				{MessageId: "mocha", Line: 82, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestMochaSkip", Output: `// if/else: not a guard clause, both branches are meant to run.
it('handles both modes', () => {
  if (readOnlyMode) {
    return;
  } else {
    db.reorderColumns();
  }
  expect(db.columns).toEqual(['a', 'b']);
});

// Unconditional return with nothing after it: nothing is being skipped over.
it('does nothing special', () => {
  if (readOnlyMode) {
    return;
  }
});

// Return with a value: usually a promise/result, not a skip attempt.
it('returns a promise', () => {
  if (readOnlyMode) {
    return Promise.resolve();
  }
  db.reorderColumns();
});

// Return inside a nested callback: not a top-level statement of the test body.
it('processes each row', () => {
  rows.forEach(row => {
    if (row.ignored) {
      return;
    }
    process(row);
  });
  expect(db.columns).toEqual(['a', 'b']);
});

// Hooks are out of scope, only it/test callbacks are checked.
beforeEach(function () {
  if (readOnlyMode) {
    return;
  }
  db.reset();
});

// Only the first of several sequential guard clauses is checked.
it('checks two prerequisites', () => {
  if (readOnlyMode) {
    return; // Noncompliant {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  if (!db.isConnected()) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// The ` + "`" + `specify` + "`" + ` alias is recognized like ` + "`" + `it` + "`" + `/` + "`" + `test` + "`" + `.
specify('reorders columns', function () {
  if (readOnlyMode) {
    return; // Noncompliant [[qf1]] {{Call ` + "`" + `this.skip()` + "`" + ` instead of returning early.}}
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf1 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf1@+1
// del@qf1
// edit@qf1@-1 {{  if (readOnlyMode) { this.skip(); }}}

// A test already marked ` + "`" + `.skip` + "`" + ` can never be misreported as "passed".
it.skip('reorders columns', function () {
  if (readOnlyMode) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});

// ` + "`" + `.only` + "`" + ` still runs normally, so the anti-pattern still applies.
it.only('reorders columns', function () {
  if (readOnlyMode) { this.skip(); }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
// fix@qf2 {{Replace with ` + "`" + `this.skip()` + "`" + `.}}
// del@qf2@+1
// del@qf2
// edit@qf2@-1 {{  if (readOnlyMode) { this.skip(); }}}

// Chained ` + "`" + `.skipIf(...)(...)` + "`" + ` declarations are not recognized as test cases at all.
it.skipIf(readOnlyMode)('reorders columns', () => {
  if (somethingElse) {
    return;
  }
  db.reorderColumns();
  expect(db.columns).toEqual(['a', 'b']);
});
`}}},
			},
		},
	})
}
