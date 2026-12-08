package unicorn_consistent_boolean_name

import "github.com/microsoft/typescript-go/shim/ast"

// Ports of the type-annotation half of consistent-boolean-name.js. Each Go function keeps the
// name and control flow of the upstream function it ports. Upstream's `scope` argument is the
// node being judged here, since names resolve from there.

// triState is the `true | false | undefined` result of getPromisedInterfaceState.
type triState int

const (
	triUndefined triState = iota
	triTrue
	triFalse
)

// getSimpleTypeAnnotationBooleanState is upstream lines 1520-1551.
func getSimpleTypeAnnotationBooleanState(node *ast.Node) string {
	if node == nil {
		return stateUnknown
	}
	if nullishTypeAnnotation(node) || unknownTypeAnnotation(node) {
		return stateUnknown
	}
	if node.Kind == ast.KindBooleanKeyword {
		return stateBoolean
	}
	if node.Kind == ast.KindLiteralType {
		literal := node.AsLiteralTypeNode().Literal
		if literal.Kind == ast.KindTrueKeyword || literal.Kind == ast.KindFalseKeyword {
			return stateBoolean
		}
		return stateNonBoolean
	}
	if node.Kind == ast.KindTypePredicate {
		if node.AsTypePredicateNode().AssertsModifier != nil {
			return stateNonBoolean
		}
		return stateBoolean
	}
	return stateNonBoolean
}

// getTypeAnnotationBooleanState is upstream lines 1553-1602.
func (r *runner) getTypeAnnotationBooleanState(node *ast.Node, state typeState) string {
	if r.hasMissingRequiredTypeArguments(node) {
		return stateUnknown
	}
	if node != nil && node.Kind == ast.KindParenthesizedType {
		return r.getTypeAnnotationBooleanState(node.Type(), state)
	}
	if node != nil && node.Kind == ast.KindTypeReference {
		if binding, ok := getTypeParameterResolution(node, &state); ok {
			return r.getTypeAnnotationBooleanState(binding.node, *binding.state)
		}
	}
	if node != nil && node.Kind == ast.KindFunctionType {
		if state.functionTypesAreBoolean {
			return r.getTypeAnnotationBooleanState(node.Type(), withFunctionTypes(state, false))
		}
		return stateNonBoolean
	}
	if node != nil && node.Kind == ast.KindUnionType {
		return r.getUnionTypeAnnotationBooleanState(node, state)
	}
	if node != nil && node.Kind == ast.KindIntersectionType {
		var callableTypes []*ast.Node
		for _, member := range typeMembers(node) {
			if r.isCallableTypeAnnotation(member, state, map[*ast.Node]bool{}) {
				callableTypes = append(callableTypes, member)
			}
		}
		if len(callableTypes) == 0 || !state.functionTypesAreBoolean {
			return stateNonBoolean
		}
		var states []string
		for _, member := range callableTypes {
			states = append(states, r.getTypeAnnotationBooleanState(member, state))
		}
		return combineBooleanStates(states)
	}
	if node != nil && node.Kind == ast.KindTypeReference {
		return r.getTypeReferenceBooleanState(node, state)
	}
	if node != nil && node.Kind == ast.KindTypeLiteral {
		return r.getTypeMembersBooleanState(membersOf(node), state)
	}
	return getSimpleTypeAnnotationBooleanState(node)
}

// getUnionTypeAnnotationBooleanState is upstream lines 1507-1518.
func (r *runner) getUnionTypeAnnotationBooleanState(node *ast.Node, state typeState) string {
	var states, nonNullishStates []string
	for _, member := range typeMembers(node) {
		memberState := r.getTypeAnnotationBooleanState(member, state)
		states = append(states, memberState)
		if !nullishTypeAnnotation(member) {
			nonNullishStates = append(nonNullishStates, memberState)
		}
	}
	nonNullishState := combineBooleanStates(nonNullishStates)
	if !state.allowNullish && nonNullishState == stateNonBoolean {
		return stateNonBoolean
	}
	if state.allowNullish {
		return combineBooleanStates(nonNullishStates)
	}
	return combineBooleanStates(states)
}

// getTypeReferenceBooleanState is upstream lines 1444-1505.
func (r *runner) getTypeReferenceBooleanState(node *ast.Node, state typeState) string {
	if r.isGlobalPromiseTypeReference(node) {
		return stateNonBoolean
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	if state.visitedTypeReferenceNodes[node] {
		return stateUnknown
	}
	state.visitedTypeReferenceNodes[node] = true

	definitions := r.typeDefinitions(name, node)
	result := stateUnknown

	interfaceDefinitions := r.interfaceDefinitions(name, node)
	if len(interfaceDefinitions) > 0 {
		var callSignatureStates []string
		for _, definition := range interfaceDefinitions {
			definitionState := withTypeParameters(state, getTypeParameterTypes(definition, getTypeArguments(node), &state))
			callSignatureStates = append(callSignatureStates, r.getInterfaceCallSignatureBooleanStates(definition, definitionState, func(returnType *ast.Node, returnState typeState) string {
				return r.getTypeAnnotationBooleanState(returnType, withFunctionTypes(returnState, false))
			}, map[*ast.Node]bool{})...)
		}
		if len(callSignatureStates) > 0 {
			result = combineBooleanStates(callSignatureStates)
		} else {
			var members []*ast.Node
			for _, definition := range interfaceDefinitions {
				members = append(members, membersOf(definition)...)
			}
			result = r.getTypeMembersBooleanState(members, state)
		}
	} else if len(definitions) > 0 && definitions[0].Kind == ast.KindTypeAliasDeclaration {
		definition := definitions[0]
		definitionState := withTypeParameters(state, getTypeParameterTypes(definition, getTypeArguments(node), &state))
		result = r.getDirectTypeAnnotationBooleanState(definition.Type(), definitionState)
	}

	delete(state.visitedTypeReferenceNodes, node)
	if result == stateUnknown && r.canUseTypeInformationFallback(node, state, definitions) {
		result = r.getTypeInformationBooleanState(node, state.functionTypesAreBoolean, state.allowNullish)
	}
	return result
}

// canUseTypeInformationFallback is upstream lines 1373-1383.
func (r *runner) canUseTypeInformationFallback(node *ast.Node, state typeState, definitions []*ast.Node) bool {
	if hasTypeParameterReferenceInType(node, &state) || hasUnresolvedTypeParameters(&state) ||
		r.hasUnresolvedTypeParameterReference(node, &state, node, true) {
		return false
	}
	for _, definition := range definitions {
		if definition.Kind == ast.KindInterfaceDeclaration || definition.Kind == ast.KindTypeAliasDeclaration {
			return true
		}
	}
	return node.AsTypeReferenceNode().TypeName.Kind == ast.KindQualifiedName
}

// getTypeMembersBooleanState is upstream lines 1385-1396.
func (r *runner) getTypeMembersBooleanState(members []*ast.Node, state typeState) string {
	var callSignatures []*ast.Node
	for _, member := range members {
		if member.Kind == ast.KindCallSignature {
			callSignatures = append(callSignatures, member)
		}
	}
	if len(callSignatures) > 0 {
		if !state.functionTypesAreBoolean {
			return stateNonBoolean
		}
		var states []string
		for _, member := range callSignatures {
			states = append(states, r.getTypeAnnotationBooleanState(member.Type(), withFunctionTypes(state, false)))
		}
		return combineBooleanStates(states)
	}
	if len(members) > 0 {
		return stateNonBoolean
	}
	return stateUnknown
}

// getInterfaceCallSignatureBooleanStates is upstream lines 1398-1442.
func (r *runner) getInterfaceCallSignatureBooleanStates(interfaceNode *ast.Node, state typeState, getReturnTypeBooleanState func(*ast.Node, typeState) string, visitedInterfaces map[*ast.Node]bool) []string {
	if visitedInterfaces[interfaceNode] {
		return nil
	}
	nextVisited := map[*ast.Node]bool{}
	for key := range visitedInterfaces {
		nextVisited[key] = true
	}
	nextVisited[interfaceNode] = true

	var callSignatureStates []string
	members := membersOf(interfaceNode)
	if state.functionTypesAreBoolean {
		for _, member := range members {
			if member.Kind == ast.KindCallSignature {
				callSignatureStates = append(callSignatureStates, getReturnTypeBooleanState(member.Type(), state))
			}
		}
	} else {
		for _, member := range members {
			if member.Kind == ast.KindCallSignature {
				callSignatureStates = []string{stateNonBoolean}
				break
			}
		}
	}

	for _, heritage := range interfaceExtends(interfaceNode) {
		name := getTypeName(exprOf(heritage))
		if name == "" {
			continue
		}
		for _, definition := range r.typeDefinitions(name, heritage) {
			definitionState := withTypeParameters(state, getTypeParameterTypes(definition, getTypeArguments(heritage), &state))
			if definition.Kind == ast.KindInterfaceDeclaration {
				callSignatureStates = append(callSignatureStates, r.getInterfaceCallSignatureBooleanStates(definition, definitionState, getReturnTypeBooleanState, nextVisited)...)
			} else if definition.Kind == ast.KindTypeAliasDeclaration {
				for _, returnType := range r.getCallSignatureReturnTypes(definition.Type(), definitionState, map[*ast.Node]bool{}) {
					callSignatureStates = append(callSignatureStates, getReturnTypeBooleanState(returnType.node, *returnType.state))
				}
			}
		}
	}
	return callSignatureStates
}

// interfaceExtends returns the heritage expressions of an interface (upstream `interfaceNode.extends`).
func interfaceExtends(node *ast.Node) []*ast.Node {
	var heritages []*ast.Node
	list := node.AsInterfaceDeclaration().HeritageClauses
	if list == nil {
		return nil
	}
	for _, clause := range list.Nodes {
		if clause.AsHeritageClause().Token != ast.KindExtendsKeyword {
			continue
		}
		heritages = append(heritages, clause.AsHeritageClause().Types.Nodes...)
	}
	return heritages
}

// getCallSignatureReturnTypes is upstream lines 854-920.
func (r *runner) getCallSignatureReturnTypes(node *ast.Node, state typeState, visitedRanges map[*ast.Node]bool) []typeBinding {
	if r.hasMissingRequiredTypeArguments(node) {
		return nil
	}
	if node == nil {
		return nil
	}
	switch node.Kind {
	case ast.KindFunctionType:
		return []typeBinding{resolveTypeParameterType(node.Type(), &state)}
	case ast.KindTypeLiteral:
		var returnTypes []typeBinding
		for _, member := range membersOf(node) {
			if member.Kind == ast.KindCallSignature {
				returnTypes = append(returnTypes, resolveTypeParameterType(member.Type(), &state))
			}
		}
		return returnTypes
	case ast.KindIntersectionType:
		var returnTypes []typeBinding
		for _, member := range typeMembers(node) {
			returnTypes = append(returnTypes, r.getCallSignatureReturnTypes(member, state, visitedRanges)...)
		}
		return returnTypes
	case ast.KindInterfaceDeclaration:
		var returnTypes []typeBinding
		for _, member := range membersOf(node) {
			if member.Kind == ast.KindCallSignature {
				returnTypes = append(returnTypes, resolveTypeParameterType(member.Type(), &state))
			}
		}
		for _, heritage := range interfaceExtends(node) {
			name := getTypeName(exprOf(heritage))
			if name == "" || visitedRanges[heritage] {
				continue
			}
			nextVisited := copyVisited(visitedRanges)
			nextVisited[heritage] = true
			for _, definition := range r.typeDefinitions(name, heritage) {
				returnTypes = append(returnTypes, r.getCallSignatureReturnTypesFromDefinition(definition, getTypeArguments(heritage), state, nextVisited)...)
			}
		}
		return returnTypes
	case ast.KindTypeReference:
		if visitedRanges[node] {
			return nil
		}
		nextVisited := copyVisited(visitedRanges)
		nextVisited[node] = true
		var returnTypes []typeBinding
		for _, definition := range r.typeDefinitions(getTypeName(node.AsTypeReferenceNode().TypeName), node) {
			returnTypes = append(returnTypes, r.getCallSignatureReturnTypesFromDefinition(definition, getTypeArguments(node), state, nextVisited)...)
		}
		return returnTypes
	}
	return nil
}

// getCallSignatureReturnTypesFromDefinition is upstream lines 833-852.
func (r *runner) getCallSignatureReturnTypesFromDefinition(definition *ast.Node, typeArguments []*ast.Node, state typeState, visitedRanges map[*ast.Node]bool) []typeBinding {
	definitionState := withTypeParameters(state, getTypeParameterTypes(definition, typeArguments, &state))
	if definition.Kind == ast.KindInterfaceDeclaration {
		return r.getCallSignatureReturnTypes(definition, definitionState, visitedRanges)
	}
	if definition.Kind == ast.KindTypeAliasDeclaration {
		return r.getCallSignatureReturnTypes(definition.Type(), definitionState, visitedRanges)
	}
	return nil
}

func copyVisited(visited map[*ast.Node]bool) map[*ast.Node]bool {
	next := make(map[*ast.Node]bool, len(visited)+1)
	for key, value := range visited {
		next[key] = value
	}
	return next
}

// isGlobalTypeReferenceName and isGlobalPromiseTypeReference are upstream lines 1741-1755.
func (r *runner) isGlobalPromiseTypeReference(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindTypeReference {
		return false
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	return (name == "Promise" || name == "PromiseLike") && len(getTypeArguments(node)) == 1 && r.isGlobalTypeReferenceName(name, node)
}

// isGlobalPromiseTypeAnnotation is upstream lines 1756-1771.
func (r *runner) isGlobalPromiseTypeAnnotation(node *ast.Node) bool {
	if node != nil && node.Kind == ast.KindParenthesizedType {
		return r.isGlobalPromiseTypeAnnotation(node.Type())
	}
	if node != nil && node.Kind == ast.KindUnionType {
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
			if !r.isGlobalPromiseTypeAnnotation(member) {
				return false
			}
		}
		return true
	}
	return r.isGlobalPromiseTypeReference(node)
}

// getDirectTypeAnnotationBooleanState is upstream lines 2112-2143.
func (r *runner) getDirectTypeAnnotationBooleanState(node *ast.Node, state typeState) string {
	if r.hasMissingRequiredTypeArguments(node) {
		return stateUnknown
	}
	if r.isGlobalPromiseTypeAnnotation(node) {
		return stateNonBoolean
	}
	stateFromFunctionTypeAnnotation := r.getFunctionTypeAnnotationBooleanState(node, state)
	if stateFromFunctionTypeAnnotation != stateUnknown {
		return stateFromFunctionTypeAnnotation
	}
	isCallable := r.isCallableTypeAnnotation(node, newTypeState(), map[*ast.Node]bool{})
	if isCallable && r.getPromisedTypeAnnotationBooleanState(node, withNullish(state, true)) == stateBoolean {
		return stateUnknown
	}
	if isCallable && r.isPromisedTypeAnnotation(node, newTypeState(), map[*ast.Node]bool{}) {
		return stateUnknown
	}
	return r.getTypeAnnotationBooleanState(node, state)
}

// getFunctionTypeAnnotationBooleanState is upstream lines 336-356.
func (r *runner) getFunctionTypeAnnotationBooleanState(node *ast.Node, state typeState) string {
	if !state.functionTypesAreBoolean || !r.isCallableTypeAnnotation(node, newTypeState(), map[*ast.Node]bool{}) {
		return stateUnknown
	}
	stateFromPromised := r.getPromisedTypeAnnotationBooleanState(node, withNullish(state, false))
	if stateFromPromised != stateUnknown || r.hasNullableType(node) ||
		r.hasUnresolvedTypeParameterReference(node, &state, node, false) {
		return stateFromPromised
	}
	return r.getFunctionReturnTypeInformationBooleanState(node, false)
}

// getPromisedTypeAnnotationBooleanState is upstream lines 1669-1726.
func (r *runner) getPromisedTypeAnnotationBooleanState(node *ast.Node, state typeState) string {
	if r.hasMissingRequiredTypeArguments(node) {
		return stateUnknown
	}
	if node != nil && node.Kind == ast.KindParenthesizedType {
		return r.getPromisedTypeAnnotationBooleanState(node.Type(), state)
	}
	if node != nil && node.Kind == ast.KindFunctionType {
		if !state.functionTypesAreBoolean {
			return stateNonBoolean
		}
		if r.isCallableTypeAnnotation(node.Type(), state, map[*ast.Node]bool{}) {
			return stateUnknown
		}
		return r.getPromisedTypeAnnotationBooleanState(node.Type(), withFunctionTypes(state, false))
	}
	if node != nil && node.Kind == ast.KindUnionType {
		var states []string
		for _, member := range typeMembers(node) {
			if !nullishTypeAnnotation(member) || !state.allowNullish {
				states = append(states, r.getPromisedTypeAnnotationBooleanState(member, state))
			}
		}
		return combineBooleanStates(states)
	}
	if node != nil && node.Kind == ast.KindIntersectionType {
		var callableTypes []*ast.Node
		for _, member := range typeMembers(node) {
			if r.isCallableTypeAnnotation(member, state, map[*ast.Node]bool{}) {
				callableTypes = append(callableTypes, member)
			}
		}
		if len(callableTypes) > 0 {
			if !state.functionTypesAreBoolean {
				return stateNonBoolean
			}
			var states []string
			for _, member := range callableTypes {
				states = append(states, r.getPromisedTypeAnnotationBooleanState(member, state))
			}
			return combineBooleanStates(states)
		}
		var states []string
		for _, member := range typeMembers(node) {
			if r.isPromisedTypeAnnotation(member, state, map[*ast.Node]bool{}) {
				states = append(states, r.getPromisedTypeAnnotationBooleanState(member, state))
			}
		}
		if len(states) == 0 {
			return stateUnknown
		}
		return combineBooleanStates(states)
	}
	if node != nil && node.Kind == ast.KindTypeLiteral {
		return r.getPromisedTypeMembersBooleanState(membersOf(node), state)
	}
	if node != nil && node.Kind == ast.KindTypeReference {
		return r.getPromisedTypeReferenceBooleanState(node, state)
	}
	return r.getTypeAnnotationBooleanState(node, withFunctionTypes(state, false))
}

// getPromisedTypeMembersBooleanState is upstream lines 1728-1739.
func (r *runner) getPromisedTypeMembersBooleanState(members []*ast.Node, state typeState) string {
	var callSignatures []*ast.Node
	for _, member := range members {
		if member.Kind == ast.KindCallSignature {
			callSignatures = append(callSignatures, member)
		}
	}
	if len(callSignatures) > 0 {
		if !state.functionTypesAreBoolean {
			return stateNonBoolean
		}
		var states []string
		for _, member := range callSignatures {
			states = append(states, r.getPromisedTypeAnnotationBooleanState(member.Type(), withFunctionTypes(state, false)))
		}
		return combineBooleanStates(states)
	}
	if len(members) > 0 {
		return stateNonBoolean
	}
	return stateUnknown
}

// getPromisedTypeReferenceBooleanState is upstream lines 1604-1667.
func (r *runner) getPromisedTypeReferenceBooleanState(node *ast.Node, state typeState) string {
	if binding, ok := getTypeParameterResolution(node, &state); ok {
		return r.getPromisedTypeAnnotationBooleanState(binding.node, *binding.state)
	}
	typeArguments := getTypeArguments(node)
	if r.isGlobalPromiseTypeReference(node) {
		return r.getTypeAnnotationBooleanState(typeArguments[0], withFunctionTypes(state, false))
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	if name == "" || state.visitedTypeReferenceNodes[node] {
		return stateUnknown
	}
	state.visitedTypeReferenceNodes[node] = true

	definitions := r.typeDefinitions(name, node)
	result := stateUnknown
	interfaceDefinitions := r.interfaceDefinitions(name, node)
	if len(interfaceDefinitions) > 0 {
		var callSignatureStates []string
		for _, definition := range interfaceDefinitions {
			definitionState := withTypeParameters(state, getTypeParameterTypes(definition, typeArguments, &state))
			callSignatureStates = append(callSignatureStates, r.getInterfaceCallSignatureBooleanStates(definition, definitionState, func(returnType *ast.Node, returnState typeState) string {
				return r.getPromisedTypeAnnotationBooleanState(returnType, withFunctionTypes(returnState, false))
			}, map[*ast.Node]bool{})...)
		}
		result = combineBooleanStates(callSignatureStates)
	} else if len(definitions) > 0 && definitions[0].Kind == ast.KindTypeAliasDeclaration {
		definition := definitions[0]
		definitionState := withTypeParameters(state, getTypeParameterTypes(definition, typeArguments, &state))
		result = r.getPromisedTypeAnnotationBooleanState(definition.Type(), definitionState)
	}

	delete(state.visitedTypeReferenceNodes, node)
	if result == stateUnknown && r.canUseTypeInformationFallback(node, state, definitions) {
		if r.isCallableTypeAnnotation(node, state, map[*ast.Node]bool{}) {
			result = r.getFunctionReturnTypeInformationBooleanState(node, state.allowNullish)
		} else {
			result = r.getPromisedTypeInformationBooleanState(node, state.allowNullish)
		}
	}
	return result
}

// isPromisedTypeAnnotation is upstream lines 966-1016.
func (r *runner) isPromisedTypeAnnotation(node *ast.Node, state typeState, visited map[*ast.Node]bool) bool {
	if r.hasMissingRequiredTypeArguments(node) {
		return false
	}
	if binding, ok := getTypeParameterResolution(node, &state); ok {
		return r.isPromisedTypeAnnotation(binding.node, *binding.state, visited)
	}
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindParenthesizedType:
		return r.isPromisedTypeAnnotation(node.Type(), state, visited)
	case ast.KindFunctionType:
		if r.isCallableTypeAnnotation(node.Type(), state, map[*ast.Node]bool{}) {
			return false
		}
		return r.isPromisedTypeAnnotation(node.Type(), state, visited)
	case ast.KindIntersectionType:
		var callableTypes []*ast.Node
		for _, member := range typeMembers(node) {
			if r.isCallableTypeAnnotation(member, state, map[*ast.Node]bool{}) {
				callableTypes = append(callableTypes, member)
			}
		}
		if len(callableTypes) > 0 {
			for _, member := range callableTypes {
				if !r.isPromisedTypeAnnotation(member, state, visited) {
					return false
				}
			}
			return true
		}
		for _, member := range typeMembers(node) {
			if r.isPromisedTypeAnnotation(member, state, visited) {
				return true
			}
		}
		return false
	case ast.KindTypeLiteral:
		var callSignatures []*ast.Node
		for _, member := range membersOf(node) {
			if member.Kind == ast.KindCallSignature {
				callSignatures = append(callSignatures, member)
			}
		}
		if len(callSignatures) == 0 {
			return false
		}
		for _, member := range callSignatures {
			if !r.isPromisedTypeAnnotation(member.Type(), state, visited) {
				return false
			}
		}
		return true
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
			if !r.isPromisedTypeAnnotation(member, state, visited) {
				return false
			}
		}
		return true
	case ast.KindTypeReference:
		return r.isPromisedTypeReference(node, state, visited)
	}
	return false
}

// isPromisedTypeReference is upstream lines 922-964.
func (r *runner) isPromisedTypeReference(node *ast.Node, state typeState, visited map[*ast.Node]bool) bool {
	if r.isGlobalPromiseTypeReference(node) {
		return true
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	definitions := r.typeDefinitions(name, node)
	if len(definitions) == 0 || visited[node] {
		return false
	}
	nextVisited := copyVisited(visited)
	nextVisited[node] = true

	sawTrue, sawFalse := false, false
	for _, definition := range definitions {
		definitionState := withTypeParameters(state, getTypeParameterTypes(definition, getTypeArguments(node), &state))
		switch {
		case definition.Kind == ast.KindTypeAliasDeclaration:
			if r.isPromisedTypeAnnotation(definition.Type(), definitionState, nextVisited) {
				sawTrue = true
			} else {
				sawFalse = true
			}
		case definition.Kind == ast.KindInterfaceDeclaration:
			switch r.getPromisedInterfaceState(definition, definitionState, nextVisited) {
			case triTrue:
				sawTrue = true
			case triFalse:
				sawFalse = true
			}
		default:
			sawFalse = true
		}
	}
	return sawTrue && !sawFalse
}

// getPromisedInterfaceState is upstream lines 745-806.
func (r *runner) getPromisedInterfaceState(interfaceNode *ast.Node, state typeState, visited map[*ast.Node]bool) triState {
	hasCallSignature := false
	for _, member := range membersOf(interfaceNode) {
		if member.Kind != ast.KindCallSignature {
			continue
		}
		hasCallSignature = true
		if !r.isPromisedTypeAnnotation(member.Type(), state, visited) {
			return triFalse
		}
	}
	for _, heritage := range interfaceExtends(interfaceNode) {
		name := getTypeName(exprOf(heritage))
		if name == "" || visited[heritage] {
			continue
		}
		nextVisited := copyVisited(visited)
		nextVisited[heritage] = true
		for _, definition := range r.typeDefinitions(name, heritage) {
			definitionState := withTypeParameters(state, getTypeParameterTypes(definition, getTypeArguments(heritage), &state))
			if definition.Kind == ast.KindInterfaceDeclaration {
				switch r.getPromisedInterfaceState(definition, definitionState, nextVisited) {
				case triFalse:
					return triFalse
				case triTrue:
					hasCallSignature = true
				}
			} else if definition.Kind == ast.KindTypeAliasDeclaration {
				returnTypes := r.getCallSignatureReturnTypes(definition.Type(), definitionState, map[*ast.Node]bool{})
				if len(returnTypes) > 0 {
					hasCallSignature = true
					for _, returnType := range returnTypes {
						if !r.isPromisedTypeAnnotation(returnType.node, *returnType.state, nextVisited) {
							return triFalse
						}
					}
				}
			}
		}
	}
	if hasCallSignature {
		return triTrue
	}
	return triUndefined
}

// isCallableTypeAnnotation is upstream lines 1018-1084.
func (r *runner) isCallableTypeAnnotation(node *ast.Node, state typeState, visited map[*ast.Node]bool) bool {
	if r.hasMissingRequiredTypeArguments(node) {
		return false
	}
	if binding, ok := getTypeParameterResolution(node, &state); ok {
		return r.isCallableTypeAnnotation(binding.node, *binding.state, visited)
	}
	if isFunctionTypeAnnotation(node, r) {
		return true
	}
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindParenthesizedType:
		return r.isCallableTypeAnnotation(node.Type(), state, visited)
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
			if !r.isCallableTypeAnnotation(member, state, visited) {
				return false
			}
		}
		return true
	case ast.KindIntersectionType:
		for _, member := range typeMembers(node) {
			if r.isCallableTypeAnnotation(member, state, visited) {
				return true
			}
		}
		return false
	case ast.KindTypeReference:
	default:
		return false
	}

	if node.AsTypeReferenceNode().TypeName.Kind == ast.KindQualifiedName {
		return r.typeInformationHasCallSignatures(node)
	}
	name := getTypeName(node.AsTypeReferenceNode().TypeName)
	if name == "" || visited[node] {
		return false
	}
	definitions := r.typeDefinitions(name, node)
	if len(definitions) == 0 {
		return false
	}
	nextVisited := copyVisited(visited)
	nextVisited[node] = true
	for _, definition := range definitions {
		definitionState := withTypeParameters(state, getTypeParameterTypes(definition, getTypeArguments(node), &state))
		if definition.Kind == ast.KindInterfaceDeclaration {
			if len(r.getInterfaceCallSignatureBooleanStates(definition, definitionState, func(*ast.Node, typeState) string {
				return stateUnknown
			}, map[*ast.Node]bool{})) > 0 {
				return true
			}
		} else if definition.Kind == ast.KindTypeAliasDeclaration && r.isCallableTypeAnnotation(definition.Type(), definitionState, nextVisited) {
			return true
		}
	}
	return false
}
