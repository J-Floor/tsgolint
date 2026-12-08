// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/S1101/accessible-name.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1101/javascript
//
// DIVERGENCES:
//   - `string | null | undefined` results become (value, ok) pairs, or the three-state
//     nameStep for resolveNameStep (undefined / null / a string).
//   - JSX nodes are typescript-go nodes: JSXElement is a JsxElement or a
//     JsxSelfClosingElement (jsx.IsJsxElement), `element.children` is jsx.Children,
//     `JSXText.value` is jsx.JsxTextValue (entity decoded), a JSXSpreadChild is a
//     JsxExpression with a `...` token.
//   - A string literal that is the whole value of a JSX attribute has its HTML entities
//     decoded, as ESTree does (jsx.UnescapeStringLiteralText).
//   - JavaScript `\s` and `trim()` are reproduced with the ECMAScript WhiteSpace and
//     LineTerminator set (isJSSpace). `toLowerCase()` is jsToLower: strings.ToLower plus the
//     JS special cases U+0130 -> "i" + U+0307 and the final sigma rule (cased-letter test
//     approximated with unicode.IsUpper/IsLower/IsTitle, case-ignorable with Mn/Me/Cf/Lm/Sk
//     and a few punctuation marks). Letters added by a Unicode version newer than Go's
//     tables (e.g. U+1C89, U+A7CB, U+10D50..) are not lower-cased as V8 does.

package links_identical_texts_different_targets

import (
	"strings"
	"unicode"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/jsx"
)

const ariaLabelledby = "aria-labelledby"
const ariaLabel = "aria-label"

// Namespaces an aria-labelledby-derived key so it can never collide with a text/aria-label name.
const labelledbyKeyPrefix = " labelledby:"

// stringLiteralValue is the `value` of an ESTree string Literal: the whole value of a JSX
// attribute has its HTML entities decoded.
func stringLiteralValue(node *ast.Node) string {
	if node.Parent != nil && node.Parent.Kind == ast.KindJsxAttribute {
		return jsx.UnescapeStringLiteralText(node.Text())
	}
	return node.Text()
}

// Only a string literal or an expression-free template literal is accepted; anything else is treated as dynamic.
func getStaticHref(value jsx.AttributeValue) (string, bool) {
	switch value.Kind {
	case jsx.AttributeValueLiteral:
		if value.Node.Kind == ast.KindStringLiteral {
			return stringLiteralValue(value.Node), true
		}
		return "", false
	case jsx.AttributeValueExpression:
		expression := value.Node
		if expression == nil {
			return "", false
		}
		if expression.Kind == ast.KindStringLiteral {
			return expression.Text(), true
		}
		if sonar.IsTemplateLiteral(expression) {
			return sonar.CookTemplateLiteral(expression)
		}
	}
	return "", false
}

// Accessible name precedence per accname: aria-labelledby > aria-label > text content > title.
// Drifts from sonar-html's S1101, which has no title fallback and uses raw text content (ignoring
// nested alt, aria-label and aria-hidden).
func computeAccessibleName(element *ast.Node, attributes []*ast.Node, elementType func(node *ast.Node) string) (string, bool) {
	labelledby := resolveNameStep(attributes, ariaLabelledby, normalizeIdRefList)
	if labelledby.kind != stepUndefined {
		// Best effort: compares the referenced id(s) directly rather than resolving them to a name.
		if labelledby.kind == stepNull {
			return "", false
		}
		return labelledbyKeyPrefix + labelledby.value, true
	}

	ariaLabelStep := resolveNameStep(attributes, ariaLabel, normalizeAccessibleName)
	if ariaLabelStep.kind != stepUndefined {
		if ariaLabelStep.kind == stepNull {
			return "", false
		}
		return ariaLabelStep.value, true
	}

	textContent, ok := computeTextContent(jsx.Children(element), elementType)
	if !ok {
		return "", false
	}
	normalizedText := normalizeAccessibleName(textContent)
	if normalizedText != "" {
		return normalizedText, true
	}

	title := resolveNameStep(attributes, "title", normalizeAccessibleName)
	if title.kind == stepString {
		return title.value, true
	}
	return "", false
}

type nameStepKind int

const (
	stepUndefined nameStepKind = iota
	stepNull
	stepString
)

type nameStep struct {
	kind  nameStepKind
	value string
}

// One precedence step: undefined falls through, null means unresolvable, a string is the name.
func resolveNameStep(attributes []*ast.Node, prop string, normalize func(raw string) string) nameStep {
	attribute := jsx.GetProp(attributes, prop)
	if attribute == nil {
		return nameStep{kind: stepUndefined}
	}
	staticValue, ok := jsx.GetStaticText(attribute.Value)
	// An unresolvable value is very likely non-empty at runtime, so exclude rather than guess.
	if !ok {
		return nameStep{kind: stepNull}
	}
	if normalized := normalize(staticValue); normalized != "" {
		return nameStep{kind: stepString, value: normalized}
	}
	return nameStep{kind: stepUndefined}
}

func computeTextContent(children []*ast.Node, elementType func(node *ast.Node) string) (string, bool) {
	text := ""
	for _, child := range children {
		contribution, ok := computeChildContribution(child, elementType)
		if !ok {
			return "", false
		}
		text += contribution
	}
	return text, true
}

func computeChildContribution(child *ast.Node, elementType func(node *ast.Node) string) (string, bool) {
	switch {
	case child.Kind == ast.KindJsxText:
		return jsx.JsxTextValue(child), true
	case jsx.IsJsxExpressionContainer(child):
		return computeExpressionContainerContribution(child.Expression())
	case jsx.IsJsxElement(child):
		return computeElementChildContribution(child, elementType)
	case child.Kind == ast.KindJsxFragment:
		return computeTextContent(jsx.Children(child), elementType)
	}
	// JSXSpreadChild and anything else: not statically resolvable.
	return "", false
}

func computeExpressionContainerContribution(expression *ast.Node) (string, bool) {
	// `expression` is nil for a JSXEmptyExpression.
	if expression == nil {
		return "", true
	}
	expression = sonar.Unparen(expression)
	if sonar.IsIdentifier(expression, "undefined") {
		return "", true
	}
	return sonar.GetStaticExpressionValue(expression)
}

// A nested element's own name: aria-labelledby (unresolvable) > aria-label > <img alt> > its text.
func computeElementChildContribution(child *ast.Node, elementType func(node *ast.Node) string) (string, bool) {
	opening := jsx.OpeningElement(child)
	attributes := jsx.Attributes(opening)

	hiddenState := ariaHiddenState(attributes)
	if hiddenState == ariaHiddenUnknown {
		return "", false
	}
	if hiddenState == ariaHiddenHidden {
		return "", true
	}

	// Named by an element we never resolve, so this contribution is unresolvable - unless the id
	// list itself resolves to empty, which names nothing and falls through like the anchor's own.
	if resolveNameStep(attributes, ariaLabelledby, normalizeIdRefList).kind != stepUndefined {
		return "", false
	}

	// A nested element's own aria-label overrides its content, e.g. a nested `<svg aria-label>`.
	ownAriaLabel := resolveNameStep(attributes, ariaLabel, func(value string) string { return value })
	if ownAriaLabel.kind == stepNull {
		return "", false
	}
	if ownAriaLabel.kind == stepString {
		return ownAriaLabel.value, true
	}

	if strings.ToLower(elementType(opening)) == "img" {
		altAttribute := jsx.GetProp(attributes, "alt")
		if altAttribute == nil {
			return "", true
		}
		return jsx.GetStaticText(altAttribute.Value)
	}

	return computeTextContent(jsx.Children(child), elementType)
}

type ariaHiddenStateValue int

const (
	ariaHiddenHidden ariaHiddenStateValue = iota
	ariaHiddenVisible
	ariaHiddenUnknown
)

func ariaHiddenState(attributes []*ast.Node) ariaHiddenStateValue {
	attribute := jsx.GetProp(attributes, "aria-hidden")
	if attribute == nil {
		return ariaHiddenVisible
	}
	literal := jsx.GetLiteralPropValue(attribute)
	if literal.Type == jsx.ValueBool {
		if literal.Bool {
			return ariaHiddenHidden
		}
		return ariaHiddenVisible
	}
	return ariaHiddenUnknown
}

// isJSSpace is the ECMAScript WhiteSpace or LineTerminator set (what `\s` and `trim()` use).
func isJSSpace(c rune) bool {
	switch c {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return c >= 0x2000 && c <= 0x200A
}

// collapseSpaces is `value.replace(/\s+/g, ' ').trim()`.
func collapseSpaces(value string) string {
	var b strings.Builder
	pendingSpace := false
	for _, c := range value {
		if isJSSpace(c) {
			pendingSpace = b.Len() > 0
			continue
		}
		if pendingSpace {
			b.WriteByte(' ')
			pendingSpace = false
		}
		b.WriteRune(c)
	}
	return b.String()
}

func normalizeAccessibleName(value string) string {
	return jsToLower(collapseSpaces(value))
}

// Unlike normalizeAccessibleName, this doesn't case-fold: IDREFs (WAI-ARIA/HTML) are case-sensitive.
func normalizeIdRefList(value string) string {
	return collapseSpaces(value)
}

func isCased(c rune) bool { return unicode.IsUpper(c) || unicode.IsLower(c) || unicode.IsTitle(c) }

func isCaseIgnorable(c rune) bool {
	switch c {
	case '\'', '.', ':', '^', '`', 0xA8, 0xAD, 0xAF, 0xB4, 0xB7, 0xB8, 0x2019:
		return true
	}
	return unicode.In(c, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk)
}

// jsToLower is JavaScript's String.prototype.toLowerCase.
func jsToLower(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, c := range runes {
		switch c {
		case 0x130:
			b.WriteString("i\u0307")
		case 0x3A3:
			before := false
			for j := i - 1; j >= 0; j-- {
				if isCaseIgnorable(runes[j]) {
					continue
				}
				before = isCased(runes[j])
				break
			}
			after := false
			for j := i + 1; j < len(runes); j++ {
				if isCaseIgnorable(runes[j]) {
					continue
				}
				after = isCased(runes[j])
				break
			}
			if before && !after {
				b.WriteRune(0x3C2)
			} else {
				b.WriteRune(0x3C3)
			}
		default:
			b.WriteRune(unicode.ToLower(c))
		}
	}
	return b.String()
}
