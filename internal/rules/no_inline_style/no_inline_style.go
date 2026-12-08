// Port of J-OS-oxlint's inline-style selectors (eslint-js/no-restricted-syntax,
// the JSXAttribute[name.name='style'] family). A `style` may only be an object
// literal, or a choice between one and undefined, whose keys are `--*` custom
// properties. Each selector reports at the node it matches, as ESTree does, so
// one written style can yield several findings.
package no_inline_style

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/estree_shape"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const message = "Style in the .module.scss file. An inline style may only be an object literal of `--*` custom properties that the SCSS reads (a data-* attribute or a class covers everything else)."

const customPropertyPrefix = "--"

// finding is one report, held until the file ends so that they come out in
// source order: the attribute-level checks fire before the keys they contain.
type finding struct {
	pos       int
	node      *ast.Node
	textRange core.TextRange
	isRange   bool
}

var NoInlineStyleRule = rule.Rule{
	Name: "no-inline-style",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		var found []finding
		report := func(node *ast.Node) {
			found = append(found, finding{pos: utils.TrimNodeTextRange(ctx.SourceFile, node).Pos(), node: node})
		}
		reportRange := func(textRange core.TextRange) {
			found = append(found, finding{pos: textRange.Pos(), textRange: textRange, isRange: true})
		}
		// A key is checked where the object literal sits under a style attribute.
		checkKey := func(property *ast.Node) {
			if !isInStyleAttribute(property) {
				return
			}
			if isBadKey(property) {
				report(property)
			}
		}
		checkAttribute := func(attribute *ast.Node) {
			checkStyleAttribute(attribute, report, reportRange, ctx.SourceFile)
		}
		return rule.RuleListeners{
			ast.KindJsxAttribute:                checkAttribute,
			ast.KindPropertyAssignment:          checkKey,
			ast.KindShorthandPropertyAssignment: checkKey,
			ast.KindMethodDeclaration:           checkKey,
			ast.KindGetAccessor:                 checkKey,
			ast.KindSetAccessor:                 checkKey,
			// The end-of-file token comes last in the walk, after every statement.
			ast.KindEndOfFile: func(_ *ast.Node) {
				slices.SortStableFunc(found, func(a, b finding) int { return a.pos - b.pos })
				for _, f := range found {
					msg := rule.RuleMessage{Id: "inlineStyle", Description: message}
					if f.isRange {
						ctx.ReportRange(f.textRange, msg)
					} else {
						ctx.ReportNode(f.node, msg)
					}
				}
			},
		}
	},
}

// isStyleAttribute reports whether a JSX attribute is a plain `style`.
func isStyleAttribute(attribute *ast.Node) bool {
	name := attribute.AsJsxAttribute().Name()
	return name != nil && name.Kind == ast.KindIdentifier && name.AsIdentifier().Text == "style"
}

// checkStyleAttribute reports the value of a style attribute: a string, an
// expression that is not an object or a choice, and the non-object branches of
// a ternary or a logical expression.
func checkStyleAttribute(attribute *ast.Node, report func(*ast.Node), reportRange func(core.TextRange), file *ast.SourceFile) {
	if !isStyleAttribute(attribute) {
		return
	}
	initializer := attribute.AsJsxAttribute().Initializer
	if initializer == nil {
		return
	}
	if initializer.Kind == ast.KindStringLiteral {
		report(attribute)
		return
	}
	if initializer.Kind != ast.KindJsxExpression {
		return
	}
	expression := initializer.AsJsxExpression().Expression
	if expression == nil {
		// `style={}`: an empty expression, reported where the `{` is.
		start := utils.TrimNodeTextRange(file, initializer).Pos() + 1
		reportRange(core.NewTextRange(start, start))
		return
	}
	value := estree_shape.Unparen(expression)
	switch {
	case value.Kind == ast.KindObjectLiteralExpression:
	case value.Kind == ast.KindConditionalExpression:
		conditional := value.AsConditionalExpression()
		reportBadBranch(conditional.WhenTrue, report)
		reportBadBranch(conditional.WhenFalse, report)
	case estree_shape.IsLogical(value):
		reportBadBranch(value.AsBinaryExpression().Right, report)
	default:
		report(value)
	}
}

// reportBadBranch reports a ternary or logical branch that is not an object
// and not `undefined`. An optional chain or an import() call is not a
// MemberExpression or CallExpression in ESTree, so it is allowed.
func reportBadBranch(branch *ast.Node, report func(*ast.Node)) {
	value := estree_shape.Unparen(branch)
	if isNonObjectBranch(value) {
		report(value)
	}
}

func isNonObjectBranch(value *ast.Node) bool {
	switch value.Kind {
	case ast.KindIdentifier:
		return value.AsIdentifier().Text != "undefined"
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		return !estree_shape.IsOptionalChainLink(value)
	case ast.KindCallExpression:
		if estree_shape.IsOptionalChainLink(value) {
			return false
		}
		return value.AsCallExpression().Expression.Kind != ast.KindImportKeyword
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral,
		ast.KindRegularExpressionLiteral, ast.KindNullKeyword, ast.KindTrueKeyword, ast.KindFalseKeyword,
		ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression:
		return true
	}
	return false
}

// isInStyleAttribute reports whether a node has a style attribute above it.
// ESTree's `JSXAttribute[...] ObjectExpression` is a descendant match.
func isInStyleAttribute(node *ast.Node) bool {
	object := node.Parent
	if object == nil || object.Kind != ast.KindObjectLiteralExpression {
		return false
	}
	for ancestor := object.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if ancestor.Kind == ast.KindJsxAttribute && isStyleAttribute(ancestor) {
			return true
		}
	}
	return false
}

// isBadKey reports whether an object property's key breaks the rule: a plain
// key that is not a `--*` custom property, or a computed key that is not a
// template spelled `--…`.
func isBadKey(property *ast.Node) bool {
	name := property.Name()
	if name == nil {
		return false
	}
	switch name.Kind {
	case ast.KindComputedPropertyName:
		key := estree_shape.Unparen(name.AsComputedPropertyName().Expression)
		if key.Kind == ast.KindTemplateExpression {
			return !strings.HasPrefix(key.AsTemplateExpression().Head.AsTemplateHead().RawText, customPropertyPrefix)
		}
		if key.Kind == ast.KindNoSubstitutionTemplateLiteral {
			return !strings.HasPrefix(key.AsNoSubstitutionTemplateLiteral().RawText, customPropertyPrefix)
		}
		return true
	case ast.KindIdentifier:
		return true
	case ast.KindStringLiteral:
		return !strings.HasPrefix(name.AsStringLiteral().Text, customPropertyPrefix)
	case ast.KindNumericLiteral, ast.KindBigIntLiteral:
		return true
	}
	return false
}
