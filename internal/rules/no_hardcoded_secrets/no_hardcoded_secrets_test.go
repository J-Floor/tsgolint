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
// Go translation of SonarJS rules/S6418/unit.test.ts, cb.test.ts, cb.fixture.ts and
// cb.options.json (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information); the rule does
//     not use types, so the case runs unchanged on file.ts. `errors: 1` is one
//     {MessageId: "message"} entry. The invalid secretWords option ("sel/\\") falls
//     back to the default words, as in the TS.
//   - cb.fixture.ts is one invalid case with the options of cb.options.json
//     (secretWords with `yolo` added, randomnessSensibility 5.0), one error per
//     `// Noncompliant` marker, with the caret columns where the fixture gives
//     them. The tester checks message ids; the `{{...}}` texts of the fixture are
//     kept as comments and verified through the snapshot.
//   - Cases beyond the TS (Go-only): destructuring assignment defaults, computed
//     keys, compound assignment, parenthesised operands, abstract and accessor
//     properties, a chained member key, and the POSTVALIDATION / secret-word regexes
//     checked against Node (testdata/regex.json, generator testdata/gen.js, see TestPostValidationMatchesNode
//     and TestSecretWordsMatchNode).

package no_hardcoded_secrets

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const secret = `1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=`

func TestNoHardcodedSecrets(t *testing.T) {
	t.Parallel()
	cbOptions := NoHardcodedSecretsOptions{
		SecretWords:           ptr("api[_.-]?key,auth,credential,secret,token,yolo"),
		RandomnessSensibility: ptr(5.0),
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoHardcodedSecretsRule, []rule_tester.ValidTestCase{
		{Code: "const secret = 'not a secret'"},
		{Code: "const token = " + "`" + secret + "`"},
		{Code: "const safe = '" + secret + "'"},
		{Code: "req.session.safe = '" + secret + "'"},
		// an empty string key is falsy in the TS, although the empty word matches it
		{Code: "const o = { '': '" + secret + "' }", Options: NoHardcodedSecretsOptions{SecretWords: ptr("")}},
		{Code: "const abstractSecret = 1; abstract class A { abstract secret = '" + secret + "' }"},
		{Code: "class A { accessor secret = '" + secret + "' }"},
		{Code: "a[b?.secret] = '" + secret + "'"},
		{Code: "[secret = foo || 'x'] = arr"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      secret = '9ah9w8dha9w8hd98h';
      `,
			Options: NoHardcodedSecretsOptions{
				SecretWords:           ptr("sel/\\"),
				RandomnessSensibility: ptr(0.5),
			},
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}},
		},
		{
			Code: `function func() {
  const token = 'rf6acB24J//1FZLRrKpjmBUYSnUX5CHlt/iD5vVVcgVuAIOB6hzcWjDnv16V6hDLevW0Qs4hKPbP1M4YfuDI16sZna1/VGRLkAbTk6xMPs4epH6A3ZqSyyI-H92y' // Noncompliant {{"token" detected here, make sure this is not a hard-coded secret.}}
//              ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  let api_key = 'not enough entropy'
  api_key = 'rf6acB24J//1FZLRrKpjmBUYSnUX5CHlt/iD5vVVcgVuAIOB6hzcWjDnv16V6hDLevW0Qs4hKPbP1M4YfuDI16sZna1/VGRLkAbTk6xMPs4epH6A3ZqSyyI-H92y' // Noncompliant {{"api_key" detected here, make sure this is not a hard-coded secret.}}
}
function entropyTooLow() {
  const token = 'rf6acB24J//1FZLRrKpjmBUYSnUX5CHlt/iD5vVaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa'
}
class MyClass {
  secret = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=' // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
}

function inFunctionCall() {
  callWithSecret({ secret: '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=' }) // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}

  function callWithSecret({}) {}
}
function functionWithSecret({ secret = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=' }) { // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
//                                     ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  }
function cleanFunction(someArg, parameter='a string', anotherParameter: 42, ...args) {
  another_call(42, 'a string', parameter, { a_keyword: 42 }, args)

  function another_call(...foo) {}
}

const someObject = {
  secret: '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=', // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
//        ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
  not_a_problem: 'not_a_secret',
  42: 'forty-two'
}

function multipleAssignment() {
  let nothing = 1, secret = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v.~=', nothing_else = 2; // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
//                          ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
}
function assignmentWithType() {
  const secret: string = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=' // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
  let someVar: string;
  const anotherVar: number = 42
}

function defaultValues(foo) {
  let secret;
  secret = foo || '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
  secret = foo ?? '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
}

function customSecretWord() {
  const yolo = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Noncompliant {{"yolo" detected here, make sure this is not a hard-coded secret.}}
}

function ternaryExpression(condition: boolean) {
  const secret = condition ? '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=' : 'fallback'; // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
  const token = condition ? 'fallback' : '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Noncompliant {{"token" detected here, make sure this is not a hard-coded secret.}}
  const safe = condition ? 'not-a-secret' : 'also-not-a-secret';
}

const objectWithStringKeys = {
  'api-key': '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=', // Noncompliant {{"api-key" detected here, make sure this is not a hard-coded secret.}}
  'auth-token': '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.=', // Noncompliant {{"auth-token" detected here, make sure this is not a hard-coded secret.}}
  'not-secret': 'some-value',
}

function memberExpressionAssignment(req, res, next) {
  req.session.secret = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Noncompliant {{"secret" detected here, make sure this is not a hard-coded secret.}}
  req.session['token'] = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Noncompliant {{"token" detected here, make sure this is not a hard-coded secret.}}
  req.session.safe = '1IfHMPanImzX8ZxC-Ud6+YhXiLwlXq$f_-3v~.='; // Compliant - property name doesn't match secret words
}
`,
			Options: cbOptions,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, EndLine: 2, Column: 17, EndColumn: 143},  // "token" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 5},                                          // "api_key" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 11},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 15},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 19, EndLine: 19, Column: 40, EndColumn: 81}, // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 29, EndLine: 29, Column: 11, EndColumn: 52}, // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 36, EndLine: 36, Column: 29, EndColumn: 70}, // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 40},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 47},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 48},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 52},                                         // "yolo" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 56},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 57},                                         // "token" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 62},                                         // "api-key" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 63},                                         // "auth-token" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 68},                                         // "secret" detected here, make sure this is not a hard-coded secret.
				{MessageId: "message", Line: 69},                                         // "token" detected here, make sure this is not a hard-coded secret.
			},
		},
		// the empty word is the regexp /()/i, which matches every name
		{Code: "const a = '" + secret + "'", Options: NoHardcodedSecretsOptions{SecretWords: ptr("")}, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, Column: 11, EndColumn: 52}}},
		{Code: "[secret = '" + secret + "'] = arr", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, Column: 11, EndColumn: 52}}},
		{Code: "({ secret = '" + secret + "' } = o)", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: "({ a: { tok: token = '" + secret + "' } } = o)", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: "({ [secret]: '" + secret + "' })", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: "(secret) = ('" + secret + "')", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, Column: 13, EndColumn: 54}}},
		{Code: "secret ||= '" + secret + "'", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: "secret += '" + secret + "'", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: "function f(secret = '" + secret + "', { token = '" + secret + "' }) {}", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}, {MessageId: "message"}}},
		{Code: "class A { constructor(private secret = '" + secret + "') {} static token = '" + secret + "' }", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}, {MessageId: "message"}}},
		{Code: "const x = { secret: (cond ? ('" + secret + "') : 'y') }", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: "this.secret = '" + secret + "'; a['x'][token] = '" + secret + "'", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}, {MessageId: "message"}}},
	})
}

func ptr[T any](v T) *T { return &v }

type regexCases struct {
	PostValidation []struct {
		V string `json:"v"`
		E bool   `json:"e"`
	} `json:"postvalidation"`
	SecretWords []struct {
		W       string `json:"w"`
		I       string `json:"i"`
		E       bool   `json:"e"`
		Invalid bool   `json:"invalid"`
	} `json:"secretWords"`
}

func loadRegexCases(t *testing.T) regexCases {
	t.Helper()
	data, err := os.ReadFile("testdata/regex.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases regexCases
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

// TestPostValidationMatchesNode compares valuePassesPostValidation with
// POSTVALIDATION_PATTERN.test run by Node (testdata/regex.json, generated by a
// script that evaluates the TS regex literal).
func TestPostValidationMatchesNode(t *testing.T) {
	t.Parallel()
	cases := loadRegexCases(t)
	if len(cases.PostValidation) < 1000 {
		t.Fatalf("too few cases: %d", len(cases.PostValidation))
	}
	trues := 0
	for _, c := range cases.PostValidation {
		if c.E {
			trues++
		}
		if got := valuePassesPostValidation(c.V); got != c.E {
			t.Errorf("valuePassesPostValidation(%q) = %v, Node says %v", c.V, got, c.E)
		}
	}
	if trues == 0 {
		t.Fatal("no positive case")
	}
}

// TestSecretWordsMatchNode compares the secret word regexes with
// `new RegExp("(" + word + ")", "i").test(input)` run by Node. An invalid word falls
// back to the default words.
func TestSecretWordsMatchNode(t *testing.T) {
	t.Parallel()
	cases := loadRegexCases(t)
	defaults := buildSecretWordRegexps(defaultSecretWords)
	for _, c := range cases.SecretWords {
		var got, want bool
		if c.Invalid {
			got = isSecretWord(buildSecretWordRegexps(c.W), c.I)
			want = isSecretWord(defaults, c.I)
		} else {
			got = isSecretWord(buildSecretWordRegexps(c.W), c.I)
			want = c.E
		}
		if got != want {
			t.Errorf("words %q input %q: got %v want %v", c.W, c.I, got, want)
		}
	}
}
