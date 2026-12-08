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
// Go translation of the functions of npm `jsx-ast-utils-x` 0.1.0 that SonarJS reads
// (via rules/helpers/accessibility.ts, jsx.ts and table.ts; master @ 7d097df4):
// `getProp`, `getPropValue`, `getLiteralPropValue`, `elementType`, `propName`, and
// the value extractors they call (src/values/**).
//
// Source: https://github.com/eslint-community/jsx-ast-utils-x (npm package
// repository field: github.com/eslinter/jsx-ast-utils-x, which redirects there), tag
// v0.1.0 (commit e43e103a31138d7e6c0dcdcdca1ad1e85dfc0057); SonarJS pins 0.1.0 in
// package.json and package-lock.json at 7d097df4. Files: src/elementType.js,
// src/getProp.js, src/getPropValue.js, src/propName.js, src/values/index.js,
// src/values/Literal.js, JSXElement.js, JSXFragment.js, JSXText.js and
// src/values/expressions/*.js. jsx-ast-utils-x is distributed under the MIT License:
//
//	The MIT License (MIT)
//
//	Copyright (c) 2025-present eslinter
//	Copyright (c) 2016-2024 Ethan Cohen
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy of
//	this software and associated documentation files (the "Software"), to deal in
//	the Software without restriction, including without limitation the rights to
//	use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of
//	the Software, and to permit persons to whom the Software is furnished to do so,
//	subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS
//	FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR
//	COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER
//	IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
//	CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
//
// Ported symbols: GetProp (getProp), ElementType (elementType), PropName (propName),
// GetLiteralPropValue (getLiteralPropValue), GetPropValue (getPropValue), the Value
// type (a JavaScript value) and every extractor the two value functions reach.
// Not ported: hasProp/hasAnyProp/hasEveryProp, eventHandlers/eventHandlersByType (no
// SonarJS helper reads them) and the `ignoreCase: false` option of getProp (no
// caller passes options).
//
// DIVERGENCES:
//   - ESTree nodes are typescript-go nodes. A JSX attribute list is the node list of
//     the JsxAttributes node (`Attributes(opening)`). getProp returns an *Attribute
//     rather than a node: a property found inside an inline-object spread
//     (`{...{id: "x"}}`) has no JSXAttribute node, so the synthetic attribute that
//     jsx-ast-utils builds is represented by Attribute{Node: the property, Value}.
//     The synthetic Literal value of such an attribute is not entity-decoded.
//   - JS values are modelled by Value (undefined, null, boolean, number, string,
//     array, object, function). Functions and regular expressions are opaque
//     objects: a function stringifies as "function" (JS prints its source), a
//     bigint is a number (exact up to 2^53), and an object keeps its own keys only
//     (for the `in` operator of BinaryExpression).
//   - Value.String is JS `String(value)`; the JS `Array.prototype.join` of the
//     extractors (null and undefined become the empty string) is done where the TS
//     joins.
//   - String.prototype.toUpperCase/toLowerCase (getProp's case-insensitive name
//     match, the Literal extractor's 'true'/'false') use Go's rune-wise mappings,
//     which differ from JS only for special-casing characters (e.g. U+00DF).
//   - Babel/Flow-only node types of the extractor tables (BindExpression,
//     TypeCastExpression, OptionalCallExpression, OptionalMemberExpression) cannot
//     come out of typescript-estree and are not ported; an unknown node type gives
//     null, as in the JS (which also logs to console.error; Go logs nothing).
//   - `instanceof` with a right-hand side that is an arrow function (what the JS
//     extractor builds for every function expression) throws a TypeError in JS and
//     crashes the rule; Go yields false. `in` against an object knows own keys
//     only (JS also finds Object.prototype members).
//   - JSXSpreadChild inside an element value (`b={<a>{...x}</a>}`) crashes the JS
//     extractor (TYPES[type] is undefined); Go yields undefined for it.
//   - typescript-estree wraps the maximal optional chain in a ChainExpression and
//     drops parentheses; both are reproduced from the typescript-go tree
//     (enode.chain, sonar.Unparen).
//   - TSNonNullExpression's `extra.parenthesized` branches are dead with
//     typescript-estree (it never sets `extra`) and are not ported.

package jsx

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// ---------------------------------------------------------------------------
// JavaScript values
// ---------------------------------------------------------------------------

// ValueType is the JS type of a Value.
type ValueType int

const (
	ValueUndefined ValueType = iota
	ValueNull
	ValueBool
	ValueNumber
	ValueString
	ValueArray
	ValueObject
	ValueFunction
)

// Value is a JavaScript value as the jsx-ast-utils extractors produce it.
type Value struct {
	Type   ValueType
	Bool   bool
	Number float64
	Str    string  // the string for ValueString; the String() form of an opaque ValueObject/ValueFunction (empty: default)
	Items  []Value // ValueArray
	Keys   []string
	name   string // builtin function name (`Array`, `Object`, ...)
}

var (
	undefinedValue = Value{Type: ValueUndefined}
	nullValue      = Value{Type: ValueNull}
)

func boolValue(b bool) Value         { return Value{Type: ValueBool, Bool: b} }
func numberValue(f float64) Value    { return Value{Type: ValueNumber, Number: f} }
func stringValue(s string) Value     { return Value{Type: ValueString, Str: s} }
func arrayValue(items []Value) Value { return Value{Type: ValueArray, Items: items} }

// IsString is JS `typeof value === 'string'`.
func (v Value) IsString() bool { return v.Type == ValueString }

// Truthy is JS `Boolean(value)`.
func (v Value) Truthy() bool {
	switch v.Type {
	case ValueUndefined, ValueNull:
		return false
	case ValueBool:
		return v.Bool
	case ValueNumber:
		return !(v.Number == 0 || math.IsNaN(v.Number))
	case ValueString:
		return v.Str != ""
	}
	return true
}

// String is JS `String(value)`.
func (v Value) String() string {
	switch v.Type {
	case ValueUndefined:
		return "undefined"
	case ValueNull:
		return "null"
	case ValueBool:
		if v.Bool {
			return "true"
		}
		return "false"
	case ValueNumber:
		return jsnum.Number(v.Number).String()
	case ValueString:
		return v.Str
	case ValueArray:
		parts := make([]string, len(v.Items))
		for i, item := range v.Items {
			parts[i] = joinString(item)
		}
		return strings.Join(parts, ",")
	case ValueFunction:
		if v.Str != "" {
			return v.Str
		}
		return "function"
	}
	if v.Str != "" {
		return v.Str
	}
	return "[object Object]"
}

// joinString is what `Array.prototype.join` does with one element.
func joinString(v Value) string {
	if v.Type == ValueUndefined || v.Type == ValueNull {
		return ""
	}
	return v.String()
}

func toNumber(v Value) float64 {
	switch v.Type {
	case ValueUndefined:
		return math.NaN()
	case ValueNull:
		return 0
	case ValueBool:
		if v.Bool {
			return 1
		}
		return 0
	case ValueNumber:
		return v.Number
	}
	return float64(jsnum.FromString(v.String()))
}

func toInt32(f float64) int32 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	f = math.Trunc(f)
	f = math.Mod(f, 4294967296)
	if f < 0 {
		f += 4294967296
	}
	return int32(uint32(f))
}

func isPrimitive(v Value) bool {
	switch v.Type {
	case ValueArray, ValueObject, ValueFunction:
		return false
	}
	return true
}

// toPrimitive is JS ToPrimitive for the values here: an array, object or function
// becomes its String().
func toPrimitive(v Value) Value {
	if isPrimitive(v) {
		return v
	}
	return stringValue(v.String())
}

func strictEquals(a, b Value) bool {
	if a.Type != b.Type {
		return false
	}
	switch a.Type {
	case ValueUndefined, ValueNull:
		return true
	case ValueBool:
		return a.Bool == b.Bool
	case ValueNumber:
		return a.Number == b.Number
	case ValueString:
		return a.Str == b.Str
	}
	// Objects compare by identity; two extracted values are never the same object,
	// except a builtin function with itself.
	return (a.Type == ValueFunction || a.Type == ValueObject) && a.name != "" && a.name == b.name
}

func looseEquals(a, b Value) bool {
	if a.Type == b.Type {
		return strictEquals(a, b)
	}
	if (a.Type == ValueUndefined || a.Type == ValueNull) && (b.Type == ValueUndefined || b.Type == ValueNull) {
		return true
	}
	if a.Type == ValueUndefined || a.Type == ValueNull || b.Type == ValueUndefined || b.Type == ValueNull {
		return false
	}
	if !isPrimitive(a) && !isPrimitive(b) {
		return false
	}
	a, b = toPrimitive(a), toPrimitive(b)
	if a.Type == ValueString && b.Type == ValueString {
		return a.Str == b.Str
	}
	return toNumber(a) == toNumber(b)
}

// lessThan is the abstract relational comparison `a < b`; ok=false means undefined
// (a NaN is involved).
func lessThan(a, b Value) (result bool, ok bool) {
	a, b = toPrimitive(a), toPrimitive(b)
	if a.Type == ValueString && b.Type == ValueString {
		return compareUTF16(a.Str, b.Str) < 0, true
	}
	x, y := toNumber(a), toNumber(b)
	if math.IsNaN(x) || math.IsNaN(y) {
		return false, false
	}
	return x < y, true
}

func compareUTF16(a, b string) int {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	return len(x) - len(y)
}

// ParseInt is JS `Number.parseInt(string)` (no radix): the decimal or `0x` prefix
// integer at the start of the string, NaN when there is none.
func ParseInt(s string) float64 {
	s = strings.TrimLeftFunc(s, utils.IsStrWhiteSpace)
	sign := 1.0
	if s != "" && (s[0] == '+' || s[0] == '-') {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}
	radix := 10
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		radix = 16
		s = s[2:]
	}
	end := 0
	for end < len(s) && digitValue(s[end]) < radix {
		end++
	}
	if end == 0 {
		return math.NaN()
	}
	value := 0.0
	if radix == 10 {
		value, _ = strconv.ParseFloat(s[:end], 64)
	} else {
		for i := 0; i < end; i++ {
			value = value*16 + float64(digitValue(s[i]))
		}
	}
	return sign * value
}

func digitValue(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return 99
}

// ---------------------------------------------------------------------------
// Attributes
// ---------------------------------------------------------------------------

// AttributeValueKind is the ESTree type of JSXAttribute.value.
type AttributeValueKind int

const (
	// AttributeValueNull is `value === null`: `<div hidden />`.
	AttributeValueNull AttributeValueKind = iota
	// AttributeValueLiteral is an ESTree Literal: a string literal, or any literal of
	// a synthetic attribute taken from a spread object.
	AttributeValueLiteral
	// AttributeValueExpression is a JSXExpressionContainer; its Node is the
	// (unparenthesised) expression, nil for JSXEmptyExpression.
	AttributeValueExpression
	// AttributeValueElement is a JSXElement or JSXFragment used as the value.
	AttributeValueElement
)

// AttributeValue is JSXAttribute.value.
type AttributeValue struct {
	Kind AttributeValueKind
	Node *ast.Node
}

// Attribute is a JSXAttribute as jsx-ast-utils' getProp returns it.
type Attribute struct {
	// Node is the JsxAttribute, or, for an attribute found in an inline-object spread,
	// the object literal member it was built from.
	Node  *ast.Node
	Value AttributeValue
}

// PropName is `propName(attribute)` for a JsxAttribute node.
func PropName(attribute *ast.Node) string {
	name := attribute.Name()
	if name.Kind == ast.KindJsxNamespacedName {
		ns := name.AsJsxNamespacedName()
		return ns.Namespace.Text() + ":" + ns.Name().Text()
	}
	return name.Text()
}

func attributeValueOf(initializer *ast.Node) AttributeValue {
	if initializer == nil {
		return AttributeValue{Kind: AttributeValueNull}
	}
	switch initializer.Kind {
	case ast.KindStringLiteral:
		return AttributeValue{Kind: AttributeValueLiteral, Node: initializer}
	case ast.KindJsxExpression:
		return AttributeValue{Kind: AttributeValueExpression, Node: sonar.Unparen(initializer.Expression())}
	}
	return AttributeValue{Kind: AttributeValueElement, Node: initializer}
}

// GetProp is `getProp(props, prop)` with the default `ignoreCase: true`: props is
// the attribute list of an opening element (`Attributes(opening)`). nil is JS
// undefined.
func GetProp(props []*ast.Node, prop string) *Attribute {
	propToFind := strings.ToUpper(prop)
	isKey := propToFind == strings.ToUpper("key")
	for _, attribute := range props {
		if attribute.Kind == ast.KindJsxSpreadAttribute {
			// If the props contain a spread prop, try to find the property in the object expression.
			argument := sonar.Unparen(attribute.Expression())
			if argument.Kind != ast.KindObjectLiteralExpression || isKey { // https://github.com/reactjs/rfcs/pull/107
				continue
			}
			for _, property := range argument.AsObjectLiteralExpression().Properties.Nodes {
				if key := propertyKeyIdentifier(property); key != nil && propToFind == strings.ToUpper(key.Text()) {
					return propertyToAttribute(property)
				}
			}
			continue
		}
		if propToFind == strings.ToUpper(PropName(attribute)) {
			return &Attribute{Node: attribute, Value: attributeValueOf(attribute.AsJsxAttribute().Initializer)}
		}
	}
	return nil
}

// propertyKeyIdentifier is `property.type === 'Property' && property.key.type ===
// 'Identifier'`: the key Identifier of a PropertyAssignment, shorthand property,
// method or accessor, also when computed (`[id]`); nil otherwise.
func propertyKeyIdentifier(property *ast.Node) *ast.Node {
	switch property.Kind {
	case ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment,
		ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
	default:
		return nil
	}
	key := property.Name()
	if key != nil && key.Kind == ast.KindComputedPropertyName {
		key = sonar.Unparen(key.Expression())
	}
	if key != nil && key.Kind == ast.KindIdentifier {
		return key
	}
	return nil
}

// propertyToAttribute is `propertyToJSXAttribute(node)`: a Literal value stays a
// Literal, any other value becomes a JSXExpressionContainer around it.
func propertyToAttribute(property *ast.Node) *Attribute {
	value := sonar.PropertyValue(property)
	if sonar.IsLiteral(value) {
		return &Attribute{Node: property, Value: AttributeValue{Kind: AttributeValueLiteral, Node: value}}
	}
	return &Attribute{Node: property, Value: AttributeValue{Kind: AttributeValueExpression, Node: value}}
}

// ElementType is `elementType(node)` for a JSXOpeningElement (KindJsxOpeningElement
// or KindJsxSelfClosingElement): `div`, `UX.Slider`, `UX:Slider`, `this.Component`.
func ElementType(node *ast.Node) string {
	return tagNameText(node.TagName())
}

func tagNameText(name *ast.Node) string {
	switch name.Kind {
	case ast.KindPropertyAccessExpression:
		// resolveMemberExpressions(object, property)
		return tagNameText(name.Expression()) + "." + name.Name().Text()
	case ast.KindJsxNamespacedName:
		ns := name.AsJsxNamespacedName()
		return ns.Namespace.Text() + ":" + ns.Name().Text()
	case ast.KindThisKeyword:
		return "this"
	}
	return name.Text()
}

// ---------------------------------------------------------------------------
// ESTree view of a typescript-go expression
// ---------------------------------------------------------------------------

// enode is an ESTree node derived from a typescript-go node: parentheses are
// dropped by the callers (sonar.Unparen), chain wraps n in an ESTree
// ChainExpression, and empty is the JSXEmptyExpression of an empty `{}` container
// (n is then the JsxExpression).
type enode struct {
	n     *ast.Node
	chain bool
	empty bool
}

func viewOf(n *ast.Node) enode {
	n = sonar.Unparen(n)
	if n == nil {
		return enode{}
	}
	// typescript-estree wraps `a?.b!` as ChainExpression > TSNonNullExpression > Member:
	// the chain wrapper is above the non-null assertions, not directly on the member.
	if n.Kind == ast.KindNonNullExpression {
		core := sonar.Unparen(n.Expression())
		for core != nil && core.Kind == ast.KindNonNullExpression {
			core = sonar.Unparen(core.Expression())
		}
		parent := n.Parent
		continues := parent != nil && ast.IsOptionalChain(parent) && parent.Expression() == n
		return enode{n: n, chain: core != nil && ast.IsOptionalChain(core) && !continues}
	}
	chain := sonar.HasChainExpressionParent(n)
	if chain && n.Parent != nil && n.Parent.Kind == ast.KindNonNullExpression {
		chain = false // the wrapper is above the non-null assertion (see above)
	}
	return enode{n: n, chain: chain}
}

// containerView is the ESTree `JSXExpressionContainer.expression` of a container
// whose TS expression is expr (nil for JSXEmptyExpression).
func containerView(container *ast.Node, expr *ast.Node) enode {
	if expr == nil {
		return enode{n: container, empty: true}
	}
	return viewOf(expr)
}

// typeName is `node.type`; "" for a node the extractor tables do not know and that
// has no ESTree counterpart worth naming.
func (e enode) typeName() string {
	if e.empty {
		return "JSXEmptyExpression"
	}
	if e.chain {
		return "ChainExpression"
	}
	n := e.n
	switch n.Kind {
	case ast.KindIdentifier:
		return "Identifier"
	case ast.KindPrivateIdentifier:
		return "PrivateIdentifier"
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral, ast.KindRegularExpressionLiteral,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return "Literal"
	case ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression:
		return "TemplateLiteral"
	case ast.KindTaggedTemplateExpression:
		return "TaggedTemplateExpression"
	case ast.KindArrowFunction:
		return "ArrowFunctionExpression"
	case ast.KindFunctionExpression, ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		// A method or accessor of an object literal is a Property whose value is a FunctionExpression.
		return "FunctionExpression"
	case ast.KindClassExpression:
		return "ClassExpression"
	case ast.KindBinaryExpression:
		switch {
		case sonar.IsLogicalExpression(n):
			return "LogicalExpression"
		case sonar.IsAssignmentExpression(n):
			return "AssignmentExpression"
		case sonar.IsSequenceExpression(n):
			return "SequenceExpression"
		}
		return "BinaryExpression"
	case ast.KindPrefixUnaryExpression:
		op := n.AsPrefixUnaryExpression().Operator
		if op == ast.KindPlusPlusToken || op == ast.KindMinusMinusToken {
			return "UpdateExpression"
		}
		return "UnaryExpression"
	case ast.KindPostfixUnaryExpression:
		return "UpdateExpression"
	case ast.KindTypeOfExpression, ast.KindVoidExpression, ast.KindDeleteExpression:
		return "UnaryExpression"
	case ast.KindAwaitExpression:
		return "AwaitExpression"
	case ast.KindYieldExpression:
		return "YieldExpression"
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		return "MemberExpression"
	case ast.KindCallExpression:
		if n.Expression().Kind == ast.KindImportKeyword {
			return "ImportExpression"
		}
		return "CallExpression"
	case ast.KindNewExpression:
		return "NewExpression"
	case ast.KindObjectLiteralExpression:
		if sonar.IsDestructuringPattern(n) {
			return "ObjectPattern"
		}
		return "ObjectExpression"
	case ast.KindArrayLiteralExpression:
		if sonar.IsDestructuringPattern(n) {
			return "ArrayPattern"
		}
		return "ArrayExpression"
	case ast.KindConditionalExpression:
		return "ConditionalExpression"
	case ast.KindThisKeyword:
		return "ThisExpression"
	case ast.KindSuperKeyword:
		return "Super"
	case ast.KindAsExpression:
		return "TSAsExpression"
	case ast.KindSatisfiesExpression:
		return "TSSatisfiesExpression"
	case ast.KindTypeAssertionExpression:
		return "TSTypeAssertion"
	case ast.KindNonNullExpression:
		return "TSNonNullExpression"
	case ast.KindExpressionWithTypeArguments:
		return "TSInstantiationExpression"
	case ast.KindSpreadElement:
		return "SpreadElement"
	case ast.KindJsxElement, ast.KindJsxSelfClosingElement:
		return "JSXElement"
	case ast.KindJsxFragment:
		return "JSXFragment"
	case ast.KindJsxText:
		return "JSXText"
	case ast.KindMetaProperty:
		return "MetaProperty"
	}
	return ""
}

// expressionProp is the ESTree `node.expression` of a TSAsExpression,
// TSSatisfiesExpression, TSNonNullExpression, TSTypeAssertion or ChainExpression.
func (e enode) expressionProp() (enode, bool) {
	if e.empty {
		return enode{}, false
	}
	if e.chain {
		return enode{n: e.n}, true
	}
	switch e.n.Kind {
	case ast.KindAsExpression, ast.KindSatisfiesExpression, ast.KindNonNullExpression, ast.KindTypeAssertionExpression,
		ast.KindExpressionWithTypeArguments: // TSInstantiationExpression
		return viewOf(e.n.Expression()), true
	}
	return enode{}, false
}

// ---------------------------------------------------------------------------
// Entry points
// ---------------------------------------------------------------------------

// GetLiteralPropValue is `getLiteralPropValue(attribute)`: the value of an attribute
// when it can be read as a literal (strings, numbers, booleans, ...). nil gives
// undefined.
func GetLiteralPropValue(attribute *Attribute) Value {
	if attribute == nil {
		return undefinedValue
	}
	switch attribute.Value.Kind {
	case AttributeValueNull:
		// Null valued attributes imply truthiness: <div aria-hidden />
		return boolValue(true)
	case AttributeValueLiteral:
		return extractLiteral(attribute.Value.Node)
	case AttributeValueExpression:
		return extractLiteralFromContainer(attribute.Value.Node)
	}
	// LITERAL_TYPES: JSXElement is null, JSXFragment is the same as for getPropValue.
	if attribute.Value.Node.Kind == ast.KindJsxFragment {
		return extractJSXFragment(attribute.Value.Node)
	}
	return nullValue
}

// GetPropValue is `getPropValue(attribute)`: the value most closely associated with
// the intention of the JSX. nil gives undefined.
func GetPropValue(attribute *Attribute) Value {
	if attribute == nil {
		return undefinedValue
	}
	switch attribute.Value.Kind {
	case AttributeValueNull:
		return boolValue(true)
	case AttributeValueLiteral:
		return extractLiteral(attribute.Value.Node)
	case AttributeValueExpression:
		return extractFromContainer(attribute.Value.Node)
	}
	if attribute.Value.Node.Kind == ast.KindJsxFragment {
		return extractJSXFragment(attribute.Value.Node)
	}
	return extractJSXElement(attribute.Value.Node)
}

// extractFromContainer is `extract(container)` of expressions/index.js: the type of
// the container's expression picks the extractor.
func extractFromContainer(expr *ast.Node) Value {
	if expr == nil {
		return nullValue // JSXEmptyExpression is not in TYPES
	}
	return extractFrom(viewOf(expr))
}

// getValue is the `getValue` the extractors call recursively (`require('.').default`
// of expressions/index.js, applied to a node that is not a container): a node that
// has an `expression` child (TSAsExpression, TSNonNullExpression, ChainExpression,
// ...) is replaced by that child first.
func getValue(n *ast.Node) Value {
	return extractFull(viewOf(n))
}

func extractFull(value enode) Value {
	e := value
	if inner, ok := value.expressionProp(); ok {
		e = inner
	}
	return extractFrom(e)
}

func extractFrom(e enode) Value {
	typ := e.typeName()
	// Typescript NonNull Expression is wrapped & it would end up in the wrong extractor
	if !e.chain && !e.empty && sonar.IsMemberExpression(e.n) && sonar.MemberObject(e.n).Kind == ast.KindNonNullExpression {
		typ = "TSNonNullExpression"
	}
	for typ == "TSAsExpression" {
		typ = e.typeName()
		if inner, ok := e.expressionProp(); ok {
			e = inner
		}
	}
	switch typ {
	case "Identifier":
		return extractIdentifier(e.n)
	case "Literal":
		return extractLiteral(e.n)
	case "JSXElement":
		return extractJSXElement(e.n)
	case "JSXFragment":
		return extractJSXFragment(e.n)
	case "JSXText":
		return stringValue(jsxTextRaw(e.n))
	case "TaggedTemplateExpression":
		return extractTemplateLiteral(e.n.AsTaggedTemplateExpression().Template)
	case "TemplateLiteral":
		return extractTemplateLiteral(e.n)
	case "ArrowFunctionExpression", "FunctionExpression":
		return Value{Type: ValueFunction}
	case "LogicalExpression":
		return extractLogical(e.n)
	case "MemberExpression":
		return extractMember(e.n)
	case "ChainExpression":
		return extractFull(enode{n: e.n})
	case "CallExpression":
		return extractCall(e.n)
	case "UnaryExpression":
		return extractUnary(e.n)
	case "ThisExpression":
		return stringValue("this")
	case "ConditionalExpression":
		c := e.n.AsConditionalExpression()
		if getValue(c.Condition).Truthy() {
			return getValue(c.WhenTrue)
		}
		return getValue(c.WhenFalse)
	case "BinaryExpression":
		b := e.n.AsBinaryExpression()
		return binaryOperation(b.OperatorToken.Kind, getValue(b.Left), getValue(b.Right))
	case "ObjectExpression":
		return extractObject(e.n)
	case "NewExpression":
		return Value{Type: ValueObject}
	case "UpdateExpression":
		return extractUpdate(e.n)
	case "ArrayExpression":
		return extractArray(e.n)
	case "SpreadElement":
		return undefinedValue
	case "SequenceExpression":
		var items []Value
		for _, x := range sequenceExpressions(e.n) {
			items = append(items, getValue(x))
		}
		return arrayValue(items)
	case "TSNonNullExpression":
		return extractNonNull(e)
	case "AssignmentExpression":
		b := e.n.AsBinaryExpression()
		return stringValue(getValue(b.Left).String() + " " + scanner.TokenToString(b.OperatorToken.Kind) + " " + getValue(b.Right).String())
	}
	return nullValue
}

// extractLiteralFromContainer is `extractLiteral(container)` of expressions/index.js
// (LITERAL_TYPES): only the types that can map to a literal are evaluated.
func extractLiteralFromContainer(expr *ast.Node) Value {
	if expr == nil {
		return nullValue
	}
	e := viewOf(expr)
	switch e.typeName() {
	case "Literal":
		v := extractLiteral(e.n)
		if v.Type == ValueNull {
			// This will be convention for attributes that have null
			// value explicitly defined (<div prop={null} /> maps to 'null').
			return stringValue("null")
		}
		return v
	case "Identifier":
		if e.n.Text() == "undefined" {
			return undefinedValue
		}
		return nullValue
	case "TemplateLiteral":
		return extractTemplateLiteral(e.n)
	case "TaggedTemplateExpression":
		return extractTemplateLiteral(e.n.AsTaggedTemplateExpression().Template)
	case "AssignmentExpression":
		return extractFrom(e)
	case "UnaryExpression":
		if v := extractUnary(e.n); v.Type != ValueUndefined {
			return v
		}
		return nullValue
	case "UpdateExpression":
		if v := extractUpdate(e.n); v.Type != ValueUndefined {
			return v
		}
		return nullValue
	case "ArrayExpression":
		array := extractArray(e.n)
		var items []Value
		for _, item := range array.Items {
			if item.Type != ValueNull {
				items = append(items, item)
			}
		}
		return arrayValue(items)
	}
	return nullValue
}

// ---------------------------------------------------------------------------
// Extractors (src/values/**)
// ---------------------------------------------------------------------------

// literalValue is the `value` of an ESTree Literal.
func literalValue(node *ast.Node) Value {
	switch node.Kind {
	case ast.KindStringLiteral:
		if node.Parent != nil && node.Parent.Kind == ast.KindJsxAttribute {
			return stringValue(UnescapeStringLiteralText(node.Text()))
		}
		return stringValue(node.Text())
	case ast.KindNumericLiteral:
		return numberValue(float64(jsnum.FromString(node.Text())))
	case ast.KindBigIntLiteral:
		text := strings.ReplaceAll(strings.TrimSuffix(node.Text(), "n"), "_", "")
		if i, ok := new(big.Int).SetString(text, 0); ok {
			f, _ := new(big.Float).SetInt(i).Float64()
			return numberValue(f)
		}
		return numberValue(math.NaN())
	case ast.KindRegularExpressionLiteral:
		return Value{Type: ValueObject, Str: node.Text()}
	case ast.KindTrueKeyword:
		return boolValue(true)
	case ast.KindFalseKeyword:
		return boolValue(false)
	}
	return nullValue
}

// extractLiteral is src/values/Literal.js: the strings 'true' and 'false' (any case)
// become booleans.
func extractLiteral(node *ast.Node) Value {
	v := literalValue(node)
	if v.Type == ValueString {
		switch strings.ToLower(v.Str) {
		case "true":
			return boolValue(true)
		case "false":
			return boolValue(false)
		}
	}
	return v
}

// extractIdentifier is expressions/Identifier.js.
func extractIdentifier(node *ast.Node) Value {
	name := node.Text()
	switch name {
	case "Array", "Date", "Number", "Object", "String":
		return Value{Type: ValueFunction, name: name, Str: "function " + name + "() { [native code] }"}
	case "Infinity":
		return numberValue(math.Inf(1))
	case "Math":
		return Value{Type: ValueObject, Str: "[object Math]", name: "Math"}
	case "undefined":
		return undefinedValue
	}
	return stringValue(name)
}

func jsxTextRaw(node *ast.Node) string {
	return ast.GetSourceFileOfNode(node).Text()[node.Pos():node.End()]
}

// jsxTagIdentifier is `value.openingElement.name.name`.
func jsxTagIdentifier(tag *ast.Node) string {
	switch tag.Kind {
	case ast.KindPropertyAccessExpression:
		return "undefined" // JSXMemberExpression has no `name`
	case ast.KindJsxNamespacedName:
		return "[object Object]" // `name` is the JSXIdentifier node
	case ast.KindThisKeyword:
		return "this"
	}
	return tag.Text()
}

// extractChildren is `[value.children].flat().map(getValue).join(”)`.
func extractChildren(children []*ast.Node) string {
	var sb strings.Builder
	for _, child := range children {
		var v Value
		switch child.Kind {
		case ast.KindJsxText:
			v = stringValue(jsxTextRaw(child))
		case ast.KindJsxElement, ast.KindJsxSelfClosingElement:
			v = extractJSXElement(child)
		case ast.KindJsxFragment:
			v = extractJSXFragment(child)
		case ast.KindJsxExpression:
			if child.AsJsxExpression().DotDotDotToken != nil {
				v = undefinedValue // JSXSpreadChild: the JS extractor throws
			} else {
				v = extractFromContainer(child.Expression())
			}
		}
		sb.WriteString(joinString(v))
	}
	return sb.String()
}

// extractJSXElement is src/values/JSXElement.js.
func extractJSXElement(node *ast.Node) Value {
	tag := jsxTagIdentifier(OpeningElement(node).TagName())
	if node.Kind == ast.KindJsxSelfClosingElement {
		return stringValue("<" + tag + " />")
	}
	return stringValue("<" + tag + ">" + extractChildren(Children(node)) + "</" + tag + ">")
}

// extractJSXFragment is src/values/JSXFragment.js.
func extractJSXFragment(node *ast.Node) Value {
	children := Children(node)
	if len(children) == 0 {
		return stringValue("<></>")
	}
	return stringValue("<>" + extractChildren(children) + "</>")
}

// templateElementRaw is a TemplateElement's `value.raw`: the source text between the
// delimiters (a head or a no-substitution literal starts after the backtick, a
// middle or a tail after the `}`; only a middle and a head end with `${`).
func templateElementRaw(node *ast.Node) string {
	sourceFile := ast.GetSourceFileOfNode(node)
	r := utils.TrimNodeTextRange(sourceFile, node)
	end := r.End() - 1
	if node.Kind == ast.KindTemplateHead || node.Kind == ast.KindTemplateMiddle {
		end--
	}
	if r.Pos()+1 > end {
		return ""
	}
	return sourceFile.Text()[r.Pos()+1 : end]
}

// extractTemplateLiteral is expressions/TemplateLiteral.js: quasis and expressions in
// source order, the expressions rendered as `{name}` / `{Type}`.
func extractTemplateLiteral(template *ast.Node) Value {
	if template.Kind == ast.KindNoSubstitutionTemplateLiteral {
		return stringValue(templateElementRaw(template))
	}
	te := template.AsTemplateExpression()
	var sb strings.Builder
	sb.WriteString(templateElementRaw(te.Head))
	for _, span := range te.TemplateSpans.Nodes {
		s := span.AsTemplateSpan()
		e := viewOf(s.Expression)
		typ := e.typeName()
		switch {
		case typ == "Identifier":
			if name := e.n.Text(); name == "undefined" {
				sb.WriteString(name)
			} else {
				sb.WriteString("{" + name + "}")
			}
		case strings.Contains(typ, "Expression"):
			sb.WriteString("{" + typ + "}")
		}
		sb.WriteString(templateElementRaw(s.Literal))
	}
	return stringValue(sb.String())
}

func extractLogical(n *ast.Node) Value {
	b := n.AsBinaryExpression()
	left, right := getValue(b.Left), getValue(b.Right)
	switch b.OperatorToken.Kind {
	case ast.KindAmpersandAmpersandToken:
		if !left.Truthy() {
			return left
		}
		return right
	case ast.KindQuestionQuestionToken:
		if left.Type == ValueUndefined || left.Type == ValueNull {
			return right
		}
		return left
	}
	if left.Truthy() {
		return left
	}
	return right
}

func extractMember(n *ast.Node) Value {
	sep := "."
	if sonar.IsOptional(n) {
		sep = "?."
	}
	return stringValue(getValue(sonar.MemberObject(n)).String() + sep + getValue(sonar.MemberProperty(n)).String())
}

func extractCall(n *ast.Node) Value {
	args := make([]string, 0, len(n.Arguments()))
	for _, arg := range n.Arguments() {
		args = append(args, joinString(getValue(arg)))
	}
	optional := ""
	if sonar.IsOptional(n) {
		optional = "?."
	}
	return stringValue(getValue(n.Expression()).String() + optional + "(" + strings.Join(args, ", ") + ")")
}

func extractUnary(n *ast.Node) Value {
	var op ast.Kind
	var operand *ast.Node
	switch n.Kind {
	case ast.KindPrefixUnaryExpression:
		p := n.AsPrefixUnaryExpression()
		op, operand = p.Operator, p.Operand
	case ast.KindTypeOfExpression:
		op = ast.KindTypeOfKeyword
	case ast.KindVoidExpression:
		op = ast.KindVoidKeyword
	case ast.KindDeleteExpression:
		op = ast.KindDeleteKeyword
	}
	switch op {
	case ast.KindMinusToken:
		return numberValue(-toNumber(getValue(operand)))
	case ast.KindPlusToken:
		return numberValue(toNumber(getValue(operand)))
	case ast.KindExclamationToken:
		return boolValue(!getValue(operand).Truthy())
	case ast.KindTildeToken:
		return numberValue(float64(^toInt32(toNumber(getValue(operand)))))
	case ast.KindDeleteKeyword:
		// I believe delete statements evaluate to true.
		return boolValue(true)
	}
	return undefinedValue
}

func extractUpdate(n *ast.Node) Value {
	var op ast.Kind
	var operand *ast.Node
	prefix := false
	if n.Kind == ast.KindPrefixUnaryExpression {
		p := n.AsPrefixUnaryExpression()
		op, operand, prefix = p.Operator, p.Operand, true
	} else {
		p := n.AsPostfixUnaryExpression()
		op, operand = p.Operator, p.Operand
	}
	val := toNumber(getValue(operand))
	delta := 1.0
	if op == ast.KindMinusMinusToken {
		delta = -1
	}
	if prefix {
		return numberValue(val + delta)
	}
	return numberValue(val)
}

func extractArray(n *ast.Node) Value {
	elements := n.AsArrayLiteralExpression().Elements.Nodes
	items := make([]Value, len(elements))
	for i, element := range elements {
		if element.Kind == ast.KindOmittedExpression {
			items[i] = undefinedValue
			continue
		}
		items[i] = getValue(element)
	}
	return arrayValue(items)
}

func extractObject(n *ast.Node) Value {
	var keys []string
	add := func(key string) {
		for _, k := range keys {
			if k == key {
				return
			}
		}
		keys = append(keys, key)
	}
	for _, property := range n.AsObjectLiteralExpression().Properties.Nodes {
		if property.Kind == ast.KindSpreadAssignment {
			// Support types: SpreadProperty and ExperimentalSpreadProperty
			if argument := sonar.Unparen(property.Expression()); argument.Kind == ast.KindObjectLiteralExpression {
				for _, key := range extractObject(argument).Keys {
					add(key)
				}
			}
			continue
		}
		key := property.Name()
		if key == nil {
			continue
		}
		if key.Kind == ast.KindComputedPropertyName {
			key = key.Expression()
		}
		add(getValue(key).String())
	}
	return Value{Type: ValueObject, Keys: keys}
}

// sequenceExpressions is ESTree SequenceExpression.expressions: a left operand that
// is itself an unparenthesised comma expression is flattened (typescript-estree).
func sequenceExpressions(n *ast.Node) []*ast.Node {
	b := n.AsBinaryExpression()
	var out []*ast.Node
	if sonar.IsSequenceExpression(b.Left) {
		out = sequenceExpressions(b.Left)
	} else {
		out = []*ast.Node{b.Left}
	}
	return append(out, b.Right)
}

// extractNonNull is expressions/TSNonNullExpression.js.
func extractNonNull(value enode) Value {
	if value.chain {
		return extractFull(enode{n: value.n})
	}
	switch value.typeName() {
	case "Identifier":
		return stringValue(value.n.Text())
	case "Literal":
		return literalValue(value.n)
	case "TSAsExpression":
		return extractNonNull(viewOf(value.n.Expression()))
	case "CallExpression":
		return extractCall(value.n)
	case "ThisExpression":
		return stringValue("this")
	case "TSNonNullExpression":
		return stringValue(extractNonNull(viewOf(value.n.Expression())).String() + "!")
	case "MemberExpression":
		obj := extractNonNull(viewOf(sonar.MemberObject(value.n))).String()
		prop := extractNonNull(viewOf(sonar.MemberProperty(value.n))).String()
		optional := sonar.IsOptional(value.n)
		switch {
		case sonar.IsComputedMember(value.n) && optional:
			return stringValue(obj + "?.[" + prop + "]")
		case sonar.IsComputedMember(value.n):
			return stringValue(obj + "[" + prop + "]")
		case optional:
			return stringValue(obj + "?." + prop)
		}
		return stringValue(obj + "." + prop)
	}
	// try to fail silently, if specs for TSNonNullExpression change
	if expression, ok := value.expressionProp(); ok {
		for {
			if expression.typeName() == "Identifier" {
				return stringValue(expression.n.Text())
			}
			next, ok := expression.expressionProp()
			if !ok {
				break
			}
			expression = next
		}
	}
	return stringValue("")
}

// binaryOperation is expressions/BinaryExpression.js.
func binaryOperation(op ast.Kind, l, r Value) Value {
	switch op {
	case ast.KindEqualsEqualsToken:
		return boolValue(looseEquals(l, r))
	case ast.KindExclamationEqualsToken:
		return boolValue(!looseEquals(l, r))
	case ast.KindEqualsEqualsEqualsToken:
		return boolValue(strictEquals(l, r))
	case ast.KindExclamationEqualsEqualsToken:
		return boolValue(!strictEquals(l, r))
	case ast.KindLessThanToken:
		result, _ := lessThan(l, r)
		return boolValue(result)
	case ast.KindGreaterThanToken:
		result, _ := lessThan(r, l)
		return boolValue(result)
	case ast.KindLessThanEqualsToken:
		result, ok := lessThan(r, l)
		return boolValue(ok && !result)
	case ast.KindGreaterThanEqualsToken:
		result, ok := lessThan(l, r)
		return boolValue(ok && !result)
	case ast.KindLessThanLessThanToken:
		return numberValue(float64(toInt32(toNumber(l)) << (uint32(toInt32(toNumber(r))) & 31)))
	case ast.KindGreaterThanGreaterThanToken:
		return numberValue(float64(toInt32(toNumber(l)) >> (uint32(toInt32(toNumber(r))) & 31)))
	case ast.KindGreaterThanGreaterThanGreaterThanToken:
		return numberValue(float64(uint32(toInt32(toNumber(l))) >> (uint32(toInt32(toNumber(r))) & 31)))
	case ast.KindPlusToken:
		pl, pr := toPrimitive(l), toPrimitive(r)
		if pl.Type == ValueString || pr.Type == ValueString {
			return stringValue(pl.String() + pr.String())
		}
		return numberValue(toNumber(pl) + toNumber(pr))
	case ast.KindMinusToken:
		return numberValue(toNumber(l) - toNumber(r))
	case ast.KindAsteriskToken:
		return numberValue(toNumber(l) * toNumber(r))
	case ast.KindSlashToken:
		return numberValue(toNumber(l) / toNumber(r))
	case ast.KindPercentToken:
		return numberValue(math.Mod(toNumber(l), toNumber(r)))
	case ast.KindBarToken:
		return numberValue(float64(toInt32(toNumber(l)) | toInt32(toNumber(r))))
	case ast.KindCaretToken:
		return numberValue(float64(toInt32(toNumber(l)) ^ toInt32(toNumber(r))))
	case ast.KindAmpersandToken:
		return numberValue(float64(toInt32(toNumber(l)) & toInt32(toNumber(r))))
	case ast.KindInKeyword:
		key := toPrimitive(l).String()
		switch r.Type {
		case ValueObject:
			for _, k := range r.Keys {
				if k == key {
					return boolValue(true)
				}
			}
		case ValueArray:
			if index, err := strconv.Atoi(key); err == nil && index >= 0 && index < len(r.Items) {
				return boolValue(true)
			}
			return boolValue(key == "length")
		}
		return boolValue(false)
	case ast.KindInstanceOfKeyword:
		if r.Type != ValueFunction {
			return boolValue(false)
		}
		switch r.name {
		case "Array":
			return boolValue(l.Type == ValueArray)
		case "Object":
			return boolValue(!isPrimitive(l))
		}
		return boolValue(false)
	}
	return undefinedValue
}
