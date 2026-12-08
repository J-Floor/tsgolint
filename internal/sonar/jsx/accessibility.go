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
// Go translation of SonarJS rules/helpers/accessibility.ts (master @ 7d097df4).
//
// Ported symbols: HIDING_ATTRIBUTES (HidingAttributes), HiddenState (HiddenState),
// getFirstConcreteRole (GetFirstConcreteRole), isPresentationTable
// (IsPresentationTable), getRole (GetRole), hasAccessibleNameAttribute
// (HasAccessibleNameAttribute), hasAccessibleName (HasAccessibleName), getElementType
// (GetElementType, GetElementTypeWithSettings), getHiddenState (GetHiddenState),
// getOwnHiddenState (GetOwnHiddenState); private: CONCRETE_ROLES, hasTitleChild,
// isNonEmptyStringAttribute, isPotentiallyNonEmptyTemplateLiteralAttribute,
// isAriaHiddenValue, resolveHiddenAttribute, toHiddenState, isDisplayNone.
// Consumers among S1101, S5256, S5257, S5260: HidingAttributes, GetElementType,
// GetHiddenState (S1101); IsPresentationTable, GetElementType, GetHiddenState
// (S5256); IsPresentationTable (S5257); GetElementType (S5260). GetFirstConcreteRole,
// GetRole, HasAccessibleNameAttribute, HasAccessibleName and GetOwnHiddenState have
// no consumer among those four rules.
//
// DIVERGENCES:
//   - A JSXOpeningElement is a KindJsxOpeningElement or KindJsxSelfClosingElement
//     node (see jsx.go); the attribute lists are `Attributes(node)`.
//   - ESLint `context.settings['jsx-a11y']` does not exist in tsgolint. GetElementType
//     is the TS function with no settings (`jsxa11ySettings` undefined: the raw
//     element type); GetElementTypeWithSettings takes the three settings explicitly
//     (A11ySettings; a nil PolymorphicAllowList is an absent setting, an empty one is
//     the JS `[]`, which is truthy and allows nothing; a nil Components map is an
//     absent setting).
//   - The `context` parameter of getHiddenState / getOwnHiddenState / getElementType
//     is `ctx rule.RuleContext` (CONTRACT.md section 1).
//   - getHiddenState walks the ESTree ancestors of the opening element, which start
//     with its own JSXElement: for a self-closing element that is the opening node
//     itself, for KindJsxOpeningElement its parent. JSXElement ancestors are
//     KindJsxElement or KindJsxSelfClosingElement nodes.
//   - `getValueOfExpression(context, x, 'Literal')` is
//     sonar.GetValueOfExpression(ctx, x, sonar.IsLiteral, false); the literal's
//     `.value` is Value (jsx_ast_utils.go): a bigint is a number there.
//   - String.prototype.trim is strings.TrimFunc with utils.IsStrWhiteSpace;
//     toLowerCase is strings.ToLower (differs only for special-casing characters).
//   - `getProperty(resolvedStyle, 'display', context)` is sonar.GetProperty; its
//     TS null / undefined results are both a nil node here (only truthiness is read).

package jsx

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// HidingAttributes is `HIDING_ATTRIBUTES`: attributes that can hide an element from
// everyone; see GetOwnHiddenState. Read only.
var HidingAttributes = []string{"aria-hidden", "hidden", "style"}

// HiddenState is the TS `HiddenState`.
type HiddenState string

const (
	HiddenStateHidden  HiddenState = "hidden"
	HiddenStateVisible HiddenState = "visible"
	HiddenStateUnknown HiddenState = "unknown"
)

// concreteRoles is `CONCRETE_ROLES`. Read only after initialisation.
var concreteRoles = func() map[string]struct{} {
	roles := make(map[string]struct{})
	for _, role := range ariaRoles {
		if !role.abstract {
			roles[role.name] = struct{}{}
		}
	}
	return roles
}()

func jsTrim(s string) string {
	return strings.TrimFunc(s, utils.IsStrWhiteSpace)
}

// splitWhitespace is JS `s.split(/\s+/)`: a leading or trailing run of whitespace
// yields an empty first or last element, and "" yields [""].
func splitWhitespace(s string) []string {
	var parts []string
	start := 0
	inRun := false
	runStart := 0
	for i, r := range s {
		white := utils.IsStrWhiteSpace(r)
		if white && !inRun {
			inRun = true
			runStart = i
		} else if !white && inRun {
			inRun = false
			parts = append(parts, s[start:runStart])
			start = i
		}
	}
	if inRun {
		parts = append(parts, s[start:runStart])
		start = len(s)
	}
	return append(parts, s[start:])
}

// GetFirstConcreteRole is `getFirstConcreteRole(roleValue)`: the first recognized,
// non-abstract role in an ordered fallback list; ok=false is TS undefined.
func GetFirstConcreteRole(roleValue string) (string, bool) {
	for _, name := range splitWhitespace(jsTrim(strings.ToLower(roleValue))) {
		if _, ok := concreteRoles[name]; ok {
			return name, true
		}
	}
	return "", false
}

// IsPresentationTable is `isPresentationTable(context, node)` for a JSXOpeningElement.
func IsPresentationTable(ctx rule.RuleContext, node *ast.Node) bool {
	disallowedValues := []string{"presentation", "none"}
	elementType := GetElementType(ctx)(node)
	if strings.ToLower(elementType) != "table" {
		return false
	}
	role := GetProp(Attributes(node), "role")
	if role == nil {
		return false
	}
	roleValue := GetLiteralPropValue(role).String()
	return slices.Contains(disallowedValues, strings.ToLower(roleValue))
}

// GetRole is `getRole(node)` for a JSXOpeningElement: the lower-cased literal `role`;
// ok=false is TS undefined.
func GetRole(node *ast.Node) (string, bool) {
	roleProp := GetProp(Attributes(node), "role")
	if roleProp == nil {
		return "", false
	}
	roleValue := GetLiteralPropValue(roleProp)
	if !roleValue.IsString() {
		return "", false
	}
	return strings.ToLower(roleValue.Str), true
}

// HasAccessibleNameAttribute is `hasAccessibleNameAttribute(attributes, name)`:
// whether an accessible-name attribute has a statically non-empty or dynamic value.
func HasAccessibleNameAttribute(attributes []*ast.Node, name string) bool {
	attribute := GetProp(attributes, name)
	if attribute == nil {
		return false
	}
	if isNonEmptyStringAttribute(attribute.Value) || isPotentiallyNonEmptyTemplateLiteralAttribute(attribute.Value) {
		return true
	}
	// Dynamic expressions are unknown statically, but nullish values should not suppress.
	if GetLiteralPropValue(attribute).Type != ValueNull {
		return false
	}
	v := GetPropValue(attribute)
	return v.Type != ValueNull && v.Type != ValueUndefined
}

func isNonEmptyStringAttribute(value AttributeValue) bool {
	switch value.Kind {
	case AttributeValueLiteral:
		v := literalValue(value.Node)
		return v.IsString() && jsTrim(v.Str) != ""
	case AttributeValueExpression:
		if value.Node != nil && sonar.IsLiteral(value.Node) {
			v := literalValue(value.Node)
			return v.IsString() && jsTrim(v.Str) != ""
		}
	}
	return false
}

func isPotentiallyNonEmptyTemplateLiteralAttribute(value AttributeValue) bool {
	if value.Kind != AttributeValueExpression || !sonar.IsTemplateLiteral(value.Node) {
		return false
	}
	if value.Node.Kind == ast.KindTemplateExpression {
		return true // expressions.length > 0
	}
	// quasi.value.cooked is null for an invalid escape: `null?.trim() !== ''`.
	cooked, ok := sonar.CookTemplateLiteral(value.Node)
	return !ok || jsTrim(cooked) != ""
}

// hasTitleChild checks whether an element has a direct-child <title> element with
// non-empty content. Independent of whitespace and of the title's position among its
// siblings. Not specific to SVG: the caller decides which elements this check applies to.
func hasTitleChild(node *ast.Node) bool {
	parent := ElementOf(node)
	if !IsJsxElement(parent) {
		return false
	}
	return slices.ContainsFunc(Children(parent), func(child *ast.Node) bool {
		return IsJsxElementNamed(child, "title") && slices.ContainsFunc(Children(child), func(c *ast.Node) bool {
			switch {
			case c.Kind == ast.KindJsxText:
				return jsTrim(JsxTextValue(c)) != ""
			case IsJsxExpressionContainer(c):
				expression := sonar.Unparen(c.Expression())
				return expression != nil &&
					!(sonar.IsLiteral(expression) && !literalValue(expression).Truthy()) &&
					!sonar.IsIdentifier(expression, "undefined")
			}
			return false
		})
	})
}

// HasAccessibleName is `hasAccessibleName(node)` for a JSXOpeningElement: whether it
// has an accessible name via aria-labelledby, aria-label, or a direct-child <title>
// element (in that precedence order). Id references in aria-labelledby are not
// resolved to their target's text, treated purely as a presence check like aria-label.
func HasAccessibleName(node *ast.Node) bool {
	attributes := Attributes(node)
	return HasAccessibleNameAttribute(attributes, "aria-labelledby") ||
		HasAccessibleNameAttribute(attributes, "aria-label") ||
		hasTitleChild(node)
}

// A11ySettings is the `jsx-a11y` entry of ESLint's `settings` that getElementType reads.
type A11ySettings struct {
	// PolymorphicPropName is `polymorphicPropName` ("" when absent).
	PolymorphicPropName string
	// PolymorphicAllowList is `polymorphicAllowList` (nil when absent).
	PolymorphicAllowList []string
	// Components is `components` (nil when absent).
	Components map[string]string
}

// GetElementType is `getElementType(context)` with no `jsx-a11y` settings, which is
// the only configuration tsgolint has: the returned function gives the element type of
// a JSXOpeningElement as written.
func GetElementType(ctx rule.RuleContext) func(node *ast.Node) string {
	return GetElementTypeWithSettings(ctx, A11ySettings{})
}

// GetElementTypeWithSettings is `getElementType(context)` with explicit `jsx-a11y`
// settings.
func GetElementTypeWithSettings(_ rule.RuleContext, settings A11ySettings) func(node *ast.Node) string {
	return func(node *ast.Node) string {
		var prop *Attribute
		if settings.PolymorphicPropName != "" {
			prop = GetProp(Attributes(node), settings.PolymorphicPropName)
		}
		polymorphicProp := undefinedValue
		if prop != nil {
			polymorphicProp = GetLiteralPropValue(prop)
		}

		rawType := ElementType(node)
		if polymorphicProp.Truthy() &&
			(settings.PolymorphicAllowList == nil || slices.Contains(settings.PolymorphicAllowList, rawType)) {
			rawType = polymorphicProp.String()
		}

		if settings.Components == nil {
			return rawType
		}
		if mapped, ok := settings.Components[rawType]; ok {
			return mapped
		}
		return rawType
	}
}

// GetHiddenState is `getHiddenState(node, context)` for a JSXOpeningElement: whether
// the element or an ancestor is hidden via `aria-hidden`, `hidden`, or `display: none`.
// HiddenStateUnknown when none is known to hide it but some value can't be resolved;
// callers decide how to treat it.
func GetHiddenState(node *ast.Node, ctx rule.RuleContext) HiddenState {
	state := HiddenStateVisible
	// The ESTree ancestors of an opening element start with its own JSXElement.
	var chain []*ast.Node
	if node.Kind == ast.KindJsxSelfClosingElement {
		chain = append(chain, node)
	}
	chain = append(chain, sonar.AncestorsChain(node)...)
	for _, ancestor := range chain {
		if !IsJsxElement(ancestor) {
			continue
		}
		ownState := GetOwnHiddenState(Attributes(OpeningElement(ancestor)), ctx)
		if ownState == HiddenStateHidden {
			return HiddenStateHidden
		}
		if ownState == HiddenStateUnknown {
			state = HiddenStateUnknown
		}
	}
	return state
}

// GetOwnHiddenState is `getOwnHiddenState(attributes, context)`: like GetHiddenState,
// but for the element's own attributes only. An unresolvable `aria-hidden` or `hidden`
// gives HiddenStateUnknown; an unresolvable `style` never hides.
func GetOwnHiddenState(attributes []*ast.Node, ctx rule.RuleContext) HiddenState {
	states := []HiddenState{
		resolveHiddenAttribute(attributes, "aria-hidden", ctx, isAriaHiddenValue),
		// React renders boolean attributes for any truthy value, e.g. `hidden="false"` still hides.
		resolveHiddenAttribute(attributes, "hidden", ctx, Value.Truthy),
		toHiddenState(isDisplayNone(attributes, ctx)),
	}
	if slices.Contains(states, HiddenStateHidden) {
		return HiddenStateHidden
	}
	if slices.Contains(states, HiddenStateUnknown) {
		return HiddenStateUnknown
	}
	return HiddenStateVisible
}

func isAriaHiddenValue(value Value) bool {
	return strings.ToLower(jsTrim(value.String())) == "true"
}

// resolveHiddenAttribute is HiddenStateVisible when the attribute is absent,
// HiddenStateUnknown when its value can't be resolved.
func resolveHiddenAttribute(attributes []*ast.Node, name string, ctx rule.RuleContext, isHidden func(Value) bool) HiddenState {
	attribute := GetProp(attributes, name)
	if attribute == nil {
		return HiddenStateVisible
	}
	value := attribute.Value
	switch value.Kind {
	case AttributeValueNull:
		return toHiddenState(isHidden(boolValue(true)))
	case AttributeValueLiteral:
		return toHiddenState(isHidden(literalValue(value.Node)))
	case AttributeValueExpression:
		literal := sonar.GetValueOfExpression(ctx, value.Node, sonar.IsLiteral, false)
		if literal != nil {
			return toHiddenState(isHidden(literalValue(literal)))
		}
	}
	return HiddenStateUnknown
}

func toHiddenState(hidden bool) HiddenState {
	if hidden {
		return HiddenStateHidden
	}
	return HiddenStateVisible
}

func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

func isDisplayNone(attributes []*ast.Node, ctx rule.RuleContext) bool {
	style := GetProp(attributes, "style")
	// String styles are invalid in React, so only object styles are resolved.
	if style == nil || style.Value.Kind != AttributeValueExpression {
		return false
	}
	resolvedStyle := sonar.GetValueOfExpression(ctx, style.Value.Node, isObjectExpression, false)
	if resolvedStyle == nil {
		return false
	}
	displayProperty, _ := sonar.GetProperty(ctx, resolvedStyle, "display")
	if displayProperty == nil {
		return false
	}
	displayValue := sonar.GetValueOfExpression(ctx, sonar.PropertyValue(displayProperty), sonar.IsLiteral, false)
	return displayValue != nil && displayValue.Kind == ast.KindStringLiteral &&
		strings.ToLower(jsTrim(displayValue.Text())) == "none"
}
