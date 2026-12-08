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
// Go translation of SonarJS rules/S6351/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information). The rule
//     never reads types, so every case runs on a JavaScript file (repro.js,
//     tsconfig.checkJs.json) with unchanged expectations.
//   - The TS expectations check the message text; the Go cases check the message id
//     (globalShadowed, extractRegex, differentInputs). The message text and the
//     secondary locations ("Usage 1", "Usage 2") are checked through the snapshot.
//   - Cases with `errors: 1` have one {MessageId} entry; the TS gives no location.
//   - Go-only cases: a parenthesised `(RegExp?.('foo', 'g'))` receiver (ESTree ChainExpression, not
//     matched) and a while-condition regex inside a computed method key.

package stateful_regex

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestStatefulRegexRule(t *testing.T) {
	t.Parallel()
	js := func(code string) rule_tester.ValidTestCase {
		return rule_tester.ValidTestCase{Code: code, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json"}
	}
	jsInvalid := func(code string, errors ...rule_tester.InvalidTestCaseError) rule_tester.InvalidTestCase {
		return rule_tester.InvalidTestCase{Code: code, FileName: "repro.js", TSConfig: "./tsconfig.checkJs.json", Errors: errors}
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &StatefulRegexRule, []rule_tester.ValidTestCase{
		js(`/none/;`),
		js(`/unicode/u;`),
		js(`/global/g;`),
		js(`RegExp('none');`),
		js(`RegExp('global', 'g');`),
		js(`new RegExp('global', 'g');`),
		js(`/sticky/y; `),
		js(`RegExp('sticky', 'y');`),
		js(`new RegExp('sticky', 'y');`),
		js(`while (condition) {/foo/g.exec(input);}`),
		js(`while (() => /foo/g.exec(input)) {}`),
		js(`const re = /foo/g; while (re.exec(input)) {}`),
		js(`while (exec(input)) {}`),
		js(`while (/foo/g.execute(input)) {}`),
		js(`while (/foo/u.exec(input)) {}`),
		js(`while (RegExp('foo').exec(input)) {}`),
		js(`
        const re = /foo/;
        re.test('foo');
        re.test('bar');
      `),
		js(`
        const re = /foo/;
        re.exec('foo');
        re.exec('bar');
      `),
		js(`
        const re = /foo/g;
        re.test('foo');
      `),
		js(`
        const re = /foo/g;
        re.exec('foo');
      `),
		js(`
        const re = /foo/g;
        re.test(input);
        re.test(input);
      `),
		js(`re.test(input);`),
		js(`
        const re = /foo/g;
        re.test(input1);
        re.lastIndex = 0;
        re.test(input2);
      `),
		js(`let re; re.lastIndex = 0;`),
		js(`re.lastIndex = 0;`),
		js(`foo = re.lastIndex;`),
		js(`
        const re = /foo/g;
        re.test('foo');
        re.test(''); // ok, empty string is used to reset the pattern
        re.test('bar');

        const re2 = /foo/g;
        re2.test('foo');
        re2.test(""); // ok, empty string is used to reset the pattern
        re2.test('bar');
      `),
		// Go-only: the receiver is an ESTree ChainExpression.
		js(`while ((RegExp?.('foo', 'g')).exec(input)) {}`),
	}, []rule_tester.InvalidTestCase{
		// settings: {"sonarRuntime":true}
		jsInvalid(`/globalsticky/gy;`,
			rule_tester.InvalidTestCaseError{MessageId: "globalShadowed", Line: 1, EndLine: 1, Column: 1, EndColumn: 17}),
		jsInvalid(`RegExp('globalsticky', 'gy');`,
			rule_tester.InvalidTestCaseError{MessageId: "globalShadowed"}),
		jsInvalid(`new RegExp('globalsticky', 'gy');`,
			rule_tester.InvalidTestCaseError{MessageId: "globalShadowed"}),
		// settings: {"sonarRuntime":true}
		jsInvalid(`while (/foo/g.exec(input)) {}`,
			rule_tester.InvalidTestCaseError{MessageId: "extractRegex", Line: 1, EndLine: 1, Column: 8, EndColumn: 14}),
		jsInvalid(`do {} while (/foo/g.exec(input));`,
			rule_tester.InvalidTestCaseError{MessageId: "extractRegex"}),
		jsInvalid(`while ((/foo/g.exec(input)) !== null) {}`,
			rule_tester.InvalidTestCaseError{MessageId: "extractRegex"}),
		jsInvalid(`while (RegExp('foo', 'g').exec(input)) {}`,
			rule_tester.InvalidTestCaseError{MessageId: "extractRegex"}),
		jsInvalid(`while (new RegExp('foo', 'g').exec(input)) {}`,
			rule_tester.InvalidTestCaseError{MessageId: "extractRegex"}),
		// settings: {"sonarRuntime":true}
		jsInvalid(`
        const re = /foo/g;
        re.test('foo');
        re.test('bar');
      `,
			// secondary: 3:8-3:22 "Usage 1"
			// secondary: 4:8-4:22 "Usage 2"
			rule_tester.InvalidTestCaseError{MessageId: "differentInputs", Line: 2, EndLine: 2, Column: 20, EndColumn: 26}),
		jsInvalid(`
        const re = RegExp('foo', 'g');
        re.test('foo');
        re.test('bar');
      `,
			rule_tester.InvalidTestCaseError{MessageId: "differentInputs"}),
		jsInvalid(`
        const re = new RegExp('foo', 'g');
        re.test('foo');
        re.test('bar');
      `,
			rule_tester.InvalidTestCaseError{MessageId: "differentInputs"}),
		jsInvalid(`
        const re = /foo/g;
        re.exec('foo');
        re.exec('bar');
      `,
			rule_tester.InvalidTestCaseError{MessageId: "differentInputs"}),
		// Go-only: a computed method key of an object literal is not inside a function.
		jsInvalid(`while ({ [/foo/g.exec(input)]() {} }) {}`,
			rule_tester.InvalidTestCaseError{MessageId: "extractRegex", Line: 1, EndLine: 1, Column: 11, EndColumn: 17}),
	})
}
