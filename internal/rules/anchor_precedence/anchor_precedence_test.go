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
// Go translation of SonarJS rules/S5850/unit.test.ts and rules/S5850/cb.fixture.js
// (cb.test.ts) (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value
// (`\\s` there is `\s` here).
//
// DIVERGENCES:
//   - The TS unit test uses DefaultParserRuleTester (no types); the rule does not
//     depend on types, so the cases run unchanged with the typed RuleTester.
//   - Cases where the TS gives only `errors: 1` check the message id; the full
//     location is checked through the snapshot.
//   - The message text is checked by the rule tester's snapshot.
//   - The comment-based fixture is one invalid case on repro.js
//     (tsconfig.checkJs.json) holding the whole file; its seven issues are listed
//     with the lines and caret columns of the fixture.

package anchor_precedence

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestAnchorPrecedence(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &AnchorPrecedenceRule, []rule_tester.ValidTestCase{
		{Code: `/^(?:a|b|c)$/`},
		{Code: `/(?:^a)|b|(?:c$)/`},
		{Code: `/^abc$/`},
		{Code: `/a|b|c/`},
		{Code: `/^a$|^b$|^c$/`},
		{Code: `/^a$|b|c/`},
		{Code: `/a|b|^c$/`},
		{Code: `/^a|^b$|c$/`},
		{Code: `/^a|^b|c$/`},
		{Code: `/^a|b$|c$/`},
		{Code: `/^a|^b|c/`},
		{Code: `/aa|bb|cc/`},
		{Code: `/^/`},
		{Code: `/^[abc]$/`},
		{Code: `/|/`},
		{Code: `/^\s+|\s+$/g`},
		{Code: `/^-+|-+$/g`},
		{Code: `/^['"]|['"]$/g`},
		{Code: `/^_+|_+$/g`},
		{Code: `/^\/|\/$/g`},
		{Code: `/^\/+|\/+$/g`},
		{Code: `/^"|"$/g`},
		{Code: `/^\{|\}$/g`},
		{Code: `/^ | $/g`},
		{Code: `/^[\s]+|[\s]+$/g`},
		{Code: `/^[\s\xA0]+|[\s\xA0]+$/g`},
		{Code: `/^http:\/\/|\.html$/`},
		{Code: `/^'|"+$/`},
		{Code: `/^\uFEFF|\0$/`},
		{Code: `/^\$|USD$/`},
		{Code: `/^\d+|me$/`},
		{Code: `/^\d+|all$/`},
		{Code: `/^[#\/]|\s+$/g`},
		{Code: `/^off|false$/`},
		{Code: `/^\s*|={3,}\s*$/`},
		{Code: `/^\s*|\s*$/g`},
		{Code: `/^([a-f0-9]{40})|(?:ref: (refs\/.*))$/m`},
		{Code: `/^^<\/?[a-z](?:[\w.:-]*\w)?|\/?>$/i`},
		{Code: `new RegExp("^" + whitespace + "+|((?:^|[^\\\\])(?:\\\\.)*)" + whitespace + "+$", "g")`},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `/^a|b|c$/`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 1, EndLine: 1, Column: 2, EndColumn: 9}},
		},
		{Code: `/^a|b|cd/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/a|b|c$/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/^a|(b|c)/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/(a|b)|c$/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/^a|b/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/a|b$/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/^active|warn-[1-4]|locked$/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/^index|examples\/|ptore2e\//`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/.+(?:\r\n?|\n)|.*$/g`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/^(?:mouse|pointer|contextmenu|drag|drop)|click/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		{Code: `/\s\S| \t|\t |\s$/`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message"}}},
		// Comment-based fixture cb.fixture.js.
		{
			Code: `let valid = [
  {
    regex: /^(?:a|b|c)$/,
  },
  {
    regex: /(?:^a)|b|(?:c$)/,
  },
  {
    regex: /^abc$/,
  },
  {
    regex: /a|b|c/,
  },
  {
    regex: /^a$|^b$|^c$/,
  },
  {
    regex: /^a$|b|c/,
  },
  {
    regex: /a|b|^c$/,
  },
  {
    regex: /^a|^b$|c$/,
  },
  {
    regex: /^a|^b|c$/,
  },
  {
    regex: /^a|b$|c$/,
  },
  {
    regex: /^a|^b|c/, // More likely intentional as there are multiple anchored alternatives
  },
  {
    regex: /aa|bb|cc/,
  },
  {
    regex: /^/,
  },
  {
    regex: /^[abc]$/,
  },
  {
    regex: /|/,
  },
  // Complementary anchor patterns - valid trimming idioms
  {
    regex: /^\s+|\s+$/g, // Whitespace trimming
  },
  {
    regex: /^\/|\/$/g, // Slash trimming
  },
  {
    regex: /^\d+|me$/, // Validation pattern
  },
];


let invalid = [
  {
    regex: /^a|b|c$/,    // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^^^^
    errors: [
      {
        message:
          'Group parts of the regex together to make the intended operator precedence explicit.',
        line: 1,
        endLine: 1,
        column: 2,
        endColumn: 9,
      },
    ],
  },
  {
    regex: /^a|b|cd/,    // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^^^^
    errors: 1,
  },
  {
    regex: /a|b|c$/,   // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^^^
    errors: 1,
  },
  {
    regex: /^a|(b|c)/,   // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^^^^^
    errors: 1,
  },
  {
    regex: /(a|b)|c$/,   // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^^^^^
    errors: 1,
  },
  // Two alternatives but NOT complementary anchors - should still be flagged
  {
    regex: /^a|b/,   // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^
    errors: 1,
  },
  {
    regex: /a|b$/,   // Noncompliant {{Group parts of the regex together to make the intended operator precedence explicit.}}
    //      ^^^^
    errors: 1,
  },
];
`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 62, EndLine: 62, Column: 13, EndColumn: 20},
				{MessageId: "message", Line: 76, EndLine: 76, Column: 13, EndColumn: 20},
				{MessageId: "message", Line: 81, EndLine: 81, Column: 13, EndColumn: 19},
				{MessageId: "message", Line: 86, EndLine: 86, Column: 13, EndColumn: 21},
				{MessageId: "message", Line: 91, EndLine: 91, Column: 13, EndColumn: 21},
				{MessageId: "message", Line: 97, EndLine: 97, Column: 13, EndColumn: 17},
				{MessageId: "message", Line: 102, EndLine: 102, Column: 13, EndColumn: 17},
			},
		},
	})
}
