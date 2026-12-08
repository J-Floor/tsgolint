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
// Go translation of SonarJS rules/S2068/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses NoTypeCheckingRuleTester; the rule does not use types,
//     so the cases run unchanged on the default file (file.ts).
//   - The TS options array `[{ passwordWords: [...] }]` is passed as the options
//     object `{"passwordWords": [...]}` (tsgolint convention); the options struct
//     also accepts the array form, which Go-only cases below cover.
//   - Where the TS gives `errors: 1`, the Go case has one `reviewPassword` error;
//     the first invalid case also checks `line: 1` and the message.
//   - Go-only cases: typed binding name, parenthesised initializer, class
//     `accessor`, invalid escape in a template, array-form options, empty word
//     list, regular expression words (lookahead, backreference), a template literal
//     type, a JSX attribute with an HTML entity, and jsToLowerCase unit tests.

package no_hardcoded_passwords

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const defaultOpts = `{"passwordWords":["password","pwd","passwd","passphrase"]}`

func opts(json string) any {
	return rule_tester.OptionsFromJSON[NoHardcodedPasswordsOptions](json)
}

func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, Options: opts(defaultOpts)}
}

func invalid(code string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:    code,
		Options: opts(defaultOpts),
		Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
	}
}

func TestNoHardcodedPasswords(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoHardcodedPasswordsRule, []rule_tester.ValidTestCase{
		// Empty password
		valid(`let password = ""`),
		// Low-entropy single dictionary words
		valid(`const password = 'password';`),
		valid(`const password = 'secret';`),
		valid(`const password = 'admin';`),
		// Ultra-short dummy values (below minimum length)
		valid(`const password = 'pw';`),
		valid(`const password = 'old';`),
		valid(`const password = 'new';`),
		valid(`let password = 'foo';`),
		// Low-entropy test passwords
		valid(`const password = 'testpass';`),
		// Strings with spaces are natural language, not credentials
		valid(`const PASSWORD_REQUIRED = "Password is required";`),
		valid(`const PASSWORD_POLICY = "Password must be at least 8 characters and include an uppercase letter, a number, and a special character.";`),
		valid(`const PASSWORDS_NO_MATCH = "Passwords do not match";`),
		valid(`const CONFIRM_PASSWORD = "Confirm your password";`),
		valid(`const PASSWORD_RESET_MSG = 'Password reset is not available through the platform. Please reset your password through your SSO provider.';`),
		// i18n translations with spaces
		valid(`const translations = { Password: 'Mot de passe' };`),
		valid(`const translations = { 'Forgot password?': 'Mot de passe oublie ?' };`),
		valid(`const translations = { 'New Password': 'Nouveau mot de passe' };`),
		// i18n single-word labels (low entropy)
		valid(`const translations = { Password: 'Password' };`),
		// CSS / XPath selectors (contain brackets/quotes)
		valid(`const selectors = { password_Input: '[id="password"]' };`),
		valid(`const selectors = { password_Input: '//input[@id="password"]' };`),
		// URL path segments (contain slashes)
		valid(`const reset_password_url = "/api/auth/reset_password/";`),
		valid(`const apiEndpoints = { createpassword: '/v1/security/createpassword' };`),
		// Module path references (contain slashes)
		valid(`const moduleMap = { 'reset-password-dialog/index.ts': '@app/users/reset-password-dialog' };`),
		// HTML input type = 'password'
		valid(`let passwordType = 'password';`),
		// OAuth2 grant type
		valid(`const oauthBody = { grant_type: 'password' };`),
		// Default operator with low-entropy fallback
		valid(`let password; password = env.PASSWORD ?? 'default';`),
		// Ternary with low-entropy values
		valid(`const password = isDev ? 'pass' : 'pass';`),
		valid("const password = `${env.PASSWORD}`;"),
		// URL with low-entropy password value
		valid(`let url = "https://example.com?password=foo";`),
		// Excluded by shared secret patterns despite high entropy
		valid(`const apiPassword = 'xK9cafebabevL5nQ8wR3';`),
		valid(`const dbPassword = '${API_SECRET_TOKEN}';`),
		valid(`const configPassword = 'arn:aws:secretsmanager:us-east-1:123456789012:secret:MyAppSecret';`),
		// Go-only: empty word list disables the variable-name check (`?? DEFAULT_NAMES` keeps []).
		{Code: `const password = 'xK9#mP2$vL5nQ8wR';`, Options: opts(`{"passwordWords":[]}`)},
		// Go-only: invalid escape in a template: cooked is null.
		valid("const password = `xK9#\\unicode`;"),
		// Go-only: ESTree AccessorProperty is not a PropertyDefinition.
		valid(`class A { accessor password = 'xK9#mP2$vL5nQ8wR'; }`),
		// Go-only: lookahead word that does not match.
		{Code: `let url = "https://example.com?password=hl2OAIXXZ60";`, Options: opts(`{"passwordWords":["pass(?=x)word"]}`)},
		// Go-only: backreference word that does not match.
		{Code: `let url = "https://example.com?pasx=hl2OAIXXZ60";`, Options: opts(`{"passwordWords":["pa(s)\\1"]}`)},
	}, []rule_tester.InvalidTestCase{
		// High-entropy random-looking strings
		{
			Code:    `const dbPassword = 'xK9#mP2$vL5nQ8wR';`,
			Options: opts(defaultOpts),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword", Line: 1}},
		},
		invalid(`const apiPassword = 'a3f8G2kL9pQ5mN7x';`),
		invalid(`const servicePassword = 'Jx!9kL#mP2vN5qW8';`),
		invalid("const servicePassword = `Jx!9kL#mP2vN5qW8`;"),
		// Case-insensitive detection
		invalid(`const PASSWORD = 'xK9#mP2$vL5nQ8wR';`),
		invalid(`const PASSword = 'xK9#mP2$vL5nQ8wR';`),
		// Different password word variations
		invalid(`const passphrase = 'xK9#mP2$vL5nQ8wR';`),
		// Assignment expression
		invalid(`let my_pwd; my_pwd = 'xK9#mP2$vL5nQ8wR';`),
		// Class property
		invalid(`
      export class Example {
        public testingPassword = 'xK9#mP2$vL5nQ8wR';
      }
      `),
		// Object property
		invalid(`const config = { passwd: 'xK9#mP2$vL5nQ8wR' };`),
		// URL parameters with high-entropy password
		invalid(`let url = "https://example.com?password=hl2OAIXXZ60";`),
		invalid(`let url = "https://example.com?PASSWORD=hl2OAIXXZ60";`),
		invalid(`let url = "https://example.com?PASSword=hl2OAIXXZ60";`),
		invalid("let url = `https://example.com?password=hl2OAIXXZ60`;"),
		// Custom password words
		{
			Code:    `let secret = 'xK9#mP2$vL5nQ8wR';`,
			Options: opts(`{"passwordWords":["secret"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		{
			Code:    `let secret = 'xK9#mP2$vL5nQ8wR';`,
			Options: opts(`{"passwordWords":["SECRET"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		{
			Code:    `let url = "https://example.com?token=hl2OAIXXZ60";`,
			Options: opts(`{"passwordWords":["token"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		// Hex hash used as password
		invalid(`const password_hash = '8fe2708bcf9c44c89ab44d0c70bf3d17';`),
		// Base64 encoded string as password
		invalid(`const password_b64 = 'dGhpcyBpcyBhIHNlY3JldA==';`),
		// High-entropy in object literal
		invalid(`const prodConfig = { password: 'Z8k#mP2$vL5nQ9wR3xJ7' };`),
		// UUID used as password
		invalid(`const password_uuid = '7c4a8d09-ca37-4273-8ecb-312b7b4e2b19';`),
		// Default operator with high-entropy fallback
		invalid(`let password; password = env.PASSWORD ?? 'xK9#mP2$vL5nQ8wR';`),
		// Ternary with high-entropy value
		invalid(`const password = isDev ? 'xK9#mP2$vL5nQ8wR' : 'a3f8G2kL9pQ5mN7x';`),

		// Go-only: the binding name spans its type annotation (typescript-estree).
		invalid(`const x: Password = 'xK9#mP2$vL5nQ8wR';`),
		// Go-only: parenthesised initializer is reported without the parentheses.
		{
			Code:    `const password = ('xK9#mP2$vL5nQ8wR');`,
			Options: opts(defaultOpts),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword", Line: 1, Column: 19, EndColumn: 37}},
		},
		// Go-only: logical assignment and computed key.
		invalid(`let password; password ||= 'xK9#mP2$vL5nQ8wR';`),
		invalid(`const o = { ['password']: 'xK9#mP2$vL5nQ8wR' };`),
		// Go-only: the ESLint array form of the options.
		{
			Code:    `let secret = 'xK9#mP2$vL5nQ8wR';`,
			Options: []any{map[string]any{"passwordWords": []string{"secret"}}},
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		// Go-only: words are regular expression sources (regexp2).
		{
			Code:    `let url = "https://example.com?pass_word=hl2OAIXXZ60";`,
			Options: opts(`{"passwordWords":["pass.word"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		{
			Code:    `let url = "https://example.com?pass1word=hl2OAIXXZ60";`,
			Options: opts(`{"passwordWords":["pass\\dword"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		// Go-only: lookahead and backreference words match.
		{
			Code:    `let url = "https://example.com?password=hl2OAIXXZ60";`,
			Options: opts(`{"passwordWords":["pass(?=word)word"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		{
			Code:    `let url = "https://example.com?pass=hl2OAIXXZ60";`,
			Options: opts(`{"passwordWords":["pa(s)\\1"]}`),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		// Go-only: a no-substitution template literal type is a TemplateLiteral in ESTree.
		invalid("type A = `https://example.com?password=hl2OAIXXZ60`;"),
		// Go-only: JSX attribute values are entity-decoded.
		{
			Code:    `const a = <input title="password=ab&#33;xK9mP2vL5nQ8" />;`,
			Tsx:     true,
			Options: opts(defaultOpts),
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword"}},
		},
		// Go-only: the value is searched from the match index; the second `=` is used.
		invalid(`let url = "a=b?password=hl2OAIXXZ60&x=1";`),
		// Go-only: in a JS file typescript-go reparses a JSDoc @type into the
		// declaration's Type (before the name); ESTree has no annotation there.
		// This used to slice the source with end < pos and panic.
		{
			Code:     "/** @type {string} */\nconst password = 'hl2OAIXXZ60';\n",
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Options:  opts(defaultOpts),
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "reviewPassword", Line: 2}},
		},
	})
}

func TestJSToLowerCase(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"PASSword": "password",
		"İ":        "i̇",
		"ΑΣ":       "ας",
		"ΣΑ":       "σα",
		"ΑΣΑ":      "ασα",
		"Σ":        "σ",
	}
	for in, want := range cases {
		if got := jsToLowerCase(in); got != want {
			t.Errorf("jsToLowerCase(%q) = %q, want %q", in, got, want)
		}
	}
}
