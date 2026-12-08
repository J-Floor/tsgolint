package unicorn_consistent_boolean_name

import (
	"math"
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Ports of the expression and variable half of consistent-boolean-name.js (lines 644-660,
// 1813-2250 and 2530-2632 for the suggestion names). Upstream function names are kept.

// isNonBooleanExpressionKind is upstream `nonBooleanExpressionTypes` (ESTree ArrayExpression,
// BinaryExpression, ObjectExpression, ClassExpression, NewExpression, TemplateLiteral,
// UnaryExpression, UpdateExpression). Logical, assignment and comma operators are not in the list.
func isNonBooleanExpressionKind(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindArrayLiteralExpression, ast.KindObjectLiteralExpression, ast.KindClassExpression,
		ast.KindNewExpression, ast.KindTemplateExpression, ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTypeOfExpression, ast.KindVoidExpression, ast.KindDeleteExpression,
		ast.KindPrefixUnaryExpression, ast.KindPostfixUnaryExpression:
		return true
	case ast.KindBinaryExpression:
		kind := node.AsBinaryExpression().OperatorToken.Kind
		return !isLogicalOperator(kind) && !isAssignmentOperator(kind) && kind != ast.KindCommaToken
	}
	return false
}

// isFunctionValue is upstream `isFunction` (consistent-boolean-name.js lines 120-128).
func isFunctionValue(node *ast.Node) bool {
	if node == nil {
		return false
	}
	// ESTree gives methods and accessors a FunctionExpression value, so they are functions here too.
	switch node.Kind {
	case ast.KindArrowFunction, ast.KindFunctionDeclaration, ast.KindFunctionExpression,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

// getFunctionValue is upstream getFunctionValue: a function through non-null and satisfies wrappers.
// Parentheses are transparent, as ESTree has no node for them.
func getFunctionValue(node *ast.Node) *ast.Node {
	for node != nil && (node.Kind == ast.KindNonNullExpression || node.Kind == ast.KindSatisfiesExpression || node.Kind == ast.KindParenthesizedExpression) {
		node = exprOf(node)
	}
	if isFunctionValue(node) {
		return node
	}
	return nil
}

// staticValueOf is the static value of an expression with no side effects (get-static-value.js,
// getStaticValueIfNoSideEffects). Gap: the subset here covers literals, unary and binary operators,
// logical and conditional expressions, and const aliases. Other expressions have no static value.
func staticValueOf(node *ast.Node, visited map[*ast.Symbol]bool, r *runner) (any, bool) {
	if node == nil {
		return nil, false
	}
	switch node.Kind {
	case ast.KindTrueKeyword:
		return true, true
	case ast.KindFalseKeyword:
		return false, true
	case ast.KindNullKeyword:
		return nil, true
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return node.Text(), true
	case ast.KindNumericLiteral:
		value, err := strconv.ParseFloat(node.Text(), 64)
		return value, err == nil
	case ast.KindParenthesizedExpression, ast.KindAsExpression, ast.KindTypeAssertionExpression,
		ast.KindSatisfiesExpression, ast.KindNonNullExpression:
		return staticValueOf(exprOf(node), visited, r)
	case ast.KindPrefixUnaryExpression:
		value, ok := staticValueOf(node.AsPrefixUnaryExpression().Operand, visited, r)
		if !ok {
			return nil, false
		}
		switch node.AsPrefixUnaryExpression().Operator {
		case ast.KindExclamationToken:
			return !truthy(value), true
		case ast.KindMinusToken:
			if number, isNumber := value.(float64); isNumber {
				return -number, true
			}
		}
		return nil, false
	case ast.KindConditionalExpression:
		conditional := node.AsConditionalExpression()
		condition, ok := staticValueOf(conditional.Condition, visited, r)
		if !ok {
			return nil, false
		}
		if truthy(condition) {
			return staticValueOf(conditional.WhenTrue, visited, r)
		}
		return staticValueOf(conditional.WhenFalse, visited, r)
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		left, leftOk := staticValueOf(binary.Left, visited, r)
		if !leftOk {
			return nil, false
		}
		switch binary.OperatorToken.Kind {
		case ast.KindAmpersandAmpersandToken:
			if !truthy(left) {
				return left, true
			}
			return staticValueOf(binary.Right, visited, r)
		case ast.KindBarBarToken:
			if truthy(left) {
				return left, true
			}
			return staticValueOf(binary.Right, visited, r)
		}
		right, rightOk := staticValueOf(binary.Right, visited, r)
		if !rightOk {
			return nil, false
		}
		return staticBinary(binary.OperatorToken.Kind, left, right)
	case ast.KindIdentifier:
		if r == nil {
			return nil, false
		}
		initializer := r.constVariableInitializer(node)
		symbol := unicorn_shared.SymbolOfIdentifier(r.c, node)
		if initializer == nil || symbol == nil || visited[symbol] {
			return nil, false
		}
		visited[symbol] = true
		defer delete(visited, symbol)
		return staticValueOf(initializer, visited, r)
	}
	return nil, false
}

func truthy(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return typed != ""
	case float64:
		return typed != 0 && !math.IsNaN(typed)
	case nil:
		return false
	}
	return true
}

func staticBinary(kind ast.Kind, left any, right any) (any, bool) {
	switch kind {
	case ast.KindEqualsEqualsEqualsToken:
		return left == right, true
	case ast.KindExclamationEqualsEqualsToken:
		return left != right, true
	}
	leftNumber, leftIsNumber := left.(float64)
	rightNumber, rightIsNumber := right.(float64)
	if leftIsNumber && rightIsNumber {
		switch kind {
		case ast.KindLessThanToken:
			return leftNumber < rightNumber, true
		case ast.KindLessThanEqualsToken:
			return leftNumber <= rightNumber, true
		case ast.KindGreaterThanToken:
			return leftNumber > rightNumber, true
		case ast.KindGreaterThanEqualsToken:
			return leftNumber >= rightNumber, true
		case ast.KindPlusToken:
			return leftNumber + rightNumber, true
		case ast.KindMinusToken:
			return leftNumber - rightNumber, true
		}
	}
	return nil, false
}

// formatNumberKey is the property key String(number) for a static numeric key.
func formatNumberKey(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// checkerKind judges an expression by its checker type. Gap: upstream's createNamedTypeChecker and
// isIndexedCollection / isString read the type reference and the literal shape; here only the type
// symbol name and flags are read.
func (r *runner) checkerKind(node *ast.Node) string {
	if kind := r.jsdocKindOf(node); kind != kindNone {
		return kind
	}
	t := r.typeOf(node)
	if t == nil {
		return kindNone
	}
	name := ""
	if symbol := t.Symbol(); symbol != nil {
		name = symbol.Name
	}
	switch {
	case name == "Array" || name == "ReadonlyArray" || typedArrayName(name):
		return kindArray
	case name == "Map" || name == "ReadonlyMap" || name == "WeakMap" || name == "URLSearchParams" || name == "Headers" || name == "FormData":
		return kindKeyed
	case name == "RegExp":
		return kindRegexp
	case name == "Set" || name == "ReadonlySet":
		return kindSet
	case utils.IsTypeFlagSet(t, checker.TypeFlagsStringLike):
		return kindString
	case name == "WeakSet":
		return kindWeakSet
	}
	return kindNone
}

// isBooleanStaticValueNode: boolean static value, excluding the node kinds upstream skips.
func (r *runner) staticBooleanOf(node *ast.Node) (bool, bool) {
	value, ok := staticValueOf(node, map[*ast.Symbol]bool{}, r)
	if !ok {
		return false, false
	}
	boolean, isBool := value.(bool)
	return boolean, isBool
}

// getStaticExpressionBooleanState is upstream getStaticExpressionBooleanState (lines 1900-1915).
func (r *runner) getStaticExpressionBooleanState(node *ast.Node) string {
	if node.Kind == ast.KindIdentifier {
		return stateUnknown
	}
	value, ok := staticValueOf(node, map[*ast.Symbol]bool{}, r)
	if !ok || value == nil || r.hasJSDocumentTypeReference(node) {
		return stateUnknown
	}
	if _, isBool := value.(bool); isBool {
		return stateBoolean
	}
	return stateNonBoolean
}

// hasPotentiallyMutableExpression is upstream hasPotentiallyMutableExpression (lines 1917-1939).
func (r *runner) hasPotentiallyMutableExpression(node *ast.Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == ast.KindIdentifier {
		variable := r.variableOf(node)
		if variable == nil || len(variable.defs) != 1 {
			return false
		}
		definition := variable.defs[0]
		return definition.kind == defVariable && initOf(definition.node) != nil &&
			initOf(definition.node).Kind == ast.KindPropertyAccessExpression &&
			r.hasPotentiallyMutableExpression(initOf(definition.node))
	}
	if node.Kind != ast.KindPropertyAccessExpression && node.Kind != ast.KindElementAccessExpression {
		return false
	}
	object := exprOf(node)
	if object.Kind != ast.KindIdentifier {
		return false
	}
	variable := r.variableOf(object)
	if variable == nil || len(variable.defs) != 1 {
		return false
	}
	definition := variable.defs[0]
	return definition.kind == defVariable && initOf(definition.node) != nil &&
		initOf(definition.node).Kind == ast.KindObjectLiteralExpression
}

// getSimpleExpressionBooleanState is upstream getSimpleExpressionBooleanState (lines 1941-1943).
func getSimpleExpressionBooleanState(node *ast.Node) string {
	if isNonBooleanExpressionKind(node) {
		return stateNonBoolean
	}
	return stateUnknown
}

// getWrappedExpression is upstream getWrappedExpression (lines 1945-1953).
func getWrappedExpression(node *ast.Node) *ast.Node {
	switch node.Kind {
	case ast.KindAwaitExpression, ast.KindNonNullExpression, ast.KindParenthesizedExpression:
		return exprOf(node)
	case ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression:
		return exprOf(node)
	}
	return nil
}

// getDerivedExpressionBooleanState is upstream getDerivedExpressionBooleanState (lines 1955-1981).
func (r *runner) getDerivedExpressionBooleanState(node *ast.Node, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) string {
	if node.Kind == ast.KindIdentifier {
		if state, ok := r.getKnownIdentifierBooleanState(node, visited, functionValuesAreBoolean); ok {
			return state
		}
		return stateUnknown
	}
	if wrapped := getWrappedExpression(node); wrapped != nil {
		return r.getExpressionBooleanState(wrapped, visited, functionValuesAreBoolean)
	}
	switch node.Kind {
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch {
		case binary.OperatorToken.Kind == ast.KindEqualsToken:
			return r.getExpressionBooleanState(binary.Right, visited, functionValuesAreBoolean)
		case isAssignmentOperator(binary.OperatorToken.Kind):
			return stateUnknown
		case binary.OperatorToken.Kind == ast.KindCommaToken:
			return r.getExpressionBooleanState(binary.Right, visited, functionValuesAreBoolean)
		}
	case ast.KindConditionalExpression:
		conditional := node.AsConditionalExpression()
		return combineBooleanStates([]string{
			r.getExpressionBooleanState(conditional.WhenTrue, visited, functionValuesAreBoolean),
			r.getExpressionBooleanState(conditional.WhenFalse, visited, functionValuesAreBoolean),
		})
	}
	return stateUnknown
}

// getExpressionBooleanState is upstream getExpressionBooleanState (lines 1983-2051).
func (r *runner) getExpressionBooleanState(node *ast.Node, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) string {
	if node == nil {
		return stateUnknown
	}
	if isFunctionValue(node) {
		if functionValuesAreBoolean {
			return r.getFunctionBooleanState(node, visited)
		}
		return stateNonBoolean
	}
	if node.Kind == ast.KindIdentifier && (r.hasJSDocumentTypeReference(node) || r.typeInformationHasCallSignatures(node)) {
		if state, ok := r.getKnownIdentifierBooleanState(node, visited, functionValuesAreBoolean); ok {
			return state
		}
	}
	typeState := newTypeState()
	annotation := typeAnnotationOf(node)
	if !r.hasUnresolvedTypeParameterReference(annotation, &typeState, node, false) {
		if functionValuesAreBoolean {
			if state := r.getFunctionReturnTypeInformationBooleanState(node, false); state != stateUnknown {
				return state
			}
			if r.getFunctionReturnTypeInformationBooleanState(node, true) == stateBoolean {
				return stateUnknown
			}
		}
		if state := r.getTypeInformationBooleanState(node, functionValuesAreBoolean, true); state != stateUnknown {
			return state
		}
	}
	if state := r.getDirectTypeAnnotationBooleanState(annotation, stateFrom(boolPtr(functionValuesAreBoolean), nil)); state != stateUnknown {
		return state
	}
	if !r.hasPotentiallyMutableExpression(node) && r.isBooleanExpression(node, visited) {
		return stateBoolean
	}
	if state := r.getStaticExpressionBooleanState(node); state != stateUnknown {
		return state
	}
	if state := getSimpleExpressionBooleanState(node); state != stateUnknown {
		return state
	}
	return r.getDerivedExpressionBooleanState(node, visited, functionValuesAreBoolean)
}

// getKnownIdentifierBooleanState is upstream getKnownIdentifierBooleanState (lines 1891-1898).
// ok is false where upstream returns undefined.
func (r *runner) getKnownIdentifierBooleanState(node *ast.Node, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) (string, bool) {
	variable := r.variableOf(node)
	if variable == nil || (getSupportedVariableDefinition(variable) == nil && getFunctionDefinitions(variable) == nil) {
		return "", false
	}
	return r.getVariableBooleanState(variable, visited, functionValuesAreBoolean), true
}

// getFunctionBooleanState is upstream getFunctionBooleanState (lines 1813-1872).
func (r *runner) getFunctionBooleanState(node *ast.Node, visited map[*ast.Symbol]bool) string {
	if generatorToken(node) != nil {
		return stateNonBoolean
	}
	async := hasAsyncModifier(node)
	if annotation := r.jsdocFunctionReturn(node); annotation != nil {
		state := stateUnknown
		if !async {
			state = jsBooleanState(annotation, true, false)
		}
		if state == stateUnknown {
			return r.getFunctionReturnTypeInformationBooleanState(node, false)
		}
		return state
	}
	stateFromReturnType := r.getPromisedReturnTypeBooleanState(node.Type())
	if stateFromReturnType != stateUnknown {
		return stateFromReturnType
	}
	if r.hasUnresolvedTypeParameterReference(node.Type(), &typeState{}, node, false) {
		return r.getFunctionReturnTypeInformationBooleanState(node, true)
	}
	return r.getFunctionBooleanStateRest(node, async, visited)
}

// getFunctionBooleanStateRest is the remainder of upstream getFunctionBooleanState (lines 1835-1872),
// split only to keep each function within a readable size.
func (r *runner) getFunctionBooleanStateRest(node *ast.Node, async bool, visited map[*ast.Symbol]bool) string {
	stateFromDirectReturnType := stateUnknown
	if !async {
		stateFromDirectReturnType = r.getTypeAnnotationBooleanState(node.Type(), stateFrom(boolPtr(false), nil))
	}
	if stateFromDirectReturnType == stateBoolean {
		return stateBoolean
	}
	if r.getPromisedTypeAnnotationBooleanState(node.Type(), stateFrom(boolPtr(false), nil)) == stateBoolean {
		return stateUnknown
	}
	stateFromTypeInformation := stateUnknown
	if !async {
		stateFromTypeInformation = r.getTypeInformationBooleanState(node, true, true)
	}
	if stateFromTypeInformation == stateBoolean {
		return stateBoolean
	}
	if state := r.getFunctionReturnTypeInformationBooleanState(node, false); state != stateUnknown {
		return state
	}
	if state := r.getFunctionReturnTypeInformationBooleanState(node, true); state != stateUnknown {
		if state == stateNonBoolean {
			return stateNonBoolean
		}
		return stateUnknown
	}
	if stateFromDirectReturnType != stateUnknown {
		return stateFromDirectReturnType
	}
	if async && r.hasNullableType(node) {
		return stateUnknown
	}
	if stateFromTypeInformation != stateUnknown {
		return stateFromTypeInformation
	}
	return r.getFunctionBodyBooleanState(node, visited)
}

// getPromisedReturnTypeBooleanState is upstream getPromisedReturnTypeBooleanState (lines 2373-2390).
func (r *runner) getPromisedReturnTypeBooleanState(typeNode *ast.Node) string {
	defaultState := newTypeState()
	if r.hasUnresolvedTypeParameterReference(typeNode, &defaultState, typeNode, false) {
		return stateUnknown
	}
	if typeNode != nil && r.isCallableTypeAnnotation(typeNode, newTypeState(), map[*ast.Node]bool{}) {
		return stateNonBoolean
	}
	state := r.getPromisedTypeAnnotationBooleanState(typeNode, stateFrom(boolPtr(false), boolPtr(false)))
	if state != stateUnknown {
		return state
	}
	if r.getPromisedTypeAnnotationBooleanState(typeNode, stateFrom(boolPtr(false), nil)) == stateNonBoolean {
		return stateNonBoolean
	}
	return stateUnknown
}

// getFunctionBodyBooleanState is upstream getFunctionBodyBooleanState (lines 1874-1889).
func (r *runner) getFunctionBodyBooleanState(node *ast.Node, visited map[*ast.Symbol]bool) string {
	if node.Body() == nil {
		return stateUnknown
	}
	if returnExpression := functionReturnExpression(node); returnExpression != nil {
		return r.getExpressionBooleanState(returnExpression, visited, false)
	}
	statements := node.Body().Statements()
	if node.Body().Kind != ast.KindBlock {
		return stateUnknown
	}
	if len(statements) == 0 || (len(statements) == 1 && statements[0].Kind == ast.KindReturnStatement) {
		return stateNonBoolean
	}
	return stateUnknown
}

// getDefinitionBooleanState is upstream getDefinitionBooleanState (lines 2145-2174).
func (r *runner) getDefinitionBooleanState(definition definition, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) string {
	annotation := r.definitionValueTag(definition)
	if annotation != nil {
		state := jsBooleanState(annotation, true, functionValuesAreBoolean)
		if state == stateUnknown {
			return r.getTypeInformationBooleanState(definition.name, functionValuesAreBoolean, true)
		}
		return state
	}
	if stateFromTypeAnnotation := r.getDirectTypeAnnotationBooleanState(declaredTypeOfName(definition.name), stateFrom(boolPtr(functionValuesAreBoolean), nil)); stateFromTypeAnnotation != stateUnknown {
		return stateFromTypeAnnotation
	}
	switch definition.kind {
	case defParameter:
		return r.getParameterBooleanState(definition, visited, functionValuesAreBoolean)
	case defVariable:
		if forStatement := definition.node.Parent; forStatement != nil && forStatement.Parent != nil &&
			forStatement.Parent.Kind == ast.KindForInStatement {
			return stateNonBoolean
		}
		return r.getExpressionBooleanState(initOf(definition.node), visited, functionValuesAreBoolean)
	}
	if functionValuesAreBoolean {
		return r.getFunctionBooleanState(definition.node, visited)
	}
	return stateNonBoolean
}

// getParameterBooleanState is upstream getParameterBooleanState (lines 2100-2110).
func (r *runner) getParameterBooleanState(definition definition, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) string {
	if !isFunctionValue(definition.node) {
		return stateUnknown
	}
	parameter := definition.param
	if parameter == nil || initOf(parameter) == nil {
		return stateUnknown
	}
	return r.getExpressionBooleanState(initOf(parameter), visited, functionValuesAreBoolean)
}

// declaredTypeOfName is ESTree `name.typeAnnotation` for a binding identifier. A rest parameter's
// annotation sits on the RestElement, not on the identifier, so it is not read.
func declaredTypeOfName(name *ast.Node) *ast.Node {
	if name == nil || name.Parent == nil {
		return nil
	}
	parent := name.Parent
	switch parent.Kind {
	case ast.KindVariableDeclaration, ast.KindPropertyDeclaration:
		if parent.Name() == name {
			return parent.Type()
		}
	case ast.KindParameter:
		if parent.Name() == name && parent.AsParameterDeclaration().DotDotDotToken == nil {
			return parent.Type()
		}
	}
	return nil
}

// getReferenceWriteBooleanState is upstream getReferenceWriteBooleanState (lines 2176-2195).
// The identifier's parent stands in for ESTree `reference.identifier.parent`.
func (r *runner) getReferenceWriteBooleanState(ref reference, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) string {
	parent := ref.identifier.Parent
	if parent.Kind == ast.KindForInStatement || isUpdateOperator(parent) {
		return stateNonBoolean
	}
	if parent.Kind == ast.KindBinaryExpression {
		operator := parent.AsBinaryExpression().OperatorToken.Kind
		if isAssignmentOperator(operator) && operator != ast.KindEqualsToken && !isLogicalAssignment(operator) {
			return stateNonBoolean
		}
	}
	if parent.Kind != ast.KindBinaryExpression || !isAssignmentOperator(parent.AsBinaryExpression().OperatorToken.Kind) ||
		parent.AsBinaryExpression().Left != ref.identifier {
		return stateUnknown
	}
	return r.getExpressionBooleanState(ref.writeExpr, visited, functionValuesAreBoolean)
}

func isLogicalAssignment(kind ast.Kind) bool {
	return kind == ast.KindAmpersandAmpersandEqualsToken || kind == ast.KindBarBarEqualsToken || kind == ast.KindQuestionQuestionEqualsToken
}

// getVariableBooleanState is upstream getVariableBooleanState (lines 2197-2249).
func (r *runner) getVariableBooleanState(variable *scopeVariable, visited map[*ast.Symbol]bool, functionValuesAreBoolean bool) string {
	if variable == nil || visited[variable.symbol] {
		return stateUnknown
	}
	visited[variable.symbol] = true
	defer delete(visited, variable.symbol)

	functionDefinitions := getFunctionDefinitions(variable)
	definition := getSupportedVariableDefinition(variable)
	if functionDefinitions == nil && definition == nil {
		return stateUnknown
	}

	var result string
	switch {
	case functionDefinitions != nil && !functionValuesAreBoolean:
		result = stateNonBoolean
	case functionDefinitions != nil:
		if hasGeneratorFunctionImplementation(variable.defs) {
			result = stateNonBoolean
		} else {
			var states []string
			for _, fn := range functionDefinitions {
				states = append(states, r.getFunctionBooleanState(fn.node, visited))
			}
			result = combineBooleanStates(states)
		}
	default:
		result = r.getDefinitionBooleanState(*definition, visited, functionValuesAreBoolean)
	}

	var writeStates []string
	for _, ref := range variable.refs {
		if ref.writeExpr != nil || ref.identifier.Parent.Kind == ast.KindForInStatement || isUpdateOperator(ref.identifier.Parent) {
			writeStates = append(writeStates, r.getReferenceWriteBooleanState(ref, visited, functionValuesAreBoolean))
		}
	}
	if len(writeStates) > 0 {
		result = combineVariableBooleanStates(append([]string{result}, writeStates...))
	}
	if result == stateUnknown && functionValuesAreBoolean && r.isBooleanVariable(variable, visited) {
		result = stateBoolean
	}
	return result
}

// combineVariableBooleanStates is upstream combineVariableBooleanStates (lines 644-650).
func combineVariableBooleanStates(states []string) string {
	for _, state := range states {
		if state == stateNonBoolean {
			return stateNonBoolean
		}
	}
	return combineBooleanStates(states)
}

// isBooleanVariable is upstream isBooleanVariable (lines 2053-2098).
func (r *runner) isBooleanVariable(variable *scopeVariable, visited map[*ast.Symbol]bool) bool {
	if functionDefinitions := getFunctionDefinitions(variable); functionDefinitions != nil {
		if hasGeneratorFunctionImplementation(variable.defs) {
			return false
		}
		for _, definition := range functionDefinitions {
			if !r.isBooleanFunctionDefinition(definition) {
				return false
			}
		}
		return true
	}
	definition := getSupportedVariableDefinition(variable)
	if definition == nil {
		return false
	}
	name := definition.name
	if declaredTypeOfName(name) != nil || r.definitionValueTag(*definition) != nil {
		return r.isBooleanTypeAnnotatedValue(*definition)
	}
	if definition.kind == defParameter {
		if !isFunctionValue(definition.node) {
			return false
		}
		parameter := definition.param
		return parameter != nil && initOf(parameter) != nil && r.isBooleanExpression(initOf(parameter), map[*ast.Symbol]bool{})
	}
	if !r.hasPotentiallyMutableExpression(name) && r.isBooleanExpression(name, map[*ast.Symbol]bool{}) {
		return true
	}
	if definition.kind == defVariable {
		if r.hasPotentiallyMutableExpression(initOf(definition.node)) {
			return false
		}
		return r.isBooleanValue(initOf(definition.node), visited)
	}
	return definition.kind == defFunctionName && r.isBooleanFunctionDefinition(*definition)
}

// isBooleanValue is upstream isBooleanValue (lines 448-461).
func (r *runner) isBooleanValue(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if functionNode := getFunctionValue(node); functionNode != nil {
		return r.isBooleanFunctionValue(functionNode)
	}
	return (r.isBooleanFunctionReference(node, map[*ast.Symbol]bool{}) ||
		r.isBooleanReturningFunctionReference(node) ||
		r.getFunctionReturnTypeInformationBooleanState(node, false) == stateBoolean) &&
		r.getExpressionBooleanState(node, visited, true) == stateBoolean ||
		r.isBooleanExpression(node, map[*ast.Symbol]bool{})
}

// isBooleanFunctionDefinition is upstream isBooleanFunctionDefinition (lines 402-405).
func (r *runner) isBooleanFunctionDefinition(definition definition) bool {
	return definition.kind == defFunctionName && isFunctionValue(definition.node) && r.isBooleanFunctionValue(definition.node)
}

// isBooleanFunctionValue is upstream isBooleanFunctionValue (lines 369-400).
func (r *runner) isBooleanFunctionValue(node *ast.Node) bool {
	if generatorToken(node) != nil {
		return false
	}
	if annotation := r.jsdocFunctionReturn(node); annotation != nil {
		state := jsBooleanState(annotation, false, false)
		return (!hasAsyncModifier(node) && state == stateBoolean) ||
			(state == stateUnknown && r.getFunctionReturnTypeInformationBooleanState(node, false) == stateBoolean)
	}
	if r.hasBooleanReturnType(node) {
		return true
	}
	if hasAsyncModifier(node) {
		return false
	}
	if node.Type() != nil &&
		r.getTypeAnnotationBooleanState(node.Type(), stateFrom(boolPtr(false), nil)) != stateBoolean &&
		r.getTypeInformationBooleanState(node, true, true) != stateBoolean {
		return false
	}
	return r.getDirectTypeAnnotationBooleanState(node.Type(), stateFrom(boolPtr(false), boolPtr(false))) == stateBoolean ||
		r.isBooleanFunction(node, map[*ast.Symbol]bool{})
}

// hasBooleanReturnType is upstream hasBooleanReturnType (lines 312-314).
func (r *runner) hasBooleanReturnType(node *ast.Node) bool {
	return r.getPromisedReturnTypeBooleanState(node.Type()) == stateBoolean ||
		r.getFunctionReturnTypeInformationBooleanState(node, false) == stateBoolean
}

// jsdocFunctionReturn is upstream getJSDocumentFunctionReturnType (lines 316-322).
func (r *runner) jsdocFunctionReturn(node *ast.Node) *jsAnnotation {
	annotation := r.returnAnnotation(node)
	// A documented Promise or PromiseLike return is left to the native return path (treatMixedUnionAsTarget).
	if annotation != nil && jsDocumentType(annotation, jsTypeOptions{targets: jsPromiseTargets, treatMixedUnionAsTarget: true}) == jsTargetMatch {
		return nil
	}
	return annotation
}

// isBooleanTypeAnnotatedValue is upstream isBooleanTypeAnnotatedValue (lines 1086-1110).
func (r *runner) isBooleanTypeAnnotatedValue(definition definition) bool {
	name := definition.name
	annotationNode := declaredTypeOfName(name)
	if annotationNode == nil {
		annotation := r.definitionValueTag(definition)
		if annotation == nil {
			return false
		}
		// upstream getJSDocumentBooleanState({...annotation, optional: false}, {functionTypesAreBoolean: true}):
		// nullish members are not dropped here.
		state := jsBooleanState(&jsAnnotation{typ: annotation.typ}, false, true)
		return state == stateBoolean || (state == stateUnknown && r.getTypeInformationBooleanState(name, true, false) == stateBoolean)
	}
	if r.hasMissingRequiredTypeArguments(annotationNode) {
		return false
	}
	return r.isBooleanTypeAnnotation(annotationNode, map[*ast.Symbol]bool{}) ||
		r.isBooleanFunctionLikeTypeAnnotation(annotationNode) ||
		(!r.isFunctionTypeAnnotation(annotationNode) &&
			r.getDirectTypeAnnotationBooleanState(annotationNode, stateFrom(boolPtr(true), boolPtr(false))) == stateBoolean)
}

// isBooleanFunctionLikeTypeAnnotation is upstream isBooleanFunctionLikeTypeAnnotation (lines 361-367).
func (r *runner) isBooleanFunctionLikeTypeAnnotation(node *ast.Node) bool {
	return r.isBooleanFunctionTypeAnnotation(node, map[*ast.Symbol]bool{}) ||
		r.getFunctionTypeAnnotationBooleanState(node, stateFrom(boolPtr(true), nil)) == stateBoolean ||
		(r.isCallableTypeAnnotation(node, newTypeState(), map[*ast.Node]bool{}) &&
			r.getDirectTypeAnnotationBooleanState(node, stateFrom(nil, boolPtr(false))) == stateBoolean)
}

// isFunctionTypeAnnotationNode is the function-type check upstream uses through isFunctionTypeAnnotation.
func (r *runner) isFunctionTypeAnnotation(node *ast.Node) bool {
	return isFunctionTypeAnnotation(node, r)
}

// getSupportedVariableDefinition is upstream getSupportedVariableDefinition (lines 463-481).
func getSupportedVariableDefinition(variable *scopeVariable) *definition {
	if len(variable.defs) != 1 {
		return nil
	}
	definition := variable.defs[0]
	if definition.kind != defVariable && definition.kind != defParameter && definition.kind != defFunctionName {
		return nil
	}
	if definition.name == nil || definition.name.Kind != ast.KindIdentifier {
		return nil
	}
	return &definition
}

// getFunctionDefinitions is upstream getFunctionDefinitions (lines 500-510). Overload declarations
// are the defs whose node is a bodiless function declaration.
func getFunctionDefinitions(variable *scopeVariable) []definition {
	if len(variable.defs) <= 1 {
		return nil
	}
	for _, definition := range variable.defs {
		if definition.kind != defFunctionName {
			return nil
		}
	}
	var overloads []definition
	for _, definition := range variable.defs {
		if definition.node.Body() == nil {
			overloads = append(overloads, definition)
		}
	}
	if len(overloads) > 0 {
		return overloads
	}
	return variable.defs
}

// hasGeneratorFunctionImplementation is upstream hasGeneratorFunctionImplementation (lines 512-514).
func hasGeneratorFunctionImplementation(definitions []definition) bool {
	for _, definition := range definitions {
		if isFunctionValue(definition.node) && generatorToken(definition.node) != nil {
			return true
		}
	}
	return false
}
