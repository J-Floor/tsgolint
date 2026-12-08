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
// Go translation of SonarJS rules/S4426/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information) on plain
//     JavaScript. The rule does not use types, so the cases run unchanged on the
//     default file.ts.
//   - The tester checks message ids only; the message texts of the TS test are kept
//     as comments and verified through the snapshot.

package no_weak_keys

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoWeakKeys(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoWeakKeysRule, []rule_tester.ValidTestCase{
		{Code: `
        crypto.generateKeyPair('rsa', {
          modulusLength: 2048,  // Compliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
         }, callback);
      `},
		{Code: `
        // adding coverage
        crypto.generateKeyPair('ed25519', {  // unrelated algorithm
          modulusLength: 1,  // Compliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
         }, callback);
         
         crypto.generateKeyPair('ed25519'); // missing options
         crypto.generateKeyPair('ed25519', options()); // options not an ObjectExpression 
         crypto.generateKeyPair(alg(), {}); // algorithm not Literal 
      `},
		{Code: `
        const alg = 'ed25519';
        crypto.generateKeyPair(alg, {  // alg not literal
          modulusLength: 1,  // Compliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
         }, callback);
      `},
		{Code: `
        crypto.generateKeyPair('dsa', {
          divisorLength: 224,  // Compliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
         }, callback);
      `},
		{Code: `
        crypto.generateKeyPair('ec', {
          namedCurve: 'secp224k1', 
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        }, callback); // compliant
      `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        var { privateKey, publicKey } = crypto.generateKeyPairSync('rsa', {
          modulusLength: 1024,  // Noncompliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        }); // Noncompliant: 1024 bits is too short for a RSA key pair       
      `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "modulusLength", Line: 3, EndLine: 3, Column: 11, EndColumn: 30}}, // Use a modulus length of at least 2048 bits for rsa cipher algorithm.
		},
		{
			Code: `
        const alg = 'rsa';
        var { privateKey, publicKey } = crypto.generateKeyPairSync(alg, {
          modulusLength: 1024,  // Noncompliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        }); // Noncompliant: 1024 bits is too short for a RSA key pair       
      `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "modulusLength", Line: 4, EndLine: 4, Column: 11, EndColumn: 30}}, // Use a modulus length of at least 2048 bits for rsa cipher algorithm.
		},
		{
			Code: `
        var options = {
          modulusLength: 1024,  // Noncompliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        };

        var { privateKey, publicKey } = crypto.generateKeyPairSync('rsa', options); // Noncompliant       
      `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "modulusLength", Line: 3, EndLine: 3, Column: 11, EndColumn: 30}}, // Use a modulus length of at least 2048 bits for rsa cipher algorithm.
		},
		{
			Code: `
        var { privateKey, publicKey } = crypto.generateKeyPairSync('dsa', {
          modulusLength: 1024,  // Noncompliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        }); // Noncompliant: 1024 bits is too short for a RSA key pair       
      `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "modulusLength", Line: 3, EndLine: 3, Column: 11, EndColumn: 30}}, // Use a modulus length of at least 2048 bits for dsa cipher algorithm.
		},
		{
			Code: `
       crypto.generateKeyPair('dsa', {
          modulusLength: 2048,  // Compliant
          divisorLength: 112, // Noncompliant
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        }, callback); // Noncompliant
      `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "divisorLength", Line: 4, EndLine: 4, Column: 11, EndColumn: 29}}, // Use a divisor length of at least 224 bits for dsa cipher algorithm.
		},
		{
			Code: `
        const crypto = require('crypto');
        crypto.generateKeyPair('ec', {
          namedCurve: 'secp112r2', 
          publicKeyEncoding:  { type: 'spki', format: 'pem' },
          privateKeyEncoding: { type: 'pkcs8', format: 'pem' }
        }, callback); // Noncompliant: secp112r2 curve doesn't provide enough security
      `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "strongerCurve", Line: 4, EndLine: 4, Column: 11, EndColumn: 34}}, // secp112r2 doesn't provide enough security. Use a stronger curve.
		},
	})
}
