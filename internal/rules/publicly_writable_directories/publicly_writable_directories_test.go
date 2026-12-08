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
// Go translation of SonarJS rules/S5443/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information). The rule
//     never reads types, so these cases run on a JavaScript file (repro.js,
//     tsconfig.checkJs.json) with unchanged expectations.
//   - Go-only cases: a parenthesised optional chain (ESTree ChainExpression object),
//     a computed Literal or lowercase identifier property, and computed or
//     optional-chain identifier access (`process.env[TMP]`, `process?.env.TMP`).
//   - The TS expectations check the message text; the Go cases check the message id
//     (safeDirectory). The message text is checked through the snapshot.
//   - Go test code is the TS template literal after JS escape processing: each
//     doubled backslash in the TS source is one backslash in the linted code.

package publicly_writable_directories

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPubliclyWritableDirectories(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PubliclyWritableDirectoriesRule, []rule_tester.ValidTestCase{
		{Code: `
      const tmp = require('tmp');
      const tmp_promise = require('tmp-promise');
      
      let tmpFile = tmp.fileSync();
      tmp.file(function _tempFileCreated(err, path, fd, cleanupCallback) {});

      const tmpDir = tmp.dirSync();
      tmp.dir(function _tempDirCreated(err, path, cleanupCallback) {});


      (async () => {
        const {fd, path, cleanup} = await tmp_promise.file();
      })(); 

      tmp_promise.file().then(o => {});


      tmpFile = "/home/foo/tmp/f";
      tmpFile = "C:\Foo\Temp";
      tmpDir = process.other.TMP;
      tmpDir = something.env.TMP;
      tmpDir = process.env.other;
      `, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
		// Go-only: a parenthesised optional chain is a ChainExpression in ESTree, so `object` is not a MemberExpression.
		{Code: `(process?.env).TMPDIR;`, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
		// Go-only: a Literal property and a non-sensitive identifier are not checked.
		{Code: `process.env["TMP"]; process.env[tmp];`, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
      tmpDir = process.env.TMPDIR;
      tmpFile = "/tmp/f";
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeDirectory", Line: 2, Column: 16, EndLine: 2, EndColumn: 34},
				{MessageId: "safeDirectory", Line: 3, Column: 17, EndLine: 3, EndColumn: 25},
			},
		},
		{
			Code: `
      tmpDir = process.env.TMP;
      tmpDir = process.env.TEMPDIR;
      tmpDir = process.env.TEMP;

      tmpFile = "/var/tmp/f";
      tmpFile = "/usr/tmp/f";
      tmpFile = "/dev/shm/f";
      tmpFile = "/dev/mqueue/f";
      tmpFile = "/run/lock/f";
      tmpFile = "/var/run/lock/f";
      tmpFile = "/Library/Caches/f";
      tmpFile = "/Users/Shared/f";
      tmpFile = "/private/tmp/f";
      tmpFile = "/private/var/tmp/f";
      tmpFile = "C:\Windows\Temp";
      tmpFile = "D:\Windows\Temp";
      tmpFile = "C:\Temp";
      tmpFile = "C:\TEMP";
      tmpFile = "C:\TMP";
      `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
				{MessageId: "safeDirectory"},
			},
		},
		// Go-only: a computed identifier is an ESTree Identifier property.
		{
			Code:     `tmpDir = process.env[TMP];`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "safeDirectory", Line: 1, Column: 10, EndLine: 1, EndColumn: 26}},
		},
		// Go-only: an optional chain link inside a longer chain is an ESTree MemberExpression.
		{
			Code:     `tmpDir = process?.env.TMP;`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "safeDirectory", Line: 1, Column: 10, EndLine: 1, EndColumn: 26}},
		},
	})
}
