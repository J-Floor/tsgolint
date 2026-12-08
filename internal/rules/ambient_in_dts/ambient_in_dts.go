// Port of J-OS's types/ambient-in-dts (apps/web/eslint/ambientInDts.js).
// `declare global` and `declare module "x"` change types in files that never
// import them. Keeping them in *.d.ts files lets the convex lint task
// (apps/web/turbo.json) hash src's .d.ts files and skip the rest of src.
package ambient_in_dts

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const moveToDtsMessage = "Move this ambient declaration to a .d.ts file: the convex lint task in turbo.json hashes src/**/*.d.ts and no other src file."

var AmbientInDtsRule = rule.Rule{
	Name: "ambient-in-dts",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if strings.HasSuffix(ctx.SourceFile.FileName(), ".d.ts") {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			ast.KindModuleDeclaration: func(node *ast.Node) {
				name := node.AsModuleDeclaration().Name()
				if ast.IsGlobalScopeAugmentation(node) || name.Kind == ast.KindStringLiteral {
					ctx.ReportNode(node, rule.RuleMessage{Id: "moveToDts", Description: moveToDtsMessage})
				}
			},
		}
	},
}
