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
// Go translation of SonarJS rules/S8785/unit.test.ts (master @ 7d097df4), with the
// package.json files of fixtures/, fixtures/jest-globals, fixtures/mocha-globals and
// fixtures/cypress-globals.
//
// DIVERGENCES:
//   - Every case runs against this package's fixtures/ directory (own tsconfig.json
//     with noEmit, include **/*). The TS file has an untyped tester (the
//     DefaultParserRuleTester part) and a typed one; here type information is always
//     available, so both parts run typed. No expectation of the untyped part depends
//     on the absence of types.
//   - Cases with a `filename` keep it as a virtual file of the test program:
//     service.test.ts, pending.test.ts, reference.test.js, mixed.test.ts, local.test.js,
//     nested.test.ts, aws-cdk.test.ts and test.js (the TS `fixtures/test.js`) sit in
//     fixtures/ (package.json `{}`, no test framework); `suite.test.js` sits in
//     fixtures/jest-globals, fixtures/mocha-globals and fixtures/cypress-globals, each
//     with its own package.json (jest, mocha and cypress dependency), as in TS.
//     Cases of the typed tester have no filename and use the tester's file.ts.
//   - The TS `sonarRuntime` cases (message id `sonarRuntime` with the JSON
//     sonarRuntimeData) use the rule's own message id here (asyncSuiteCallback,
//     removeAsync, asyncHelperCall); the message text and the secondary locations
//     (message, line, column, endLine, endColumn) are checked through the snapshot.
//   - Errors carry the message id (and the removeAsync suggestion with its output),
//     as in the TS cases; the TS gives no other location.

package synchronous_suite_callback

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

func TestSynchronousSuiteCallback(t *testing.T) {
	t.Parallel()
	const jestGlobals = "jest-globals/suite.test.js"
	const mochaGlobals = "mocha-globals/suite.test.js"
	const cypressGlobals = "cypress-globals/suite.test.js"
	const noFrameworkFixture = "test.js"
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &SynchronousSuiteCallbackRule, []rule_tester.ValidTestCase{
		{
			// synchronous arrow / function callbacks
			Code: `
import { describe, suite, context } from 'mocha';
describe('user service', () => {
  it('returns users', () => {});
});
suite('billing', function () {});
context('checkout', () => {});
          `,
			FileName: "service.test.ts",
		},
		{
			// a non-async generator callback is fine
			Code: `
import { describe } from 'mocha';
describe('user service', function* () {});
          `,
			FileName: "service.test.ts",
		},
		{
			// pending suite without a callback is valid
			Code: `
import { describe } from 'mocha';
describe('not implemented yet');
          `,
			FileName: "pending.test.ts",
		},
		{
			// callback passed by reference may resolve to a function: do not report
			Code: `
const mocha = require('mocha');
function register() {}
describe('user service', register);
describe('payments', getCallback());
describe('orders', cb);
          `,
			FileName: "reference.test.js",
		},
		{
			// skip and focus-skip variants are excluded: their tests never run anyway
			Code: `
describe.skip('a', async () => {});
xdescribe('b', async () => {});
describe.skip.each([1])('c', async () => {});
xdescribe.each([1])('d', async () => {});
          `,
			FileName: jestGlobals,
		},
		{
			// Mocha skip variants are excluded too
			Code: `
context.skip('a', async () => {});
suite.skip('b', async () => {});
describe.skip('c', async () => {});
          `,
			FileName: mochaGlobals,
		},
		{
			// A Vitest-only project (no jest/mocha/cypress dependency) is out of scope: Vitest
			// awaits the suite callback, so an async callback is safe there
			Code: `
import { describe } from 'vitest';
describe('user service', async () => {
  await loadConfig();
  it('returns users', () => {});
});
          `,
			FileName: noFrameworkFixture,
		},
		{
			// a Vitest import is excluded even when the project also uses Mocha
			Code: `
import { describe } from 'vitest';
const mocha = require('mocha');
describe('user service', async () => {
  await loadConfig();
  it('returns users', () => {});
});
          `,
			FileName: "mixed.test.ts",
		},
		{
			// a locally-defined function named describe is not a framework suite
			Code: `
const mocha = require('mocha');
function describe(cb) {}
describe(async () => {});
          `,
			FileName: "local.test.js",
		},
		{
			// no supported test framework: rule does not apply
			Code: `
describe('user service', async () => {});
          `,
			FileName: noFrameworkFixture,
		},
		{
			// an await nested inside another function is not a top-level await of the suite callback,
			// and a synchronous suite callback is always fine
			Code: `
import { describe } from 'mocha';
describe('user service', () => {
  it('returns users', async () => {
    await loadConfig();
  });
});
          `,
			FileName: "nested.test.ts",
		},
		{
			// Assertion-library calls are external APIs, not local async helpers to resolve.
			Code: `
import { describe } from 'mocha';
import { Template } from 'aws-cdk-lib/assertions';
describe('stack', () => {
  Template.fromStack(stack).hasResourceProperties('AWS::S3::Bucket', {});
});
          `,
			FileName: "aws-cdk.test.ts",
		},
		// typed tester
		{
			// sync helper is never async — no issue
			Code: `import { describe } from 'mocha';
function setup() { return 42; }
describe('suite', () => { setup(); });`,
		},
		{
			// async helper has no tests after its await — nothing dropped
			Code: `import { describe } from 'mocha';
async function setup() { await Promise.resolve(); }
describe('suite', () => { setup(); });`,
		},
		{
			// async helper has tests but BEFORE its await — nothing dropped
			Code: `import { describe } from 'mocha';
async function setup() {
  it('before', () => {});
  await Promise.resolve();
}
describe('suite', () => { setup(); });`,
		},
		{
			// only one hop is followed for referenced suite callbacks
			Code: `import { describe } from 'mocha';
async function setup() {
  await Promise.resolve();
  it('dropped', () => {});
}
const register = setup;
describe('suite', register);`,
		},
		{
			// concise-body arrow with sync helper — no issue
			Code: `import { describe } from 'mocha';
function syncHelper() { return 42; }
describe('suite', () => syncHelper());`,
		},
		{
			// cross-file helper via declare: no ESTree body available — skip
			Code: `import { describe } from 'mocha';
declare function asyncHelper(): Promise<void>;
describe('suite', () => { asyncHelper(); });`,
		},
	}, []rule_tester.InvalidTestCase{
		{
			// `@jest/globals` is a supported Jest entry point and must be detected like `jest`
			Code: `import { describe } from '@jest/globals';
describe('user service', async () => {
  await setup();
});`,
			FileName: "service.test.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// async callback without a top-level await: remove the misleading async keyword
			Code: `import { describe } from 'mocha';
describe('user service', async () => {
  it('returns users', () => {});
});`,
			FileName: "service.test.ts",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "removeAsync",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "removeAsyncQuickFix",
							Output: `import { describe } from 'mocha';
describe('user service', () => {
  it('returns users', () => {});
});`,
						},
					},
				},
			},
		},
		{
			// a nested suite is flagged independently of its (synchronous) parent, and the quick fix
			// removes only the nested async keyword
			Code: `describe('outer', () => {
  describe('inner', async () => {
    it('returns users', () => {});
  });
});`,
			FileName: mochaGlobals,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "removeAsync",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "removeAsyncQuickFix",
							Output: `describe('outer', () => {
  describe('inner', () => {
    it('returns users', () => {});
  });
});`,
						},
					},
				},
			},
		},
		{
			// both an async parent and an async nested suite are flagged
			Code: `
describe('outer', async () => {
  await setup();
  describe('inner', async () => {
    await innerSetup();
  });
});
          `,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}, {MessageId: "asyncSuiteCallback"}},
		},
		{
			// async callback with a top-level await: tests declared after it are silently dropped
			Code: `
describe('user service', async () => {
  const config = await loadConfig();
  it('returns users', () => {});
});
          `,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// a top-level `for await...of` is also an awaiting suite callback
			Code: `
describe('user service', async () => {
  for await (const chunk of stream()) {}
  it('returns users', () => {});
});
          `,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// Jest variants: aliases, modifiers, and the curried .each forms all raise
			Code: `
describe.only('a', async () => { await a(); });
fdescribe('b', async () => { await b(); });
describe.each([1])('c', async () => { await c(); });
describe.only.each([1])('d', async () => { await d(); });
fdescribe.each([1])('e', async () => { await e(); });
          `,
			FileName: jestGlobals,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "asyncSuiteCallback"},
				{MessageId: "asyncSuiteCallback"},
				{MessageId: "asyncSuiteCallback"},
				{MessageId: "asyncSuiteCallback"},
				{MessageId: "asyncSuiteCallback"},
			},
		},
		{
			// Mocha aliases context() and suite()
			Code: `
context('checkout', async () => { await a(); });
suite('billing', async function () { await b(); });
          `,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}, {MessageId: "asyncSuiteCallback"}},
		},
		{
			// Cypress globals (project depends on cypress)
			Code: `
describe('e2e', async () => { await a(); });
context('group', async () => { await b(); });
          `,
			FileName: cypressGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}, {MessageId: "asyncSuiteCallback"}},
		},
		{
			// secondary locations point at the tests dropped after the await
			// (line 3, columns 2-4, "This test is declared after the await and is never registered.")
			Code: `describe('user service', async () => {
  await loadConfig();
  it('returns users', () => {});
});`,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// secondary locations also cover registrations nested in blocks (if/try/loops) after the
			// await: they are dropped too. The walk stops at function boundaries, so the `it` inside
			// the dropped nested `describe` is not collected separately (only the `describe` callee).
			// (line 4 col 4-6, line 5 col 4-12)
			Code: `describe('svc', async () => {
  await loadConfig();
  if (cond) {
    it('a', () => {});
    describe('inner', () => {
      it('b', () => {});
    });
  }
});`,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// secondary locations for a `for await...of` suspension cover tests declared *inside* the
			// loop body as well as after it: the loop suspends on the first `iterator.next()`, so its
			// body never runs during discovery and every registration there is dropped too.
			// (line 3 col 4-6, line 5 col 2-4)
			Code: `describe('svc', async () => {
  for await (const chunk of stream()) {
    it('inside', () => {});
  }
  it('after', () => {});
});`,
			FileName: mochaGlobals,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// regression: the removeAsync report carries no secondary locations
			Code: `describe('user service', async () => {
  it('returns users', () => {});
});`,
			FileName: mochaGlobals,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "removeAsync",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "removeAsyncQuickFix",
							Output: `describe('user service', () => {
  it('returns users', () => {});
});`,
						},
					},
				},
			},
		},
		// typed tester
		{
			// async callback passed by reference to a named function: report on the declaration,
			// but do not auto-fix because the function may be reused elsewhere
			Code: `import { describe } from 'mocha';
async function register() {
  it('registered', () => {});
}
describe('suite', register);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "removeAsync"}},
		},
		{
			// async callback passed by reference through a variable initializer is also resolved
			Code: `import { describe } from 'mocha';
const register = async () => {
  await Promise.resolve();
  it('dropped', () => {});
};
describe('suite', register);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// one-hop resolution also catches named async function declarations with dropped tests
			Code: `import { describe } from 'mocha';
async function register() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', register);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// the callback can still be found when the suite title is itself passed by reference
			Code: `import { describe } from 'mocha';
const title = 'suite';
async function register() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe(title, register);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}},
		},
		{
			// Sync describe + unawaited async helper with dropped tests
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', () => {
  testing();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// AWS CDK assertion boundary: the assertion must not be resolved as a local helper,
			// while the adjacent local async helper is still reported.
			Code: `import { describe, it } from 'mocha';
import { Stack } from 'aws-cdk-lib';
import { Bucket } from 'aws-cdk-lib/aws-s3';
import { Template } from 'aws-cdk-lib/assertions';

async function registerTests() {
  await Promise.resolve();
  it('dropped', () => {});
}

describe('stack', () => {
  const stack = new Stack();
  new Bucket(stack, 'Bucket', { bucketName: 'example-bucket' });
  Template.fromStack(stack).hasResourceProperties('AWS::S3::Bucket', {
    BucketName: 'example-bucket',
  });
  registerTests();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// User-defined async helper named after a framework hook (e.g. 'before') must be
			// reported — the bare-name match against TEST_FRAMEWORK_STRUCTURE_FUNCTIONS must not
			// exempt it without verifying import provenance.
			Code: `import { describe } from 'mocha';
async function before() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', () => {
  before();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// top-level await inside a variable initializer still drops later tests in the helper
			Code: `import { describe } from 'mocha';
async function testing() {
  const value = await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', () => {
  testing();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// Async describe (no top-level await) + unawaited async helper
			// removeAsync (with QF) + asyncHelperCall both fire
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', async () => {
  testing();
});`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "removeAsync",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{
							MessageId: "removeAsyncQuickFix",
							Output: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', () => {
  testing();
});`,
						},
					},
				},
				{MessageId: "asyncHelperCall"},
			},
		},
		{
			// Async describe + top-level await that IS the async helper
			// asyncHelperCall fires, asyncSuiteCallback suppressed
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped in helper', () => {});
}
describe('suite', async () => {
  await testing();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// Tests dropped in both the helper body and the describe body
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped in helper', () => {});
}
describe('suite', async () => {
  await testing();
  it('dropped in describe', () => {});
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// Async describe + non-helper top-level await + unawaited async helper
			// asyncSuiteCallback + asyncHelperCall both fire independently
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped in helper', () => {});
}
describe('suite', async () => {
  await Promise.resolve();
  it('dropped in describe', () => {});
  testing();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncSuiteCallback"}, {MessageId: "asyncHelperCall"}},
		},
		{
			// sonarRuntime — asyncHelperCall secondary locations: tests inside the helper
			// (line 4 col 2-4)
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', () => {
  testing();
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// concise-body arrow: () => helper() — unawaited async helper
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', () => testing());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// concise-body arrow: async () => await helper() — awaited async helper
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped', () => {});
}
describe('suite', async () => await testing());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// sonarRuntime — awaited async helper: secondaries from helper body + describe body
			// (line 4 col 2-4, line 8 col 2-4)
			Code: `import { describe } from 'mocha';
async function testing() {
  await Promise.resolve();
  it('dropped in helper', () => {});
}
describe('suite', async () => {
  await testing();
  it('dropped in describe', () => {});
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}},
		},
		{
			// sonarRuntime — two sequential awaited helpers: each reports only its own dropped tests,
			// with no overlap between their secondary locations.
			// (first: line 4 and 12; second: line 8 and 14, all col 2-4)
			Code: `import { describe } from 'mocha';
async function helperA() {
  await Promise.resolve();
  it('dropped in helperA', () => {});
}
async function helperB() {
  await Promise.resolve();
  it('dropped in helperB', () => {});
}
describe('suite', async () => {
  await helperA();
  it('dropped after helperA', () => {});
  await helperB();
  it('dropped after helperB', () => {});
});`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "asyncHelperCall"}, {MessageId: "asyncHelperCall"}},
		},
	})
}
