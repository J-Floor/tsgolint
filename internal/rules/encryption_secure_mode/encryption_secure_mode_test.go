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
// Go translation of SonarJS rules/S5542/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test runs every case twice: with DefaultParserRuleTester (no types) and
//     with RuleTester (types). The rule does not use types, so both runs give the
//     same results; only the typed run is ported (rule_tester always has types).
//   - Cases with `errors: N` (no lines given) become N entries with the message id
//     only; their locations are checked through the snapshot.
//   - Go-only cases: a parenthesised first argument, reported without its
//     parentheses, and an optional call `crypto?.createCipheriv(...)` (a
//     CallExpression inside an ESTree ChainExpression, checked the same way).

package encryption_secure_mode

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestEncryptionSecureMode(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &EncryptionSecureModeRule, []rule_tester.ValidTestCase{
		{Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      var iv8 = Buffer.from(crypto.randomBytes(8));
      const nonce = crypto.randomBytes(12);
      crypto.createCipheriv("AES-128-CFB", key, iv);

      crypto.createCipheriv("AES-128-CFB8", key, iv);
      crypto.createCipheriv("AES-128-CTR", key, iv);
      crypto.createCipheriv("id-aes128-GCM", key, iv);
      crypto.createCipheriv("AES-128-OCB", key, nonce, {
        authTagLength: 16
      });
      crypto.createCipheriv("AES-128-OFB", key, iv);
      crypto.createCipheriv("aes128-wrap", key, iv8); // Alias of id-aes128-wrap
      crypto.createCipheriv("id-aes128-CCM", key, nonce, {
        authTagLength: 16
      });
      crypto.createCipheriv("id-aes128-wrap", key, iv8);
      crypto.createCipheriv("AES-192-CFB", key, iv);

      crypto.createCipheriv("RC4", key, "");
      crypto.createCipheriv("RC4-40", key, "");
      crypto.createCipheriv("RC4-HMAC-MD5", key, "");
      crypto.createCipheriv("SEED-CFB", key, iv);
            `},
		{Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      let algorithm = "AES-128-CBC";
      if (x) {
        algorithm = "other";
      }
      crypto.createCipheriv(algorithm, key, iv);
            `},
		{Code: `
      const crypto = require('crypto');
      crypto.createCipheriv();
            `},
		{Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      crypto.createCipheriv();
            `},
		{Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv(42, key, iv);
            `},
		// Go-only: `import()` is not a CallExpression of crypto.createCipheriv.
		{Code: `import("crypto");`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES-128-CBC", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useSecureMode", Line: 5, Column: 29, EndLine: 5, EndColumn: 42},
			},
		},
		{
			Code: `
      const crypto = require('node:crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES-128-CBC", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      const algorithm = "AES-128-CBC";
      crypto.createCipheriv(algorithm, key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useSecureMode", Line: 6, Column: 29, EndLine: 6, EndColumn: 38},
			},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES-128-CBC-HMAC-SHA1", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES-128-CBC-HMAC-SHA256", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      crypto.createCipheriv("AES-128-ECB", key, "");
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES128", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("aes128", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      crypto.createCipheriv("AES-192-ECB", key, "");
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      crypto.createCipheriv("AES192", key, "");
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES-192-CBC", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("aes192", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("AES256", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("BF", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("blowfish", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("CAMELLIA128", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("CAMELLIA192", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("CAMELLIA256", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("CAST", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("DES", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("DES-EDE", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("DES-EDE3", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("DES3", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("DESX", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("RC2", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("RC2-40", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("RC2-64", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("RC2-128", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv("SEED", key, iv);
            `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode"}},
		},
		// Go-only: the report excludes the parentheses around the argument (ESTree range).
		{
			Code:   `const crypto = require('crypto'); crypto.createCipheriv(("AES-128-CBC"), null, null);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode", Line: 1, Column: 58, EndLine: 1, EndColumn: 71}},
		},
		// Go-only: optional call is a CallExpression inside an ESTree ChainExpression.
		{
			Code:   `const crypto = require('crypto'); crypto?.createCipheriv("AES-128-CBC", null, null);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "useSecureMode", Line: 1, Column: 58, EndLine: 1, EndColumn: 71}},
		},
	})
}
