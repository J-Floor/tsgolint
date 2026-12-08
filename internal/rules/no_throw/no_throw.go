// Port of J-OS-oxlint's eslint-js/no-restricted-syntax selector `ThrowStatement`.
package no_throw

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const message = "Don't throw. Wrap a throwing call with Result.fromThrowable or ResultAsync.fromPromise, return err(...) for an expected failure, or call invariant(...) from @j-os/result for a bug."

var NoThrowRule = rule.Rule{
	Name: "no-throw",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindThrowStatement: func(node *ast.Node) {
				ctx.ReportNode(node, rule.RuleMessage{Id: "noThrow", Description: message})
			},
		}
	},
}
