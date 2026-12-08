package unicorn_consistent_boolean_name

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Ports of utils/get-type-boolean-state.js and the type-information helpers of
// consistent-boolean-name.js (lines 652-740, 1772-1812).
//
// Gap: the shim does not export the checker's getAwaitedType. unionAwaitedState and
// awaitedIsSelf approximate it from getPromisedTypeOfPromise per union member.

// combineBooleanStates is upstream combineBooleanStates: unknown when empty or any unknown,
// boolean when all are boolean, otherwise non-boolean.
func combineBooleanStates(states []string) string {
	if len(states) == 0 {
		return stateUnknown
	}
	allBoolean := true
	for _, state := range states {
		if state == stateUnknown {
			return stateUnknown
		}
		if state != stateBoolean {
			allBoolean = false
		}
	}
	if allBoolean {
		return stateBoolean
	}
	return stateNonBoolean
}

// isNullishType: the intrinsic null and undefined types.
func isNullishType(t *checker.Type) bool {
	return utils.IsTypeFlagSet(t, checker.TypeFlagsNull|checker.TypeFlagsUndefined)
}

// isUnknownType is upstream isUnknownType: any, error, unknown.
func isUnknownType(t *checker.Type) bool {
	return utils.IsTypeFlagSet(t, checker.TypeFlagsAny|checker.TypeFlagsUnknown)
}

// getTypeBooleanState is upstream getTypeBooleanState (get-type-boolean-state.js lines 27-80).
func (r *runner) getTypeBooleanState(t *checker.Type, visited map[*checker.Type]bool, functionTypesAreBoolean bool) string {
	if isUnknownType(t) || utils.IsTypeFlagSet(t, checker.TypeFlagsNever) {
		return stateUnknown
	}
	if visited[t] {
		return stateUnknown
	}
	visited[t] = true
	defer delete(visited, t)

	if t.IsTypeParameter() {
		constraint := r.c.GetConstraintOfTypeParameter(t)
		if constraint == nil {
			return stateUnknown
		}
		return r.getTypeBooleanState(constraint, visited, functionTypesAreBoolean)
	}
	if nonNullable := r.c.GetNonNullableType(t); nonNullable != t {
		return r.getTypeBooleanState(nonNullable, visited, functionTypesAreBoolean)
	}
	if t.IsUnion() {
		var states []string
		for _, part := range utils.UnionTypeParts(t) {
			if isNullishType(part) {
				continue
			}
			states = append(states, r.getTypeBooleanState(part, visited, functionTypesAreBoolean))
		}
		return combineBooleanStates(states)
	}
	if signatures := r.c.GetSignaturesOfType(t, checker.SignatureKindCall); len(signatures) > 0 {
		if !functionTypesAreBoolean {
			return stateNonBoolean
		}
		var states []string
		for _, signature := range signatures {
			states = append(states, r.getTypeBooleanState(r.c.GetReturnTypeOfSignature(signature), visited, false))
		}
		return combineBooleanStates(states)
	}
	if constraint := r.c.GetBaseConstraintOfType(t); constraint != nil && constraint != t {
		return r.getTypeBooleanState(constraint, visited, functionTypesAreBoolean)
	}
	if len(r.c.GetPropertiesOfType(t)) == 0 {
		return stateUnknown
	}
	if r.c.TypeToString(r.c.GetWidenedType(r.c.GetBaseTypeOfLiteralType(t))) == "boolean" {
		return stateBoolean
	}
	return stateNonBoolean
}

// promisedTypeOf is the awaited-or-promised type upstream reads for a possibly promised type.
// It returns nil when the type is not promised.
func (r *runner) promisedTypeOf(t *checker.Type) *checker.Type {
	if t.IsUnion() {
		return nil
	}
	return r.c.GetPromisedTypeOfPromise(t)
}

// getPossiblyPromisedTypeBooleanState is upstream lines 726-738.
func (r *runner) getPossiblyPromisedTypeBooleanState(t *checker.Type, allowNullish bool) string {
	var awaited *checker.Type
	if t.IsUnion() {
		return r.unionAwaitedState(t, allowNullish)
	}
	awaited = r.c.GetPromisedTypeOfPromise(t)
	if awaited == nil {
		return stateUnknown
	}
	nonNullable := r.c.GetNonNullableType(awaited)
	if allowNullish || nonNullable == awaited {
		return r.getTypeBooleanState(nonNullable, map[*checker.Type]bool{}, false)
	}
	return stateUnknown
}

// unionAwaitedState is the union branch of getPossiblyPromisedTypeBooleanState. The awaited
// union is judged member by member: a promised member contributes its awaited type, any other
// member contributes itself.
func (r *runner) unionAwaitedState(t *checker.Type, allowNullish bool) string {
	var states []string
	for _, part := range utils.UnionTypeParts(t) {
		awaited := part
		if promised := r.c.GetPromisedTypeOfPromise(part); promised != nil {
			awaited = promised
		}
		nonNullable := r.c.GetNonNullableType(awaited)
		if !allowNullish && nonNullable != awaited {
			return stateUnknown
		}
		states = append(states, r.getTypeBooleanState(nonNullable, map[*checker.Type]bool{}, false))
	}
	return combineBooleanStates(states)
}

// awaitedIsSelf is `checker.getAwaitedType(t) === t` for a non-union type: t is not a thenable.
func (r *runner) awaitedIsSelf(t *checker.Type) bool {
	if t.IsUnion() {
		for _, part := range utils.UnionTypeParts(t) {
			if r.c.GetPromisedTypeOfPromise(part) != nil {
				return false
			}
		}
		return true
	}
	return r.c.GetPromisedTypeOfPromise(t) == nil
}

// getTypeInformationBooleanState is upstream getTypeInformationBooleanState (lines 652-670).
func (r *runner) getTypeInformationBooleanState(node *ast.Node, functionTypesAreBoolean bool, allowNullish bool) string {
	t := r.typeOf(node)
	nonNullable := r.c.GetNonNullableType(t)
	if !allowNullish && nonNullable != t {
		return stateUnknown
	}
	if !allowNullish && r.hasNullableType(node) {
		return stateUnknown
	}
	return r.getTypeBooleanState(t, map[*checker.Type]bool{}, functionTypesAreBoolean)
}

// getPromisedTypeInformationBooleanState is upstream lines 711-724.
func (r *runner) getPromisedTypeInformationBooleanState(node *ast.Node, allowNullish bool) string {
	t := r.typeOf(node)
	nonNullable := r.c.GetNonNullableType(t)
	if !allowNullish && nonNullable != t {
		return stateUnknown
	}
	if !allowNullish && r.hasNullableType(node) {
		return stateUnknown
	}
	return r.getPossiblyPromisedTypeBooleanState(nonNullable, allowNullish)
}

// hasNullableType is upstream lines 672-709.
func (r *runner) hasNullableType(node *ast.Node) bool {
	if node != nil && node.Kind == ast.KindParenthesizedType {
		return r.hasNullableType(node.Type())
	}
	if node != nil && node.Kind == ast.KindUnionType {
		for _, member := range typeMembers(node) {
			if nullishTypeAnnotation(member) {
				return true
			}
		}
	}
	var hasNullishType func(t *checker.Type, visited map[*checker.Type]bool) bool
	hasNullishType = func(t *checker.Type, visited map[*checker.Type]bool) bool {
		if t == nil || visited[t] {
			return false
		}
		visited[t] = true
		if r.c.GetNonNullableType(t) != t {
			return true
		}
		if t.IsUnion() {
			for _, part := range utils.UnionTypeParts(t) {
				if hasNullishType(part, visited) {
					return true
				}
			}
		}
		if promised := r.c.GetPromisedTypeOfPromise(t); promised != nil && hasNullishType(promised, visited) {
			return true
		}
		for _, signature := range r.c.GetSignaturesOfType(t, checker.SignatureKindCall) {
			if hasNullishType(r.c.GetReturnTypeOfSignature(signature), visited) {
				return true
			}
		}
		return false
	}
	return hasNullishType(r.typeOf(node), map[*checker.Type]bool{})
}

// typeInformationHasCallSignatures is `type.getCallSignatures().length > 0` for a node's type.
func (r *runner) typeInformationHasCallSignatures(node *ast.Node) bool {
	return len(r.c.GetSignaturesOfType(r.typeOf(node), checker.SignatureKindCall)) > 0
}

// getFunctionReturnTypeInformationBooleanState is upstream lines 1772-1811.
func (r *runner) getFunctionReturnTypeInformationBooleanState(node *ast.Node, allowNullish bool) string {
	if node == nil {
		return stateUnknown
	}
	for node != nil && node.Kind == ast.KindParenthesizedType {
		node = node.Type()
	}
	var signatures []*checker.Signature
	if isFunctionNode(node) {
		if signature := r.c.GetSignatureFromDeclaration(node); signature != nil {
			signatures = []*checker.Signature{signature}
		}
	} else {
		signatures = r.c.GetSignaturesOfType(r.typeOf(node), checker.SignatureKindCall)
	}
	var states []string
	for _, signature := range signatures {
		returnType := r.c.GetReturnTypeOfSignature(signature)
		nonNullableReturnType := r.c.GetNonNullableType(returnType)
		if !allowNullish && nonNullableReturnType != returnType {
			states = append(states, stateUnknown)
			continue
		}
		if r.awaitedIsSelf(nonNullableReturnType) {
			states = append(states, r.getTypeBooleanState(nonNullableReturnType, map[*checker.Type]bool{}, false))
			continue
		}
		defaultState := newTypeState()
		if r.hasUnresolvedTypeParameterReference(node.Type(), &defaultState, node, false) {
			states = append(states, stateUnknown)
			continue
		}
		states = append(states, r.getPossiblyPromisedTypeBooleanState(nonNullableReturnType, allowNullish))
	}
	return combineBooleanStates(states)
}
