package unicorn_consistent_boolean_name

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Port of utils/is-boolean.js. Upstream's ESTree node types are mapped to typescript-go kinds:
// LogicalExpression, AssignmentExpression and SequenceExpression are BinaryExpression with the
// matching operator; UpdateExpression is a ++/-- unary. Each Go function names the upstream
// function it ports, with its line range in is-boolean.js.
//
// Gap: type-helpers.js (createTypeCheckers, getType) and is-array.js / is-string.js are only
// approximated by checkerKind, which judges the checker type by its symbol name.

// booleanBinaryOperators is `booleanBinaryOperators` (is-boolean.js lines 22-33).
func isBooleanBinaryOperator(kind ast.Kind) bool {
	switch kind {
	case ast.KindGreaterThanToken, ast.KindGreaterThanEqualsToken, ast.KindLessThanToken, ast.KindLessThanEqualsToken,
		ast.KindEqualsEqualsToken, ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsToken,
		ast.KindExclamationEqualsEqualsToken, ast.KindInKeyword, ast.KindInstanceOfKeyword:
		return true
	}
	return false
}

// unwrapTypeScriptExpression is upstream unwrapTypeScriptExpression: TS-only wrappers
// (`as`, `<T>`, `satisfies`, `!`) and parentheses.
func unwrapTypeScriptExpression(node *ast.Node) *ast.Node {
	for node != nil {
		switch node.Kind {
		case ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression,
			ast.KindNonNullExpression, ast.KindParenthesizedExpression:
			node = exprOf(node)
			continue
		}
		return node
	}
	return nil
}

// isChainExpression is ESTree's ChainExpression: the outermost node of an optional chain.
func isChainExpression(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression, ast.KindCallExpression:
	default:
		return false
	}
	if node.Flags&ast.NodeFlagsOptionalChain == 0 {
		return false
	}
	parent := node.Parent
	if parent == nil {
		return true
	}
	switch parent.Kind {
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression, ast.KindCallExpression:
		return exprOf(parent) != node || parent.Flags&ast.NodeFlagsOptionalChain == 0
	}
	return true
}

// unwrapChainAndTypeScriptExpression is upstream unwrapChainAndTypeScriptExpression.
func unwrapChainAndTypeScriptExpression(node *ast.Node) *ast.Node {
	node = unwrapTypeScriptExpression(node)
	if node != nil && isChainExpression(node) {
		return node
	}
	return node
}

// jsdocTypeAnnotation is upstream getJSDocumentTypeAnnotation for a node.
func (r *runner) jsdocTypeAnnotation(node *ast.Node) *jsAnnotation {
	if node.Kind == ast.KindIdentifier {
		return r.jsdocDeclarationAnnotation(node)
	}
	return tagAnnotation(r.documentationTags(node), func(tag jsdocTag) bool { return tag.name == "type" })
}

// typeAnnotationOf is ESTree `node.typeAnnotation`: a declared binding's type, or an assertion's type.
func typeAnnotationOf(node *ast.Node) *ast.Node {
	switch node.Kind {
	case ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression:
		return node.Type()
	case ast.KindIdentifier:
		parent := node.Parent
		if parent != nil && (parent.Kind == ast.KindVariableDeclaration || parent.Kind == ast.KindParameter ||
			parent.Kind == ast.KindPropertyDeclaration) && parent.Name() == node {
			return parent.Type()
		}
	}
	return nil
}

// isBooleanStaticValue is upstream isBooleanStaticValue (lines 58-70).
func (r *runner) isBooleanStaticValue(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindTrueKeyword, ast.KindFalseKeyword:
		return true
	case ast.KindArrayLiteralExpression, ast.KindArrowFunction, ast.KindClassExpression, ast.KindFunctionExpression,
		ast.KindNewExpression, ast.KindObjectLiteralExpression, ast.KindTaggedTemplateExpression,
		ast.KindTemplateExpression, ast.KindNoSubstitutionTemplateLiteral:
		return false
	}
	value, ok := staticValueOf(node, map[*ast.Symbol]bool{}, r)
	_, isBool := value.(bool)
	return ok && isBool
}

// isBooleanTypeScriptType is upstream isBooleanTypeScriptType (lines 72-84).
func (r *runner) isBooleanTypeScriptType(t *checker.Type, visited map[*checker.Type]bool) bool {
	if t.IsUnion() {
		for _, part := range utils.UnionTypeParts(t) {
			if !r.isBooleanTypeScriptType(part, visited) {
				return false
			}
		}
		return true
	}
	if constraint := r.c.GetBaseConstraintOfType(t); constraint != nil && constraint != t {
		return r.isBooleanTypeScriptType(constraint, visited)
	}
	switch r.c.TypeToString(t) {
	case "boolean", "true", "false":
		return true
	}
	return false
}

// hasStrictNullChecks is upstream hasStrictNullChecks (utils/types.js lines 44-47), evaluated on the
// program's effective options as typescript-go computes them (TS 7: an unset `strict` is true).
func (r *runner) hasStrictNullChecks() bool {
	if r.ctx.Program == nil {
		return false
	}
	options := r.ctx.Program.Options()
	return options.GetStrictOptionValue(options.StrictNullChecks)
}

// hasBooleanType is upstream hasBooleanType (is-boolean.js lines 278-284).
func (r *runner) hasBooleanType(node *ast.Node) bool {
	return r.isBooleanTypeScriptType(r.typeOf(node), map[*checker.Type]bool{}) && !r.isKnownNonBoolean(node)
}

// isKnownNonBoolean is `isKnownNonBoolean` (is-boolean.js lines 147-150): the checker type is
// Array, ReadonlyArray, Promise or PromiseLike.
func (r *runner) isKnownNonBoolean(node *ast.Node) bool {
	t := r.typeOf(node)
	if t == nil || t.Symbol() == nil {
		return false
	}
	switch t.Symbol().Name {
	case "Array", "ReadonlyArray", "Promise", "PromiseLike":
		return true
	}
	return false
}

// isBooleanTypeInformation is upstream isBooleanTypeInformation (lines 286-322).
func (r *runner) isBooleanTypeInformation(node *ast.Node) bool {
	if !r.hasBooleanType(node) {
		return false
	}
	operand := node
	if node.Kind == ast.KindAwaitExpression {
		operand = exprOf(node)
	}
	binding := operand
	if operand.Kind == ast.KindBinaryExpression && isLogicalOperator(operand.AsBinaryExpression().OperatorToken.Kind) {
		binding = unwrapChainAndTypeScriptExpression(operand.AsBinaryExpression().Left)
	}
	if binding.Kind == ast.KindIdentifier {
		symbol := unicorn_shared.SymbolOfIdentifier(r.c, binding)
		// TypeScript can retain a narrowed type across a call that writes to the binding.
		if symbol != nil {
			for _, ref := range r.references(symbol) {
				if referenceOf(ref).isWrite && variableScopeNode(ref) != variableScopeNode(symbol.ValueDeclaration) {
					return false
				}
			}
		}
		if binding == operand && !r.hasStrictNullChecks() {
			annotation := r.jsdocTypeAnnotation(binding)
			return !r.variableHasNullableDefinition(symbol) &&
				!(annotation != nil && jsBooleanState(annotation, true, true) == stateBoolean)
		}
	}
	if binding.Kind != ast.KindPropertyAccessExpression && binding.Kind != ast.KindElementAccessExpression {
		return true
	}
	return r.hasBooleanPropertyType(node, binding)
}

// variableHasNullableDefinition: a definition that is optional or annotated with a nullish type
// (upstream `variable.defs.some(({name}) => name.optional || hasNullishTypeAnnotation(...))`).
func (r *runner) variableHasNullableDefinition(symbol *ast.Symbol) bool {
	if symbol == nil {
		return false
	}
	for _, declaration := range symbol.Declarations {
		if declaration.Kind == ast.KindParameter && declaration.QuestionToken() != nil {
			return true
		}
		if declaration.Type() != nil && r.hasNullishTypeAnnotation(declaration.Type(), map[*ast.Symbol]bool{}) {
			return true
		}
	}
	return false
}

func isLogicalOperator(kind ast.Kind) bool {
	return kind == ast.KindAmpersandAmpersandToken || kind == ast.KindBarBarToken || kind == ast.KindQuestionQuestionToken
}

// hasBooleanPropertyType is upstream hasBooleanPropertyType (lines 169-234), with the property
// lookup done through the checker. The static names come from getStablePropertyName.
func (r *runner) hasBooleanPropertyType(expression *ast.Node, operand *ast.Node) bool {
	strict := r.hasStrictNullChecks()
	hasFallback := expression.Kind == ast.KindBinaryExpression && isLogicalOperator(expression.AsBinaryExpression().OperatorToken.Kind)
	isKnownProperty := func(property *ast.Symbol) bool {
		if property == nil || (!hasFallback && property.Flags&ast.SymbolFlagsOptional != 0) {
			return false
		}
		if strict {
			t := r.c.GetTypeOfSymbol(property)
			if expression.Kind == ast.KindAwaitExpression {
				t = r.promisedTypeOf(t)
			} else if hasFallback {
				t = r.c.GetNonNullableType(t)
			}
			return t != nil && r.isBooleanTypeScriptType(t, map[*checker.Type]bool{})
		}
		// Only the linted file has ESTree nodes, so a declaration from another file has no annotation to read.
		declaration := property.ValueDeclaration
		if declaration == nil || declaration.Type() == nil || sourceFileOf(declaration) != r.file {
			return false
		}
		return r.isBooleanTypeAnnotation(declaration.Type(), map[*ast.Symbol]bool{})
	}

	name := stablePropertyName(operand, r)
	if name == "" {
		return false
	}
	receiver := unwrapTypeScriptExpression(exprOf(operand))
	if receiver.Kind == ast.KindPropertyAccessExpression || receiver.Kind == ast.KindElementAccessExpression || isChainExpression(receiver) {
		return false
	}
	var receiverType *checker.Type
	if receiver.Kind == ast.KindIdentifier {
		if symbol := unicorn_shared.SymbolOfIdentifier(r.c, receiver); symbol != nil {
			receiverType = r.c.GetTypeOfSymbol(symbol)
		}
	}
	if receiverType == nil {
		receiverType = r.typeOf(receiver)
	}
	if hasFallback {
		receiverType = r.c.GetNonNullableType(receiverType)
	}
	receiverType = r.c.GetApparentType(receiverType)
	receiverTypes := []*checker.Type{receiverType}
	if receiverType.IsUnion() {
		receiverTypes = utils.UnionTypeParts(receiverType)
	}
	for _, t := range receiverTypes {
		if !isKnownProperty(r.c.GetPropertyOfType(t, name)) {
			return false
		}
	}
	return true
}

// stablePropertyName is upstream getStablePropertyName (lines 105-116) for a non-computed name or
// a static computed key.
func stablePropertyName(node *ast.Node, r *runner) string {
	if node.Kind == ast.KindPropertyAccessExpression {
		return node.Name().Text()
	}
	if node.Kind != ast.KindElementAccessExpression {
		return ""
	}
	value, ok := staticValueOf(node.AsElementAccessExpression().ArgumentExpression, map[*ast.Symbol]bool{}, r)
	if !ok {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case float64:
		return formatNumberKey(typed)
	}
	return ""
}

// isBooleanTypeAnnotation is upstream isBooleanTypeAnnotation (lines 367-389 in is-boolean.js).
func (r *runner) isBooleanTypeAnnotation(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindParenthesizedType:
		return r.isBooleanTypeAnnotation(node.Type(), visited)
	case ast.KindBooleanKeyword:
		return true
	case ast.KindLiteralType:
		literal := node.AsLiteralTypeNode().Literal
		return literal.Kind == ast.KindTrueKeyword || literal.Kind == ast.KindFalseKeyword
	case ast.KindTypeReference:
		return r.isBooleanTypeReference(node, visited)
	case ast.KindTypePredicate:
		return node.AsTypePredicateNode().AssertsModifier == nil
	case ast.KindUnionType:
		for _, member := range typeMembers(node) {
			if !r.isBooleanTypeAnnotation(member, visited) {
				return false
			}
		}
		return true
	}
	return false
}

// isTypeReference is upstream isTypeReference (is-boolean.js lines 292-311): the first type definition
// of a plain identifier reference is judged by predicate. visited breaks cycles between aliases.
func (r *runner) isTypeReference(node *ast.Node, visited map[*ast.Symbol]bool, predicate func(definition *ast.Node) bool) bool {
	if node == nil || node.Kind != ast.KindTypeReference || node.AsTypeReferenceNode().TypeName.Kind != ast.KindIdentifier {
		return false
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	symbol := r.c.ResolveName(name, node, ast.SymbolFlagsType, false)
	if symbol == nil || visited[symbol] {
		return false
	}
	visited[symbol] = true
	defer delete(visited, symbol)
	definitions := r.typeDefinitions(name, node)
	if len(definitions) == 0 {
		return false
	}
	return predicate(definitions[0])
}

// isBooleanTypeReference is the alias branch of upstream isBooleanTypeReference (is-boolean.js 339-346).
func (r *runner) isBooleanTypeReference(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	return r.isTypeReference(node, visited, func(definition *ast.Node) bool {
		return definition.Kind == ast.KindTypeAliasDeclaration && r.isBooleanTypeAnnotation(definition.Type(), visited)
	})
}

// hasNullishTypeAnnotation is upstream hasNullishTypeAnnotation (lines 404-448).
func (r *runner) hasNullishTypeAnnotation(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindParenthesizedType:
		return r.hasNullishTypeAnnotation(node.Type(), visited)
	case ast.KindUnionType:
		for _, member := range typeMembers(node) {
			if r.hasNullishTypeAnnotation(member, visited) {
				return true
			}
		}
		return false
	case ast.KindTypeReference:
		return r.isTypeReference(node, visited, func(definition *ast.Node) bool {
			return definition.Kind == ast.KindTypeAliasDeclaration && r.hasNullishTypeAnnotation(definition.Type(), visited)
		})
	case ast.KindLiteralType:
		return node.AsLiteralTypeNode().Literal.Kind == ast.KindNullKeyword
	}
	return nullishTypeAnnotation(node) || node.Kind == ast.KindVoidKeyword
}

// isFunctionTypeAnnotation is upstream isFunctionTypeAnnotation (lines 450-480).
func isFunctionTypeAnnotation(node *ast.Node, r *runner) bool {
	return isFunctionTypeAnnotationVisited(node, r, map[*ast.Symbol]bool{})
}

func isFunctionTypeAnnotationVisited(node *ast.Node, r *runner, visited map[*ast.Symbol]bool) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindParenthesizedType:
		return isFunctionTypeAnnotationVisited(node.Type(), r, visited)
	case ast.KindFunctionType:
		return true
	case ast.KindTypeLiteral:
		for _, member := range membersOf(node) {
			if member.Kind == ast.KindCallSignature {
				return true
			}
		}
		return false
	case ast.KindTypeReference:
		return r.isFunctionTypeReference(node, visited)
	case ast.KindUnionType:
		var members []*ast.Node
		for _, member := range typeMembers(node) {
			if !nullishTypeAnnotation(member) {
				members = append(members, member)
			}
		}
		if len(members) == 0 {
			return false
		}
		for _, member := range members {
			if !isFunctionTypeAnnotationVisited(member, r, visited) {
				return false
			}
		}
		return true
	}
	return false
}

// isFunctionTypeReference is upstream isFunctionTypeReference (is-boolean.js lines 395-403 via isTypeReference).
func (r *runner) isFunctionTypeReference(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	return r.isTypeReference(node, visited, func(definition *ast.Node) bool {
		if definition.Kind == ast.KindTypeAliasDeclaration {
			return isFunctionTypeAnnotationVisited(definition.Type(), r, visited)
		}
		if definition.Kind == ast.KindInterfaceDeclaration {
			for _, member := range membersOf(definition) {
				if member.Kind == ast.KindCallSignature {
					return true
				}
			}
		}
		return false
	})
}

// isBooleanFunctionTypeAnnotation is upstream isBooleanFunctionTypeAnnotation (lines 352-395 of is-boolean.js).
func (r *runner) isBooleanFunctionTypeAnnotation(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindParenthesizedType:
		return r.isBooleanFunctionTypeAnnotation(node.Type(), visited)
	case ast.KindFunctionType:
		return r.isBooleanTypeAnnotation(node.Type(), visited)
	case ast.KindTypeLiteral:
		return r.isBooleanCallSignatureMembers(membersOf(node), visited)
	case ast.KindTypeReference:
		return r.isTypeReference(node, visited, func(definition *ast.Node) bool {
			if definition.Kind == ast.KindTypeAliasDeclaration {
				return r.isBooleanFunctionTypeAnnotation(definition.Type(), visited)
			}
			return definition.Kind == ast.KindInterfaceDeclaration && r.isBooleanCallSignatureMembers(membersOf(definition), visited)
		})
	case ast.KindUnionType:
		for _, member := range typeMembers(node) {
			if !r.isBooleanFunctionTypeAnnotation(member, visited) {
				return false
			}
		}
		return true
	}
	return false
}

// isBooleanCallSignatureMembers is upstream isBooleanCallSignatureMembers (is-boolean.js lines 332-337).
func (r *runner) isBooleanCallSignatureMembers(members []*ast.Node, visited map[*ast.Symbol]bool) bool {
	count := 0
	for _, member := range members {
		if member.Kind != ast.KindCallSignature {
			continue
		}
		count++
		if !r.isBooleanTypeAnnotation(member.Type(), visited) {
			return false
		}
	}
	return count > 0
}

// isBooleanFunction is upstream isBooleanFunction (is-boolean.js lines 514-536, function-level).
func (r *runner) isBooleanFunction(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if generatorToken(node) != nil || hasAsyncModifier(node) {
		return false
	}
	if annotation := r.jsdocReturnAnnotation(node); annotation != nil {
		return jsBooleanState(annotation, false, false) == stateBoolean
	}
	if r.isBooleanTypeAnnotation(node.Type(), visited) {
		return true
	}
	if node.Body() == nil {
		return false
	}
	return r.isBooleanExpression(functionReturnExpression(node), visited)
}

// functionReturnExpression is upstream getFunctionReturnExpression (utils/function-body.js).
func functionReturnExpression(node *ast.Node) *ast.Node {
	body := node.Body()
	if body == nil {
		return nil
	}
	if body.Kind != ast.KindBlock {
		return body
	}
	statements := body.Statements()
	if len(statements) == 1 && statements[0].Kind == ast.KindReturnStatement {
		return statements[0].Expression()
	}
	return nil
}

func hasAsyncModifier(node *ast.Node) bool {
	for _, modifier := range modifierNodes(node) {
		if modifier.Kind == ast.KindAsyncKeyword {
			return true
		}
	}
	return false
}

// jsdocReturnAnnotation is upstream getJSDocumentReturnType for a function.
func (r *runner) jsdocReturnAnnotation(node *ast.Node) *jsAnnotation {
	return r.returnAnnotation(node)
}

// isBooleanFunctionReference is upstream isBooleanFunctionReference (is-boolean.js lines 538-600).
func (r *runner) isBooleanFunctionReference(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if node == nil || node.Kind != ast.KindIdentifier {
		return false
	}
	variable := r.variableOf(node)
	if variable == nil || visited[variable.symbol] {
		return false
	}
	visited[variable.symbol] = true
	defer delete(visited, variable.symbol)

	isBoolean := false
	if len(variable.defs) > 1 && r.hasStableFunctionNameDefinitions(variable) {
		functionDefinitions := variable.defs
		var overloads []definition
		for _, definition := range variable.defs {
			if definition.node.Kind == ast.KindFunctionDeclaration && definition.node.Body() == nil {
				overloads = append(overloads, definition)
			}
		}
		if len(overloads) > 0 {
			functionDefinitions = overloads
		}
		isBoolean = allReferencesNotWrite(variable)
		for _, definition := range functionDefinitions {
			if !isBoolean {
				break
			}
			isBoolean = r.isBooleanFunction(definition.node, visited)
		}
	} else if len(variable.defs) == 1 {
		isBoolean = r.isBooleanFunctionReferenceSingle(variable.defs[0], variable, visited)
	}
	return isBoolean
}

// isBooleanFunctionReferenceSingle is the single-definition branch of upstream isBooleanFunctionReference
// (is-boolean.js lines 563-596).
func (r *runner) isBooleanFunctionReferenceSingle(definition definition, variable *scopeVariable, visited map[*ast.Symbol]bool) bool {
	if annotation := r.definitionTypeTag(definition); annotation != nil {
		initializer := definitionInitializer(definition)
		value := unwrapTypeScriptExpression(initializer)
		returnType := jsCallableReturnType(annotation.typ)
		if value != nil && (generatorToken(value) != nil || hasAsyncModifier(value)) {
			return false
		}
		if definition.kind == defParameter && value != nil && (value.Type() != nil || hasNativeTypeAssertion(initializer)) {
			return false
		}
		if !allReferencesWritesInit(variable) {
			return false
		}
		if value != nil && value.Type() != nil {
			return r.isBooleanTypeAnnotation(value.Type(), map[*ast.Symbol]bool{})
		}
		return !annotation.optional && returnType != nil &&
			jsBooleanState(&jsAnnotation{typ: returnType}, false, false) == stateBoolean
	}
	if typeNode := declaredTypeOfName(definition.name); typeNode != nil {
		return r.isBooleanFunctionTypeAnnotation(typeNode, map[*ast.Symbol]bool{})
	}
	var functionNode *ast.Node
	if r.hasStableFunctionNameDefinitions(variable) {
		if allReferencesNotWrite(variable) {
			functionNode = definition.node
		}
	} else if definition.kind == defVariable && definition.node.Name() == definition.name && allReferencesWritesInit(variable) {
		initializer := definition.node.Initializer()
		for initializer != nil && (initializer.Kind == ast.KindSatisfiesExpression || initializer.Kind == ast.KindNonNullExpression) {
			initializer = exprOf(initializer)
		}
		if initializer != nil && (initializer.Kind == ast.KindArrowFunction || initializer.Kind == ast.KindFunctionExpression) {
			functionNode = initializer
		}
	}
	if functionNode == nil {
		return false
	}
	return (functionNode.Type() == nil || r.isBooleanTypeAnnotation(functionNode.Type(), map[*ast.Symbol]bool{})) &&
		r.isBooleanFunction(functionNode, visited)
}

// definitionInitializer is upstream getDefinitionInitializer (type-helpers.js lines 603-612).
func definitionInitializer(definition definition) *ast.Node {
	if definition.kind == defVariable {
		return initOf(definition.node)
	}
	if definition.kind == defParameter && definition.param != nil && definition.param.Parent != nil {
		return initOf(definition.param)
	}
	return nil
}

// allReferencesWritesInit is `variable.references.every(reference => !reference.isWrite() || reference.init)`.
func allReferencesWritesInit(variable *scopeVariable) bool {
	for _, ref := range variable.refs {
		if ref.isWrite && !ref.init {
			return false
		}
	}
	return true
}

// hasStableFunctionNameDefinitions is upstream hasStableFunctionNameDefinitions (is-boolean.js lines 603-606):
// every definition is a function name, in a non-global strict scope (ES modules and strict code).
func (r *runner) hasStableFunctionNameDefinitions(variable *scopeVariable) bool {
	for _, definition := range variable.defs {
		if definition.kind != defFunctionName {
			return false
		}
	}
	if len(variable.defs) == 0 {
		return false
	}
	declaration := variable.defs[0].node
	// A top-level function in a .ts file is in a module scope, which is strict: typescript-eslint's
	// scope manager gives `variable.scope.type === 'module'` for it even with the default
	// `sourceType: 'script'` (probed with the typed ESLint runner, 2026-12-08). So the top-level
	// case is stable, as upstream's `scope.type !== 'global' && scope.isStrict` is for those scopes.
	if declaration.Parent != nil && declaration.Parent.Kind == ast.KindSourceFile {
		return true
	}
	return r.isStrictCode(declaration)
}

// isExternalModule: the file has import or export syntax, so its top-level scope is a strict module scope.
func (r *runner) isExternalModule() bool {
	return r.file.ExternalModuleIndicator != nil
}

// isStrictCode: the node is in strict mode code: a module, a class body, or under a "use strict" directive.
func (r *runner) isStrictCode(node *ast.Node) bool {
	if r.isExternalModule() {
		return true
	}
	for current := node.Parent; current != nil; current = current.Parent {
		switch current.Kind {
		case ast.KindClassDeclaration, ast.KindClassExpression:
			return true
		case ast.KindSourceFile, ast.KindBlock, ast.KindFunctionDeclaration, ast.KindFunctionExpression,
			ast.KindArrowFunction, ast.KindMethodDeclaration:
			if hasUseStrictDirective(current) {
				return true
			}
		}
	}
	return false
}

// hasUseStrictDirective: a "use strict" string statement leads the body.
func hasUseStrictDirective(node *ast.Node) bool {
	var statements []*ast.Node
	switch node.Kind {
	case ast.KindSourceFile:
		statements = node.AsSourceFile().Statements.Nodes
	case ast.KindBlock:
		statements = node.Statements()
	default:
		if body := node.Body(); body != nil && body.Kind == ast.KindBlock {
			statements = body.Statements()
		}
	}
	for _, statement := range statements {
		if statement.Kind != ast.KindExpressionStatement {
			return false
		}
		expression := statement.Expression()
		if expression == nil || expression.Kind != ast.KindStringLiteral {
			return false
		}
		if expression.Text() == "use strict" {
			return true
		}
	}
	return false
}

func allReferencesNotWrite(variable *scopeVariable) bool {
	for _, ref := range variable.refs {
		if ref.isWrite {
			return false
		}
	}
	return true
}

// isBooleanVariable is upstream isBooleanVariable (is-boolean.js lines 2053-2100's counterpart
// in is-boolean.js): a variable whose binding value is boolean.
func (r *runner) isBooleanVariableValue(variable *scopeVariable, visited map[*ast.Symbol]bool) bool {
	if variable == nil || visited[variable.symbol] || len(variable.defs) != 1 {
		return false
	}
	visited[variable.symbol] = true
	defer delete(visited, variable.symbol)
	definition := variable.defs[0]
	if definition.name != nil && definition.name.Parent != nil && definition.name.Parent.Type() != nil &&
		definition.kind == defVariable {
		return !optionalBinding(definition.name) && r.isBooleanTypeAnnotation(definition.name.Parent.Type(), map[*ast.Symbol]bool{})
	}
	if definition.kind == defVariable && isSimpleConstVariableDefinition(definition) {
		return r.isBooleanExpression(initOf(definition.node), visited)
	}
	return false
}

func optionalBinding(name *ast.Node) bool {
	return name.Parent != nil && name.Parent.QuestionToken() != nil
}

// isSimpleConstVariableDefinition is upstream isSimpleConstVariableDefinition: a const declaration
// whose name is the definition name.
func isSimpleConstVariableDefinition(definition definition) bool {
	return definition.kind == defVariable && definition.node != nil && definition.node.Parent != nil &&
		definition.node.Parent.Flags&ast.NodeFlagsConst != 0 && definition.node.Name() == definition.name
}

// isBooleanIdentifier is upstream isBooleanIdentifier (is-boolean.js lines 1-1 region; isBooleanIdentifier).
func (r *runner) isBooleanIdentifier(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	return r.isBooleanVariableValue(r.variableOf(node), visited) || r.isBooleanTypeInformation(node)
}

// isBooleanTypeScriptExpression is upstream isBooleanTypeScriptExpression.
func (r *runner) isBooleanTypeScriptExpression(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	annotation := typeAnnotationOf(node)
	if r.isBooleanTypeAnnotation(annotation, map[*ast.Symbol]bool{}) {
		return true
	}
	if node.Kind == ast.KindSatisfiesExpression || (annotation != nil && (annotation.Kind == ast.KindAnyKeyword || annotation.Kind == ast.KindUnknownKeyword)) {
		if r.isBooleanExpression(exprOf(node), visited) {
			return true
		}
	}
	return r.isBooleanTypeInformation(node)
}

// getKnownLiteralExpressionKind is upstream getKnownLiteralExpressionKind.
func getKnownLiteralExpressionKind(node *ast.Node) string {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return kindString
	case ast.KindRegularExpressionLiteral:
		return kindRegexp
	}
	return kindNone
}

// getKnownConstructorExpressionKind is upstream getKnownConstructorExpressionKind.
func (r *runner) getKnownConstructorExpressionKind(node *ast.Node) string {
	callee := exprOf(node)
	if callee.Kind != ast.KindIdentifier || !unicorn_shared.IsGlobalReference(r.c, callee) {
		return kindNone
	}
	switch name := callee.Text(); {
	case name == "RegExp":
		return kindRegexp
	case name == "Array" || typedArrayName(name):
		return kindArray
	case name == "Map" || name == "WeakMap" || name == "URLSearchParams" || name == "Headers" || name == "FormData":
		return kindKeyed
	case name == "Set":
		return kindSet
	case name == "WeakSet":
		return kindWeakSet
	}
	return kindNone
}

// typedArrayName is `typedArray.includes(name)` (shared/typed-array.js).
func typedArrayName(name string) bool {
	switch name {
	case "Int8Array", "Uint8Array", "Uint8ClampedArray", "Int16Array", "Uint16Array", "Int32Array", "Uint32Array",
		"Float32Array", "Float64Array", "BigInt64Array", "BigUint64Array", "Float16Array":
		return true
	}
	return false
}

// getDirectBuiltinReceiver is upstream getDirectBuiltinReceiver. Returns the literal or
// constructor node that gives a builtin kind, or nil.
func (r *runner) getDirectBuiltinReceiver(node *ast.Node) *ast.Node {
	node = unwrapTypeScriptExpression(node)
	if node == nil {
		return nil
	}
	if initializer := r.constVariableInitializer(node); initializer != nil {
		if initializer.End() <= node.Pos() {
			return r.getDirectBuiltinReceiver(initializer)
		}
		return nil
	}
	switch node.Kind {
	case ast.KindArrayLiteralExpression, ast.KindTemplateExpression, ast.KindNoSubstitutionTemplateLiteral:
		return node
	case ast.KindStringLiteral, ast.KindRegularExpressionLiteral:
		if getKnownLiteralExpressionKind(node) != kindNone {
			return node
		}
	case ast.KindNewExpression:
		if r.getKnownConstructorExpressionKind(node) != kindNone {
			return node
		}
	}
	return nil
}

// constVariableInitializer is upstream getConstVariableInitializer (utils/get-const-variable-initializer.js):
// the initializer of an identifier that names a single const variable.
func (r *runner) constVariableInitializer(node *ast.Node) *ast.Node {
	if node.Kind != ast.KindIdentifier {
		return nil
	}
	variable := r.variableOf(node)
	if variable == nil || len(variable.defs) != 1 {
		return nil
	}
	definition := variable.defs[0]
	if definition.kind != defVariable || definition.node.Parent == nil || definition.node.Parent.Flags&ast.NodeFlagsConst == 0 {
		return nil
	}
	return initOf(definition.node)
}

// getTypeCheckedExpressionKind is upstream getTypeCheckedExpressionKind (is-boolean.js lines 683-689):
// array, keyed collection, regexp, set, string, weak set, in that order.
func (r *runner) getTypeCheckedExpressionKind(node *ast.Node) string {
	if r.isIndexedCollectionExpr(node) {
		return kindArray
	}
	switch kind := r.checkerKind(node); kind {
	case kindKeyed, kindRegexp, kindSet, kindWeakSet:
		return kind
	}
	visited := map[*ast.Symbol]bool{}
	if r.isStringWith(node, func(child *ast.Node) bool { return r.getType(child, stringSpec, visited) == jsTargetMatch }) {
		return kindString
	}
	return kindNone
}

// getKnownIdentifierExpressionKind is upstream getKnownIdentifierExpressionKind (lines 602-619).
func (r *runner) getKnownIdentifierExpressionKind(node *ast.Node, visited map[*ast.Symbol]bool) string {
	if kind := r.getTypeCheckedExpressionKind(node); kind != kindNone {
		return kind
	}
	if r.jsdocTypeAnnotation(node) != nil {
		return kindNone
	}
	variable := r.variableOf(node)
	if variable == nil || visited[variable.symbol] || len(variable.defs) != 1 || !isSimpleConstVariableDefinition(variable.defs[0]) {
		return kindNone
	}
	visited[variable.symbol] = true
	result := r.getKnownExpressionKind(initOf(variable.defs[0].node), visited)
	delete(visited, variable.symbol)
	return result
}

// getKnownExpressionKind is upstream getKnownExpressionKind (lines 621-650).
func (r *runner) getKnownExpressionKind(node *ast.Node, visited map[*ast.Symbol]bool) string {
	if node == nil {
		return kindNone
	}
	switch node.Kind {
	case ast.KindArrayLiteralExpression:
		return kindArray
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral, ast.KindRegularExpressionLiteral:
		return getKnownLiteralExpressionKind(node)
	case ast.KindTemplateExpression:
		return kindString
	case ast.KindNewExpression:
		if kind := r.getKnownConstructorExpressionKind(node); kind != kindNone {
			return kind
		}
		return r.getTypeCheckedExpressionKind(node)
	case ast.KindIdentifier:
		return r.getKnownIdentifierExpressionKind(node, visited)
	case ast.KindParenthesizedExpression, ast.KindNonNullExpression, ast.KindSatisfiesExpression:
		return r.getKnownExpressionKind(exprOf(node), visited)
	}
	return r.getTypeCheckedExpressionKind(node)
}

// ecmaScriptBuiltinGlobals are the objects of the boolean static-method table that are globals
// without any DOM lib. Source: the names the typed ESLint scope manager (typescript-eslint, default
// lib) declares as globals, probed 2026-12-08: Array, ArrayBuffer, Atomics, Boolean, Error, Number,
// Object, Reflect, globalThis, isFinite, isNaN are declared; URL is not, so an unresolved `URL` is
// not the global and `URL.canParse` is not a known boolean call.
var ecmaScriptBuiltinGlobals = map[string]bool{
	"Array": true, "ArrayBuffer": true, "Atomics": true, "Boolean": true, "Error": true, "Number": true,
	"Object": true, "Reflect": true, "globalThis": true, "isFinite": true, "isNaN": true,
}

// isKnownBooleanFunctionReference is upstream isKnownBooleanFunctionReference (is-boolean.js 2 region).
func (r *runner) isKnownBooleanFunctionReference(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindIdentifier:
		switch node.Text() {
		case "Boolean", "isFinite", "isNaN":
			return unicorn_shared.IsGlobalReference(r.c, node)
		}
		return false
	case ast.KindPropertyAccessExpression:
		object := exprOf(node)
		if object.Kind != ast.KindIdentifier || !unicorn_shared.IsGlobalReference(r.c, object) {
			return false
		}
		// An unresolved name is a global only when ESLint configures it, which means an ECMAScript builtin.
		if unicorn_shared.SymbolOfIdentifier(r.c, object) == nil && !ecmaScriptBuiltinGlobals[object.Text()] {
			return false
		}
		method := node.Name().Text()
		switch object.Text() {
		case "globalThis":
			return method == "Boolean" || method == "isFinite" || method == "isNaN"
		case "Array":
			return method == "isArray"
		case "ArrayBuffer":
			return method == "isView"
		case "Atomics":
			return method == "isLockFree"
		case "Error":
			return method == "isError"
		case "Number":
			return method == "isFinite" || method == "isInteger" || method == "isNaN" || method == "isSafeInteger"
		case "Object":
			return method == "hasOwn" || method == "is" || method == "isExtensible" || method == "isFrozen" || method == "isSealed"
		case "Reflect":
			switch method {
			case "defineProperty", "deleteProperty", "has", "isExtensible", "preventExtensions", "set", "setPrototypeOf":
				return true
			}
		case "URL":
			return method == "canParse"
		}
	}
	return false
}

// isKnownBooleanInstanceMethodCall is upstream isKnownBooleanInstanceMethodCall (lines 739-752).
func (r *runner) isKnownBooleanInstanceMethodCall(callee *ast.Node, receiver *ast.Node) bool {
	if callee.Kind != ast.KindPropertyAccessExpression && callee.Kind != ast.KindElementAccessExpression || receiver == nil {
		return false
	}
	method := stablePropertyName(callee, r)
	if method == "delete" {
		return r.isMutableKeyedCollection(receiver)
	}
	switch r.getKnownExpressionKind(receiver, map[*ast.Symbol]bool{}) {
	case kindArray:
		return method == "every" || method == "includes" || method == "some"
	case kindKeyed:
		return method == "has"
	case kindRegexp:
		return method == "test"
	case kindSet:
		return method == "has" || method == "isDisjointFrom" || method == "isSubsetOf" || method == "isSupersetOf"
	case kindString:
		return method == "endsWith" || method == "includes" || method == "isWellFormed" || method == "startsWith"
	case kindWeakSet:
		return method == "has"
	}
	return false
}

// isMutableKeyedCollection is upstream isMutableKeyedCollection: Map, Set, WeakMap, WeakSet (not readonly).
func (r *runner) isMutableKeyedCollection(receiver *ast.Node) bool {
	if r.jsdocMatches(receiver, map[string]bool{"Map": true, "Set": true, "WeakMap": true, "WeakSet": true}) {
		return true
	}
	kind := r.checkerKind(receiver)
	return kind == kindKeyed || kind == kindSet || kind == kindWeakSet
}

// isKnownBooleanPropertyRead is upstream isKnownBooleanPropertyRead (lines 754-766).
func (r *runner) isKnownBooleanPropertyRead(node *ast.Node, receiver *ast.Node) bool {
	if (node.Kind != ast.KindPropertyAccessExpression && node.Kind != ast.KindElementAccessExpression) || receiver == nil {
		return false
	}
	if r.getKnownExpressionKind(receiver, map[*ast.Symbol]bool{}) != kindRegexp {
		return false
	}
	switch stablePropertyName(node, r) {
	case "dotAll", "global", "hasIndices", "ignoreCase", "multiline", "sticky", "unicode", "unicodeSets":
		return true
	}
	return false
}

// isBooleanExpressionBySyntax is upstream isBooleanExpressionBySyntax (lines 915-978). ok is false
// where upstream returns undefined, which falls through to the type information check.
func (r *runner) isBooleanExpressionBySyntax(node *ast.Node, visited map[*ast.Symbol]bool) (value bool, ok bool) {
	switch node.Kind {
	case ast.KindIdentifier:
		return r.isBooleanIdentifier(node, visited), true
	case ast.KindPrefixUnaryExpression:
		if isUpdateOperator(node) {
			return false, true
		}
		return node.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken, true
	case ast.KindTypeOfExpression, ast.KindVoidExpression:
		return false, true
	case ast.KindDeleteExpression:
		return true, true
	case ast.KindPostfixUnaryExpression:
		return false, true
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		switch {
		case isLogicalOperator(binary.OperatorToken.Kind):
			return r.isBooleanExpression(binary.Left, visited) && r.isBooleanExpression(binary.Right, visited), true
		case binary.OperatorToken.Kind == ast.KindCommaToken:
			return r.isBooleanExpression(binary.Right, visited), true
		case isAssignmentOperator(binary.OperatorToken.Kind):
			return binary.OperatorToken.Kind == ast.KindEqualsToken && r.isBooleanExpression(binary.Right, visited), true
		}
		return isBooleanBinaryOperator(binary.OperatorToken.Kind), true
	case ast.KindConditionalExpression:
		conditional := node.AsConditionalExpression()
		return r.isBooleanExpression(conditional.WhenTrue, visited) && r.isBooleanExpression(conditional.WhenFalse, visited), true
	case ast.KindAsExpression, ast.KindTypeAssertionExpression, ast.KindSatisfiesExpression:
		return r.isBooleanTypeScriptExpression(node, visited), true
	case ast.KindCallExpression:
		callee := exprOf(node)
		return r.isKnownBooleanFunctionReference(callee) ||
			r.isKnownBooleanInstanceMethodCall(callee, calleeObject(callee)) ||
			r.isBooleanFunctionReference(callee, visited) ||
			r.isBooleanTypeInformation(node), true
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		if r.isKnownBooleanPropertyRead(node, exprOf(node)) {
			return true, true
		}
		return false, false
	}
	return r.isBooleanWrappedExpression(node, visited)
}

// calleeObject is ESTree `callee.object` for a member callee.
func calleeObject(callee *ast.Node) *ast.Node {
	if callee.Kind == ast.KindPropertyAccessExpression || callee.Kind == ast.KindElementAccessExpression {
		return exprOf(callee)
	}
	return nil
}

// isBooleanWrappedExpression is upstream isBooleanWrappedExpression (lines 880-913).
func (r *runner) isBooleanWrappedExpression(node *ast.Node, visited map[*ast.Symbol]bool) (bool, bool) {
	switch node.Kind {
	case ast.KindYieldExpression:
		if generatorToken(node) != nil {
			return false, false
		}
		return false, true
	case ast.KindAwaitExpression, ast.KindNonNullExpression, ast.KindParenthesizedExpression:
		return r.isBooleanExpression(exprOf(node), visited), true
	}
	return false, false
}

// isBooleanExpression is upstream isBooleanExpression (is-boolean.js lines 890-917 and
// isBooleanExpressionBySyntax's caller).
func (r *runner) isBooleanExpression(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	if node == nil {
		return false
	}
	if unwrapTypeScriptExpression(node).Kind == ast.KindPropertyAccessExpression && isChainExpression(unwrapTypeScriptExpression(node)) ||
		isChainExpression(unwrapTypeScriptExpression(node)) {
		return r.isBooleanStaticValue(node)
	}
	if annotation := r.jsdocTypeAnnotation(node); annotation != nil {
		return jsBooleanState(annotation, false, false) == stateBoolean || r.isBooleanTypeInformation(node)
	}
	if annotation := typeAnnotationOf(node); annotation != nil && r.isBooleanTypeAnnotation(annotation, map[*ast.Symbol]bool{}) ||
		r.isBooleanStaticValue(node) {
		return true
	}
	if value, ok := r.isBooleanExpressionBySyntax(node, visited); ok {
		return value
	}
	return r.isBooleanTypeInformation(node)
}

// generatorToken is ESTree `node.generator` as typescript-go's asterisk token: function
// declarations, function expressions and methods.
func generatorToken(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindFunctionDeclaration:
		return node.AsFunctionDeclaration().AsteriskToken
	case ast.KindFunctionExpression:
		return node.AsFunctionExpression().AsteriskToken
	case ast.KindMethodDeclaration:
		return node.AsMethodDeclaration().AsteriskToken
	}
	return nil
}
