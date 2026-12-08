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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/mocha.test.ts
// (master @ 7d097df4), plus the Go-only tests of the symbols it does not cover
// (isDescribeCase, isLifecycleHook, the explicit-empty-constructs default of
// IsTestConstruct) and of test_frameworks.ts isTestFrameworkCall /
// TEST_FRAMEWORK_STRUCTURE_FUNCTIONS (no TS helper test exists).
//
// DIVERGENCES:
//   - The TS cases parse with esprima and take `program.body[0].expression`; Go
//     visits the first ExpressionStatement of a file.ts and takes its expression.
//   - TS `extractTestCase(node)?.callback.type` is 'ArrowFunctionExpression'; Go
//     checks the callback kind is ast.KindArrowFunction.

package sonartesting

import (
	"fmt"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// firstExpression runs check on the expression of the first expression statement.
func firstExpression(t *testing.T, code string, check func(ctx rule.RuleContext, node *ast.Node) string) []string {
	t.Helper()
	first := true
	return collect(t, code, nil, []ast.Kind{ast.KindExpressionStatement}, func() visitFunc {
		return func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
			if !first {
				return "", false
			}
			first = false
			return check(ctx, node.Expression()), true
		}
	})
}

func TestMocha(t *testing.T) {
	t.Run("should recognize test constructs", func(t *testing.T) {
		got := firstExpression(t, `it('foo', () => {})`, func(_ rule.RuleContext, node *ast.Node) string {
			return fmt.Sprint(IsTestConstruct(node, nil))
		})
		assertResults(t, got, []string{"true"})
	})
	t.Run("should recognize special test constructs", func(t *testing.T) {
		got := firstExpression(t, `it.only('foo', () => {})`, func(_ rule.RuleContext, node *ast.Node) string {
			return fmt.Sprint(IsTestConstruct(node, nil))
		})
		assertResults(t, got, []string{"true"})
	})
	t.Run("should recognize test case aliases", func(t *testing.T) {
		got := firstExpression(t, `test.only('foo', () => {})`, func(_ rule.RuleContext, node *ast.Node) string {
			return fmt.Sprint(IsTestCase(node))
		})
		assertResults(t, got, []string{"true"})
	})
	t.Run("should extract test case aliases", func(t *testing.T) {
		got := firstExpression(t, `test('foo', () => {})`, func(ctx rule.RuleContext, node *ast.Node) string {
			testCase := ExtractTestCase(node)
			if testCase == nil {
				return "<nil>"
			}
			return fmt.Sprint(testCase.Callback.Kind == ast.KindArrowFunction, " ", nodeText(ctx, testCase.Node))
		})
		assertResults(t, got, []string{"true test"})
	})
	t.Run("should not recognize garbage", func(t *testing.T) {
		got := firstExpression(t, `'foo'`, func(_ rule.RuleContext, node *ast.Node) string {
			return fmt.Sprint(IsTestConstruct(node, nil))
		})
		assertResults(t, got, []string{"false"})
	})

	// Go-only tests.
	t.Run("classifies describe blocks, lifecycle hooks and test cases", func(t *testing.T) {
		got := collectCalls(t, `
describe('a', () => {});
context.skip('b', () => {});
beforeEach(() => {});
after.only(() => {});
specify('c', () => {});
describe[only]('d', () => {});
foo('e', () => {});
describe.each([1])('f', () => {});
it('g');
(it)('h', () => {});
`, nil, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
			return fmt.Sprintf("%s describe=%t hook=%t case=%t construct=%t", nodeText(ctx, sonar.Callee(node)),
				IsDescribeCase(node), IsLifecycleHook(node), IsTestCase(node), IsTestConstruct(node, nil)), true
		})
		assertResults(t, got, []string{
			"describe describe=true hook=false case=false construct=true",
			"context.skip describe=true hook=false case=false construct=true",
			"beforeEach describe=false hook=true case=false construct=true",
			"after.only describe=false hook=true case=false construct=true",
			"specify describe=false hook=false case=true construct=true",
			"describe[only] describe=true hook=false case=false construct=true",
			"foo describe=false hook=false case=false construct=false",
			// `describe.each([1])` is a call whose callee is a call: not a plain construct.
			"describe.each([1]) describe=false hook=false case=false construct=false",
			"describe.each describe=false hook=false case=false construct=false",
			"it describe=false hook=false case=true construct=true",
			"it describe=false hook=false case=true construct=true",
		})
	})
	t.Run("explicit empty constructs match nothing, nil means the default list", func(t *testing.T) {
		got := collectCalls(t, `it('a', () => {})`, nil, func(_ rule.RuleContext, node *ast.Node) (string, bool) {
			return fmt.Sprint(IsTestConstruct(node, []string{}), IsTestConstruct(node, nil), IsTestConstruct(node, []string{"it"})), true
		})
		assertResults(t, got, []string{"false true true"})
	})
	t.Run("extractTestCase returns nil without a function callback", func(t *testing.T) {
		got := collectCalls(t, `
it('no callback');
it('named', callback);
it('parenthesised', (function () {}));
describe('not a test case', () => {});
it('a', async function () {});
`, nil, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
			testCase := ExtractTestCase(node)
			if testCase == nil {
				return "<nil>", true
			}
			return nodeText(ctx, testCase.Node) + ":" + nodeText(ctx, testCase.Callback), true
		})
		assertResults(t, got, []string{"<nil>", "<nil>", "it:function () {}", "<nil>", "it:async function () {}"})
	})
}

func TestIsTestFrameworkCall(t *testing.T) {
	// Go-only: test-frameworks.ts has no helper test in SonarJS.
	got := collectCalls(t, `
describe('a', () => {});
describe.only('b', () => {});
test.skip('c', () => {});
beforeAll(() => {});
xit('d', () => {});
fcontext('e', () => {});
suite('f', () => {});
other('g');
other.describe('h');
describe['x']('i');
(describe)('j');
a.b.describe('k');
describe?.('l');
describe();
import('m');
`, nil, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if node.Expression().Kind == ast.KindImportKeyword {
			return "import " + fmt.Sprint(IsTestFrameworkCall(node)), true
		}
		return nodeText(ctx, node) + " " + fmt.Sprint(IsTestFrameworkCall(node)), true
	})
	assertResults(t, got, []string{
		"describe('a', () => {}) true",
		"describe.only('b', () => {}) true",
		"test.skip('c', () => {}) true",
		"beforeAll(() => {}) true",
		"xit('d', () => {}) true",
		"fcontext('e', () => {}) true",
		"suite('f', () => {}) true",
		"other('g') false",
		"other.describe('h') false",
		"describe['x']('i') true",
		"(describe)('j') true",
		"a.b.describe('k') false",
		"describe?.('l') true",
		"describe() true",
		"import false",
	})
	for _, name := range []string{"describe", "context", "suite", "it", "test", "specify", "before", "after", "beforeEach",
		"afterEach", "beforeAll", "afterAll", "xdescribe", "xcontext", "xit", "xtest", "fdescribe", "fcontext", "fit", "ftest"} {
		if _, ok := TestFrameworkStructureFunctions[name]; !ok {
			t.Errorf("TestFrameworkStructureFunctions misses %q", name)
		}
	}
	if len(TestFrameworkStructureFunctions) != 20 {
		t.Errorf("TestFrameworkStructureFunctions has %d entries, want 20", len(TestFrameworkStructureFunctions))
	}
}
