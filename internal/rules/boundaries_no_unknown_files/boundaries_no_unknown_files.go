// Port of eslint-plugin-boundaries' no-unknown-files rule (MIT License, Copyright
// (c) 2020 Javier Brea), for the subset J-OS configures. It reports a file that
// matches no file category and belongs to no element. Ignored files are not
// reported.
package boundaries_no_unknown_files

import (
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/boundaries_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const ruleName = "boundaries-no-unknown-files"

const message = "File does not match any file pattern and does not belong to any known element"

var BoundariesNoUnknownFilesRule = rule.Rule{
	Name: ruleName,
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[boundaries_shared.Options](options, ruleName)
		matcher, err := boundaries_shared.Compile(opts)
		if err != nil {
			panic(ruleName + ": " + err.Error())
		}
		entity := matcher.DescribeFile(matcher.RelPath(ctx.SourceFile.FileName()))
		if entity.File.IsIgnored || !entity.File.IsUnknown || !entity.Element.IsUnknown {
			return rule.RuleListeners{}
		}
		// The linter visits only the children of a file, so the file-level report
		// is made here, at the start of the file (the plugin reports at Program).
		ctx.ReportRange(core.NewTextRange(0, len(ctx.SourceFile.Text())), rule.RuleMessage{Id: message, Description: message})
		return rule.RuleListeners{}
	},
}
