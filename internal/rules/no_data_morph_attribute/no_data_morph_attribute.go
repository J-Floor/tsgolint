// Port of J-OS-oxlint's eslint-js/no-restricted-syntax selector
// `JSXAttribute[name.name=/^data-morph-/]`. A namespaced name (`a:data-morph-x`)
// has no plain name in ESTree, so it is not matched.
package no_data_morph_attribute

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const message = "Don't write data-morph-* attributes. Use morphId on Card.Root, List.Item or <Morph>, morphPart for a field and morphTitle for a title."

var NoDataMorphAttributeRule = rule.Rule{
	Name: "no-data-morph-attribute",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindJsxAttribute: func(node *ast.Node) {
				name := node.AsJsxAttribute().Name()
				if name.Kind == ast.KindIdentifier && strings.HasPrefix(name.AsIdentifier().Text, "data-morph-") {
					ctx.ReportNode(node, rule.RuleMessage{Id: "dataMorph", Description: message})
				}
			},
		}
	},
}
