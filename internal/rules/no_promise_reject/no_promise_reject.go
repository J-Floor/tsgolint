// Port of J-OS-oxlint's eslint-js/no-restricted-syntax selector
// `CallExpression[callee.object.name='Promise'][callee.property.name='reject']`.
package no_promise_reject

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/estree_shape"
)

const message = "Don't reject. Wrap a throwing call with Result.fromThrowable or ResultAsync.fromPromise, return err(...) for an expected failure, or call invariant(...) from @j-os/result for a bug."

var NoPromiseRejectRule = rule.Rule{
	Name: "no-promise-reject",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				callee := estree_shape.Unparen(node.AsCallExpression().Expression)
				if callee == nil || !estree_shape.IsIdentifierNamed(estree_shape.MemberObject(callee), "Promise") {
					return
				}
				if name, ok := estree_shape.MemberPropertyName(callee); ok && name == "reject" {
					ctx.ReportNode(node, rule.RuleMessage{Id: "noPromiseReject", Description: message})
				}
			},
		}
	},
}
