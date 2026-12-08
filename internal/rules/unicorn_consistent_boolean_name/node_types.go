package unicorn_consistent_boolean_name

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Port of utils/type-helpers.js getType (the non-JSDoc parts are in type_helpers.go) and of the node
// logic of utils/is-string.js and utils/is-array.js that the expression-kind checks read. Each
// upstream function is named in its comment. ESTree node types map to typescript-go kinds; parentheses
// are transparent.

// typeSpec mirrors the createTypeCheckers options a checker passes to getType.
type typeSpec struct {
	targets      map[string]bool
	nonTargets   map[string]bool
	targetCalls  map[string]bool
	targetCtors  map[string]bool
	isTargetNode func(r *runner, node *ast.Node, isTarget func(*ast.Node) bool) bool
	isNonTarget  func(node *ast.Node) bool
	staticType   func(value any, node *ast.Node) string
	// targetAnnotation is isTargetTypeAnnotation: a TypeScript type node that is the target by shape.
	targetAnnotation func(node *ast.Node) bool
}

// normalizeType is type-helpers.js normalizeType: nullish is non-target.
func normalizeType(t string) string {
	if t == jsNullishMatch {
		return jsNonTargetMatch
	}
	return t
}

// combineUnionTypes is type-helpers.js combineUnionTypes with the default options (no treatMixedUnionAsTarget).
func combineUnionTypes(types []string) string {
	for i := range types {
		types[i] = normalizeType(types[i])
	}
	if len(types) == 0 {
		return jsNonTargetMatch
	}
	if allString(types, jsTargetMatch) {
		return jsTargetMatch
	}
	if allString(types, jsNonTargetMatch) {
		return jsNonTargetMatch
	}
	return jsUnknownMatch
}

// combineIntersectionTypes is type-helpers.js combineIntersectionTypes.
func combineIntersectionTypes(types []string) string {
	for i := range types {
		types[i] = normalizeType(types[i])
	}
	if containsString(types, jsUnknownMatch) {
		return jsUnknownMatch
	}
	if containsString(types, jsTargetMatch) {
		return jsTargetMatch
	}
	return jsNonTargetMatch
}

// getType is type-helpers.js getType (lines 888-939).
func (r *runner) getType(node *ast.Node, spec *typeSpec, visited map[*ast.Symbol]bool) string {
	if node == nil {
		return jsUnknownMatch
	}
	if node.Kind == ast.KindSatisfiesExpression {
		return r.getType(exprOf(node), spec, visited)
	}
	if annotation := r.jsdocDeclarationAnnotation(node); annotation != nil {
		if typed := jsDocumentType(annotation, jsTypeOptions{targets: spec.targets, nonTargets: spec.nonTargets}); typed != jsUnknownMatch {
			return typed
		}
		return r.typeInformationClass(node, spec)
	}
	if typed := r.getTypeFromExpression(node, spec, visited); typed != jsUnknownMatch {
		return typed
	}
	if node.Kind != ast.KindIdentifier && spec.staticType != nil {
		if value, ok := staticValueOf(node, map[*ast.Symbol]bool{}, r); ok && !r.hasJSDocumentTypeReference(node) {
			if typed := spec.staticType(value, node); typed != jsUnknownMatch {
				return typed
			}
		}
	}
	if spec.isTargetNode != nil && spec.isTargetNode(r, node, func(child *ast.Node) bool {
		return r.getType(child, spec, visited) == jsTargetMatch
	}) {
		return jsTargetMatch
	}
	if callNamed(node, spec.targetCalls) || newNamed(node, spec.targetCtors) {
		return jsTargetMatch
	}
	if typed := r.typeInformationClass(node, spec); typed != jsUnknownMatch {
		return typed
	}
	if spec.isNonTarget != nil && spec.isNonTarget(node) {
		return jsNonTargetMatch
	}
	return jsUnknownMatch
}

// getTypeFromExpression is type-helpers.js getTypeFromExpression (lines 816-886).
func (r *runner) getTypeFromExpression(node *ast.Node, spec *typeSpec, visited map[*ast.Symbol]bool) string {
	switch node.Kind {
	case ast.KindIdentifier:
		return r.getTypeFromVariable(node, spec, visited)
	case ast.KindCallExpression:
		return r.getTypeFromFunctionCall(node, spec, visited)
	case ast.KindAsExpression, ast.KindTypeAssertionExpression:
		typed := annotationClass(node.Type(), spec)
		if typed == jsUnknownMatch && node.Type() != nil && (node.Type().Kind == ast.KindAnyKeyword || node.Type().Kind == ast.KindUnknownKeyword) {
			return r.getType(exprOf(node), spec, visited)
		}
		return typed
	case ast.KindNonNullExpression, ast.KindParenthesizedExpression:
		return r.getType(exprOf(node), spec, visited)
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindEqualsToken, ast.KindCommaToken:
			return r.getType(binary.Right, spec, visited)
		case ast.KindAmpersandAmpersandToken, ast.KindBarBarToken, ast.KindQuestionQuestionToken:
			return combineUnionTypes([]string{r.getType(binary.Left, spec, visited), r.getType(binary.Right, spec, visited)})
		}
		return jsUnknownMatch
	case ast.KindConditionalExpression:
		conditional := node.AsConditionalExpression()
		return combineUnionTypes([]string{r.getType(conditional.WhenTrue, spec, visited), r.getType(conditional.WhenFalse, spec, visited)})
	}
	return jsUnknownMatch
}

// getTypeFromVariable is type-helpers.js getTypeFromVariable (lines 562-601).
func (r *runner) getTypeFromVariable(node *ast.Node, spec *typeSpec, visited map[*ast.Symbol]bool) string {
	variable := r.variableOf(node)
	if variable == nil || visited[variable.symbol] || len(variable.defs) != 1 {
		return jsUnknownMatch
	}
	visited[variable.symbol] = true
	defer delete(visited, variable.symbol)
	definition := variable.defs[0]
	if definition.name != nil {
		if typed := annotationClass(declaredTypeOfName(definition.name), spec); typed != jsUnknownMatch {
			return typed
		}
	}
	if isSimpleConstVariableDefinition(definition) && initOf(definition.node) != nil {
		return r.getType(initOf(definition.node), spec, visited)
	}
	return jsUnknownMatch
}

// getTypeFromFunctionCall is type-helpers.js getTypeFromFunctionCall (lines 614-675) for a call of a
// local function identifier.
func (r *runner) getTypeFromFunctionCall(node *ast.Node, spec *typeSpec, visited map[*ast.Symbol]bool) string {
	callee := node.Expression()
	if callee.Kind != ast.KindIdentifier {
		return jsUnknownMatch
	}
	variable := r.variableOf(callee)
	if variable == nil || len(variable.defs) != 1 {
		return jsUnknownMatch
	}
	for _, ref := range variable.refs {
		if ref.isWrite && !ref.init {
			return jsUnknownMatch
		}
	}
	definition := variable.defs[0]
	if definition.name != nil && definition.name.Type() != nil {
		return jsUnknownMatch
	}
	var functionNode *ast.Node
	switch definition.kind {
	case defFunctionName:
		functionNode = definition.node
	case defVariable:
		if definition.node.Name() == definition.name {
			functionNode = getFunctionValue(initOf(definition.node))
		}
	case defParameter:
		return jsUnknownMatch
	}
	if functionNode == nil || hasAsyncModifier(functionNode) || generatorToken(functionNode) != nil {
		return jsUnknownMatch
	}
	if functionNode.TypeParameters() != nil {
		return jsUnknownMatch
	}
	if functionNode.Type() != nil {
		return annotationClass(functionNode.Type(), spec)
	}
	if annotation := r.jsdocDeclarationAnnotation(definition.name); annotation != nil {
		if annotation.optional {
			return jsUnknownMatch
		}
		return jsDocumentType(&jsAnnotation{typ: jsCallableReturnType(annotation.typ)}, jsTypeOptions{targets: spec.targets, nonTargets: spec.nonTargets})
	}
	annotation := r.returnAnnotation(functionNode)
	if annotation == nil {
		return jsUnknownMatch
	}
	return jsDocumentType(annotation, jsTypeOptions{targets: spec.targets, nonTargets: spec.nonTargets})
}

// annotationClass is the shape of a TypeScript type node under a spec (type-helpers.js
// getTypeAnnotationType, reduced to keywords, literal and array shapes and named references).
func annotationClass(node *ast.Node, spec *typeSpec) string {
	if node == nil {
		return jsUnknownMatch
	}
	if spec.targetAnnotation != nil && spec.targetAnnotation(node) {
		return jsTargetMatch
	}
	name := ""
	switch node.Kind {
	case ast.KindStringKeyword:
		name = "string"
	case ast.KindNumberKeyword:
		name = "number"
	case ast.KindBooleanKeyword:
		name = "boolean"
	case ast.KindBigIntKeyword:
		name = "bigint"
	case ast.KindSymbolKeyword:
		name = "symbol"
	case ast.KindVoidKeyword:
		name = "void"
	case ast.KindArrayType, ast.KindTupleType, ast.KindTypeLiteral, ast.KindFunctionType, ast.KindConstructorType:
		return jsNonTargetMatch
	case ast.KindLiteralType:
		if node.AsLiteralTypeNode().Literal.Kind == ast.KindStringLiteral {
			name = "string"
		}
	case ast.KindTypeReference:
		if reference := node.AsTypeReferenceNode().TypeName; reference.Kind == ast.KindIdentifier {
			name = reference.Text()
		}
	}
	if name == "" {
		return jsUnknownMatch
	}
	if spec.targets[name] {
		return jsTargetMatch
	}
	if spec.nonTargets[name] || jsPrimitiveNames[name] {
		return jsNonTargetMatch
	}
	return jsUnknownMatch
}

// typeInformationClass is getTypeFromTypeInformation with getTypeScriptType (type-helpers.js lines 489-542),
// reduced to the checker type's union, intersection, primitive and named-object cases.
func (r *runner) typeInformationClass(node *ast.Node, spec *typeSpec) string {
	return r.typeClassOfChecker(r.typeOf(node), spec, 0)
}

func (r *runner) typeClassOfChecker(t *checker.Type, spec *typeSpec, depth int) string {
	if t == nil || depth > 8 || isUnknownType(t) {
		return jsUnknownMatch
	}
	if isNullishType(t) {
		return jsNullishMatch
	}
	if t.IsUnion() {
		var classes []string
		for _, member := range t.Types() {
			classes = append(classes, r.typeClassOfChecker(member, spec, depth+1))
		}
		return combineUnionTypes(classes)
	}
	if t.IsIntersection() {
		var classes []string
		for _, member := range t.Types() {
			classes = append(classes, r.typeClassOfChecker(member, spec, depth+1))
		}
		return combineIntersectionTypes(classes)
	}
	if spec.targets["string"] && utils.IsTypeFlagSet(t, checker.TypeFlagsStringLike) {
		return jsTargetMatch
	}
	if utils.IsTypeFlagSet(t, checker.TypeFlagsStringLike|checker.TypeFlagsNumberLike|checker.TypeFlagsBooleanLike|
		checker.TypeFlagsBigIntLike|checker.TypeFlagsESSymbolLike|checker.TypeFlagsVoid|checker.TypeFlagsUndefined|
		checker.TypeFlagsNull|checker.TypeFlagsNever) {
		return jsNonTargetMatch
	}
	symbol := t.Symbol()
	if symbol == nil {
		return jsUnknownMatch
	}
	if spec.targets[symbol.Name] {
		return jsTargetMatch
	}
	return jsNonTargetMatch
}

// callNamed is a call of a plain identifier callee with one of the names (ESTree isCallExpression with name).
func callNamed(node *ast.Node, names map[string]bool) bool {
	if len(names) == 0 || node.Kind != ast.KindCallExpression {
		return false
	}
	callee := node.Expression()
	return callee.Kind == ast.KindIdentifier && names[callee.Text()]
}

// newNamed is a `new Name()` expression with one of the names (ESTree isNewExpression with name).
func newNamed(node *ast.Node, names map[string]bool) bool {
	if len(names) == 0 || node.Kind != ast.KindNewExpression {
		return false
	}
	callee := node.Expression()
	return callee.Kind == ast.KindIdentifier && names[callee.Text()]
}

// stringReturningMethods is is-string.js stringReturningMethods.
var stringReturningMethods = []string{
	"charAt", "concat", "normalize", "padEnd", "padStart", "repeat", "slice", "substring", "toLocaleLowerCase",
	"toLocaleUpperCase", "toLowerCase", "toString", "toUpperCase", "toWellFormed", "trim", "trimEnd", "trimStart", "valueOf",
}

// dateStringReturningMethods is is-string.js dateStringReturningMethods.
var dateStringReturningMethods = []string{
	"toDateString", "toISOString", "toLocaleDateString", "toLocaleString", "toLocaleTimeString", "toString",
	"toTimeString", "toUTCString",
}

// stringSpec is the createTypeCheckers options of is-string.js (lines 183-190).
var stringSpec = &typeSpec{
	targets:     map[string]bool{"string": true},
	targetCalls: map[string]bool{"String": true, "Date": true, "encodeURI": true, "encodeURIComponent": true, "decodeURI": true, "decodeURIComponent": true, "atob": true, "btoa": true},
	staticType: func(value any, _ *ast.Node) string {
		if _, ok := value.(string); ok {
			return jsTargetMatch
		}
		return jsUnknownMatch
	},
	targetAnnotation: func(node *ast.Node) bool {
		return node.Kind == ast.KindStringKeyword
	},
}

// The node logic refers back to stringSpec, so it is attached in init to keep the package
// initialization acyclic.
func init() {
	stringSpec.isTargetNode = func(r *runner, node *ast.Node, isTarget func(*ast.Node) bool) bool {
		return r.isStringNode(node, isTarget)
	}
}

// dateSpec is createBuiltinTypeCheckers({name: 'Date'}) in is-string.js (lines 69-72).
var dateSpec = &typeSpec{targets: map[string]bool{"Date": true}, targetCtors: map[string]bool{"Date": true}}

// regExpSpec is the RegExp checker of is-reg-exp.js (reduced to the named type).
var regExpSpec = &typeSpec{targets: map[string]bool{"RegExp": true}, targetCtors: map[string]bool{"RegExp": true}}

// isString is is-string.js isString(node, context, isTarget) (lines 192-211), with the target callback.
func (r *runner) isStringWith(node *ast.Node, isTarget func(*ast.Node) bool) bool {
	if node == nil {
		return false
	}
	if node.Kind == ast.KindSatisfiesExpression && stringSpec.targetAnnotation(node.Type()) {
		return true
	}
	if isTarget(node) {
		return true
	}
	value, ok := staticValueOf(node, map[*ast.Symbol]bool{}, r)
	_, isString := value.(string)
	return ok && isString && !r.hasJSDocumentTypeReference(node)
}

// isStringNode is is-string.js isStringNode (lines 114-179).
func (r *runner) isStringNode(node *ast.Node, isTarget func(*ast.Node) bool) bool {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral, ast.KindTemplateExpression:
		return true
	case ast.KindCallExpression:
		if callNamed(node, map[string]bool{"String": true}) {
			return true
		}
		if isStringMethodCall(node) {
			return true
		}
		if unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: []string{"join"}, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) {
			return r.isIndexedCollectionExpr(node.Expression().Expression())
		}
		if unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: dateStringReturningMethods, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) &&
			r.getType(node.Expression().Expression(), dateSpec, map[*ast.Symbol]bool{}) == jsTargetMatch {
			return true
		}
		return unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: stringReturningMethods, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) &&
			r.isStringWith(node.Expression().Expression(), isTarget)
	case ast.KindPropertyAccessExpression:
		// `/re/.source` and `/re/.flags`, which are strings on a RegExp object.
		name := node.Name().Text()
		return (name == "source" || name == "flags") && r.isRegExpObject(node.Expression())
	case ast.KindTaggedTemplateExpression:
		tag := node.AsTaggedTemplateExpression().Tag
		return tag.Kind == ast.KindPropertyAccessExpression && tag.Expression().Kind == ast.KindIdentifier &&
			tag.Expression().Text() == "String" && tag.Name().Text() == "raw"
	case ast.KindTypeOfExpression:
		return true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch binary.OperatorToken.Kind {
		case ast.KindEqualsToken:
			return r.isStringWith(binary.Right, isTarget)
		case ast.KindPlusToken, ast.KindPlusEqualsToken:
			return r.isStringWith(binary.Left, isTarget) || r.isStringWith(binary.Right, isTarget)
		}
	}
	return false
}

// isStringMethodCall is is-string.js isStringMethodCall: `String.fromCharCode(…)` and similar.
func isStringMethodCall(node *ast.Node) bool {
	if node.Kind != ast.KindCallExpression || node.Expression().Kind != ast.KindPropertyAccessExpression {
		return false
	}
	callee := node.Expression()
	if callee.Expression().Kind != ast.KindIdentifier || callee.Expression().Text() != "String" {
		return false
	}
	switch callee.Name().Text() {
	case "fromCharCode", "fromCodePoint", "raw":
		return true
	}
	return false
}

// isRegExpObject is is-reg-exp.js isRegExp (reduced: a literal, or a RegExp-typed expression).
func (r *runner) isRegExpObject(node *ast.Node) bool {
	if node.Kind == ast.KindRegularExpressionLiteral {
		return true
	}
	return r.getType(node, regExpSpec, map[*ast.Symbol]bool{}) == jsTargetMatch
}

// arraySpec is is-array.js arrayTypeCheckerOptions with the isIndexedCollection overrides (lines 111-157).
var arraySpec = func() *typeSpec {
	targets := map[string]bool{"Array": true, "ReadonlyArray": true}
	ctors := map[string]bool{"Array": true}
	for name := range typedArrayNames {
		targets[name] = true
		ctors[name] = true
	}
	return &typeSpec{
		targets:     targets,
		nonTargets:  knownNonIndexedCollectionTypeNames,
		targetCalls: map[string]bool{"Array": true},
		targetCtors: ctors,
		isTargetNode: func(r *runner, node *ast.Node, isTarget func(*ast.Node) bool) bool {
			return isArrayNode(r, node, isTarget) || isTypedArrayFactory(node)
		},
		isNonTarget: func(node *ast.Node) bool {
			switch node.Kind {
			case ast.KindNewExpression, ast.KindObjectLiteralExpression, ast.KindFunctionExpression,
				ast.KindArrowFunction, ast.KindClassExpression, ast.KindTemplateExpression:
				return true
			}
			return isTypedArrayFactory(node)
		},
		staticType: func(value any, node *ast.Node) string {
			if _, ok := value.([]any); ok {
				return jsTargetMatch
			}
			if node.Kind == ast.KindIdentifier || node.Kind == ast.KindPropertyAccessExpression {
				return jsUnknownMatch
			}
			return jsNonTargetMatch
		},
		targetAnnotation: func(node *ast.Node) bool { return node.Kind == ast.KindArrayType || node.Kind == ast.KindTupleType },
	}
}()

var typedArrayNames = map[string]bool{
	"Int8Array": true, "Uint8Array": true, "Uint8ClampedArray": true, "Int16Array": true, "Uint16Array": true,
	"Int32Array": true, "Uint32Array": true, "Float32Array": true, "Float64Array": true, "BigInt64Array": true,
	"BigUint64Array": true, "Float16Array": true,
}

// knownNonIndexedCollectionTypeNames is is-array.js knownNonIndexedCollectionTypeNames.
var knownNonIndexedCollectionTypeNames = map[string]bool{
	"Map": true, "ReadonlyMap": true, "WeakMap": true, "Set": true, "ReadonlySet": true, "WeakSet": true,
	"URLSearchParams": true, "Headers": true, "FormData": true, "CanvasRenderingContext2D": true,
	"OffscreenCanvasRenderingContext2D": true,
}

// isTypedArrayFactory is is-array.js isTypedArrayFactory: `Uint8Array.from(…)` and `Uint8Array.of(…)`.
func isTypedArrayFactory(node *ast.Node) bool {
	return unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: []string{"from", "of"}, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) &&
		node.Expression().Expression().Kind == ast.KindIdentifier && typedArrayNames[node.Expression().Expression().Text()]
}

// isArrayNode is is-array.js isArrayNode (lines 72-97).
func isArrayNode(r *runner, node *ast.Node, isTarget func(*ast.Node) bool) bool {
	if node.Kind == ast.KindArrayLiteralExpression || r.isRestParameter(node) {
		return true
	}
	if unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: []string{"from", "of"}, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) &&
		node.Expression().Expression().Kind == ast.KindIdentifier && node.Expression().Expression().Text() == "Array" {
		return true
	}
	if unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: []string{"keys", "values", "entries", "getOwnPropertyNames", "getOwnPropertySymbols"}, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) &&
		node.Expression().Expression().Kind == ast.KindIdentifier && node.Expression().Expression().Text() == "Object" {
		return true
	}
	return unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{Methods: []string{"copyWithin", "fill", "reverse", "sort", "toReversed", "toSorted", "toSpliced", "with"}, OptionalCall: unicorn_shared.No, OptionalMember: unicorn_shared.No}) &&
		isTarget(node.Expression().Expression())
}

// isRestParameter is is-array.js isRestParameter (lines 60-70): a rest binding that is never written.
func (r *runner) isRestParameter(node *ast.Node) bool {
	if node.Kind != ast.KindIdentifier {
		return false
	}
	variable := r.variableOf(node)
	if variable == nil || len(variable.defs) != 1 {
		return false
	}
	definition := variable.defs[0]
	if definition.kind != defParameter || definition.param == nil || definition.param.AsParameterDeclaration().DotDotDotToken == nil {
		return false
	}
	for _, ref := range variable.refs {
		if ref.isWrite {
			return false
		}
	}
	return true
}

// isIndexedCollectionExpr is isIndexedCollection(node, context): the array checker over a node.
func (r *runner) isIndexedCollectionExpr(node *ast.Node) bool {
	return r.getType(node, arraySpec, map[*ast.Symbol]bool{}) == jsTargetMatch
}
