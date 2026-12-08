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
// Go translation of SonarJS rules/S5976/unit.test.ts (master @ 7d097df4), with the
// package.json files of fixtures/jest, fixtures/no-framework, fixtures/playwright and
// fixtures/vitest and fixtures/jest/app/test.js.
//
// DIVERGENCES:
//   - Every case runs against this package's fixtures/ directory (own tsconfig.json
//     with noEmit, include **/*). The TS tester is untyped (DefaultParserRuleTester);
//     here type information is always available, which does not influence this rule.
//   - The TS `filename` constants map to virtual files of the test program:
//     jestTestFile = jest/test.js, noFrameworkTestFile = no-framework/test.js,
//     playwrightTestFile = playwright/test.ts, vitestTestFile = vitest/test.ts. The
//     dependency (package.json) lookup of the rule finds fixtures/<framework>/package.json.
//   - The first TS test ('finds Jest above the ESLint working directory', with a
//     Linter whose cwd is fixtures/jest/app) is the case with the real file
//     jest/app/test.js: its package.json is two directories above it. The cwd has no
//     counterpart in tsgolint; the dependency lookup walks up from the file.
//   - The errors the TS gives as `errors: 1` or `{ message }` are one error with the
//     message id replaceWithParameterizedTest (the TS tests give no location). The
//     message text with its count and the secondary locations (the TS
//     SONAR_RUNTIME_MESSAGE: 'Value to parameterize' 3:27-3:30 and 'Related test'
//     8:5-8:30, 14:5-14:30) are checked through the snapshot.
//   - Code in TS template literals is copied with its escapes resolved (\` and \${).

package parameterized_tests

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

func TestParameterizedTests(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &ParameterizedTestsRule, []rule_tester.ValidTestCase{
		{
			Code: `
test('normalizes a 200 status', () => {
  const status = normalize(200);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes a 201 status', () => {
  const status = normalize(201);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test('normalizes a 200 status', () => expect(normalize(200)).toBe(200));
test('normalizes a 201 status', () => expect(normalize(201)).toBe(201));
test('normalizes a 202 status', () => expect(normalize(202)).toBe(202));
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test('normalizes a status', () => {
  const status = normalize(200);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes a status', () => {
  const status = normalize(200);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes a status', () => {
  const status = normalize(200);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
import { test, expect } from '@jest/globals';

test('normalizes x', () => {
  const result = normalize(f('x'));
  expect(result).toBe(1);
  expect(result.ok).toBe(true);
});

test('normalizes x again', () => {
  const result = normalize(f("x"));
  expect(result).toBe(1.0);
  expect(result.ok).toBe(true);
});

test('normalizes x once more', () => {
  const result = normalize(f('x'));
  expect(result).toBe(1);
  expect(result.ok).toBe(true);
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test('normalizes a 200 status', () => {
  const status = normalize(200);
  expect(status).toBe(200);
});

test('normalizes a 201 status', () => {
  const status = normalize(201);
  expect(status).toBe(201);
});

test('normalizes a 202 status', () => {
  const status = normalize(202);
  expect(status).toBe(202);
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test('builds case 1', () => {
  const value = build(1);
  expect(value.a).toBe('a');
  expect(value.b).toBe('b');
  expect(value.c).toBe('c');
});

test('builds case 2', () => {
  const value = build(2);
  expect(value.a).toBe('aa');
  expect(value.b).toBe('bb');
  expect(value.c).toBe('cc');
});

test('builds case 3', () => {
  const value = build(3);
  expect(value.a).toBe('aaa');
  expect(value.b).toBe('bbb');
  expect(value.c).toBe('ccc');
});

test('builds case 4', () => {
  const value = build(4);
  expect(value.a).toBe('aaaa');
  expect(value.b).toBe('bbbb');
  expect(value.c).toBe('cccc');
});

test('builds case 5', () => {
  const value = build(5);
  expect(value.a).toBe('aaaaa');
  expect(value.b).toBe('bbbbb');
  expect(value.c).toBe('ccccc');
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test(` + "`" + `normalizes ${status}` + "`" + `, () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test(` + "`" + `normalizes ${otherStatus}` + "`" + `, () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test(` + "`" + `normalizes ${nextStatus}` + "`" + `, () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test('handles numeric status', () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('handles string status', () => {
  const value = normalize('201');
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('handles boolean status', () => {
  const value = normalize(true);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
          `,
			FileName: "jest/test.js",
		},
		{
			// Current heuristic does not report when all varying literals are in the 2 body statements.
			Code: `
import { test, expect } from 'vitest';

test('labels 0 degrees as north', () => {
  const heading = formatHeading(0);
  expect(heading).toBe('north');
});

test('labels 90 degrees as east', () => {
  const heading = formatHeading(90);
  expect(heading).toBe('east');
});

test('labels 180 degrees as south', () => {
  const heading = formatHeading(180);
  expect(heading).toBe('south');
});
          `,
			FileName: "vitest/test.ts",
		},
		{
			Code: `
test.each([200, 201, 202])('normalizes %i', status => {
  const value = normalize(status);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.skip('normalizes a 200 status', () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.skip('normalizes a 201 status', () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.skip('normalizes a 202 status', () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.todo('normalizes the next status');
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
test('normalizes a 200 status', () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 201 status', () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 202 status', () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
          `,
			FileName: "no-framework/test.js",
		},
		{
			Code: `
import { it } from 'mocha';
it('normalizes a 200 status', () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

it('normalizes a 201 status', () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

it('normalizes a 202 status', () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
          `,
			FileName: "no-framework/test.js",
		},
		{
			Code: `
import { test } from '@playwright/test';
test.skip('normalizes a 200 status', async () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.skip('normalizes a 201 status', async () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.skip('normalizes a 202 status', async () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test.fixme('normalizes the next status');
          `,
			FileName: "playwright/test.ts",
		},
		{
			Code: `
test('normalizes a 200 status', async () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 201 status', async () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 202 status', async () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
          `,
			FileName: "playwright/test.ts",
		},
		{
			Code: `
import 'cypress';
test('normalizes a 200 status', () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 201 status', () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 202 status', () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
const cypress = require('cypress');
test('normalizes a 200 status', () => {
  const value = normalize(200);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 201 status', () => {
  const value = normalize(201);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});

test('normalizes a 202 status', () => {
  const value = normalize(202);
  expect(value).toBeGreaterThan(199);
  expect(value).toBeLessThan(300);
});
cypress.run();
          `,
			FileName: "jest/test.js",
		},
		{
			Code: `
import { describe, test } from 'vitest';
describe('outer', () => {
  test('normalizes a 200 status', () => {
    const value = normalize(200);
    expect(value).toBeGreaterThan(199);
    expect(value).toBeLessThan(300);
  });

  describe('inner', () => {
    test('normalizes a 201 status', () => {
      const value = normalize(201);
      expect(value).toBeGreaterThan(199);
      expect(value).toBeLessThan(300);
    });

    test('normalizes a 202 status', () => {
      const value = normalize(202);
      expect(value).toBeGreaterThan(199);
      expect(value).toBeLessThan(300);
    });
  });
});
          `,
			FileName: "vitest/test.ts",
		},
	}, []rule_tester.InvalidTestCase{
		{
			// TS test 'finds Jest above the ESLint working directory': fixtures/jest/app/test.js
			Code: `test('normalizes 200', () => {
  const status = normalize(200);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes 201', () => {
  const status = normalize(201);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes 202', () => {
  const status = normalize(202);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});
`,
			FileName: "jest/app/test.js",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { test, expect } from 'bun:test';

test('normalizes 200', () => {
  const status = normalize(200);
  expect(status).toBe(200);
  expect(status).toBeGreaterThan(199);
});

test('normalizes 201', () => {
  const status = normalize(201);
  expect(status).toBe(201);
  expect(status).toBeGreaterThan(199);
});

test('normalizes 202', () => {
  const status = normalize(202);
  expect(status).toBe(202);
  expect(status).toBeGreaterThan(199);
});
          `,
			FileName: "no-framework/test.js",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
test('normalizes a 200 status', () => {
  const status = normalize(200);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes a 201 status', () => {
  const status = normalize(201);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});

test('normalizes a 202 status', () => {
  const status = normalize(202);
  expect(status).toBeGreaterThan(199);
  expect(status).toBeLessThan(300);
});
          `,
			FileName: "jest/test.js",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { it as check } from 'vitest';
check('renders /users', () => {
  const route = buildRoute('/users');
  render(route);
  expect(screen.url()).toContain('/users');
});

check('renders /teams', () => {
  const route = buildRoute('/teams');
  render(route);
  expect(screen.url()).toContain('/teams');
});

check('renders /projects', () => {
  const route = buildRoute('/projects');
  render(route);
  expect(screen.url()).toContain('/projects');
});
          `,
			FileName: "vitest/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import 'cypress';
import { test } from 'vitest';
test('renders /users', () => {
  const route = buildRoute('/users');
  render(route);
  expect(screen.url()).toContain('/users');
});

test('renders /teams', () => {
  const route = buildRoute('/teams');
  render(route);
  expect(screen.url()).toContain('/teams');
});

test('renders /projects', () => {
  const route = buildRoute('/projects');
  render(route);
  expect(screen.url()).toContain('/projects');
});
          `,
			FileName: "vitest/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
test('loads /users with admin role', () => {
  const response = request('/users');
  expect(response.status).toBe(200);
  expect(response.role).toBe('admin');
  expect(response.cached).toBe(false);
});

test('loads /teams with member role', () => {
  const response = request('/teams');
  expect(response.status).toBe(201);
  expect(response.role).toBe('member');
  expect(response.cached).toBe(false);
});

test('loads /projects with owner role', () => {
  const response = request('/projects');
  expect(response.status).toBe(202);
  expect(response.role).toBe('owner');
  expect(response.cached).toBe(false);
});

test('loads /tasks with viewer role', () => {
  const response = request('/tasks');
  expect(response.status).toBe(203);
  expect(response.role).toBe('viewer');
  expect(response.cached).toBe(false);
});

test('loads /reports with guest role from cache', () => {
  const response = request('/reports');
  expect(response.status).toBe(204);
  expect(response.role).toBe('guest');
  expect(response.cached).toBe(true);
});
          `,
			FileName: "jest/test.js",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { test, expect } from '@jest/globals';
test('loads the users endpoint', () => {
  const response = request('/users');
  expect(response.status).toBe(200);
  expect(response.path).toBe('/users');
});

test('loads the teams endpoint', () => {
  const response = request('/teams');
  expect(response.status).toBe(200);
  expect(response.path).toBe('/teams');
});

test('loads the projects endpoint', () => {
  const response = request('/projects');
  expect(response.status).toBe(200);
  expect(response.path).toBe('/projects');
});
          `,
			FileName: "jest/test.js",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
const { test: check } = require('vitest');
check('loads the users endpoint', () => {
  const response = request('/users');
  expect(response.status).toBe(200);
  expect(response.path).toBe('/users');
});

check('loads the teams endpoint', () => {
  const response = request('/teams');
  expect(response.status).toBe(200);
  expect(response.path).toBe('/teams');
});

check('loads the projects endpoint', () => {
  const response = request('/projects');
  expect(response.status).toBe(200);
  expect(response.path).toBe('/projects');
});
          `,
			FileName: "vitest/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { test, expect } from 'vitest';

test('describes Europa', () => {
  const moon = describeMoon('europa');
  expect(moon.kind).toBe('moon');
  expect(moon.planet).toBe('Jupiter');
  expect(moon.label).toBe('Europa');
});

test('describes Io', () => {
  const moon = describeMoon('io');
  expect(moon.kind).toBe('moon');
  expect(moon.planet).toBe('Jupiter');
  expect(moon.label).toBe('Io');
});

test('describes Ganymede', () => {
  const moon = describeMoon('ganymede');
  expect(moon.kind).toBe('moon');
  expect(moon.planet).toBe('Jupiter');
  expect(moon.label).toBe('Ganymede');
});
          `,
			FileName: "vitest/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { test } from '@playwright/test';
test('opens /users', async ({ page }) => {
  await page.goto('/users');
  await page.waitForLoadState('networkidle');
  await expect(page.getByRole('heading', { name: 'Users' })).toBeVisible();
});

test('opens /teams', async ({ page }) => {
  await page.goto('/teams');
  await page.waitForLoadState('networkidle');
  await expect(page.getByRole('heading', { name: 'Teams' })).toBeVisible();
});

test('opens /projects', async ({ page }) => {
  await page.goto('/projects');
  await page.waitForLoadState('networkidle');
  await expect(page.getByRole('heading', { name: 'Projects' })).toBeVisible();
});
          `,
			FileName: "playwright/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { test, expect } from '@playwright/test';

test('opens the planets page', async ({ page }) => {
  await page.goto('/planets');
  await page.waitForLoadState('networkidle');
  await expect(page.getByRole('heading', { name: 'Planets' })).toBeVisible();
});

test('opens the moons page', async ({ page }) => {
  await page.goto('/moons');
  await page.waitForLoadState('networkidle');
  await expect(page.getByRole('heading', { name: 'Moons' })).toBeVisible();
});

test('opens the comets page', async ({ page }) => {
  await page.goto('/comets');
  await page.waitForLoadState('networkidle');
  await expect(page.getByRole('heading', { name: 'Comets' })).toBeVisible();
});
          `,
			FileName: "playwright/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import { test as pwTest } from '@playwright/test';
pwTest.only('opens /users', async ({ page }) => {
  await page.goto('/users');
  await page.waitForLoadState('networkidle');
  await expect(page.locator('h1')).toHaveText('Users');
});

pwTest.only('opens /teams', async ({ page }) => {
  await page.goto('/teams');
  await page.waitForLoadState('networkidle');
  await expect(page.locator('h1')).toHaveText('Teams');
});

pwTest.only('opens /projects', async ({ page }) => {
  await page.goto('/projects');
  await page.waitForLoadState('networkidle');
  await expect(page.locator('h1')).toHaveText('Projects');
});
          `,
			FileName: "playwright/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
const { test: check } = require('@playwright/test');
check.fail('loads /users', async ({ page }) => {
  await page.goto('/users');
  await page.waitForLoadState('networkidle');
  await expect(page.locator('main')).toContainText('Users');
});

check.fail('loads /teams', async ({ page }) => {
  await page.goto('/teams');
  await page.waitForLoadState('networkidle');
  await expect(page.locator('main')).toContainText('Teams');
});

check.fail('loads /projects', async ({ page }) => {
  await page.goto('/projects');
  await page.waitForLoadState('networkidle');
  await expect(page.locator('main')).toContainText('Projects');
});
          `,
			FileName: "playwright/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
		{
			Code: `
import * as playwright from '@playwright/test';
playwright.test.slow('shows /users', async ({ page }) => {
  await page.goto('/users');
  await page.waitForLoadState('networkidle');
  await playwright.expect(page.locator('main')).toContainText('Users');
});

playwright.test.slow('shows /teams', async ({ page }) => {
  await page.goto('/teams');
  await page.waitForLoadState('networkidle');
  await playwright.expect(page.locator('main')).toContainText('Teams');
});

playwright.test.slow('shows /projects', async ({ page }) => {
  await page.goto('/projects');
  await page.waitForLoadState('networkidle');
  await playwright.expect(page.locator('main')).toContainText('Projects');
});
          `,
			FileName: "playwright/test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "replaceWithParameterizedTest"}},
		},
	})
}
