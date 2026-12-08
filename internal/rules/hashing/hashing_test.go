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
// Go translation of SonarJS rules/S4790/cb.test.ts + cb.fixture.js (master @ 7d097df4).
// S4790 has no unit.test.ts; cb.test.ts runs the comment-based checker on cb.fixture.js.
//
// DIVERGENCES:
//   - The comment-based fixture is one invalid case holding the whole fixture (a
//     JavaScript file: repro.js, tsconfig.checkJs.json), with one error per
//     `// Noncompliant` marker; its compliant lines are covered by the exact error
//     count. Columns are given where the fixture has `// ^^^` carets (lines 6, 25
//     and 34). The expected message is checked through the snapshot.

package hashing

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestHashing(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &HashingRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: `const c = require('crypto');
c.createHash();
c.createHash(unknown);
c.createHash('sha512');
c.createNotHash('sha1');
   c.createHash('sha1'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
// ^^^^^^^^^^^^
c.createHash('SHA1'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('md2'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('md4'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('md5'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('md6'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('haval128'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('hmacmd5'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('dsa'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('ripemd'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('ripemd128'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('ripemd160'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
c.createHash('hmacripemd160'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}

const foo = require('crypto');
foo.createHash('sha1'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}

const createHash = require('crypto').createHash;
   createHash('sha1'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
// ^^^^^^^^^^
import * as crypto from 'crypto';
crypto.createHash('sha1'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}

const otpyrc = require('otpyrc');
otpyrc.createHash('sha1');

crypto.subtle.digest('SHA-512', data);
   crypto.subtle.digest('SHA-1', data); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
// ^^^^^^^^^^^^^^^^^^^^
notCrypto.subtle.digest('SHA-1', data);
crypto.notSubtle.digest('SHA-1', data);
crypto.subtle.notDigest('SHA-1', data);

// Truncated digest output — short identifier, cache key, ETag
crypto.createHash('sha1').update(x).digest('hex').slice(0, 8);
crypto.createHash('md5').update(url).digest('hex').substring(0, 4);
crypto.createHash('sha1').update(x).digest('hex').slice(-6);
crypto.createHash('md5').update(payload).digest().slice(0, 4);
crypto.createHash('sha1').update(p).digest('hex').toUpperCase().slice(0, 5);

const h1 = crypto.createHash('sha1').update(x).digest('hex');
h1.slice(0, 8);

const PREFIX = 8;
crypto.createHash('sha1').update(x).digest('hex').slice(0, PREFIX);
crypto.createHash('md5').update(x).digest('hex').substring(0, PREFIX);

const hConst = crypto.createHash('sha1').update(x).digest('hex');
hConst.slice(0, PREFIX);

const h2 = crypto.createHash('md5').update(x).digest('hex'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
useFully(h2);

crypto.createHash('sha1').update(x).digest('hex'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('md5').update(x).digest('hex').toString(); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}

// Mixed-use binding: one ref full, one sliced — full ref still sensitive
const h3 = crypto.createHash('md5').update(password).digest('hex'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
storeCredential(h3);
h3.slice(0, 8);

// No-op slices don't actually truncate
crypto.createHash('sha1').update(x).digest('hex').slice(); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('sha1').update(x).digest('hex').slice(0); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('md5').update(x).digest('hex').substring(0); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('sha1').update(x).digest('hex').slice(-0); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('sha1').update(x).digest('hex').slice(0, undefined); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('sha1').update(x).digest('hex').slice(0, Infinity); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('sha1').update(x).digest('hex').slice(undefined); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('sha1').update(x).digest('hex').slice('foo'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('md5').update(x).digest('hex').substring(0, undefined); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('md5').update(x).digest('hex').substring(-1); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('md5').update(x).digest('hex').substring('foo'); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
crypto.createHash('md5').update(x).digest('hex').substring(undefined); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}

// crypto.subtle.digest truncation — same idiom, async via await or .then
async function subtleTruncated() {
  const b1 = await crypto.subtle.digest('SHA-1', data);
  b1.slice(0, 4);

  const LEN = 4;
  (await crypto.subtle.digest('SHA-1', data)).slice(0, LEN);
  (await crypto.subtle.digest('SHA-1', data)).slice(0, 4);

  crypto.subtle.digest('SHA-1', data).then(buf => buf.slice(0, 4));
  crypto.subtle.digest('SHA-1', data).then(function (buf) { return buf.slice(0, 4); });

  const b2 = await crypto.subtle.digest('SHA-1', data); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
  sendFully(b2);

  crypto.subtle.digest('SHA-1', data).then(buf => sendFully(buf)); // Noncompliant {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
}
`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				// {{Make sure this weak hash algorithm is not used in a sensitive context here.}}
				{MessageId: "message", Line: 6, Column: 4, EndLine: 6, EndColumn: 16},
				{MessageId: "message", Line: 8},
				{MessageId: "message", Line: 9},
				{MessageId: "message", Line: 10},
				{MessageId: "message", Line: 11},
				{MessageId: "message", Line: 12},
				{MessageId: "message", Line: 13},
				{MessageId: "message", Line: 14},
				{MessageId: "message", Line: 15},
				{MessageId: "message", Line: 16},
				{MessageId: "message", Line: 17},
				{MessageId: "message", Line: 18},
				{MessageId: "message", Line: 19},
				{MessageId: "message", Line: 22},
				{MessageId: "message", Line: 25, Column: 4, EndLine: 25, EndColumn: 14},
				{MessageId: "message", Line: 28},
				{MessageId: "message", Line: 34, Column: 4, EndLine: 34, EndColumn: 24},
				{MessageId: "message", Line: 57},
				{MessageId: "message", Line: 60},
				{MessageId: "message", Line: 61},
				{MessageId: "message", Line: 64},
				{MessageId: "message", Line: 69},
				{MessageId: "message", Line: 70},
				{MessageId: "message", Line: 71},
				{MessageId: "message", Line: 72},
				{MessageId: "message", Line: 73},
				{MessageId: "message", Line: 74},
				{MessageId: "message", Line: 75},
				{MessageId: "message", Line: 76},
				{MessageId: "message", Line: 77},
				{MessageId: "message", Line: 78},
				{MessageId: "message", Line: 79},
				{MessageId: "message", Line: 80},
				{MessageId: "message", Line: 94},
				{MessageId: "message", Line: 97},
			},
		},
	})
}
