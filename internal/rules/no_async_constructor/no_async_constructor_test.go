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
// Go translation of SonarJS rules/S7059/cb.test.ts with cb.fixture.ts and
// sentinel.fixture.js (master @ 7d097df4).
//
// DIVERGENCES:
//   - Each comment-based fixture is one invalid case holding the whole file, with
//     one error per `// Noncompliant` marker. The fixtures have no `^^^` markers,
//     so only the line is checked; the full location is checked through the
//     snapshot. Compliant lines are covered by the exact error count.
//   - sentinel.fixture.js runs as repro.js with tsconfig.checkJs.json.
//   - Go-only invalid case: optional-chain forms of the sentinel (see the rule's
//     DIVERGENCES).

package no_async_constructor

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoAsyncConstructor(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoAsyncConstructorRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		// Go-only: an optional call ends in an ESTree ChainExpression, so it is not
		// the resolved-promise sentinel.
		{
			Code: `class OptionalChains {
  constructor() {
    this.tail = Promise?.resolve();
    this.tail = Promise.resolve?.();
    this.tail = Promise?.resolve()!;
  }
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "noAsyncConstructor", Line: 3, Column: 5, EndLine: 3, EndColumn: 36},
				{MessageId: "noAsyncConstructor", Line: 4, Column: 5, EndLine: 4, EndColumn: 37},
				{MessageId: "noAsyncConstructor", Line: 5, Column: 5, EndLine: 5, EndColumn: 37},
			},
		},
		// cb.fixture.ts
		{
			Code: `async function fetchData() {
  return Promise.resolve();
}

class MyClass {
  constructor() {
    this.init = () => this.data = fetchData(); // compliant, declarations are not executed
    this.data = null;
  }

  async initialize() {
    this.data = await fetchData();
  }
}

(async () => {
  const myObject = new MyClass();
  await myObject.initialize();
})();


class MyClass {
  constructor() {
    console.log('correct');
    Promise.resolve().then(() => this.data = fetchData()); //Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class TaskQueue {
  private tail: Promise<void>;
  constructor() {
    this.tail = Promise.resolve();
    this[0] = Promise.resolve();
  }
}

class SentinelSyntax {
  constructor(ready: boolean) {
    this.tail = (Promise /* ready */ . resolve(/* no value */));
    this.tail = Promise.resolve() as Promise<void>;
    this.tail = Promise.resolve() satisfies Promise<void>;
    this.tail = Promise.resolve()!;
    this.tail = <Promise<void>>Promise.resolve();
    this.tail = ((<Promise<void>>Promise.resolve()) satisfies Promise<void>)! as Promise<void>;
    if (ready) {
      this.tail = Promise.resolve();
    }
    this.init = () => Promise.resolve(); // compliant, the function is not executed
  }
}

class PromiseArguments {
  constructor(thenable: PromiseLike<void>) {
    this.tail = Promise.resolve(undefined); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(undefined) as Promise<void>; // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this['tail'] = Promise.resolve(undefined); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(null); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(1); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(thenable); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(Promise.resolve()); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(...[]); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class AsynchronousOperations {
  constructor() {
    this.tail = Promise.resolve().then(() => this.data = fetchData()); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve().catch(() => {}); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve().finally(() => {}); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve().then(() => {}) satisfies Promise<void>; // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.reject(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.all([]); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.race([]); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = fetchData(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = new Promise<void>(resolve => queueMicrotask(resolve)).then(() => {}); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class ShadowedPromiseParameter {
  constructor(Promise: PromiseConstructor) {
    this.tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this['tail'] = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class ShadowedPromiseObject {
  constructor() {
    const Promise = { resolve: async () => {} };
    this.tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve()!; // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

declare function getCustomPromise(): { resolve(): Promise<void> };

class CustomPromise {
  constructor() {
    const Promise: { resolve(): Promise<void> } = getCustomPromise();
    this.tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class PromiseAlias {
  constructor() {
    const P = Promise;
    this.tail = P.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

function wrap(value: Promise<void>): void {}

class OtherPromiseUses {
  constructor(other: { tail: Promise<void> }) {
    this.tail = Promise['resolve'](); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this['tail'] = Promise.resolve();
    other.tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    other['tail'] = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail ||= Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this['tail'] ||= Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = wrap(Promise.resolve()); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = <Promise<void>><unknown>wrap(Promise.resolve()); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = (fetchData(), Promise.resolve()) as Promise<void>; // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.tail = Promise.resolve(), fetchData(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    fetchData(), this.tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    return Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class PrivateTaskQueue {
  #tail: Promise<void>;
  constructor() {
    this.#tail = Promise.resolve();
  }
}

class PrivateAsynchronousTaskQueue {
  #tail: Promise<void>;
  constructor() {
    this.#tail = Promise.resolve().then(() => {}); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

declare function getName(): string;

class DynamicFieldTaskQueue {
  constructor(name: string) {
    this[name] = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this[getName()] = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this[` + "`" + `tail${name}` + "`" + `] = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "noAsyncConstructor", Line: 25},
				{MessageId: "noAsyncConstructor", Line: 54},
				{MessageId: "noAsyncConstructor", Line: 55},
				{MessageId: "noAsyncConstructor", Line: 56},
				{MessageId: "noAsyncConstructor", Line: 57},
				{MessageId: "noAsyncConstructor", Line: 58},
				{MessageId: "noAsyncConstructor", Line: 59},
				{MessageId: "noAsyncConstructor", Line: 60},
				{MessageId: "noAsyncConstructor", Line: 61},
				{MessageId: "noAsyncConstructor", Line: 67},
				{MessageId: "noAsyncConstructor", Line: 68},
				{MessageId: "noAsyncConstructor", Line: 69},
				{MessageId: "noAsyncConstructor", Line: 70},
				{MessageId: "noAsyncConstructor", Line: 71},
				{MessageId: "noAsyncConstructor", Line: 72},
				{MessageId: "noAsyncConstructor", Line: 73},
				{MessageId: "noAsyncConstructor", Line: 74},
				{MessageId: "noAsyncConstructor", Line: 75},
				{MessageId: "noAsyncConstructor", Line: 81},
				{MessageId: "noAsyncConstructor", Line: 82},
				{MessageId: "noAsyncConstructor", Line: 89},
				{MessageId: "noAsyncConstructor", Line: 90},
				{MessageId: "noAsyncConstructor", Line: 99},
				{MessageId: "noAsyncConstructor", Line: 106},
				{MessageId: "noAsyncConstructor", Line: 114},
				{MessageId: "noAsyncConstructor", Line: 116},
				{MessageId: "noAsyncConstructor", Line: 117},
				{MessageId: "noAsyncConstructor", Line: 118},
				{MessageId: "noAsyncConstructor", Line: 119},
				{MessageId: "noAsyncConstructor", Line: 120},
				{MessageId: "noAsyncConstructor", Line: 121},
				{MessageId: "noAsyncConstructor", Line: 122},
				{MessageId: "noAsyncConstructor", Line: 123},
				{MessageId: "noAsyncConstructor", Line: 124},
				{MessageId: "noAsyncConstructor", Line: 125},
				{MessageId: "noAsyncConstructor", Line: 126},
				{MessageId: "noAsyncConstructor", Line: 140},
				{MessageId: "noAsyncConstructor", Line: 148},
				{MessageId: "noAsyncConstructor", Line: 149},
				{MessageId: "noAsyncConstructor", Line: 150},
			},
		},
		// sentinel.fixture.js
		{
			Code: `class JsTaskQueue {
  constructor() {
    this.tail = Promise.resolve();
    this['tail'] = Promise.resolve();
    this[0] = Promise.resolve();
  }
}

class JsPrivateTaskQueue {
  #tail;
  constructor() {
    this.#tail = Promise.resolve();
  }
}

class JsAsynchronousTaskQueue {
  #tail;
  constructor() {
    this.tail = Promise.resolve().then(() => this.data = 'ready'); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this['tail'] = Promise.resolve(undefined); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.#tail = Promise.resolve().then(() => {}); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}

class JsShadowedPromise {
  #tail;
  constructor() {
    const Promise = { resolve: async () => {} };
    this.tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
    this.#tail = Promise.resolve(); // Noncompliant {{Refactor this asynchronous operation outside of the constructor.}}
  }
}
`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "noAsyncConstructor", Line: 19},
				{MessageId: "noAsyncConstructor", Line: 20},
				{MessageId: "noAsyncConstructor", Line: 21},
				{MessageId: "noAsyncConstructor", Line: 29},
				{MessageId: "noAsyncConstructor", Line: 30},
			},
		},
	})
}
