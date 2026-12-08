package unicorn_consistent_boolean_name

import (
	"github.com/microsoft/typescript-go/shim/ast"
)

// Port of the JSDoc half of utils/type-helpers.js and utils/jsdoc-type.js: the documented type of
// an identifier (getJSDocumentTypeAnnotation), and hasJSDocumentTypeReference. The checker-type
// judgment stays in checkerKind.

// jsdocDeclarationAnnotation is upstream getJSDocumentTypeAnnotation (jsdoc-type.js) for an
// identifier. A declaration reads its own tags; a reference follows its single definition.
func (r *runner) jsdocDeclarationAnnotation(node *ast.Node) *jsAnnotation {
	if node == nil || node.Kind != ast.KindIdentifier {
		return nil
	}
	parent := node.Parent
	if parent != nil && parent.Kind == ast.KindVariableDeclaration && parent.Name() == node {
		if parent.Type() != nil || hasNativeTypeAssertion(initOf(parent)) {
			return nil
		}
		return tagAnnotation(r.documentationTags(variableOwners(parent)...), func(tag jsdocTag) bool { return tag.name == "type" })
	}
	if parent != nil && parent.Kind == ast.KindParameter && parent.Name() == node {
		if parent.Type() != nil {
			return nil
		}
		if annotation := r.parameterAnnotation(parent); annotation != nil && annotation.typ != nil {
			return annotation
		}
		return nil
	}
	variable := r.variableOf(node)
	if variable == nil || len(variable.defs) != 1 || variable.defs[0].name == node || variable.defs[0].name == nil {
		return nil
	}
	return r.jsdocDeclarationAnnotation(variable.defs[0].name)
}

// hasJSDocumentTypeReference is upstream hasJSDocumentTypeReference (type-helpers.js lines 157-188).
func (r *runner) hasJSDocumentTypeReference(node *ast.Node) bool {
	return r.hasJSDocumentTypeReferenceVisited(node, map[*ast.Symbol]bool{})
}

func (r *runner) hasJSDocumentTypeReferenceVisited(node *ast.Node, visited map[*ast.Symbol]bool) bool {
	node = unwrapTypeScriptExpression(node)
	if node == nil {
		return false
	}
	if node.Kind == ast.KindIdentifier {
		if r.jsdocDeclarationAnnotation(node) != nil {
			return true
		}
		variable := r.variableOf(node)
		if variable == nil || len(variable.defs) != 1 {
			return false
		}
		definition := variable.defs[0]
		if definition.kind != defVariable || definition.node.Name() != definition.name || initOf(definition.node) == nil || visited[variable.symbol] {
			return false
		}
		visited[variable.symbol] = true
		return r.hasJSDocumentTypeReferenceVisited(initOf(definition.node), visited)
	}
	if isFunctionNodeKind(node) || node.Kind == ast.KindClassDeclaration || node.Kind == ast.KindClassExpression {
		return false
	}
	found := false
	node.ForEachChild(func(child *ast.Node) bool {
		if found || ast.IsTypeNode(child) {
			return false
		}
		found = r.hasJSDocumentTypeReferenceVisited(child, visited)
		return found
	})
	return found
}

// isFunctionNodeKind is isFunction for the function-like declarations and expressions.
func isFunctionNodeKind(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	}
	return false
}

// jsdocKindTargets are the documented names each collection kind accepts (upstream createBuiltinTypeCheckers
// and the is-array / is-string / is-boolean name sets).
var jsdocKindTargets = []struct {
	kind    string
	targets map[string]bool
}{
	{kindArray, map[string]bool{"Array": true, "ReadonlyArray": true, "Int8Array": true, "Uint8Array": true,
		"Uint8ClampedArray": true, "Int16Array": true, "Uint16Array": true, "Int32Array": true, "Uint32Array": true,
		"Float32Array": true, "Float64Array": true, "BigInt64Array": true, "BigUint64Array": true, "Float16Array": true}},
	{kindKeyed, map[string]bool{"Map": true, "WeakMap": true, "URLSearchParams": true, "Headers": true, "FormData": true}},
	{kindSet, map[string]bool{"Set": true}},
	{kindWeakSet, map[string]bool{"WeakSet": true}},
	{kindString, map[string]bool{"string": true}},
	{kindRegexp, map[string]bool{"RegExp": true}},
}

// jsdocKindOf classifies a documented identifier by its JSDoc type: the first collection kind whose
// names the documented type matches. Untyped or undocumented nodes return kindNone.
func (r *runner) jsdocKindOf(node *ast.Node) string {
	annotation := r.jsdocDeclarationAnnotation(unwrapTypeScriptExpression(node))
	if annotation == nil {
		return kindNone
	}
	for _, candidate := range jsdocKindTargets {
		if jsDocumentType(annotation, jsTypeOptions{targets: candidate.targets}) == jsTargetMatch {
			return candidate.kind
		}
	}
	return kindNone
}

// jsdocMatches reports whether a documented identifier's JSDoc type names one of the targets.
func (r *runner) jsdocMatches(node *ast.Node, targets map[string]bool) bool {
	annotation := r.jsdocDeclarationAnnotation(unwrapTypeScriptExpression(node))
	return annotation != nil && jsDocumentType(annotation, jsTypeOptions{targets: targets}) == jsTargetMatch
}
