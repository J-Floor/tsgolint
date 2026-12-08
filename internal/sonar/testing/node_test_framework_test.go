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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/node-test.test.ts
// (master @ 7d097df4), the `isAssertion` suite, plus Go-only tests for
// getSkippedTests (no TS helper test).
//
// DIVERGENCES:
//   - The TS cases run through ESLint's Linter as a.test.js (espree, module); Go runs
//     them as file.ts. The expected values (call source texts) are unchanged.
//   - `import { test } from 'some-other-runner'` is unresolved in the fixtures
//     program; the check is name based, as in TS.

package sonartesting

import (
	"fmt"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// detectedNodeTest is the `detected(source)` helper of node-test.test.ts.
func detectedNodeTest(t *testing.T, code string) []string {
	t.Helper()
	return collectCalls(t, code, nil, func(ctx rule.RuleContext, node *ast.Node) (string, bool) {
		if NodeTestIsAssertion(ctx, node) {
			return nodeText(ctx, node), true
		}
		return "", false
	})
}

func TestNodeTestIsAssertion(t *testing.T) {
	t.Run("recognizes assertions on the context parameter of every entry point", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test, { it } from 'node:test';
test('default export', t => { t.assert.equal(a, b); });
it('named export', ctx => { ctx.assert.ok(value); });
`), []string{"t.assert.equal(a, b)", "ctx.assert.ok(value)"})
	})
	t.Run("recognizes assertions nested inside the callback", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test('nested', async t => {
  for (const c of cases) {
    if (c) { t.assert.deepStrictEqual(c, expected); }
  }
});
`), []string{"t.assert.deepStrictEqual(c, expected)"})
	})
	t.Run("recognizes assertions in skipped and focused tests", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test.skip('skipped', t => { t.assert.ok(value); });
test.only('focused', t => { t.assert.equal(actual, expected); });
`), []string{"t.assert.ok(value)", "t.assert.equal(actual, expected)"})
	})
	t.Run("ignores a receiver that is not the context parameter", func(t *testing.T) {
		// Same shape, but `helper` is a local object and `t` here is an ordinary parameter of a
		// function nobody passed to node:test.
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test('lookalikes', () => {
  const helper = { assert: { equal() {} } };
  helper.assert.equal(a, b);
});
function standalone(t) { t.assert.equal(a, b); }
`), nil)
	})
	t.Run("ignores the context parameter when the file does not use node:test", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import { test } from 'some-other-runner';
test('t', t => { t.assert.equal(a, b); });
`), nil)
	})
	t.Run("ignores non-assert members of the context", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test('t', t => { t.diagnostic('note'); t.mock.fn(); });
`), nil)
	})
	t.Run("resolves the nearest binding when callbacks nest", func(t *testing.T) {
		// The inner `t` shadows the outer one and is not a test context.
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test('outer', t => {
  t.assert.ok(1);
  helpers.forEach(t => { t.assert.ok(2); });
});
`), []string{"t.assert.ok(1)"})
	})
	t.Run("rejects a lexical binding that shadows the context parameter", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test('shadowed', t => {
  (() => {
    const t = { assert: { ok() {} } };
    t.assert.ok(true);
  })();
});
`), nil)
	})

	// Go-only tests.
	t.Run("rejects computed members, optional-chain parentheses and non-call nodes", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
test('shapes', t => {
  t['assert'].ok(1);
  t.assert['ok'](2);
  t.assert?.ok(3);
  (t?.assert).ok(4);
  t.assert.ok(5);
  new t.assert.ok(6);
});
`), []string{"t.assert?.ok(3)", "t.assert.ok(5)"})
	})
	t.Run("a test callback that is not directly an argument is not a context", func(t *testing.T) {
		assertResults(t, detectedNodeTest(t, `
import test from 'node:test';
const run = t => { t.assert.ok(1); };
test('indirect', run);
test('wrapped', t => { run(t); }, () => {});
test('parenthesised', ((t) => { t.assert.ok(2); }));
`), []string{"t.assert.ok(2)"})
	})
}

func TestNodeTestGetSkippedTests(t *testing.T) {
	// Go-only: getSkippedTests has no helper test in SonarJS.
	describeSkips := func(ctx rule.RuleContext, call *ast.Node) (string, bool) {
		skips := NodeTestGetSkippedTests(ctx, call)
		if skips == nil {
			return "", false
		}
		parts := make([]string, 0, len(skips))
		for _, skip := range skips {
			parts = append(parts, fmt.Sprintf("%s reason=%t target=%t", nodeText(ctx, skip.Node), skip.HasReason, skip.CommentTarget != nil))
		}
		return "[" + strings.Join(parts, "; ") + "]", true
	}
	t.Run("options argument", func(t *testing.T) {
		assertResults(t, collectCalls(t, `
import test from 'node:test';
test('a', { skip: true }, () => {});
test('b', { skip: 'not ready' }, () => {});
test('c', { skip: '' }, () => {});
test('d', { skip: false }, () => {});
test('e', { skip: 1 }, () => {});
const options = { skip: 'because' };
test('f', options, () => {});
test('g', { ...options }, () => {});
test('h', { only: true }, () => {});
`, nil, describeSkips), []string{
			"[skip: true reason=false target=false]",
			"[skip: 'not ready' reason=true target=false]",
			"[skip: '' reason=false target=false]",
			"[skip: 'because' reason=true target=false]",
			// getProperty follows the spread of a single-write object, as in TS.
			"[skip: 'because' reason=true target=false]",
		})
	})
	t.Run("context skip calls", func(t *testing.T) {
		assertResults(t, collectCalls(t, `
import test from 'node:test';
test('a', t => { t.skip(); });
test('b', t => { t.skip('why'); t.skip(''); });
test('c', async function (t) { if (x) { t.skip(); } t.diagnostic(); foo(t); });
test('d', () => {});
test('e', ({ skip }) => {});
test('f', named);
function named(ctx) { ctx.skip('named'); }
test('g', t => { t?.skip(); });
`, nil, describeSkips), []string{
			"[t.skip reason=false target=false]",
			"[t.skip reason=true target=false; t.skip reason=false target=false]",
			"[t.skip reason=false target=false]",
			"[ctx.skip reason=true target=false]",
			"[t?.skip reason=false target=false]",
		})
	})
	t.Run("a call that is not node:test's test", func(t *testing.T) {
		assertResults(t, collectCalls(t, `
import { it } from 'node:test';
it('a', t => { t.skip(); });
other('b', t => { t.skip(); });
`, nil, describeSkips), []string(nil))
	})
}
