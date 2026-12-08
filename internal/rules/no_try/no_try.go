// Port of J-OS-oxlint's eslint-js/no-restricted-syntax selector `TryStatement`.
package no_try

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const message = "Don't try/catch. Wrap a throwing call with Result.fromThrowable or ResultAsync.fromPromise, return err(...) for an expected failure, or call invariant(...) from @j-os/result for a bug."

var NoTryRule = rule.Rule{
	Name: "no-try",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindTryStatement: func(node *ast.Node) {
				ctx.ReportNode(node, rule.RuleMessage{Id: "noTry", Description: message})
			},
		}
	},
}
