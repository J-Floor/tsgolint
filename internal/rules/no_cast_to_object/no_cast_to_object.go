// Port of J-OS-oxlint's eslint-js/no-restricted-syntax selector
// `TSAsExpression > TSObjectKeyword`: an `as object` cast, parentheses skipped.
package no_cast_to_object

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const message = "Don't cast to `object` to silence a prop mismatch. Pass Ark asChild props to the component built for them (Button's `triggerProps`, Tooltip.Anchor) or fix the type."

var NoCastToObjectRule = rule.Rule{
	Name: "no-cast-to-object",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindAsExpression: func(node *ast.Node) {
				typeNode := node.AsAsExpression().Type
				for typeNode != nil && typeNode.Kind == ast.KindParenthesizedType {
					typeNode = typeNode.AsParenthesizedTypeNode().Type
				}
				if typeNode != nil && typeNode.Kind == ast.KindObjectKeyword {
					ctx.ReportNode(typeNode, rule.RuleMessage{Id: "castToObject", Description: message})
				}
			},
		}
	},
}
