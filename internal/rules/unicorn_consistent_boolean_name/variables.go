package unicorn_consistent_boolean_name

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
)

// The variable model mirrors the ESLint scope manager that upstream reads: a variable has
// definitions (`defs`) and references (`references`). Definitions and references are derived
// from the checker symbol, since tsgolint has no scope manager.

type definitionType int

const (
	defVariable definitionType = iota
	defParameter
	defFunctionName
	defType
	defOther
)

// definition mirrors an ESLint definition. For a Parameter, node is the function that owns it
// (upstream reads `definition.node.params`); for a Variable, node is the VariableDeclaration;
// for a FunctionName, node is the function declaration.
type definition struct {
	kind  definitionType
	node  *ast.Node
	name  *ast.Node
	param *ast.Node
}

// reference mirrors an ESLint reference. writeExpr is set for writes that carry a value
// (`x = v`, `const x = v`, `for (x of v)`, destructuring); isWrite marks every write.
type reference struct {
	identifier *ast.Node
	writeExpr  *ast.Node
	isWrite    bool
	init       bool
}

// variableKey identifies a variable: the symbol plus the name it is read under.
type variableKey struct {
	symbol *ast.Symbol
	name   string
}

type scopeVariable struct {
	name   string
	symbol *ast.Symbol
	defs   []definition
	refs   []reference
	// declNode is the declaration the variable is checked from.
	declNode *ast.Node
}

// variableOf builds the variable of an identifier that names a declaration or reference.
func (r *runner) variableOf(identifier *ast.Node) *scopeVariable {
	symbol := unicorn_shared.SymbolOfIdentifier(r.c, identifier)
	if symbol == nil {
		return nil
	}
	key := variableKey{symbol: symbol, name: identifier.Text()}
	if cached, ok := r.variables[key]; ok {
		return cached
	}
	if r.variables == nil {
		r.variables = map[variableKey]*scopeVariable{}
	}
	variable := &scopeVariable{name: identifier.Text(), symbol: symbol}
	r.variables[key] = variable
	for _, declaration := range symbol.Declarations {
		if def, ok := definitionOf(declaration, identifier.Text()); ok {
			variable.defs = append(variable.defs, def)
		}
	}
	for _, identifierRef := range r.references(symbol) {
		variable.refs = append(variable.refs, referenceOf(identifierRef))
	}
	return variable
}

// definitionOf maps a declaration to an ESLint-style definition. Declarations that upstream never
// reads (classes, enums, imports) are defOther, so they still count toward a variable's defs.
func definitionOf(declaration *ast.Node, name string) (definition, bool) {
	nameNode := declaration.Name()
	switch declaration.Kind {
	case ast.KindVariableDeclaration:
		// A catch binding is a `CatchClause` definition in ESLint, which upstream never reads.
		if declaration.Parent != nil && declaration.Parent.Kind == ast.KindCatchClause {
			return definition{kind: defOther}, true
		}
		if nameNode == nil || nameNode.Kind != ast.KindIdentifier || nameNode.Text() != name {
			return definition{kind: defOther}, true
		}
		return definition{kind: defVariable, node: declaration, name: nameNode}, true
	case ast.KindParameter:
		if nameNode == nil || nameNode.Kind != ast.KindIdentifier || nameNode.Text() != name {
			return definition{kind: defOther}, true
		}
		return definition{kind: defParameter, node: declaration.Parent, name: nameNode, param: declaration}, true
	case ast.KindFunctionDeclaration:
		return definition{kind: defFunctionName, node: declaration, name: nameNode}, true
	case ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration, ast.KindTypeParameter:
		return definition{kind: defType, node: declaration, name: nameNode}, true
	}
	return definition{kind: defOther, node: declaration, name: nameNode}, true
}

// referenceOf classifies an identifier the way the ESLint scope manager does. A write without a
// value (`let x;`, update expressions) carries no writeExpr; upstream reads the parent for those.
func referenceOf(identifier *ast.Node) reference {
	ref := reference{identifier: identifier}
	parent := identifier.Parent
	if parent == nil {
		return ref
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration:
		if parent.Name() == identifier && initOf(parent) != nil {
			ref.isWrite, ref.init, ref.writeExpr = true, true, initOf(parent)
		} else if forStatement := parent.Parent; forStatement != nil && forStatement.Parent != nil &&
			(forStatement.Parent.Kind == ast.KindForInStatement || forStatement.Parent.Kind == ast.KindForOfStatement) &&
			initOf(forStatement.Parent) == forStatement && exprOf(forStatement.Parent) != nil {
			ref.isWrite, ref.writeExpr = true, exprOf(forStatement.Parent)
		}
	case ast.KindBinaryExpression:
		binary := parent.AsBinaryExpression()
		if binary.Left == identifier && isAssignmentOperator(binary.OperatorToken.Kind) {
			ref.isWrite, ref.writeExpr = true, binary.Right
		}
	case ast.KindForInStatement, ast.KindForOfStatement:
		if initOf(parent) == identifier {
			ref.isWrite, ref.writeExpr = true, exprOf(parent)
		}
	case ast.KindPrefixUnaryExpression, ast.KindPostfixUnaryExpression:
		if isUpdateOperator(parent) {
			ref.isWrite = true
		}
	}
	if !ref.isWrite && isDestructuringTarget(identifier) {
		ref.isWrite = true
		ref.writeExpr = identifier
	}
	return ref
}

func isAssignmentOperator(kind ast.Kind) bool {
	return kind == ast.KindEqualsToken || (kind >= ast.KindPlusEqualsToken && kind <= ast.KindCaretEqualsToken) ||
		kind == ast.KindAmpersandAmpersandEqualsToken || kind == ast.KindBarBarEqualsToken ||
		kind == ast.KindQuestionQuestionEqualsToken
}

// isUpdateOperator: a `++` or `--` expression (ESTree UpdateExpression).
func isUpdateOperator(node *ast.Node) bool {
	if node == nil {
		return false
	}
	var operator ast.Kind
	switch node.Kind {
	case ast.KindPrefixUnaryExpression:
		operator = node.AsPrefixUnaryExpression().Operator
	case ast.KindPostfixUnaryExpression:
		operator = node.AsPostfixUnaryExpression().Operator
	default:
		return false
	}
	return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken
}

// isDestructuringTarget: the identifier sits inside the target of a destructuring assignment.
func isDestructuringTarget(identifier *ast.Node) bool {
	child := identifier
	for parent := identifier.Parent; parent != nil; child, parent = parent, parent.Parent {
		switch parent.Kind {
		case ast.KindArrayLiteralExpression, ast.KindObjectLiteralExpression, ast.KindSpreadElement,
			ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment, ast.KindBindingElement:
			continue
		case ast.KindBinaryExpression:
			binary := parent.AsBinaryExpression()
			return binary.OperatorToken.Kind == ast.KindEqualsToken && binary.Left == child
		}
		return false
	}
	return false
}

// variableScopeNode is the function-like (or source file) that owns a declaration: the
// ESLint `variableScope`. Writes from another variable scope can break TypeScript's narrowing.
func variableScopeNode(node *ast.Node) *ast.Node {
	for current := node.Parent; current != nil; current = current.Parent {
		switch current.Kind {
		case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
			ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor,
			ast.KindSourceFile, ast.KindModuleBlock:
			return current
		}
	}
	return nil
}

// symbolTypeDeclarations returns the declarations of the type named by a reference, resolved from
// the location. Only the declaration kinds upstream reads are kept (interfaces, aliases, type parameters).
func (r *runner) typeDefinitions(name string, location *ast.Node) []*ast.Node {
	symbol := r.c.ResolveName(name, location, ast.SymbolFlagsType, false)
	if symbol == nil {
		return nil
	}
	var found []*ast.Node
	for _, declaration := range symbol.Declarations {
		// ESLint's scope manager only sees the file being linted, so lib and other-file types have no definitions.
		if sourceFileOf(declaration) != r.file {
			continue
		}
		switch declaration.Kind {
		case ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration, ast.KindTypeParameter:
			found = append(found, declaration)
		}
	}
	return found
}

// sourceFileOf is the source file that contains node.
func sourceFileOf(node *ast.Node) *ast.SourceFile {
	for current := node; current != nil; current = current.Parent {
		if current.Kind == ast.KindSourceFile {
			return current.AsSourceFile()
		}
	}
	return nil
}

// isGlobalTypeReferenceName: upstream `getTypeDefinitions(name, scope).length === 0`.
func (r *runner) isGlobalTypeReferenceName(name string, location *ast.Node) bool {
	return len(r.typeDefinitions(name, location)) == 0
}

// interfaceDefinitions: upstream `getInterfaceDefinitions`.
func (r *runner) interfaceDefinitions(name string, location *ast.Node) []*ast.Node {
	var found []*ast.Node
	for _, declaration := range r.typeDefinitions(name, location) {
		if declaration.Kind == ast.KindInterfaceDeclaration {
			found = append(found, declaration)
		}
	}
	return found
}

// definitionTypeTag is upstream getJSDocumentTypeAnnotation for a definition's name: the @type tag of
// the declaration, or the @param tag of a parameter.
func (r *runner) definitionTypeTag(def definition) *jsAnnotation {
	switch def.kind {
	case defVariable:
		// upstream getJSDocumentTypeAnnotation: a declarator with a native type or an `as` initializer has none.
		if def.node.Type() != nil || hasNativeTypeAssertion(initOf(def.node)) {
			return nil
		}
		return tagAnnotation(r.documentationTags(variableOwners(def.node)...), isTypeTag)
	case defParameter:
		// upstream getJSDocumentTypeAnnotation: a parameter with a native type has no documented type.
		if def.param == nil || def.param.Type() != nil {
			return nil
		}
		return r.parameterAnnotation(def.param)
	case defFunctionName:
		return tagAnnotation(r.documentationTags(def.node), isTypeTag)
	}
	return nil
}

func isTypeTag(tag jsdocTag) bool { return tag.name == "type" }

// definitionValueTag is upstream getJSDocumentValueTypeAnnotation (consistent-boolean-name.js lines 324-334):
// the definition's type tag, unless its function value declares a return type or is a generator.
func (r *runner) definitionValueTag(def definition) *jsAnnotation {
	annotation := r.definitionTypeTag(def)
	if annotation == nil || def.kind != defVariable {
		return annotation
	}
	functionNode := getFunctionValue(initOf(def.node))
	if functionNode != nil && (generatorToken(functionNode) != nil || functionNode.Type() != nil) &&
		jsCallableReturnType(annotation.typ) != nil {
		return nil
	}
	return annotation
}
