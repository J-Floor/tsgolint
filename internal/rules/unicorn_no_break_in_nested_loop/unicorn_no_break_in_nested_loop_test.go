// Go port of eslint-plugin-unicorn's no-break-in-nested-loop tests (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Generated from the upstream test cases, with expectations taken from running ESLint with the installed plugin.
package unicorn_no_break_in_nested_loop

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUnicornNoBreakInNestedLoop(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &UnicornNoBreakInNestedLoopRule, []rule_tester.ValidTestCase{
		{Code: "for (const item of items) {\n\tif (item.done) {\n\t\tbreak;\n\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "for (const item of items) {\n\tif (!item.visible) {\n\t\tcontinue;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}")},
		{Code: "for (const group of groups) { for (const item of group) { if (!item.isValid) { continue; } validate(item); save(item); } }", FileName: "react.tsx", Tsx: true},
		{Code: "for (const item of items) { switch (item.type) { case 1: continue; } process(item); }", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":false}")},
		{Code: "for (const item of items) {\n\tfor (const child of item.children) {\n\t\tcheck(child);\n\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "outer: for (const item of items) {\n\tfor (const child of item.children) {\n\t\tbreak outer;\n\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "outer: for (const item of items) {\n\tfor (const child of item.children) {\n\t\tcontinue outer;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}")},
		{Code: "for (const item of items) {\n\tinner: for (const child of item.children) {\n\t\tbreak inner;\n\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "label: {\n\tfor (const item of items) {\n\t\tswitch (item.type) {\n\t\t\tcase 'child':\n\t\t\t\tbreak label;\n\t\t}\n\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "outer: for (const item of items) {\n\tswitch (item.type) {\n\t\tcase 'child':\n\t\t\tcontinue outer;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}")},
		{Code: "switch (value) {\n\tcase 1:\n\t\tbreak;\n}", FileName: "react.tsx", Tsx: true},
		{Code: "switch (value) {\n\tcase 1:\n\t\tfor (const item of items) {\n\t\t\tbreak;\n\t\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "switch (value) {\n\tcase 1:\n\t\tswitch (otherValue) {\n\t\t\tcase 2:\n\t\t\t\tbreak;\n\t\t}\n}", FileName: "react.tsx", Tsx: true},
		{Code: "function processItem(item) {\n\tfor (const child of item.children) {\n\t\tbreak;\n\t}\n}\n\nfor (const item of items) {\n\tprocessItem(item);\n}", FileName: "react.tsx", Tsx: true},
		{Code: "for (const item of items) {\n\tfunction processItem() {\n\t\tfor (const child of item.children) {\n\t\t\tif (child.done) {\n\t\t\t\tbreak;\n\t\t\t}\n\n\t\t\tcontinue;\n\t\t}\n\t}\n\n\tprocessItem();\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}")},
	}, []rule_tester.InvalidTestCase{
		{Code: "for (const item of items) {\n\tfor (const child of item.children) {\n\t\tbreak;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":false}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 3, Column: 3, EndLine: 3, EndColumn: 9}}},
		{Code: "for (const item of items) {\n\twhile (item.children.pop()) {\n\t\tcontinue;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 3, Column: 3, EndLine: 3, EndColumn: 12}}},
		{Code: "for (const item of items) {\n\tswitch (item.type) {\n\t\tcase 'child':\n\t\t\tbreak;\n\t}\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 4, Column: 4, EndLine: 4, EndColumn: 10}}},
		{Code: "for (const item of items) {\n\tswitch (item.type) {\n\t\tcase 'child':\n\t\t\tcontinue;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "switch-continue", Line: 4, Column: 4, EndLine: 4, EndColumn: 13}}},
		{Code: "for (const item of items) {\n\tfor (const child of item.children) {\n\t\tswitch (child.type) {\n\t\t\tcase 'child':\n\t\t\t\tcontinue;\n\t\t}\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "switch-continue", Line: 5, Column: 5, EndLine: 5, EndColumn: 14}}},
		{Code: "for (const item of items) {\n\tswitch (item.type) {\n\t\tcase 'child':\n\t\t\twhile (item.pending) {\n\t\t\t\tcontinue;\n\t\t\t}\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 5, Column: 5, EndLine: 5, EndColumn: 14}}},
		{Code: "for (let index = 0; index < items.length; index++) {\n\tfor (const child of items[index].children) {\n\t\tbreak;\n\t}\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 3, Column: 3, EndLine: 3, EndColumn: 9}}},
		{Code: "for (const key in items) {\n\tdo {\n\t\tcontinue;\n\t} while (items[key].pending);\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[UnicornNoBreakInNestedLoopOptions]("{\"checkContinue\":true}"), Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 3, Column: 3, EndLine: 3, EndColumn: 12}}},
		{Code: "for (const a of b) {\n\tswitch (a) {\n\t\tcase 1:\n\t\t\tfor (const c of d) {\n\t\t\t\tbreak;\n\t\t\t}\n\t}\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-break-in-nested-loop", Line: 5, Column: 5, EndLine: 5, EndColumn: 11}}},
	})
}
