// Go port of eslint-plugin-solid's prefer-show (MIT License, Copyright (c) 2021 Josh Wilson).
// Enforce using Solid's `<Show />` component for conditionally showing content.
// Solid's compiler covers this case, so it's a stylistic rule only.
package solid_prefer_show

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
)

const (
	preferShowAndMessage     = "Use Solid's `<Show />` component for conditionally showing content."
	preferShowTernaryMessage = "Use Solid's `<Show />` component for conditionally showing content with a fallback."
)

var SolidPreferShowRule = rule.Rule{
	Name: "solid-prefer-show",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		file := ctx.SourceFile

		// putIntoJSX leaves JSX as it is and wraps any other expression in braces.
		putIntoJSX := func(node *ast.Node) string {
			text := solid_shared.Text(file, node)
			if solid_shared.IsJsxElement(node) {
				return text
			}
			return "{" + text + "}"
		}

		// replacementTarget is the JSX container when the expression fills it,
		// and the expression otherwise.
		replacementTarget := func(node *ast.Node) core.TextRange {
			parent := solid_shared.EsParent(node)
			if parent != nil && parent.Kind == ast.KindJsxExpression && solid_shared.IsJsxElement(solid_shared.EsParent(parent)) {
				return solid_shared.Range(file, parent)
			}
			return solid_shared.Range(file, node)
		}

		logicalHandler := func(node *ast.Node) {
			binary := node.AsBinaryExpression()
			if binary.OperatorToken.Kind != ast.KindAmpersandAmpersandToken {
				return
			}
			right := solid_shared.Unparen(binary.Right)
			if !isExpensive(right) {
				return
			}
			replacement := "<Show when={" + solid_shared.Text(file, solid_shared.Unparen(binary.Left)) + "}>" +
				putIntoJSX(right) + "</Show>"
			ctx.ReportNodeWithFixes(node, rule.RuleMessage{Id: "preferShowAnd", Description: preferShowAndMessage}, func() []rule.RuleFix {
				return []rule.RuleFix{rule.RuleFixReplaceRange(replacementTarget(node), replacement)}
			})
		}

		conditionalHandler := func(node *ast.Node) {
			conditional := node.AsConditionalExpression()
			consequent := solid_shared.Unparen(conditional.WhenTrue)
			alternate := solid_shared.Unparen(conditional.WhenFalse)
			if !isExpensive(consequent) && !isExpensive(alternate) {
				return
			}
			replacement := "<Show when={" + solid_shared.Text(file, solid_shared.Unparen(conditional.Condition)) +
				"} fallback={" + solid_shared.Text(file, alternate) + "}>" + putIntoJSX(consequent) + "</Show>"
			ctx.ReportNodeWithFixes(node, rule.RuleMessage{Id: "preferShowTernary", Description: preferShowTernaryMessage}, func() []rule.RuleFix {
				return []rule.RuleFix{rule.RuleFixReplaceRange(replacementTarget(node), replacement)}
			})
		}

		return rule.RuleListeners{
			ast.KindJsxExpression: func(container *ast.Node) {
				if !solid_shared.IsJsxElement(container.Parent) {
					return
				}
				expression := solid_shared.Unparen(container.AsJsxExpression().Expression)
				if expression == nil {
					return
				}
				switch {
				case isLogical(expression):
					logicalHandler(expression)
				case expression.Kind == ast.KindArrowFunction && isLogical(solid_shared.Unparen(expression.Body())):
					logicalHandler(solid_shared.Unparen(expression.Body()))
				case expression.Kind == ast.KindConditionalExpression:
					conditionalHandler(expression)
				case expression.Kind == ast.KindArrowFunction && solid_shared.Unparen(expression.Body()) != nil &&
					solid_shared.Unparen(expression.Body()).Kind == ast.KindConditionalExpression:
					conditionalHandler(solid_shared.Unparen(expression.Body()))
				}
			},
		}
	},
}

// isLogical is ESTree's LogicalExpression: `&&`, `||` and `??`.
func isLogical(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindBinaryExpression {
		return false
	}
	switch node.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindAmpersandAmpersandToken, ast.KindBarBarToken, ast.KindQuestionQuestionToken:
		return true
	}
	return false
}

// isExpensive is EXPENSIVE_TYPES: JSX elements, fragments and identifiers.
// A self-closing element is an ESTree JSXElement too.
func isExpensive(node *ast.Node) bool {
	return node != nil && (solid_shared.IsJsxElement(node) || node.Kind == ast.KindIdentifier)
}
