// Port of J-OS-oxlint's eslint-js/no-restricted-syntax selector
// `MemberExpression[property.name='_id']`: a read or write of a `_id` member,
// dotted, optional, private or bracketed by a `_id` variable.
package no_backend_id_access

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/estree_shape"
)

const message = "The design system knows no backend: take an `id` (or a key accessor) from the caller instead of reading `._id`."

var NoBackendIDAccessRule = rule.Rule{
	Name: "no-backend-id-access",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		check := func(node *ast.Node) {
			if name, ok := estree_shape.MemberPropertyName(node); ok && name == "_id" {
				ctx.ReportNode(node, rule.RuleMessage{Id: "backendId", Description: message})
			}
		}
		return rule.RuleListeners{
			ast.KindPropertyAccessExpression: check,
			ast.KindElementAccessExpression:  check,
		}
	},
}
