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
// Go translation of SonarJS rules/S5547/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information). tsgolint
//     always has types; the rule does not read them, so every case runs on a
//     JavaScript file (repro.js, tsconfig.checkJs.json) with the same expectations.
//   - Error entries carry the TS messageId `strongerCipher`. The TS message text is
//     kept as a comment and is checked through the snapshot.

package no_weak_cipher

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoWeakCipher(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoWeakCipherRule, []rule_tester.ValidTestCase{
		{
			Code: `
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

      crypto.createCipheriv("SEED-CFB", key, iv);
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      let algorithm = "AES-128-CBC";
      if (x) {
        algorithm = "other";
      }
      crypto.createCipheriv(algorithm, key, iv);
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      const crypto = require('crypto');
      crypto.createCipheriv();
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      crypto.createCipheriv();
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
		{
			Code: `
      const crypto = require('crypto');
      var key = crypto.randomBytes(16);
      var iv = Buffer.from(crypto.randomBytes(16));
      crypto.createCipheriv(42, key, iv);
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      const crypto = require('crypto');

      crypto.createCipheriv("DES", key, iv);
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				// {{Use a strong cipher algorithm.}}
				{MessageId: "strongerCipher", Line: 4, Column: 29, EndLine: 4, EndColumn: 34},
			},
		},
		{
			Code: `
      const crypto = require('node:crypto');

      crypto.createCipheriv("DES", key, iv);
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "strongerCipher"},
			},
		},
		{
			Code: `
      const crypto = require('crypto');

      crypto.createCipheriv("DES", key, iv);
      crypto.createCipheriv("DES-EDE", key, "");
      crypto.createCipheriv("DES-EDE3", key, "");
      crypto.createCipheriv("RC2", key, iv);
      crypto.createCipheriv("RC4", key, "");
      crypto.createCipheriv("BF", key, iv);
      crypto.createCipheriv("blowfish", key, iv);
            `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "strongerCipher"},
				{MessageId: "strongerCipher"},
				{MessageId: "strongerCipher"},
				{MessageId: "strongerCipher"},
				{MessageId: "strongerCipher"},
				{MessageId: "strongerCipher"},
				{MessageId: "strongerCipher"},
			},
		},
	})
}
