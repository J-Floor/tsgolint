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
// Go-only tests (no SonarJS helper test exists) for rules/helpers/testing/ava.ts,
// vitest.ts, playwright.ts, the skipped-test detectors of
// mocha-style-test-frameworks.ts and getTestDeclarationLookup of test-frameworks.ts
// (master @ 7d097df4).
//
// DIVERGENCES:
//   - Every ava case shares one virtual package.json (`avaFiles`) declaring `ava`,
//     because dependencies.go caches manifests per path for the whole process. The
//     "ava not enabled" case therefore differs by the missing import only.

package sonartesting

import (
	"fmt"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func TestAvaTestDeclarations(t *testing.T) {
	got := collect(t, `
import test from 'ava';
test('plain', t => {});
test.skip('skipped', t => {});
test.only('focused', t => {});
test.serial('serial', t => {});
test.serial.only('serial focused', t => {});
test.failing('failing', t => {});
test.serial.failing.skip('serial failing skipped', t => {});
test.todo('todo');
test.serial.todo('serial todo');
test.before(t => {});
test();
function body(t) {}
test('titled helper', body);
test(body);
const arrow = t => {};
test(arrow);
test('no callback', 1);
let reassigned = t => {};
reassigned = other;
test(reassigned);
`, avaFiles, []ast.Kind{ast.KindCallExpression}, func() visitFunc {
		var lookup TestDeclarationLookup
		initialised := false
		return func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			if !initialised {
				initialised = true
				lookup = GetTestDeclarationLookup(ctx)
			}
			if lookup == nil {
				return "no lookup", true
			}
			declaration := lookup(call)
			if declaration == nil {
				return "", false
			}
			callback, framework := "<nil>", ""
			if testCase := declaration.GetTestCase(); testCase != nil {
				callback = nodeText(ctx, testCase.Callback)
				framework = fmt.Sprintf("%s %s", testCase.Framework, nodeText(ctx, testCase.Node))
			}
			return fmt.Sprintf("%s runs=%t modifier=%q callback=%q [%s]", nodeText(ctx, sonar.Callee(call)), declaration.Runs, declaration.Modifier, callback, framework), true
		}
	})
	assertResults(t, got, []string{
		`test runs=true modifier="" callback="t => {}" [ava test]`,
		`test.skip runs=false modifier="skip" callback="t => {}" [ava test.skip]`,
		`test.only runs=true modifier="only" callback="t => {}" [ava test.only]`,
		`test.serial runs=true modifier="" callback="t => {}" [ava test.serial]`,
		`test.serial.only runs=true modifier="only" callback="t => {}" [ava test.serial.only]`,
		`test.failing runs=true modifier="" callback="t => {}" [ava test.failing]`,
		`test.serial.failing.skip runs=false modifier="skip" callback="t => {}" [ava test.serial.failing.skip]`,
		`test.todo runs=false modifier="" callback="<nil>" []`,
		`test.serial.todo runs=false modifier="" callback="<nil>" []`,
		`test runs=true modifier="" callback="function body(t) {}" [ava test]`,
		`test runs=true modifier="" callback="function body(t) {}" [ava test]`,
		`test runs=true modifier="" callback="t => {}" [ava test]`,
		`test runs=true modifier="" callback="<nil>" []`,
		`test runs=true modifier="" callback="<nil>" []`,
	})
}

func TestAvaIsEnabled(t *testing.T) {
	enabled := func(t *testing.T, code string) []string {
		t.Helper()
		return collect(t, code, avaFiles, []ast.Kind{ast.KindEndOfFile}, func() visitFunc {
			return func(ctx rule.RuleContext, _ *ast.Node) (string, bool) {
				lookup := GetTestDeclarationLookup(ctx)
				return fmt.Sprintf("%t lookup=%t", AvaIsEnabled(ctx), lookup != nil), true
			}
		})
	}
	assertResults(t, enabled(t, `import test from 'ava'; test('a', t => {});`), []string{"true lookup=true"})
	assertResults(t, enabled(t, `const test = require('ava'); test('a', t => {});`), []string{"true lookup=true"})
	assertResults(t, enabled(t, `import test from 'other'; test('a', t => {});`), []string{"false lookup=false"})
}

func TestAvaIsAssertion(t *testing.T) {
	// Visits every call: a declaration found by the lookup becomes the current test
	// case; every other call is classified against it.
	classify := func(t *testing.T, code string) []string {
		t.Helper()
		return collect(t, code, avaFiles, []ast.Kind{ast.KindCallExpression}, func() visitFunc {
			var lookup TestDeclarationLookup
			var testCase *FrameworkTestCase
			initialised := false
			return func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
				if !initialised {
					initialised = true
					lookup = GetTestDeclarationLookup(ctx)
				}
				if lookup != nil {
					if declaration := lookup(call); declaration != nil {
						testCase = declaration.GetTestCase()
						return "", false
					}
				}
				result := ""
				if AvaIsAssertion(ctx, call, testCase) {
					result = "assertion " + nodeText(ctx, call)
				}
				if testCase != nil {
					if async := AvaGetAsyncAssertionNode(ctx, call, testCase.Callback); async != nil {
						result += " async=" + nodeText(ctx, async)
					}
				}
				return result, result != ""
			}
		})
	}
	t.Run("methods of the context parameter, its aliases and destructured members", func(t *testing.T) {
		assertResults(t, classify(t, `
import test from 'ava';
test('a', t => {
  t.is(1, 1);
  t.log('x');
  t.is.skip(1, 2);
  t['deepEqual'](a, b);
  t[`+"`"+`falsy`+"`"+`](a);
  const { truthy, log } = t;
  truthy(a);
  log(a);
  const check = t.false;
  check(a);
  const alias = t;
  alias.true(a);
  other.is(1, 1);
  t.throwsAsync(p);
  t.notThrowsAsync(p);
  t.throws(fn);
  t.try(fn);
  t.title;
  t.skip(1);
});
`), []string{
			"assertion t.is(1, 1)",
			"assertion t.is.skip(1, 2)",
			"assertion t['deepEqual'](a, b)",
			"assertion t[`falsy`](a)",
			"assertion truthy(a)",
			"assertion check(a)",
			"assertion alias.true(a)",
			"assertion t.throwsAsync(p) async=t.throwsAsync",
			"assertion t.notThrowsAsync(p) async=t.notThrowsAsync",
			"assertion t.throws(fn)",
			"assertion t.try(fn)",
		})
	})
	t.Run("destructured parameters", func(t *testing.T) {
		assertResults(t, classify(t, `
import test from 'ava';
test('b', ({ is, log }) => { is(1, 1); log(1); });
test('c', ({ is: eq }) => { eq(1, 1); });
test('d', ({ ['is']: eq }) => { eq(1, 1); });
test('e', ({ [is]: eq }) => { eq(1, 1); });
test('f', ({ is = fallback }) => { is(1, 1); });
test('g', ({ ...rest }) => { rest(1, 1); });
test('h', ({ is }) => { is = other; is(1, 1); });
test('i', (t = {}) => { t.is(1, 1); });
test('j', (...args) => { args.is(1, 1); });
`), []string{
			"assertion is(1, 1)",
			"assertion eq(1, 1)",
			"assertion eq(1, 1)",
		})
	})
	t.Run("aliases that cannot be followed", func(t *testing.T) {
		assertResults(t, classify(t, `
import test from 'ava';
test('k', t => {
  let reassigned = t;
  reassigned = other;
  reassigned.is(1, 1);
  const a = b, b = a;
  a.is(1, 1);
  const viaOther = other;
  viaOther.is(1, 1);
  const wrapped = (t as any)!;
  wrapped.is(1, 1);
  const chained = t?.is;
  chained(1, 1);
  (t?.is)(1, 1);
  t?.is(1, 1);
});
`), []string{
			"assertion wrapped.is(1, 1)",
			"assertion t?.is(1, 1)",
		})
	})
	t.Run("a call outside a test case or of another framework is not an assertion", func(t *testing.T) {
		got := collectCalls(t, `
import test from 'ava';
test('a', t => { t.is(1, 1); });
`, avaFiles, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			foreign := &FrameworkTestCase{Framework: "other", TestCase: TestCase{Callback: call}}
			return fmt.Sprint(AvaIsAssertion(ctx, call, nil), AvaIsAssertion(ctx, call, foreign)), true
		})
		assertResults(t, got, []string{"false false", "false false"})
	})
}

func TestVitest(t *testing.T) {
	assertions := func(t *testing.T, code string) []string {
		t.Helper()
		return collectCalls(t, code, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			return fmt.Sprintf("%s %t", nodeText(ctx, call), VitestIsAssertion(ctx, call)), true
		})
	}
	t.Run("assertion roots and non-assertion expect members", func(t *testing.T) {
		assertResults(t, assertions(t, `
import { expect, expectTypeOf, assertType, vi } from 'vitest';
expect(1).toBe(1);
expect.extend({});
expect.assertions(1);
expect.hasAssertions();
expect.getState();
expect.soft(1).toBe(1);
expectTypeOf(1).toBeNumber();
assertType<number>(1);
vi.fn();
foo();
`), []string{
			"expect(1).toBe(1) true",
			"expect(1) true",
			"expect.extend({}) false",
			"expect.assertions(1) false",
			"expect.hasAssertions() false",
			"expect.getState() false",
			"expect.soft(1).toBe(1) true",
			"expect.soft(1) true",
			"expectTypeOf(1).toBeNumber() true",
			"expectTypeOf(1) true",
			"assertType<number>(1) true",
			"vi.fn() false",
			"foo() false",
		})
	})
	t.Run("bun:test expect", func(t *testing.T) {
		assertResults(t, assertions(t, `
import { expect } from 'bun:test';
expect(1).toBe(1);
expect.extend({});
`), []string{
			"expect(1).toBe(1) true",
			"expect(1) true",
			"expect.extend({}) false",
		})
	})
	t.Run("skipped tests", func(t *testing.T) {
		got := collectCalls(t, `
it.skip('a');
test.skip('b');
describe.skip('c');
suite.skip('d');
it.only('e');
foo.skip('f');
it['skip']('g');
it();
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			return fmt.Sprintf("%s %t", nodeText(ctx, call), VitestIsSkippedTest(call)), true
		})
		assertResults(t, got, []string{
			"it.skip('a') true",
			"test.skip('b') true",
			"describe.skip('c') true",
			"suite.skip('d') true",
			"it.only('e') false",
			"foo.skip('f') false",
			"it['skip']('g') false",
			"it() false",
		})
	})
	t.Run("type-level roots", func(t *testing.T) {
		assertResults(t, VitestTypeLevelRoots, []string{"vitest.expectTypeOf", "vitest.assertType"})
	})
}

func TestPlaywright(t *testing.T) {
	t.Run("skipped tests", func(t *testing.T) {
		got := collectCalls(t, `
test.skip('a', () => {});
test.skip(browserName === 'firefox');
test.skip();
test.skip(`+"`tpl`"+`);
test.describe.skip('b', () => {});
test.describe.parallel.skip('c', () => {});
test.describe.serial.skip('d', () => {});
test.describe('e', () => {});
test.describe.parallel('f', () => {});
foo.describe.skip('g', () => {});
test.only('h', () => {});
test.parallel.skip('i');
test.describe['skip']('j');
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			return fmt.Sprintf("%s %t", nodeText(ctx, sonar.Callee(call)), PlaywrightIsSkippedTest(call)), true
		})
		assertResults(t, got, []string{
			"test.skip true",
			"test.skip false",
			"test.skip false",
			"test.skip true",
			"test.describe.skip true",
			"test.describe.parallel.skip true",
			"test.describe.serial.skip true",
			"test.describe false",
			"test.describe.parallel false",
			"foo.describe.skip false",
			"test.only false",
			"test.parallel.skip false",
			"test.describe['skip'] false",
		})
	})
	t.Run("describe", func(t *testing.T) {
		got := collect(t, `
test.describe;
test.describe.parallel;
test.describe.serial.parallel;
test.parallel;
test['describe'];
test.describe.only;
other.describe;
test;
(test.describe).serial;
test?.describe;
`, nil, []ast.Kind{ast.KindExpressionStatement}, func() visitFunc {
			return func(ctx rule.RuleContext, statement *ast.Node) (string, bool) {
				return fmt.Sprintf("%s %t", nodeText(ctx, statement.Expression()), PlaywrightIsDescribe(statement.Expression())), true
			}
		})
		assertResults(t, got, []string{
			"test.describe true",
			"test.describe.parallel true",
			"test.describe.serial.parallel true",
			"test.parallel false",
			"test['describe'] false",
			"test.describe.only false",
			"other.describe false",
			"test false",
			"(test.describe).serial true",
			"test?.describe false",
		})
		if PlaywrightIsDescribe(nil) {
			t.Error("PlaywrightIsDescribe(nil) must be false")
		}
	})
	t.Run("isExpectFqn", func(t *testing.T) {
		for fqn, want := range map[string]bool{
			"":                                   false,
			"@playwright.test.expect":            true,
			"@playwright.test.expect.soft":       true,
			"@playwright/test.expect":            true,
			"@playwright/test.expect.poll":       true,
			"@playwright.test.test.expect":       true,
			"@playwright.test.test.expect.soft":  true,
			"@playwright.test.expected":          false,
			"@playwright.test.test":              false,
			"vitest.expect":                      false,
			"prefix.@playwright.test.expect":     false,
			"@playwright.test.test.expectAnyway": false,
		} {
			if got := PlaywrightIsExpectFqn(fqn); got != want {
				t.Errorf("PlaywrightIsExpectFqn(%q) = %t, want %t", fqn, got, want)
			}
		}
	})
}

func TestMochaStyleSkippedTests(t *testing.T) {
	got := collectCalls(t, `
xit('a');
xdescribe('b');
xcontext('c');
xtest('d');
xspecify('e');
it.skip('f');
describe.skip('g');
context.skip('h');
specify.skip('i');
test.skip('j');
suite.skip('k');
it('l');
it.skip();
it.only('m');
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
		return fmt.Sprintf("%s jasmine=%t jest=%t mocha=%t", nodeText(ctx, sonar.Callee(call)),
			IsJasmineSkippedTest(call), IsJestSkippedTest(call), IsMochaSkippedTest(call)), true
	})
	assertResults(t, got, []string{
		"xit jasmine=true jest=true mocha=true",
		"xdescribe jasmine=true jest=true mocha=true",
		"xcontext jasmine=true jest=false mocha=true",
		"xtest jasmine=false jest=true mocha=false",
		"xspecify jasmine=false jest=false mocha=true",
		"it.skip jasmine=false jest=true mocha=true",
		"describe.skip jasmine=false jest=true mocha=true",
		"context.skip jasmine=false jest=false mocha=true",
		"specify.skip jasmine=false jest=false mocha=true",
		"test.skip jasmine=false jest=true mocha=false",
		"suite.skip jasmine=false jest=false mocha=false",
		"it jasmine=false jest=false mocha=false",
		"it.skip jasmine=false jest=true mocha=true",
		"it.only jasmine=false jest=false mocha=false",
	})
}
