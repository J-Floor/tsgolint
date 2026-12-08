// Helpers shared by the Go ports of eslint-plugin-solid's rules (MIT,
// Copyright (c) 2021 Josh Wilson). They answer ESTree questions about the
// typescript-go tree: parentheses are skipped where ESTree has none, and the
// JSX and function kinds are the ones the ESTree node types map to.
package solid_shared

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Unparen skips ParenthesizedExpression, which ESTree does not have.
func Unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// EsParent is the parent as ESTree sees it: parentheses are skipped.
func EsParent(node *ast.Node) *ast.Node {
	parent := node.Parent
	for parent != nil && parent.Kind == ast.KindParenthesizedExpression {
		parent = parent.Parent
	}
	return parent
}

// Range is the node's text range without leading trivia.
func Range(file *ast.SourceFile, node *ast.Node) core.TextRange {
	return utils.TrimNodeTextRange(file, node)
}

// Text is the node's source text.
func Text(file *ast.SourceFile, node *ast.Node) string {
	r := Range(file, node)
	return file.Text()[r.Pos():r.End()]
}

// IsJsxElement: the three ESTree JSXElement and JSXFragment shapes.
func IsJsxElement(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindJsxElement ||
		node.Kind == ast.KindJsxSelfClosingElement || node.Kind == ast.KindJsxFragment)
}

// IsFunctionLike: the nodes ESTree calls FunctionExpression, FunctionDeclaration
// or ArrowFunctionExpression, methods and accessors included.
func IsFunctionLike(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

// FunctionName is getFunctionName from eslint-plugin-solid's utils: the name
// of a named function, or of the variable a function is assigned to.
func FunctionName(fn *ast.Node) (string, bool) {
	if fn.Kind == ast.KindFunctionDeclaration || fn.Kind == ast.KindFunctionExpression {
		if name := fn.Name(); name != nil {
			return name.AsIdentifier().Text, true
		}
	}
	parent := EsParent(fn)
	if parent != nil && parent.Kind == ast.KindVariableDeclaration {
		if name := parent.Name(); name != nil && name.Kind == ast.KindIdentifier {
			return name.AsIdentifier().Text, true
		}
	}
	return "", false
}

// Edit replaces the source between Start and End with Text.
type Edit struct {
	Start int
	End   int
	Text  string
}

// MergeEdits merges edits into one fix over the span they cover, as ESLint
// merges the fixes of one report. Edits must not overlap.
func MergeEdits(file *ast.SourceFile, edits []Edit) rule.RuleFix {
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].Start != edits[j].Start {
			return edits[i].Start < edits[j].Start
		}
		return edits[i].End < edits[j].End
	})
	start, end := edits[0].Start, edits[0].End
	for _, edit := range edits {
		if edit.End > end {
			end = edit.End
		}
	}
	text := file.Text()
	var builder strings.Builder
	cursor := start
	for _, edit := range edits {
		builder.WriteString(text[cursor:edit.Start])
		builder.WriteString(edit.Text)
		cursor = edit.End
	}
	builder.WriteString(text[cursor:end])
	return rule.RuleFix{Text: builder.String(), Range: core.NewTextRange(start, end)}
}

// StaticString is getStringIfConstant from eslint-utils for the forms these
// rules meet: string, number, boolean and null literals, template literals
// whose substitutions are constant too, and `+` of constants, which adds two
// numbers or concatenates when either side is a string. A type assertion,
// `satisfies` or a non-null `!` is transparent, as getStaticValue sees through
// it. A string literal written as a JSX attribute value has its character
// references decoded, as typescript-estree decodes it. Any other expression is
// not constant.
func StaticString(node *ast.Node) (string, bool) {
	node = skipStaticWrappers(node)
	if node == nil {
		return "", false
	}
	switch node.Kind {
	case ast.KindStringLiteral:
		if node.Parent != nil && node.Parent.Kind == ast.KindJsxAttribute {
			return unescapeAttribute(node.Text()), true
		}
		return node.Text(), true
	case ast.KindNumericLiteral:
		return formatNumber(node.Text()), true
	case ast.KindNoSubstitutionTemplateLiteral:
		return node.Text(), true
	case ast.KindTrueKeyword:
		return "true", true
	case ast.KindFalseKeyword:
		return "false", true
	case ast.KindNullKeyword:
		return "null", true
	case ast.KindTemplateExpression:
		template := node.AsTemplateExpression()
		var builder strings.Builder
		builder.WriteString(template.Head.Text())
		for _, span := range template.TemplateSpans.Nodes {
			value, ok := StaticString(span.AsTemplateSpan().Expression)
			if !ok {
				return "", false
			}
			builder.WriteString(value)
			builder.WriteString(span.AsTemplateSpan().Literal.Text())
		}
		return builder.String(), true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		if binary.OperatorToken.Kind != ast.KindPlusToken {
			return "", false
		}
		left, leftOk := StaticString(binary.Left)
		right, rightOk := StaticString(binary.Right)
		if !leftOk || !rightOk {
			return "", false
		}
		if isStringish(binary.Left) || isStringish(binary.Right) {
			return left + right, true
		}
		if !isNumeric(binary.Left) || !isNumeric(binary.Right) {
			return "", false
		}
		a, errA := strconv.ParseFloat(left, 64)
		b, errB := strconv.ParseFloat(right, 64)
		if errA != nil || errB != nil {
			return "", false
		}
		return strconv.FormatFloat(a+b, 'f', -1, 64), true
	}
	return "", false
}

// skipStaticWrappers removes parentheses, type assertions, `satisfies` and non-null `!`.
func skipStaticWrappers(node *ast.Node) *ast.Node {
	for node != nil {
		switch node.Kind {
		case ast.KindParenthesizedExpression:
			node = node.AsParenthesizedExpression().Expression
		case ast.KindAsExpression:
			node = node.AsAsExpression().Expression
		case ast.KindSatisfiesExpression:
			node = node.AsSatisfiesExpression().Expression
		case ast.KindNonNullExpression:
			node = node.AsNonNullExpression().Expression
		default:
			return node
		}
	}
	return nil
}

// formatNumber is String(n) for a numeric literal's text, or the text as it is when it does not parse.
func formatNumber(text string) string {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return text
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// isNumeric: a node whose constant value is a number, so `+` adds it.
func isNumeric(node *ast.Node) bool {
	node = skipStaticWrappers(node)
	switch node.Kind {
	case ast.KindNumericLiteral:
		return true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		return binary.OperatorToken.Kind == ast.KindPlusToken && isNumeric(binary.Left) && isNumeric(binary.Right)
	}
	return false
}

// isStringish: a node whose constant value is a string, so `+` concatenates.
func isStringish(node *ast.Node) bool {
	node = skipStaticWrappers(node)
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression:
		return true
	case ast.KindBinaryExpression:
		return isStringish(node.AsBinaryExpression().Left) || isStringish(node.AsBinaryExpression().Right)
	}
	return false
}

var characterReference = regexp.MustCompile(`&(?:#\d+|#x[\da-fA-F]+|[0-9a-zA-Z]+);`)

// unescapeAttribute decodes the character references typescript-estree decodes
// in JSX string attributes: numeric ones, and the named ones it knows. Anything
// else is left as it is.
func unescapeAttribute(text string) string {
	return characterReference.ReplaceAllStringFunc(text, func(reference string) string {
		item := reference[1 : len(reference)-1]
		if item[0] == '#' {
			digits, base := item[1:], 10
			if item[1] == 'x' {
				digits, base = item[2:], 16
			}
			codePoint, err := strconv.ParseUint(digits, base, 64)
			if err != nil || codePoint > 0x10FFFF {
				return reference
			}
			return string(rune(codePoint))
		}
		if value, ok := xhtmlEntities[item]; ok {
			return value
		}
		return reference
	})
}

// Walk calls visit on root and on every node under it, in source order.
func Walk(root *ast.Node, visit func(*ast.Node)) {
	visit(root)
	root.ForEachChild(func(child *ast.Node) bool {
		Walk(child, visit)
		return false
	})
}
