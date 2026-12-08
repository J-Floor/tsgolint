package unicorn_consistent_boolean_name

import (
	"regexp"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
)

// Ports of the rule body of consistent-boolean-name.js: checkVariable (lines 2633-2722 of the
// create function), getNameForPrefixCheck and its React/Vue helpers (lines 516-643), the
// reference-function checks (lines 407-446) and isAutofixableVariable (lines 2566-2598).

const (
	kindNone    = ""
	kindArray   = "array"
	kindKeyed   = "keyedCollection"
	kindRegexp  = "regexp"
	kindSet     = "set"
	kindString  = "string"
	kindWeakSet = "weakSet"
)

var stableReferenceSuffix = regexp.MustCompile(`(?:Ref|Reference)$`)

// hasReactReferenceSuffix is upstream hasReactReferenceSuffix (line 118).
func hasReactReferenceSuffix(name string) bool {
	return stableReferenceSuffix.MatchString(stripLeadingUnderscores(name))
}

// isInDeclareContext is upstream isInDeclareContext (lines 2599-2607). TypeScript marks nodes of an
// ambient (`declare`) context with the Ambient flag.
func isInDeclareContext(node *ast.Node) bool {
	for current := node; current != nil; current = current.Parent {
		if current.Flags&ast.NodeFlagsAmbient != 0 {
			return true
		}
	}
	return false
}

// hasWriteAfterInitialization is upstream hasWriteAfterInitialization (lines 309-310).
func hasWriteAfterInitialization(variable *scopeVariable) bool {
	for _, ref := range variable.refs {
		if !ref.init && ref.isWrite {
			return true
		}
	}
	return false
}

// checkVariable is upstream checkVariable (create, lines 2633-2722). identifier is the declared name.
func (r *runner) checkVariable(identifier *ast.Node, declaration *ast.Node) {
	variable := r.variableOf(identifier)
	if variable == nil || len(variable.defs) == 0 {
		return
	}
	if matchesIgnore := r.ignoredName(variable.name); matchesIgnore {
		return
	}
	if stripLeadingUnderscores(variable.name) == "" && !isUnderscoreCheckedParameter(declaration) {
		return
	}

	option := r.variableOption(variable)
	if option == modeNever || option == kindNone {
		return
	}

	nameForPrefixCheck := r.getNameForPrefixCheck(variable)
	if prefix, ok := booleanPrefix(nameForPrefixCheck, r.opts.Prefixes); ok {
		if r.getVariableBooleanState(variable, map[*ast.Symbol]bool{}, true) == stateNonBoolean &&
			!r.isBooleanReactReferenceVariable(variable) && !r.isBooleanVueReferenceVariable(variable) {
			r.ctx.ReportDiagnostic(rule.RuleDiagnostic{
				Range:    nameRange(r.file, identifier),
				RuleName: ruleName,
				Message: rule.RuleMessage{
					Id:          messageIDNonBoolean,
					Description: "`" + nameForPrefixCheck + "` starts with `" + prefix + "`, so it should be boolean.",
				},
				SourceFile: r.file,
			})
		}
		return
	}

	// For names without a boolean prefix, only structurally boolean values are reported.
	if option != modeAlways {
		return
	}
	if !r.isBooleanVariable(variable, map[*ast.Symbol]bool{}) ||
		r.getVariableBooleanState(variable, map[*ast.Symbol]bool{}, true) == stateNonBoolean {
		return
	}
	var init *ast.Node
	if declaration.Kind == ast.KindVariableDeclaration {
		init = initOf(declaration)
	}
	r.reportRename(identifier, variable.name, nameForPrefixCheck, declaration, init)
}

// variableOption is upstream getVariableOption (lines 483-498) with the mode read from the options.
func (r *runner) variableOption(variable *scopeVariable) string {
	if getFunctionDefinitions(variable) != nil {
		return r.opts.CheckFunctions
	}
	definition := getSupportedVariableDefinition(variable)
	if definition == nil {
		return kindNone
	}
	switch definition.kind {
	case defVariable:
		return r.opts.CheckVariables
	case defParameter:
		return r.opts.CheckArguments
	case defFunctionName:
		return r.opts.CheckFunctions
	}
	return kindNone
}

// isReactHookFunctionBinding is upstream isReactHookFunctionBinding (lines 516-547).
func (r *runner) isReactHookFunctionBinding(variable *scopeVariable) bool {
	if variable.name == "use" || !reactHookName.MatchString(variable.name) {
		return false
	}
	if getFunctionDefinitions(variable) != nil {
		return true
	}
	definition := getSupportedVariableDefinition(variable)
	if definition != nil && definition.kind == defFunctionName {
		return isFunctionValue(definition.node)
	}
	if definition == nil || definition.kind != defVariable {
		return false
	}
	init := initOf(definition.node)
	if getFunctionValue(init) != nil || r.isBooleanFunctionReference(init, map[*ast.Symbol]bool{}) ||
		r.isBooleanReturningFunctionReference(init) {
		return true
	}
	if r.isCallableTypeAnnotation(declaredTypeOfName(definition.name), newTypeState(), map[*ast.Node]bool{}) {
		return true
	}
	if annotation := r.definitionTypeTag(*definition); annotation != nil &&
		jsDocumentType(annotation, jsTypeOptions{allowNullishInMixedUnion: true, isTargetFunction: true}) == jsTargetMatch {
		return true
	}
	return r.typeInformationHasCallSignatures(definition.name)
}

// getNameForPrefixCheck is upstream getNameForPrefixCheck (lines 549-557).
func (r *runner) getNameForPrefixCheck(variable *scopeVariable) string {
	if !r.isReactHookFunctionBinding(variable) {
		return variable.name
	}
	hookName := variable.name[3:]
	if isScreamingCase(hookName) {
		return hookName
	}
	return lowerFirst(hookName)
}

// isReactUseReferenceCall is upstream isReactUseReferenceCall (lines 559-576).
func isReactUseReferenceCall(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindCallExpression {
		return false
	}
	callee := exprOf(node)
	if callee.Kind == ast.KindIdentifier {
		return callee.Text() == "useRef"
	}
	return callee.Kind == ast.KindPropertyAccessExpression && exprOf(callee).Kind == ast.KindIdentifier &&
		exprOf(callee).Text() == "React" && callee.Name().Text() == "useRef"
}

// isBooleanReactReferenceVariable is upstream isBooleanReactReferenceVariable (lines 595-603).
func (r *runner) isBooleanReactReferenceVariable(variable *scopeVariable) bool {
	definition := getSupportedVariableDefinition(variable)
	if definition == nil || definition.kind != defVariable || hasWriteAfterInitialization(variable) ||
		!hasReactReferenceSuffix(variable.name) || !isReactUseReferenceCall(initOf(definition.node)) {
		return false
	}
	arguments := initOf(definition.node).Arguments()
	if len(arguments) == 0 {
		return false
	}
	return r.getExpressionBooleanState(arguments[0], map[*ast.Symbol]bool{}, false) == stateBoolean
}

// isDirectVueFunctionReference is upstream isDirectVueFunctionReference (lines 578-593): the
// callee is `vue`'s own export, or it is declared in an ambient context.
func (r *runner) isDirectVueFunctionReference(node *ast.Node) bool {
	symbol := unicorn_shared.SymbolOfIdentifier(r.c, node)
	if symbol == nil {
		return true
	}
	for _, declaration := range symbol.Declarations {
		if isInDeclareContext(declaration) {
			continue
		}
		if declaration.Kind != ast.KindImportSpecifier {
			return false
		}
		importDeclaration := declaration.Parent.Parent.Parent
		if importDeclaration == nil || importDeclaration.Kind != ast.KindImportDeclaration ||
			importDeclaration.ModuleSpecifier().Text() != "vue" {
			return false
		}
		imported := declaration.PropertyName()
		if imported == nil {
			imported = declaration.Name()
		}
		if imported.Kind != ast.KindIdentifier || imported.Text() != node.Text() {
			return false
		}
	}
	return true
}

// unwrapVueComputedGetter is upstream unwrapVueComputedGetter (lines 605-615).
func unwrapVueComputedGetter(node *ast.Node) *ast.Node {
	for node != nil && (node.Kind == ast.KindParenthesizedExpression || node.Kind == ast.KindNonNullExpression ||
		node.Kind == ast.KindAsExpression || node.Kind == ast.KindTypeAssertionExpression || node.Kind == ast.KindSatisfiesExpression) {
		node = exprOf(node)
	}
	return node
}

// isBooleanVueReferenceVariable is upstream isBooleanVueReferenceVariable (lines 617-642).
func (r *runner) isBooleanVueReferenceVariable(variable *scopeVariable) bool {
	definition := getSupportedVariableDefinition(variable)
	if definition == nil || definition.kind != defVariable {
		return false
	}
	call := initOf(definition.node)
	if call == nil || call.Kind != ast.KindCallExpression || exprOf(call).Kind != ast.KindIdentifier ||
		!r.isDirectVueFunctionReference(exprOf(call)) || hasWriteAfterInitialization(variable) {
		return false
	}
	var argument *ast.Node
	if arguments := call.Arguments(); len(arguments) > 0 {
		argument = arguments[0]
	}
	if exprOf(call).Text() == "ref" {
		return r.getExpressionBooleanState(argument, map[*ast.Symbol]bool{}, false) == stateBoolean
	}
	getter := unwrapVueComputedGetter(argument)
	return exprOf(call).Text() == "computed" &&
		((isFunctionValue(getter) && !hasAsyncModifier(getter) && generatorToken(getter) == nil) ||
			r.isBooleanFunctionReference(getter, map[*ast.Symbol]bool{})) &&
		r.getGetterBooleanState(getter) == stateBoolean &&
		r.getExpressionBooleanState(argument, map[*ast.Symbol]bool{}, true) == stateBoolean
}

// getGetterBooleanState is upstream getGetterBooleanState (lines 2397-2425) for function getters.
func (r *runner) getGetterBooleanState(node *ast.Node) string {
	if node == nil {
		return stateUnknown
	}
	if node.Kind == ast.KindIdentifier {
		variable := r.variableOf(node)
		return r.getVariableBooleanState(variable, map[*ast.Symbol]bool{}, true)
	}
	annotation := r.returnAnnotation(node)
	var stateFromReturnType string
	if annotation != nil {
		stateFromReturnType = jsBooleanState(annotation, true, false)
	} else {
		stateFromReturnType = r.getTypeAnnotationBooleanState(node.Type(), stateFrom(boolPtr(false), nil))
	}
	if stateFromReturnType != stateUnknown {
		return stateFromReturnType
	}
	if signature := r.c.GetSignatureFromDeclaration(node); signature != nil {
		if state := r.getTypeBooleanState(r.c.GetReturnTypeOfSignature(signature), map[*checker.Type]bool{}, false); state != stateUnknown {
			return state
		}
	}
	if annotation != nil {
		return stateUnknown
	}
	return r.getFunctionBodyBooleanState(node, map[*ast.Symbol]bool{})
}

// isBooleanReturningFunctionReference is upstream isBooleanReturningFunctionReference (lines 407-446).
func (r *runner) isBooleanReturningFunctionReference(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindIdentifier {
		return false
	}
	variable := r.variableOf(node)
	if variable == nil || hasWriteAfterInitialization(variable) {
		return false
	}
	if functionDefinitions := getFunctionDefinitions(variable); functionDefinitions != nil {
		if hasGeneratorFunctionImplementation(variable.defs) {
			return false
		}
		for _, definition := range functionDefinitions {
			if !r.hasBooleanReturnType(definition.node) {
				return false
			}
		}
		return true
	}
	if len(variable.defs) != 1 {
		return false
	}
	definition := variable.defs[0]
	if typeNode := declaredTypeOfName(definition.name); typeNode != nil {
		return r.getFunctionTypeAnnotationBooleanState(typeNode, stateFrom(boolPtr(true), nil)) == stateBoolean
	}
	if definition.kind == defFunctionName {
		return generatorToken(definition.node) == nil && r.hasBooleanReturnType(definition.node)
	}
	return definition.kind == defVariable && definition.node.Parent != nil && definition.node.Parent.Flags&ast.NodeFlagsConst != 0 &&
		isFunctionValue(initOf(definition.node)) && generatorToken(initOf(definition.node)) == nil &&
		r.hasBooleanReturnType(initOf(definition.node))
}

// isAutofixableVariable is upstream isAutofixableVariable (lines 2566-2597) for a declaration.
func (r *runner) isAutofixable(declaration *ast.Node, init *ast.Node) bool {
	if declaration.Kind != ast.KindVariableDeclaration {
		return false
	}
	if declaration.Parent != nil && declaration.Parent.Parent != nil && declaration.Parent.Parent.Kind == ast.KindSourceFile &&
		r.file.ExternalModuleIndicator == nil {
		return false
	}
	if isInDeclareContext(declaration) || getFunctionValue(init) != nil {
		return false
	}
	if symbol := unicorn_shared.SymbolOfIdentifier(r.c, declaration.Name()); symbol != nil {
		for _, identifier := range r.references(symbol) {
			if isExportSpecifierLocal(identifier) || identifier.Parent.Kind == ast.KindExportAssignment {
				return false
			}
		}
	}
	if isExportedDeclaration(declaration) {
		return false
	}
	name := declaration.Name()
	if annotation := r.definitionTypeTag(definition{kind: defVariable, node: declaration, name: name}); annotation != nil &&
		jsBooleanState(annotation, true, true) == stateBoolean && jsBooleanState(annotation, false, false) != stateBoolean {
		return false
	}
	return !r.isBooleanFunctionLikeTypeAnnotation(declaredTypeOfName(name)) &&
		!r.isBooleanFunctionReference(init, map[*ast.Symbol]bool{}) &&
		!r.isBooleanReturningFunctionReference(init) &&
		r.getFunctionReturnTypeInformationBooleanState(init, false) != stateBoolean
}
