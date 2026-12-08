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
// Go translation of SonarJS rules/S6437/unit.test.ts and rules/S6437/cb.test.ts
// (cb.fixture.ts) (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no types); the rule does not use
//     types, so its cases run unchanged as JavaScript files (repro.js with
//     tsconfig.checkJs.json). Each `errors: 1` is one {MessageId: "message"} entry.
//   - cb.fixture.ts is one invalid case holding the whole file (file.ts), with one
//     error per `// Noncompliant` marker, with the line, and the column and end
//     column given by the caret line that follows it. The expected message (the
//     same for every marker) and the secondary locations ("Hardcoded value
//     assigned here") are checked through the snapshot.
//   - The explanatory comments of the unit cases are not carried over.

package hardcoded_secret_signatures

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestHardcodedSecretSignaturesRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &HardcodedSecretSignaturesRule, []rule_tester.ValidTestCase{
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `doSomethingRandom('zQ9mPfXtRk3wDbn');`},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import crypto from 'node:crypto';
            const suffix = 'zQ9mPfXtRk3wDbn';
            crypto.createHmac('sha256', ` + "`" + `prefix-${suffix}` + "`" + `);
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import crypto from 'node:crypto';
            crypto.createHmac('sha256', 'zQ9' + 'mPfXtRk3wDbn');
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import crypto from 'node:crypto';
            const dynamicSecret = getSecret();
            crypto.createHmac('sha256', dynamicSecret);
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import crypto from 'node:crypto';
            const args = ['sha256', 'zQ9mPfXtRk3wDbn'];
            crypto.createHmac(...args);
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import superagent from 'superagent';
            superagent.auth();
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import session from 'express-session';
            session();
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import session from 'express-session';
            session(getSessionOptions());
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import session from 'express-session';
            session({ name: 'connect.sid' });
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import cookieSession from 'cookie-session';
            const extraKeys = [];
            const dynamicKey = getKey();
            cookieSession({ keys: [...extraKeys, dynamicKey] });
          `},
		{FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Code: `
            import session from 'express-session';
            const secret = 'changeit';
            session({ secret });
          `},
	}, []rule_tester.InvalidTestCase{
		{
			FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json",
			Code: `
            import crypto from 'node:crypto';
            crypto.createHmac('sha256', ` + "`" + `zQ9mPfXtRk3wDbn` + "`" + `);
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json",
			Code: `
            import { SignJWT } from 'jose';
            SignJWT('zQ9mPfXtRk3wDbn');
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json",
			Code: `
            import { jwtVerify } from 'jose';
            jwtVerify(token, 'zQ9mPfXtRk3wDbn');
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json",
			Code: `
            import jose from 'node-jose';
            jose.JWK.asKey('zQ9mPfXtRk3wDbn');
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code: `import crypto from 'node:crypto';

const dh = crypto.createDiffieHellman(512);
   dh.setPrivateKey('0123456789abcdef0123456789abcdef');
   dh.setPrivateKey('9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
// ^^^^^^^^^^^^^^^^

const ecdh = crypto.createECDH('secp256k1');
  ecdh.setPrivateKey('abcdef0123456789abcdef0123456789');
  ecdh.setPrivateKey('9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^

const sign = crypto.createSign('SHA256');
sign.write('some data to sign');
sign.end();
const signature = sign.sign('privateKeyPEM', 'hex'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//                ^^^^^^^^^

const verify = crypto.createVerify('SHA256');
verify.write('some data to verify');
verify.end();
  verify.verify('publicKeyPEM', signature); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^
const verifyKey = 'key';
verify.verify(verifyKey, signature);
const actualVerifyKey = '9f86d081884c7d659a2feaa0c55ad015';
//                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  verify.verify(actualVerifyKey, signature); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^

const x509 = new crypto.X509Certificate('public-cert.pem (imagine its imported)');
const value = x509.checkPrivateKey('key');
  x509.checkPrivateKey('9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^

  crypto.createHmac('sha256', 'hardcodedSecret123');
  crypto.createHmac('sha256', '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^
crypto.createHmac('sha256', process.env.SECRET);

  crypto.createSecretKey('mySecretKey123');
  crypto.createSecretKey('9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^
crypto.createSecretKey(Buffer.from(process.env.KEY || '', 'hex'));

const dataBuffer = Buffer.from('data');
const signatureBuffer = Buffer.from('signature');
  crypto.sign('sha256', dataBuffer, 'privateKeyPEM'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^
const privateKeyVar = 'key';
  crypto.sign('sha256', dataBuffer, privateKeyVar);
const actualPrivateKey = '9f86d081884c7d659a2feaa0c55ad015';
//                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  crypto.sign('sha256', dataBuffer, actualPrivateKey); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^

  crypto.verify('sha256', dataBuffer, 'publicKeyPEM', signatureBuffer); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^
const publicKeyVar = 'key';
  crypto.verify('sha256', dataBuffer, publicKeyVar, signatureBuffer);
const actualPublicKey = '9f86d081884c7d659a2feaa0c55ad015';
//                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  crypto.verify('sha256', dataBuffer, actualPublicKey, signatureBuffer); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^

  crypto.privateEncrypt('privateKeyPEM', Buffer.from('data')); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^
const privKey = 'key';
  crypto.privateEncrypt(privKey, Buffer.from('data'));
const actualPrivateEncryptionKey = '9f86d081884c7d659a2feaa0c55ad015';
//                                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  crypto.privateEncrypt(actualPrivateEncryptionKey, Buffer.from('data')); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^

const encData = Buffer.from('encrypted');
  crypto.privateDecrypt('privateKeyPEM', encData); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^
const privKey2 = 'key';
  crypto.privateDecrypt(privKey2, encData);
const actualPrivateDecryptionKey = '9f86d081884c7d659a2feaa0c55ad015';
//                                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  crypto.privateDecrypt(actualPrivateDecryptionKey, encData); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^

import superagent from 'superagent';
  superagent.auth('username:password123');
  superagent.auth('svcuser:9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^
const creds = 'user:pass';
  superagent.auth(creds);
const actualCreds = 'svcacct:9f86d081884c7d659a2feaa0c55ad015';
//                  ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  superagent.auth(actualCreds); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^

import express from 'express';
import cookieParser from 'cookie-parser';

const app = express();
app.disable('x-powered-by');
app.use(cookieParser('mySecretKey123'));
app.use(cookieParser('9f86d081884c7d659a2feaa0c55ad015')); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//      ^^^^^^^^^^^^
app.use(cookieParser(process.env.COOKIE_SECRET));

  cookieParser.JSONCookie('{"data":"value"}', 'secret123');
  cookieParser.JSONCookie('{"data":"value"}', '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^
const jsonSecret = 'secret';
  cookieParser.JSONCookie('{"data":"value"}', jsonSecret);
const actualJsonSecret = '9f86d081884c7d659a2feaa0c55ad015';
//                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  cookieParser.JSONCookie('{"data":"value"}', actualJsonSecret); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^

  cookieParser.signedCookie('cookieValue', 'secretKey123');
  cookieParser.signedCookie('cookieValue', '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^^^
cookieParser.signedCookie('cookieValue', process.env.SECRET);

const cookiesObj = {};
  cookieParser.signedCookies(cookiesObj, 'secretKey123');
  cookieParser.signedCookies(cookiesObj, '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^^^^
const cookieSecret = 'secret';
  cookieParser.signedCookies(cookiesObj, cookieSecret);
const actualCookieSecret = '9f86d081884c7d659a2feaa0c55ad015';
//                         ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  cookieParser.signedCookies(cookiesObj, actualCookieSecret); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^^^^

import jwt from 'jsonwebtoken';
  jwt.sign({ userId: 123 }, 'mySecretKey123');
  jwt.sign({ userId: 123 }, '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^
jwt.sign({ userId: 123 }, process.env.JWT_SECRET);
const jwtSecret = 'secret';
  jwt.sign({ userId: 123 }, jwtSecret);
const actualJwtSecret = '9f86d081884c7d659a2feaa0c55ad015';
//                      ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  jwt.sign({ userId: 123 }, actualJwtSecret); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^

const tokenStr = 'token';
  jwt.verify(tokenStr, 'mySecretKey123');
  jwt.verify(tokenStr, '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^
jwt.verify(tokenStr, process.env.JWT_SECRET);
const jwtSecret2 = 'secret';
  jwt.verify(tokenStr, jwtSecret2);
const actualJwtSecret2 = '9f86d081884c7d659a2feaa0c55ad015';
//                       ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  jwt.verify(tokenStr, actualJwtSecret2); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^

import session from 'express-session';
  session({ secret: 'hardcoded_secret', name: 'connect.sid', cookie: { path: '/' } });
  session({ secret: '9f86d081884c7d659a2feaa0c55ad015', name: 'connect.sid', cookie: { path: '/' } }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^
session({ secret: process.env.SESSION_SECRET, name: 'connect.sid' });
const sessionSecret = 'beautiful dog';
//                    ^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  session({ secret: sessionSecret }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^

import ldap from 'ldapjs';
const client = ldap.createClient({ url: 'ldap://localhost:389' });
  client.bind('cn=admin,dc=example,dc=org', 'hardcodedPassword123');
  client.bind('cn=admin,dc=example,dc=org', '9f86d081884c7d659a2feaa0c55ad015'); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^
client.bind('cn=admin,dc=example,dc=org', process.env.LDAP_PASSWORD);
const ldapPassword = 'secret';
  client.bind('cn=admin,dc=example,dc=org', ldapPassword);
const actualLdapPassword = '9f86d081884c7d659a2feaa0c55ad015';
//                         ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  client.bind('cn=admin,dc=example,dc=org', actualLdapPassword); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^
import cookieSession from 'cookie-session';
  cookieSession({ keys: ['f6dc-5eba-13e5-9e29-b3f662e10b89'], name: 'session' }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^
cookieSession({ keys: [process.env.SESSION_KEY], name: 'session' });
const cookieKey = 'hardcoded-key';
//                ^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  cookieSession({ keys: [cookieKey] }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^

import typeorm from 'typeorm';
  typeorm.createConnection({
  name: 'mysql',
  type: 'mysql',
  host: 'localhost',
  port: 3306,
  username: 'root',
  password: 'root',
  database: 'acme',
  synchronize: true,
  logging: true,
  entities: [],
});
  typeorm.createConnection({ password: '9f86d081884c7d659a2feaa0c55ad015' }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^^

const typeormDbPass = 'root';
  typeorm.createConnection({
  type: 'mysql',
  host: 'localhost',
  password: typeormDbPass,
});
const actualTypeormDbPass = '9f86d081884c7d659a2feaa0c55ad015';
//                          ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
  typeorm.createConnection({ // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^^
  type: 'mysql',
  host: 'localhost',
  password: actualTypeormDbPass,
});

typeorm.createConnection({
  type: 'mysql',
  host: 'localhost',
  password: process.env.DB_PASSWORD,
});

import mysql from 'mysql';
  mysql.createConnection({ password: 'root' });
  mysql.createConnection({ password: '9f86d081884c7d659a2feaa0c55ad015' }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^
mysql.createConnection({ password: process.env.DB_PASSWORD });

  mysql.createPool({ password: 'root' });
  mysql.createPool({ password: '9f86d081884c7d659a2feaa0c55ad015' }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^
mysql.createPool({ password: process.env.DB_PASSWORD });

import mysql2 from 'mysql2';
  mysql2.createConnection({ password: 'root' });
  mysql2.createConnection({ password: '9f86d081884c7d659a2feaa0c55ad015' }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^^^^^^^
mysql2.createConnection({ password: process.env.DB_PASSWORD });

  mysql2.createPool({ password: 'root' });
  mysql2.createPool({ password: '9f86d081884c7d659a2feaa0c55ad015' }); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//^^^^^^^^^^^^^^^^^
mysql2.createPool({ password: process.env.DB_PASSWORD });

session({ secret: 'changeit' }); // Compliant, well-known placeholder value
crypto.createHmac('sha256', '${HMAC_KEY}'); // Compliant, placeholder-shaped value

toString('not a secret'); // Compliant

const shadowRoot = '9f86d081884c7d659a2feaa0c55ad015';
//                 ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ > {{Hardcoded value assigned here}}
const shadowAlias = shadowRoot;
{
  const shadowRoot = shadowAlias;
    crypto.createHmac('sha256', shadowRoot); // Noncompliant {{Revoke and change this password, as it is compromised.}}
//  ^^^^^^^^^^^^^^^^^
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 5, Column: 4, EndLine: 5, EndColumn: 20},
				{MessageId: "message", Line: 10, Column: 3, EndLine: 10, EndColumn: 21},
				{MessageId: "message", Line: 16, Column: 19, EndLine: 16, EndColumn: 28},
				{MessageId: "message", Line: 22, Column: 3, EndLine: 22, EndColumn: 16},
				{MessageId: "message", Line: 28, Column: 3, EndLine: 28, EndColumn: 16},
				{MessageId: "message", Line: 33, Column: 3, EndLine: 33, EndColumn: 23},
				{MessageId: "message", Line: 37, Column: 3, EndLine: 37, EndColumn: 20},
				{MessageId: "message", Line: 42, Column: 3, EndLine: 42, EndColumn: 25},
				{MessageId: "message", Line: 48, Column: 3, EndLine: 48, EndColumn: 14},
				{MessageId: "message", Line: 54, Column: 3, EndLine: 54, EndColumn: 14},
				{MessageId: "message", Line: 57, Column: 3, EndLine: 57, EndColumn: 16},
				{MessageId: "message", Line: 63, Column: 3, EndLine: 63, EndColumn: 16},
				{MessageId: "message", Line: 66, Column: 3, EndLine: 66, EndColumn: 24},
				{MessageId: "message", Line: 72, Column: 3, EndLine: 72, EndColumn: 24},
				{MessageId: "message", Line: 76, Column: 3, EndLine: 76, EndColumn: 24},
				{MessageId: "message", Line: 82, Column: 3, EndLine: 82, EndColumn: 24},
				{MessageId: "message", Line: 87, Column: 3, EndLine: 87, EndColumn: 18},
				{MessageId: "message", Line: 93, Column: 3, EndLine: 93, EndColumn: 18},
				{MessageId: "message", Line: 102, Column: 9, EndLine: 102, EndColumn: 21},
				{MessageId: "message", Line: 107, Column: 3, EndLine: 107, EndColumn: 26},
				{MessageId: "message", Line: 113, Column: 3, EndLine: 113, EndColumn: 26},
				{MessageId: "message", Line: 117, Column: 3, EndLine: 117, EndColumn: 28},
				{MessageId: "message", Line: 123, Column: 3, EndLine: 123, EndColumn: 29},
				{MessageId: "message", Line: 129, Column: 3, EndLine: 129, EndColumn: 29},
				{MessageId: "message", Line: 134, Column: 3, EndLine: 134, EndColumn: 11},
				{MessageId: "message", Line: 141, Column: 3, EndLine: 141, EndColumn: 11},
				{MessageId: "message", Line: 146, Column: 3, EndLine: 146, EndColumn: 13},
				{MessageId: "message", Line: 153, Column: 3, EndLine: 153, EndColumn: 13},
				{MessageId: "message", Line: 158, Column: 3, EndLine: 158, EndColumn: 10},
				{MessageId: "message", Line: 163, Column: 3, EndLine: 163, EndColumn: 10},
				{MessageId: "message", Line: 169, Column: 3, EndLine: 169, EndColumn: 14},
				{MessageId: "message", Line: 176, Column: 3, EndLine: 176, EndColumn: 14},
				{MessageId: "message", Line: 179, Column: 3, EndLine: 179, EndColumn: 16},
				{MessageId: "message", Line: 184, Column: 3, EndLine: 184, EndColumn: 16},
				{MessageId: "message", Line: 200, Column: 3, EndLine: 200, EndColumn: 27},
				{MessageId: "message", Line: 211, Column: 3, EndLine: 211, EndColumn: 27},
				{MessageId: "message", Line: 226, Column: 3, EndLine: 226, EndColumn: 25},
				{MessageId: "message", Line: 231, Column: 3, EndLine: 231, EndColumn: 19},
				{MessageId: "message", Line: 237, Column: 3, EndLine: 237, EndColumn: 26},
				{MessageId: "message", Line: 242, Column: 3, EndLine: 242, EndColumn: 20},
				{MessageId: "message", Line: 256, Column: 5, EndLine: 256, EndColumn: 22},
			},
		},
	})
}
