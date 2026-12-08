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
// Go translation of SonarJS rules/S2245/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts runs its first block with DefaultParserRuleTester and its
//     second block ("S2245 TypeScript import forms") with
//     NoTypeCheckingRuleTester. tsgolint always has type information, so every
//     case runs through the typed tester on the default file (file.ts) with
//     unchanged expectations. The five cases of the second block come last.
//   - `errors: 1` is one {MessageId: "safeGenerator"} entry; the location
//     given for the `node:crypto` case is ported (Line/EndLine/Column/EndColumn).
//   - Case code that mentions 'crypto-js/aes' is only a string for the
//     module-name check; the TS test imports nothing from crypto-js.

package pseudo_random

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPseudoRandom(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PseudoRandomRule, []rule_tester.ValidTestCase{
		// names bound to nested functions belong to those functions, as for declarations
		{Code: `const verifyInput = (x) => {};
const id = Math.random();`},
		{Code: `function outer() { const hashPassword = () => {}; return Math.random(); }`},
		{Code: `const helpers = { verify: () => {} };
const id = Math.random();`},
		// a variable holding a callback's result is still a name in this scope
		{Code: `function f() { const x = [1].map(() => 1); return Math.random(); }`},
		// `insecure` alone is not a keyword; only the two-word form is
		{Code: `function f() { const insecure = Math.random(); }`},
		{Code: `class Shuffler { run() { return Math.random(); } }`},
		// keyword in an unrelated top-level function does not count for module-level code
		{Code: `function verifyInput(x) {}
const id = Math.random();`},
		{Code: `class A { verify() {} }
const id = Math.random();`},
		// identifiers of nested functions are other scopes
		{Code: `function outer() { function hashPassword() {} return Math.random(); }`},
		{Code: `class A { shuffle(xs) { return xs.map(() => Math.random()); } }`},
		// anonymous module wrapper must not pull unrelated identifiers of the whole file into scope
		{Code: `(function () { function tokenize() { var token; } var f = function () { return Math.random(); }; })();`},
		{Code: `foo(x)`},
		{Code: `"Math.random()"`},
		{Code: `Math.foo()`},
		{Code: `Foo.random()`},
		{Code: `let x = Math.random();`},
		{Code: `foo(Math.random())`},
		{Code: `let random = Math.random; foo(random());`},
		{Code: `import _ from 'lodash';
export function shuffleCards(cards) { return [...cards].sort(() => Math.random() - 0.5); }`},
		{Code: `function randomDelayMs() { return Math.floor(Math.random() * 500); }`},
		// 'iv' and 'ecc' must not match as substrings
		{Code: `function derivePrivateEccentric() { return Math.random(); }`},
		// keyword outside the enclosing function does not count
		{Code: `function generateToken() {}
function pickColor() { return Math.random(); }`},
		// second block (NoTypeCheckingRuleTester)
		{Code: `import lodash = require('lodash'); foo(Math.random());`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `function f() { const token = [1].map(() => 1); return Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const insecureRandom = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		// class name is outside the method but part of its context
		{
			Code:   `class AuthService { shuffle() { return Math.random(); } }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		// result variable of a callback-built value
		{
			Code:   `const token = Array.from({ length: 16 }, () => chars[Math.floor(Math.random() * 62)]).join('');`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function build() { const token = Array.from({ length: 16 }, () => Math.random()); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `import AES from 'crypto-js/aes'; foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `import { useSession } from 'next-auth/react'; foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const aes = require('crypto-js/aes'); foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const AES256_KEY = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const RSA2048 = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const HMAC256 = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const AES_256_KEY = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const SHA256RSA = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const aes256key = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		// digit-bearing keywords still match whole
		{
			Code:   `function f() { const pbkdf2 = Math.random(); const ChaCha20 = 1; }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const PBKDF2SALT = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `class A { generateToken() { return [1].map(() => Math.random()); } }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function generatePassword(n) { return Array.from({ length: n }, () => chars[Math.floor(Math.random() * chars.length)]).join(''); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function generateToken() { return [...Array(16)].map(() => Math.random().toString(36)[2]).join(''); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const f = () => [1].map(() => Math.random()); const g = { makeSecret() { return [1].map(() => Math.random()); } };`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const h = require('crypto').createHash('sha256'); foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `require('crypto').randomBytes(8); foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `export * from 'crypto'; foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code: `import { createCipheriv } from 'node:crypto';
export function pickColor() { return Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator", Line: 2, EndLine: 2, Column: 38, EndColumn: 51}},
		},
		{
			Code:   `const c = require('crypto'); foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `import { x } from '@noble/hashes/sha256'; foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function generateSessionToken() { return Math.random().toString(36); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function resetPassword(email) { const code = Math.floor(Math.random() * 1000000); send(email, code); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function sign(payload) { const nonce = Math.random(); return hash(payload + nonce); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const generateToken = () => Math.random();`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const obj = { makeSecret: function () { return Math.random(); } };`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const token = Math.random();`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const sessionId = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const randomBytes = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `function f() { const AES_KEY = Math.random(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code: `export class InsecureRandomService extends ChallengeService {
  public static generate5RandomValues(numberOfValues = 5): number[] {
    const numbers = []
    for (let i = 0; i < 5; i++)
      numbers.push(Math.random())
    return numbers
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const generateToken = (() => Math.random()) as () => number;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const generateToken = (() => Math.random()) satisfies () => number;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `const generateToken = (() => Math.random())!;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
		{
			Code:   `import crypto = require('crypto'); foo(Math.random());`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "safeGenerator"}},
		},
	})
}
