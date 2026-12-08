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
// Go-only tests (no SonarJS helper test exists) for the symbols of
// mocha_style_test_frameworks_more.go, from rules/helpers/testing/mocha-style-test-frameworks.ts
// (master @ 7d097df4).
//
// Fix round 2 adds the chain-aware callee checks (mocha.go, test_frameworks.go,
// isRequireCall) and the parameterized-test helpers / getStaticTitle.
//
// DIVERGENCES:
//   - Cases run as file.ts; `jest` and `vitest` activity is decided by imports
//     (no package.json declares them in the fixtures).

package sonartesting

import (
	"fmt"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func TestGetMochaCalleeParts(t *testing.T) {
	got := collectCalls(t, `
it('a');
it.only.concurrent('b');
describe.each([1])('c');
describe.each([1]);
a.b.c();
foo()();
it['only']('d');
this.x();
(it.skip)('e');
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
		parts := GetMochaCalleeParts(sonar.Callee(call))
		if parts == nil {
			return nodeText(ctx, call) + " <nil>", true
		}
		return fmt.Sprintf("%s %s [%s]", nodeText(ctx, call), nodeText(ctx, parts.Base), strings.Join(parts.Modifiers, ",")), true
	})
	assertResults(t, got, []string{
		"it('a') it []",
		"it.only.concurrent('b') it [only,concurrent]",
		"describe.each([1])('c') describe [each]",
		"describe.each([1]) <nil>", // inner call: the bare `each` factory
		"describe.each([1]) <nil>",
		"a.b.c() a [b,c]",
		"foo()() foo []",
		"foo() foo []",
		"it['only']('d') <nil>",
		"this.x() <nil>",
		"(it.skip)('e') it [skip]",
	})
}

func TestCollectMemberChain(t *testing.T) {
	got := collect(t, `
test.describe.parallel;
test;
a.b['c'].d;
f().g.h;
`, nil, []ast.Kind{ast.KindExpressionStatement}, func() visitFunc {
		return func(ctx rule.RuleContext, statement *ast.Node) (string, bool) {
			base, qualifiers := CollectMemberChain(statement.Expression())
			return fmt.Sprintf("%s [%s]", nodeText(ctx, base), strings.Join(qualifiers, ",")), true
		}
	})
	assertResults(t, got, []string{"test [describe,parallel]", "test []", "a.b['c'] [d]", "f() [g,h]"})
}

func TestIsMochaTestConstruct(t *testing.T) {
	constructs := func(t *testing.T, code string, names []string, allowParameterized bool) []string {
		t.Helper()
		return collectCalls(t, code, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			return fmt.Sprintf("%s %t", nodeText(ctx, call), IsMochaTestConstruct(ctx, call, names, allowParameterized)), true
		})
	}
	t.Run("globals and mocha imports", func(t *testing.T) {
		assertResults(t, constructs(t, `
import { it as myIt, describe } from 'mocha';
myIt('a');
describe.only('b');
describe('c');
other('d');
`, TestFunctionNames, false), []string{
			"myIt('a') true",
			"describe.only('b') false",
			"describe('c') false",
			"other('d') false",
		})
		assertResults(t, constructs(t, `
it('a');
it.only('b');
specify.concurrent('c');
it.skip('d');
suite('e');
`, TestFunctionNames, false), []string{
			"it('a') true",
			"it.only('b') true",
			"specify.concurrent('c') true",
			"it.skip('d') false",
			"suite('e') false",
		})
		assertResults(t, constructs(t, `suite.only('e'); describe('f');`, SuiteFunctionNames, false),
			[]string{"suite.only('e') true", "describe('f') true"})
	})
	t.Run("node:test default import, named import and require", func(t *testing.T) {
		assertResults(t, constructs(t, `
import test, { it } from 'node:test';
test('a');
test.it('b');
test.describe('c');
test.test('d');
it('e');
`, TestFunctionNames, false), []string{
			"test('a') true",
			"test.it('b') true",
			"test.describe('c') false",
			"test.test('d') true",
			"it('e') true",
		})
		assertResults(t, constructs(t, `
const test = require('node:test');
const lodash = require('lodash');
test('a');
test.describe('b');
lodash('c');
`, SuiteFunctionNames, false), []string{
			"require('node:test') false",
			"require('lodash') false",
			"test('a') false",
			"test.describe('b') true",
			"lodash('c') false",
		})
	})
	t.Run("framework specific modifiers", func(t *testing.T) {
		assertResults(t, constructs(t, `
import 'jest';
it.failing('a');
it.sequential('b');
`, TestFunctionNames, false), []string{"it.failing('a') true", "it.sequential('b') false"})
		assertResults(t, constructs(t, `
import 'vitest';
it.failing('a');
it.sequential('b');
`, TestFunctionNames, false), []string{"it.failing('a') false", "it.sequential('b') true"})
	})
	t.Run("parameterized each form is opt-in", func(t *testing.T) {
		code := `
it.each([1])('a');
it.each([1]);
`
		assertResults(t, constructs(t, code, TestFunctionNames, false), []string{"it.each([1])('a') false", "it.each([1]) false", "it.each([1]) false"})
		assertResults(t, constructs(t, code, TestFunctionNames, true), []string{"it.each([1])('a') true", "it.each([1]) false", "it.each([1]) false"})
	})
}

func TestGetPlaywrightTestQualifiers(t *testing.T) {
	got := collectCalls(t, `
import { test } from '@playwright/test';
test('a');
test.skip('b');
test.describe.parallel('c');
other.skip('d');
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
		qualifiers := GetPlaywrightTestQualifiers(ctx, sonar.Callee(call))
		if qualifiers == nil {
			return nodeText(ctx, call) + " <nil>", true
		}
		return fmt.Sprintf("%s [%s]", nodeText(ctx, call), strings.Join(qualifiers, ",")), true
	})
	assertResults(t, got, []string{
		"test('a') []",
		"test.skip('b') [skip]",
		"test.describe.parallel('c') [describe,parallel]",
		"other.skip('d') <nil>",
	})
	for _, modifier := range []string{"only", "fail"} {
		if _, ok := PlaywrightTestModifiers[modifier]; !ok {
			t.Errorf("PlaywrightTestModifiers misses %q", modifier)
		}
	}
	assertResults(t, SuiteFunctionNames, []string{"describe", "context", "suite"})
}

// outerCurriedCalls reports on calls whose callee is itself a call (`x.each(table)(...)`).
func outerCurriedCalls(t *testing.T, code string, report func(ctx rule.RuleContext, call *ast.Node) string) []string {
	t.Helper()
	return collectCalls(t, code, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
		if sonar.Callee(call).Kind != ast.KindCallExpression {
			return "", false
		}
		return nodeText(ctx, sonar.Callee(call)) + " " + report(ctx, call), true
	})
}

func TestChainAwareCallees(t *testing.T) {
	got := collectCalls(t, `
describe?.only('a', () => {});
(describe?.only)('b', () => {});
(describe.only)('c', () => {});
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
		return fmt.Sprintf("%s frameworkCall=%t construct=%t", nodeText(ctx, call), IsTestFrameworkCall(call), IsTestConstruct(call, nil)), true
	})
	assertResults(t, got, []string{
		"describe?.only('a', () => {}) frameworkCall=true construct=true",
		// ESTree: the parenthesised optional chain is a ChainExpression callee.
		"(describe?.only)('b', () => {}) frameworkCall=false construct=false",
		"(describe.only)('c', () => {}) frameworkCall=true construct=true",
	})
	t.Run("require?.() is a ChainExpression, not a require call", func(t *testing.T) {
		assertResults(t, collectCalls(t, `
const test = require?.('node:test');
const other = require('node:test');
test.describe('a');
other.describe('b');
`, nil, func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
			if sonar.Callee(call).Kind != ast.KindPropertyAccessExpression {
				return "", false
			}
			return fmt.Sprintf("%s %t", nodeText(ctx, call), IsMochaTestConstruct(ctx, call, SuiteFunctionNames, false)), true
		}), []string{"test.describe('a') false", "other.describe('b') true"})
	})
}

func TestIsSupportedParameterizedDeclaration(t *testing.T) {
	declared := func(t *testing.T, code string) []string {
		t.Helper()
		return outerCurriedCalls(t, code, func(ctx rule.RuleContext, call *ast.Node) string {
			return fmt.Sprint(IsSupportedParameterizedDeclaration(ctx, call, GetParameterizedTestFrameworks(ctx)))
		})
	}
	t.Run("vitest", func(t *testing.T) {
		assertResults(t, declared(t, `
import { it, describe, suite } from 'vitest';
it.each([1])('a', () => {});
describe.each([1])('b', () => {});
it.only.each([1])('c', () => {});
it.fails.each([1])('d', () => {});
it.failing.each([1])('e', () => {});
it.skip.each([1])('f', () => {});
suite.each([1])('g', () => {});
describe.sequential.each([1])('h', () => {});
it.sequential.each([1])('i', () => {});
it.each([1]);
`), []string{
			"it.each([1]) true", "describe.each([1]) true", "it.only.each([1]) true", "it.fails.each([1]) true",
			"it.failing.each([1]) false", "it.skip.each([1]) false", "suite.each([1]) true",
			"describe.sequential.each([1]) true", "it.sequential.each([1]) true",
		})
	})
	t.Run("jest", func(t *testing.T) {
		assertResults(t, declared(t, `
import { it, describe } from '@jest/globals';
it.each([1])('a', () => {});
it.failing.each([1])('b', () => {});
it.fails.each([1])('c', () => {});
it.concurrent.each([1])('d', () => {});
describe.each([1])('e', () => {});
describe.failing.each([1])('f', () => {});
`), []string{
			"it.each([1]) true", "it.failing.each([1]) true", "it.fails.each([1]) false",
			"it.concurrent.each([1]) true", "describe.each([1]) true", "describe.failing.each([1]) false",
		})
	})
	t.Run("bun", func(t *testing.T) {
		assertResults(t, declared(t, `
import { test, describe, it } from 'bun:test';
test.each([1])('a', () => {});
test.only.each([1])('b', () => {});
test.concurrent.each([1])('c', () => {});
describe.each([1])('d', () => {});
it.each([1])('e', () => {});
`), []string{
			"test.each([1]) true", "test.only.each([1]) true", "test.concurrent.each([1]) false",
			"describe.each([1]) true", "it.each([1]) false",
		})
	})
	t.Run("globals depend on the single active framework", func(t *testing.T) {
		assertResults(t, declared(t, `
import 'jest';
it.each([1])('a', () => {});
suite.each([1])('b', () => {});
const local = 1;
`), []string{"it.each([1]) true", "suite.each([1]) false"})
		assertResults(t, declared(t, `it.each([1])('a', () => {});`), []string{"it.each([1]) false"})
		assertResults(t, declared(t, `
import 'jest';
import 'vitest';
it.each([1])('a', () => {});
suite.each([1])('b', () => {});
`), []string{"it.each([1]) false", "suite.each([1]) true"})
	})
	t.Run("a shadowed or non-curried callee", func(t *testing.T) {
		assertResults(t, declared(t, `
import 'jest';
function f(it) { it.each([1])('a', () => {}); }
foo.each([1])('b');
`), []string{"it.each([1]) false", "foo.each([1]) false"})
	})
	t.Run("frameworks", func(t *testing.T) {
		got := collect(t, `import { test } from 'bun:test'; import 'vitest';`, nil, []ast.Kind{ast.KindEndOfFile}, func() visitFunc {
			return func(ctx rule.RuleContext, _ *ast.Node) (string, bool) {
				return fmt.Sprintf("%+v", GetParameterizedTestFrameworks(ctx)), true
			}
		})
		assertResults(t, got, []string{"{Bun:true Jest:false Vitest:true}"})
	})
}

func TestHasSupportedParameterizedCallback(t *testing.T) {
	got := outerCurriedCalls(t, `
import imported from 'x';
function named() {}
const arrow = () => {};
let reassigned = () => {};
reassigned = null;
function rewritten() {}
rewritten = 1;
const notFunction = 1;
it.each([1])('a', () => {});
it.each([1])('b', named);
it.each([1])('c', arrow);
it.each([1])('d', reassigned);
it.each([1])('e', imported);
it.each([1])('f');
it.each([1])('g', rewritten);
it.each([1])('h', notFunction);
it.each([1])('i', function () {});
it.each([1])('j', ((c) => c));
`, func(ctx rule.RuleContext, call *ast.Node) string {
		return fmt.Sprint(nodeText(ctx, call.Arguments()[0]), " ", HasSupportedParameterizedCallback(ctx, call), " ", HasCallback(call))
	})
	assertResults(t, got, []string{
		"it.each([1]) 'a' true true", "it.each([1]) 'b' true false", "it.each([1]) 'c' true false",
		"it.each([1]) 'd' false false", "it.each([1]) 'e' false false", "it.each([1]) 'f' false false",
		"it.each([1]) 'g' false false", "it.each([1]) 'h' false false", "it.each([1]) 'i' true true",
		"it.each([1]) 'j' true true",
	})
}

func TestGetStaticTitle(t *testing.T) {
	got := collect(t, "'a';\n`b`;\n`c${x}`;\n1;\n(`d`);\n`\\unicode`;\nx;", nil, []ast.Kind{ast.KindExpressionStatement}, func() visitFunc {
		return func(ctx rule.RuleContext, statement *ast.Node) (string, bool) {
			title, ok := GetStaticTitle(sonar.Unparen(statement.Expression()))
			return fmt.Sprintf("%t %s", ok, title), true
		}
	})
	assertResults(t, got, []string{"true a", "true b", "false ", "false ", "true d", "true \\unicode", "false "})
}
