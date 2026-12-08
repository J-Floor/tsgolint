package disable_enable_pair

import (
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// The upstream cases are written with eslint- directives. Each one runs once
// per directive family, with eslint- replaced by that family's prefix. Columns
// after the prefix move by the length difference (tsgolint- is 2 characters
// longer). Column 1 is the start of the comment and never moves.

type upstreamCase struct {
	code           string
	allowWholeFile bool
}

type upstreamError struct {
	messageID string
	line      int
	column    int
	endLine   int
	endColumn int
}

type upstreamInvalid struct {
	upstreamCase
	errors []upstreamError
}

var upstreamValid = []upstreamCase{
	{code: "\n/*eslint-disable*/\n/*eslint-enable*/\n"},
	{code: "\n/*eslint-disable no-undef,no-unused-vars*/\n/*eslint-enable no-undef,no-unused-vars*/\n"},
	{code: "\n/*eslint-disable no-undef,no-unused-vars*/\n/*eslint-enable*/\n"},
	{code: "//eslint-disable-line"},
	{code: "//eslint-disable-next-line"},
	{code: "/*eslint-disable-line*/"},
	{code: "/*eslint-disable-next-line*/"},
	{code: "/*eslint no-undef: off */"},
	{code: "\nfunction foo() {\n    /*eslint-disable*/\n    /*eslint-enable*/\n}\n"},
	{code: "\n/*eslint-disable no-undef*/\n/*eslint-disable no-unused-vars*/\n/*eslint-enable*/\n/*eslint-enable*/\n"},
	{code: "\nconsole.log('This code does not even have any special comments')\n", allowWholeFile: true},
	{code: "\n/*eslint-disable*/\n", allowWholeFile: true},
	{code: "\n/*eslint-disable no-undef*/\n/*eslint-disable no-unused-vars*/\n/*eslint-enable*/\n", allowWholeFile: true},
	{code: "\n\n/**\n * @file This test case makes sure comments and blank lines\n * before \"whole-file\" eslint-disable are allowed.\n */\n\n/*eslint-disable*/\n", allowWholeFile: true},
	{code: "\n/*eslint-disable no-unused-vars, no-undef */\nvar foo = 1\n", allowWholeFile: true},
	{code: "\n/*eslint-disable no-undef -- description*/\n/*eslint-enable no-undef*/\n"},
	{code: "\n/*eslint-disable no-undef,no-unused-vars -- description*/\n/*eslint-enable no-undef,no-unused-vars*/\n"},
}

var upstreamInvalidCases = []upstreamInvalid{
	{
		upstreamCase: upstreamCase{code: "\n/*eslint-disable*/\n"},
		errors:       []upstreamError{{"missingPair", 2, 1, 2, 19}},
	},
	{
		upstreamCase: upstreamCase{code: "\n/*eslint-disable no-undef*/\n"},
		errors:       []upstreamError{{"missingRulePair", 2, 18, 2, 26}},
	},
	{
		upstreamCase: upstreamCase{code: "\n/*eslint-disable no-undef,no-unused-vars*/\n/*eslint-enable no-undef*/\n"},
		errors:       []upstreamError{{"missingRulePair", 2, 27, 2, 41}},
	},
	{
		upstreamCase: upstreamCase{code: "\n/*eslint-disable no-undef*/\n/*eslint-disable no-unused-vars*/\n/*eslint-enable no-unused-vars*/\n"},
		errors:       []upstreamError{{"missingRulePair", 2, 18, 2, 26}},
	},
	{
		upstreamCase: upstreamCase{code: "\n/*eslint-disable no-undef*/\nconsole.log();\n/*eslint-disable no-unused-vars*/\n", allowWholeFile: true},
		errors:       []upstreamError{{"missingRulePair", 4, 18, 4, 32}},
	},
	{
		upstreamCase: upstreamCase{code: "\nconsole.log();\n/*eslint-disable no-unused-vars*/\n", allowWholeFile: true},
		errors:       []upstreamError{{"missingRulePair", 3, 18, 3, 32}},
	},
	{
		upstreamCase: upstreamCase{code: "\n{\n/*eslint-disable no-unused-vars*/\n}\n", allowWholeFile: true},
		errors:       []upstreamError{{"missingRulePair", 3, 18, 3, 32}},
	},
	{
		upstreamCase: upstreamCase{code: "\n{\n/*eslint-disable no-unused-vars -- description */\n}\n", allowWholeFile: true},
		errors:       []upstreamError{{"missingRulePair", 3, 18, 3, 32}},
	},
}

// withPrefix rewrites the upstream eslint- directive names to prefix-.
func withPrefix(code, prefix string) string {
	return strings.ReplaceAll(code, "eslint-", prefix+"-")
}

func upstreamOptions(allowWholeFile bool) any {
	if !allowWholeFile {
		return nil
	}
	return rule_tester.OptionsFromJSON[Options](`{"allowWholeFile": true}`)
}

// shiftColumn moves a column that lies after the prefix. Column 1 is the start
// of the comment, which stays where it is.
func shiftColumn(column, shift int) int {
	if column == 1 {
		return column
	}
	return column + shift
}

func TestDisableEnablePairUpstreamCases(t *testing.T) {
	t.Parallel()
	for _, prefix := range []string{"oxlint", "tsgolint", "eslint"} {
		shift := len(prefix) - len("eslint")

		var valid []rule_tester.ValidTestCase
		for _, c := range upstreamValid {
			valid = append(valid, rule_tester.ValidTestCase{
				Code:    withPrefix(c.code, prefix),
				Options: upstreamOptions(c.allowWholeFile),
			})
		}

		var invalid []rule_tester.InvalidTestCase
		for _, c := range upstreamInvalidCases {
			var errs []rule_tester.InvalidTestCaseError
			for _, e := range c.errors {
				errs = append(errs, rule_tester.InvalidTestCaseError{
					MessageId: e.messageID,
					Line:      e.line,
					Column:    shiftColumn(e.column, shift),
					EndLine:   e.endLine,
					EndColumn: e.endColumn + shift,
				})
			}
			invalid = append(invalid, rule_tester.InvalidTestCase{
				Code:    withPrefix(c.code, prefix),
				Options: upstreamOptions(c.allowWholeFile),
				Errors:  errs,
			})
		}

		t.Run(prefix, func(t *testing.T) {
			rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &DisableEnablePairRule, valid, invalid)
		})
	}
}

// The prefixes pair only with their own enable, and line comments are ignored.
func TestDisableEnablePairPrefixes(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &DisableEnablePairRule, []rule_tester.ValidTestCase{
		{Code: "/*tsgolint-disable no-undef*/\n/*tsgolint-enable no-undef*/"},
		{Code: "/*oxlint-disable*/ /*oxlint-enable*/"},
		{Code: "/*oxlint-disable*/ /*oxlint-enable*/ /*eslint-disable*/ /*eslint-enable*/"},
		{Code: "/*oxlint-disable no-undef*/ /*oxlint-disable no-undef*/ /*oxlint-enable*/"},
		{Code: "/*oxlint-disable no-undef*/ /*oxlint-enable no-undef*/"},
		// Line comments are not block disables.
		{Code: "// oxlint-disable\n// tsgolint-disable no-undef"},
		// A block disable-line or disable-next-line has no enable to pair with.
		{Code: "/* oxlint-disable-line */ /* tsgolint-disable-next-line */"},
		// Inside string literals the text is not a comment.
		{Code: "const s = \"/*oxlint-disable*/\";"},
		{Code: "const t = `/*tsgolint-disable*/`;"},
	}, []rule_tester.InvalidTestCase{
		{
			// The eslint-enable does not close an oxlint-disable.
			Code:   "/*oxlint-disable*/\n/*eslint-enable*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingPair", Line: 1, Column: 1, EndLine: 1, EndColumn: 19}},
		},
		{
			// The oxlint-enable does not close a tsgolint-disable.
			Code:   "/*tsgolint-disable*/ /*oxlint-enable*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingPair", Line: 1, Column: 1, EndLine: 1, EndColumn: 21}},
		},
		{
			Code:   "/*oxlint-disable no-undef*/\n/*eslint-enable no-undef*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingRulePair", Line: 1, Column: 18, EndLine: 1, EndColumn: 26}},
		},
		{
			Code:   "/*tsgolint-disable no-undef*/\n/*oxlint-enable no-undef*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingRulePair", Line: 1, Column: 20, EndLine: 1, EndColumn: 28}},
		},
		{
			// An enable that names a rule does not close a disable with no rule.
			Code:   "/*oxlint-disable*/ /*oxlint-enable no-alert*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingPair", Line: 1, Column: 1, EndLine: 1, EndColumn: 19}},
		},
		{
			Code:   "/*oxlint-disable no-undef*/ /*oxlint-enable no-alert*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingRulePair", Line: 1, Column: 18, EndLine: 1, EndColumn: 26}},
		},
		{
			// The line comment is ignored, so only the block disable is reported.
			Code:   "// oxlint-disable\n/*oxlint-disable*/",
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "missingPair", Line: 2, Column: 1, EndLine: 2, EndColumn: 19}},
		},
	})
}
