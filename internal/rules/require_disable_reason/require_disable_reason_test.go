package require_disable_reason

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestRequireDisableReason(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &RequireDisableReasonRule, []rule_tester.ValidTestCase{
		{Code: `// oxlint-disable-next-line no-console -- logging the boot banner is intended`},
		{Code: `const a = 1; // oxlint-disable-line no-console -- intended`},
		{Code: `/* oxlint-disable no-console -- intended */`},
		{Code: `/* oxlint-disable-next-line no-console --- three dashes are fine */`},
		{Code: `/* oxlint-disable -- reason on
		  the next line */`},
		{Code: `/* oxlint-enable */`},
		{Code: `/* tsgolint-disable-next-line must-use-result -- handled upstream */`},
		{Code: `// tsgolint-disable-line must-use-result -- handled upstream`},
		// Plain comments that only mention a directive are not directives.
		{Code: `// we used to write eslint-disable here, but no more`},
		{Code: `// see the oxlint-disable docs before you add one`},
		{Code: `/* the oxlint-disable word mid-sentence is prose */`},
		{Code: `// oxlint-enable`},
		{Code: `/* tsgolint-enable */`},
		// Not directives: no whitespace after the name, or a colon.
		{Code: `// oxlint-disable--x`},
		{Code: `// oxlint-disable: no-console`},
		{Code: `//oxlint-disabled-later`},
		// eslint-disable-nextline is not an ESLint directive name.
		{Code: `// eslint-disable-nextline`},
		// eslint-enabled is prose, not an eslint directive.
		{Code: `// eslint-enabled by default in this app`},
		// Inside strings, templates and JSX text the text is not a comment.
		{Code: "const s = '// oxlint-disable-line no-console';"},
		{Code: `const s = "/* eslint-disable */";`},
		{Code: "const t = `// eslint-disable-next-line`;"},
		{Code: "const r = /\\/\\/ eslint-disable/;"},
		{Code: "const el = <p>// eslint-disable-line</p>;", FileName: "react.tsx", Tsx: true},
		{Code: `const el = <p title="// eslint-disable">x</p>;`, FileName: "react.tsx", Tsx: true},
		{Code: "const x = `a ${b /* plain */} c`;"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `// oxlint-disable-next-line no-console`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason", Line: 1, Column: 1}},
		},
		{
			Code:   `const a = 1; // oxlint-disable-line no-console`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			// `--` without surrounding whitespace is not a separator.
			Code:   `/* oxlint-disable no-console--because */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `/* oxlint-disable no-console --because */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			// Only whitespace after the separator is no reason.
			Code:   `/* oxlint-disable no-console -- */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `/* oxlint-disable no-console -- ` + "\n" + ` */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			// A single dash is not a separator.
			Code:   `/* oxlint-disable no-console - reason */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `/* tsgolint-disable-line */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `/* oxlint-disable */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			// A line comment is checked too.
			Code:   `// oxlint-disable no-console`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `//oxlint-disable`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `// tsgolint-disable must-use-result`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			Code:   `// tsgolint-disable-next-line`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
		{
			// Multi-line block comment: the range covers the whole comment.
			Code:   "/*\n oxlint-disable-next-line\n no-console\n*/\nconsole.log(1);",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason", Line: 1, Column: 1, EndLine: 4, EndColumn: 3}},
		},
		{
			Code:   `// eslint-disable-next-line no-console`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "eslintDirective"}},
		},
		{
			Code:   `/* eslint-disable */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "eslintDirective"}},
		},
		{
			Code:   `/* eslint-disable-line no-console -- with a reason */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "eslintDirective"}},
		},
		{
			Code:   `// eslint-disable-line`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "eslintDirective"}},
		},
		{
			Code:   `/* eslint-enable no-console */`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "eslintDirective"}},
		},
		{
			// A comment after a string still counts; the string hides nothing else.
			Code:   "const s = '// x'; // oxlint-disable-line no-console",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingReason"}},
		},
	})
}
