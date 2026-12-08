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
// Go translation of SonarJS rules/S4036/cb.test.ts with its cb.fixture.js (master @ 7d097df4).
// The TS sources have no unit test file; the only test is the comment-based fixture.
//
// DIVERGENCES:
//   - cb.fixture.js runs as repro.js with tsconfig.checkJs.json (testdata/cb.fixture.js,
//     verbatim). It is one invalid case holding the whole file, with one error per
//     `// Noncompliant` comment (13 issues): Line, Column and EndColumn from the `^^^` caret line
//     (EndColumn = Column + caret count, the 1-based exclusive end). The message text is checked
//     through the message id "issue" and the snapshot.
//   - The Go-only cases below have no TS counterpart. They cover the optional-chain call, a
//     parenthesised argument (range without the parentheses) and a template literal (not an
//     ESTree Literal, so not reported), which are the ESTree/TS differences this rule touches.

package no_os_command_from_path

import (
	_ "embed"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

//go:embed testdata/cb.fixture.js
var cbFixture string

func TestNoOsCommandFromPath(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoOsCommandFromPathRule, []rule_tester.ValidTestCase{
		{
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Code:     "const cp = require('child_process');\ncp.exec(`file.exe`);\n",
		},
	}, []rule_tester.InvalidTestCase{
		{
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Code:     cbFixture,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue", Line: 2, Column: 9, EndLine: 2, EndColumn: 19},
				{MessageId: "issue", Line: 4, Column: 13, EndLine: 4, EndColumn: 23},
				{MessageId: "issue", Line: 6, Column: 10, EndLine: 6, EndColumn: 20},
				{MessageId: "issue", Line: 8, Column: 14, EndLine: 8, EndColumn: 24},
				{MessageId: "issue", Line: 10, Column: 13, EndLine: 10, EndColumn: 23},
				{MessageId: "issue", Line: 12, Column: 17, EndLine: 12, EndColumn: 27},
				{MessageId: "issue", Line: 16, Column: 6, EndLine: 16, EndColumn: 16},
				{MessageId: "issue", Line: 18, Column: 10, EndLine: 18, EndColumn: 20},
				{MessageId: "issue", Line: 20, Column: 7, EndLine: 20, EndColumn: 17},
				{MessageId: "issue", Line: 22, Column: 11, EndLine: 22, EndColumn: 21},
				{MessageId: "issue", Line: 24, Column: 10, EndLine: 24, EndColumn: 20},
				{MessageId: "issue", Line: 26, Column: 14, EndLine: 26, EndColumn: 24},
				{MessageId: "issue", Line: 30, Column: 6, EndLine: 30, EndColumn: 13},
			},
		},
		{
			// Go-only: optional-chain call (ESTree CallExpression inside a ChainExpression).
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Code:     "const cp = require('child_process');\ncp?.exec('file.exe');\n",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue", Line: 2, Column: 10, EndLine: 2, EndColumn: 20},
			},
		},
		{
			// Go-only: parenthesised argument, reported without the parentheses.
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Code:     "const cp = require('child_process');\ncp.exec(('file.exe'));\n",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "issue", Line: 2, Column: 10, EndLine: 2, EndColumn: 20},
			},
		},
	})
}
