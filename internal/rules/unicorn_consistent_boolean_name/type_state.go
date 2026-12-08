package unicorn_consistent_boolean_name

import "github.com/microsoft/typescript-go/shim/ast"

// typeState mirrors the upstream type state object. The visited sets are shared by copies, as
// the JavaScript spread copies references to the same Set.
type typeState struct {
	visitedTypeReferenceNodes map[*ast.Node]bool
	visitedTypeParameterNodes map[*ast.Node]bool
	functionTypesAreBoolean   bool
	allowNullish              bool
	typeParameterTypes        map[string]typeBinding
}

// typeBinding is a type node together with the state it must be read in. Upstream substitutes
// type arguments into a cloned node; binding the node to its state gives the same reads.
type typeBinding struct {
	node  *ast.Node
	state *typeState
}

// newTypeState is upstream `getTypeState()` with no overrides.
func newTypeState() typeState {
	return typeState{
		visitedTypeReferenceNodes: map[*ast.Node]bool{},
		visitedTypeParameterNodes: map[*ast.Node]bool{},
		functionTypesAreBoolean:   true,
		allowNullish:              true,
		typeParameterTypes:        map[string]typeBinding{},
	}
}

// copyTypeState is the JavaScript spread `{...typeState}`: the struct is copied and the maps are shared.
func copyTypeState(state typeState) typeState {
	return state
}

// withTypeParameters is `{...typeState, typeParameterTypes}`.
func withTypeParameters(state typeState, typeParameterTypes map[string]typeBinding) typeState {
	next := copyTypeState(state)
	next.typeParameterTypes = typeParameterTypes
	return next
}

// withFunctionTypes is `{...typeState, functionTypesAreBoolean}`.
func withFunctionTypes(state typeState, functionTypesAreBoolean bool) typeState {
	next := copyTypeState(state)
	next.functionTypesAreBoolean = functionTypesAreBoolean
	return next
}

// withNullish is `{...typeState, allowNullish}`.
func withNullish(state typeState, allowNullish bool) typeState {
	next := copyTypeState(state)
	next.allowNullish = allowNullish
	return next
}

// stateFrom is upstream `getTypeState(partial)` where partial sets only the flags given.
func stateFrom(functionTypesAreBoolean *bool, allowNullish *bool) typeState {
	state := newTypeState()
	if functionTypesAreBoolean != nil {
		state.functionTypesAreBoolean = *functionTypesAreBoolean
	}
	if allowNullish != nil {
		state.allowNullish = *allowNullish
	}
	return state
}

func boolPtr(value bool) *bool {
	return &value
}

// getTypeName is upstream `getTypeName`: a dotted name for an Identifier or a QualifiedName.
func getTypeName(node *ast.Node) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return node.Text()
	case ast.KindQualifiedName:
		left := getTypeName(node.AsQualifiedName().Left)
		if left == "" {
			return ""
		}
		return left + "." + node.AsQualifiedName().Right.Text()
	}
	return ""
}

// getTypeArguments is upstream `getTypeArguments`: the type arguments of a reference or heritage clause.
func getTypeArguments(node *ast.Node) []*ast.Node {
	if node == nil {
		return nil
	}
	if node.Kind == ast.KindExpressionWithTypeArguments {
		return typeArgumentsOf(node)
	}
	return typeArgumentsOf(node)
}

// typeParameterOf returns the type parameter declarations of a definition (upstream `typeParameters?.params`).
func typeParameterOf(definition *ast.Node) []*ast.Node {
	if definition == nil {
		return nil
	}
	return typeParametersOf(definition)
}

// getTypeParameterResolution is upstream `getTypeParameterResolution`: a reference to a bound type
// parameter resolves to the bound type, following chains of bindings.
func getTypeParameterResolution(node *ast.Node, state *typeState) (typeBinding, bool) {
	currentNode := node
	currentState := state
	for {
		name := ""
		if currentNode != nil && currentNode.Kind == ast.KindTypeReference {
			name = getTypeName(currentNode.AsTypeReferenceNode().TypeName)
		}
		if name == "" {
			return typeBinding{}, false
		}
		typeParameterType, ok := currentState.typeParameterTypes[name]
		if !ok || currentState.visitedTypeParameterNodes[typeParameterType.node] {
			return typeBinding{}, false
		}
		visited := map[*ast.Node]bool{}
		for key, value := range currentState.visitedTypeParameterNodes {
			visited[key] = value
		}
		visited[typeParameterType.node] = true
		nextState := copyTypeState(*currentState)
		nextState.visitedTypeParameterNodes = visited

		nextName := ""
		if typeParameterType.node.Kind == ast.KindTypeReference {
			nextName = getTypeName(typeParameterType.node.AsTypeReferenceNode().TypeName)
		}
		nextTypeParameterType, hasNext := nextState.typeParameterTypes[nextName]
		if !hasNext || visited[nextTypeParameterType.node] {
			return typeBinding{node: typeParameterType.node, state: &nextState}, true
		}
		currentNode = typeParameterType.node
		currentState = &nextState
	}
}

// resolveTypeParameterType is upstream `resolveTypeParameterType` (consistent-boolean-name.js lines
// 1158-1264), eager at the top level: a type argument that is itself a bound type parameter is
// substituted now, in the state it is written in, so the stored binding no longer depends on the
// binding chain that a later lookup could walk back into. Gap: type arguments nested inside another
// type (`Foo<Bar<T>>`) stay as written and are read lazily in the captured state, instead of being
// rebuilt as substituted nodes.
func resolveTypeParameterType(node *ast.Node, state *typeState) typeBinding {
	if binding, ok := getTypeParameterResolution(node, state); ok {
		return binding
	}
	snapshot := copyTypeState(*state)
	return typeBinding{node: node, state: &snapshot}
}

// getTypeParameterTypes is upstream `getTypeParameterTypes`.
func getTypeParameterTypes(definition *ast.Node, typeArguments []*ast.Node, state *typeState) map[string]typeBinding {
	typeParameterTypes := map[string]typeBinding{}
	for key, value := range state.typeParameterTypes {
		typeParameterTypes[key] = value
	}
	for index, parameter := range typeParameterOf(definition) {
		name := parameter.Name().Text()
		if index < len(typeArguments) {
			typeParameterTypes[name] = resolveTypeParameterType(typeArguments[index], state)
		} else if defaultTypeOf(parameter) != nil {
			inner := withTypeParameters(*state, typeParameterTypes)
			typeParameterTypes[name] = resolveTypeParameterType(defaultTypeOf(parameter), &inner)
		} else {
			delete(typeParameterTypes, name)
		}
	}
	return typeParameterTypes
}

// hasTypeParameterReference is upstream `hasTypeParameterReference`: a type reference named name
// occurs under node.
func hasTypeParameterReference(node *ast.Node, name string) bool {
	found := false
	var visit func(*ast.Node)
	visit = func(current *ast.Node) {
		if found || current == nil {
			return
		}
		if current.Kind == ast.KindTypeReference && getTypeName(current.AsTypeReferenceNode().TypeName) == name {
			found = true
			return
		}
		current.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return found
		})
	}
	visit(node)
	return found
}

// hasTypeParameterReferenceInType is upstream `hasTypeParameterReferenceInType`.
func hasTypeParameterReferenceInType(node *ast.Node, state *typeState) bool {
	for name := range state.typeParameterTypes {
		if hasTypeParameterReference(node, name) {
			return true
		}
	}
	return false
}

// hasUnresolvedTypeParameters is upstream `hasUnresolvedTypeParameters`.
func hasUnresolvedTypeParameters(state *typeState) bool {
	for name, binding := range state.typeParameterTypes {
		if hasTypeParameterReference(binding.node, name) {
			return true
		}
	}
	return false
}

// hasUnresolvedTypeParameterReference is upstream `hasUnresolvedTypeParameterReference`: a
// reference to a type parameter that is not bound in the state.
func (r *runner) hasUnresolvedTypeParameterReference(node *ast.Node, state *typeState, location *ast.Node, checkNode bool) bool {
	type item struct {
		node      *ast.Node
		checkNode bool
	}
	stack := []item{{node, checkNode}}
	visited := map[*ast.Node]bool{}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current.node == nil || visited[current.node] {
			continue
		}
		visited[current.node] = true
		name := ""
		if current.node.Kind == ast.KindTypeReference {
			name = getTypeName(current.node.AsTypeReferenceNode().TypeName)
		}
		if current.checkNode && name != "" {
			if _, bound := getTypeParameterResolution(current.node, state); !bound {
				for _, declaration := range r.typeDefinitions(name, location) {
					if declaration.Kind == ast.KindTypeParameter {
						return true
					}
				}
			}
		}
		current.node.ForEachChild(func(child *ast.Node) bool {
			stack = append(stack, item{child, true})
			return false
		})
	}
	return false
}

// hasMissingRequiredTypeArguments is upstream `hasMissingRequiredTypeArguments`.
func (r *runner) hasMissingRequiredTypeArguments(node *ast.Node) bool {
	for node != nil && node.Kind == ast.KindParenthesizedType {
		node = node.Type()
	}
	if node == nil || node.Kind != ast.KindTypeReference {
		return false
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	typeArguments := getTypeArguments(node)
	for _, declaration := range r.typeDefinitions(name, node) {
		for index, parameter := range typeParameterOf(declaration) {
			if index >= len(typeArguments) && defaultTypeOf(parameter) == nil {
				return true
			}
		}
	}
	return false
}

// nullishTypeAnnotation reports the nullish keyword types upstream lists in nullishTypeAnnotationTypes.
// typescript-go parses a `null` type as a LiteralType around NullKeyword; ESTree gives TSNullKeyword.
func nullishTypeAnnotation(node *ast.Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == ast.KindLiteralType {
		return node.AsLiteralTypeNode().Literal.Kind == ast.KindNullKeyword
	}
	return node.Kind == ast.KindNullKeyword || node.Kind == ast.KindUndefinedKeyword
}

// unknownTypeAnnotation reports the type nodes upstream lists in unknownTypeAnnotationTypes.
func unknownTypeAnnotation(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindAnyKeyword || node.Kind == ast.KindNeverKeyword ||
		node.Kind == ast.KindUnknownKeyword || node.Kind == ast.KindConditionalType)
}

// typeMembers is the member type list of a union or intersection type (ESTree `types`).
func typeMembers(node *ast.Node) []*ast.Node {
	switch node.Kind {
	case ast.KindUnionType:
		return node.AsUnionTypeNode().Types.Nodes
	case ast.KindIntersectionType:
		return node.AsIntersectionTypeNode().Types.Nodes
	}
	return nil
}

// defaultTypeOf is the `default` of a type parameter declaration.
func defaultTypeOf(parameter *ast.Node) *ast.Node {
	return parameter.AsTypeParameterDeclaration().DefaultType
}

// modifierNodes is the modifier list of a node, or nil.
func modifierNodes(node *ast.Node) []*ast.Node {
	if list := node.Modifiers(); list != nil {
		return list.Nodes
	}
	return nil
}

// initOf is the initializer of a declaration, or nil. typescript-go panics on accessors a kind
// does not have, so only the declaration kinds that carry an initializer are read.
func initOf(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindVariableDeclaration, ast.KindParameter, ast.KindPropertyDeclaration, ast.KindBindingElement,
		ast.KindForInStatement, ast.KindForOfStatement:
		return node.Initializer()
	}
	return nil
}

// exprOf is the `expression` of a node that has one, or nil.
func exprOf(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindParenthesizedExpression, ast.KindAsExpression, ast.KindTypeAssertionExpression,
		ast.KindSatisfiesExpression, ast.KindNonNullExpression, ast.KindPropertyAccessExpression,
		ast.KindElementAccessExpression, ast.KindCallExpression, ast.KindExpressionWithTypeArguments,
		ast.KindAwaitExpression, ast.KindReturnStatement, ast.KindExpressionStatement,
		ast.KindForInStatement, ast.KindForOfStatement, ast.KindNewExpression, ast.KindTypeOfExpression, ast.KindVoidExpression,
		ast.KindDeleteExpression, ast.KindSpreadElement, ast.KindYieldExpression:
		return node.Expression()
	}
	return nil
}

// typeParametersOf is the type parameter list of a declaration that can have one.
func typeParametersOf(node *ast.Node) []*ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration, ast.KindFunctionDeclaration,
		ast.KindFunctionExpression, ast.KindArrowFunction, ast.KindMethodDeclaration, ast.KindClassDeclaration,
		ast.KindClassExpression, ast.KindCallSignature, ast.KindFunctionType:
		return node.TypeParameters()
	}
	return nil
}

// typeArgumentsOf is the type argument list of a reference, heritage clause or call.
func typeArgumentsOf(node *ast.Node) []*ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindTypeReference, ast.KindExpressionWithTypeArguments, ast.KindCallExpression, ast.KindNewExpression:
		return node.TypeArguments()
	}
	return nil
}

// membersOf is the member list of an interface or a type literal.
func membersOf(node *ast.Node) []*ast.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindInterfaceDeclaration, ast.KindTypeLiteral, ast.KindClassDeclaration, ast.KindClassExpression:
		return node.Members()
	}
	return nil
}
