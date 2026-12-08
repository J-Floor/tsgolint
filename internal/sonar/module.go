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
// Go translation of SonarJS rules/helpers/module.ts (master @ 7d097df4).
// Ported symbols: importsModule, importsOrDependsOnModule, getFullyQualifiedName,
// getCurrentFileImports (as GetCurrentFileImports),
// removeNodePrefixIfExists, and the internal computeCurrentFileImports,
// collectStaticImports, collectScopedVariableImports (+ collectScopeImports,
// collectVariableImports), getRequireModuleName, getRequireCall,
// getDynamicImportModuleName, getDynamicImportExpression, isRequire (as IsRequire),
// getModuleNameFromRequire, getFullyQualifiedNameRaw, checkFqnFromImport,
// addImportSpecifierQualifier, checkFqnFromTsImportEquals,
// isTypeOnlyImportBinding, checkFqnFromRequire, reduceToIdentifier, reduceTo,
// reduceMemberExpression.
// Also ported: getCurrentFileModuleReferences (with computeCurrentFileModuleReferences,
// getReferencedModuleName, getUnshadowedRequireModuleName and isGlobalShadowed, all
// internal).
// Not ported: getImportDeclarations, clearFileCaches.
//
// DIVERGENCES:
//   - `string | null` results are (string, bool); RemoveNodePrefixIfExists takes a
//     plain string (callers handle the null case).
//   - getFullyQualifiedName's optional `fqn` / `scope` parameters are internal (no
//     ported caller passes them).
//   - The builtin-global branch (`variable.writeable === false`) is driven by the
//     builtin-global model of scope.go: names the checker resolves only to other
//     declaration files (lib, @types), plus `undefined` / `globalThis`.
//   - reduceTo also steps through ParenthesizedExpression (absent in ESTree); a
//     ChainExpression step is unnecessary (TS has no such wrapper).
//   - getFullyQualifiedName(nil) returns ok=false; the TS code throws a TypeError
//     (`nodeToCheck.type` on undefined in reduceTo).
//   - In checkFqnFromRequire, a destructuring key that is not an Identifier
//     contributes "" (TS: `undefined`, which Array.join renders as "").
//   - GetCurrentFileModuleReferences returns a sorted, de-duplicated []string instead of
//     a ReadonlySet, and is NOT cached: the per-file cache lives in cache.go, which is
//     not part of this change, so every call walks the file again. It visits every
//     node (type nodes included) with an explicit stack. Matches: import / export
//     declarations with a string module specifier, `import x = require('m')`,
//     `import('m')` types, unshadowed `require('m')` calls (also `require('m').x`),
//     and `import('m')` / `await import('m')` expressions.
//   - isGlobalShadowed is `getVariableFromScope(getScope(node), name)` with at least
//     one definition; names that only exist as checker builtins have no definitions.
//   - The per-file imports cache is keyed by checker + file (cache.go), not by the
//     ESLint SourceCode object.

package sonar

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// GetCurrentFileImports is the Go form of `getCurrentFileImports(context)`: the
// module names imported by the file (top-level import declarations, and
// require()/import() calls used as variable initialisers). It returns a sorted
// copy; the TS Set's insertion order is not kept, so callers must not depend on
// order.
func GetCurrentFileImports(ctx rule.RuleContext) []string {
	imports := getCurrentFileImports(ctx)
	names := make([]string, 0, len(imports))
	for name := range imports {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func getCurrentFileImports(ctx rule.RuleContext) map[string]struct{} {
	c := getFileCache(ctx)
	if !c.importsComputed {
		c.imports = computeCurrentFileImports(ctx)
		c.importsComputed = true
	}
	return c.imports
}

// computeCurrentFileImports: the imports used by dependency-sensitive rules.
func computeCurrentFileImports(ctx rule.RuleContext) map[string]struct{} {
	imports := make(map[string]struct{})
	collectStaticImports(ctx, imports)
	collectScopedVariableImports(ctx, imports)
	return imports
}

func collectStaticImports(ctx rule.RuleContext, imports map[string]struct{}) {
	if ctx.SourceFile.Statements == nil {
		return
	}
	for _, node := range ctx.SourceFile.Statements.Nodes {
		if node.Kind == ast.KindImportDeclaration {
			source := node.AsImportDeclaration().ModuleSpecifier
			if IsStringLiteral(source) {
				imports[source.Text()] = struct{}{}
			}
		}
	}
}

func collectScopedVariableImports(ctx rule.RuleContext, imports map[string]struct{}) {
	for _, scope := range GetScopeManager(ctx).Scopes {
		collectScopeImports(scope, imports)
	}
}

func collectScopeImports(scope *Scope, imports map[string]struct{}) {
	for _, variable := range scope.Variables {
		collectVariableImports(variable, imports)
	}
}

func collectVariableImports(variable *Variable, imports map[string]struct{}) {
	for _, def := range variable.Defs {
		init := Init(def.Node)
		if def.Type != DefinitionTypeVariable || init == nil {
			continue
		}
		name, ok := getRequireModuleName(init)
		if !ok {
			name, ok = getDynamicImportModuleName(init)
		}
		if ok {
			imports[name] = struct{}{}
		}
	}
}

func getRequireModuleName(node *ast.Node) (string, bool) {
	requireCall := getRequireCall(UnwrapTypeScriptExpression(node))
	if requireCall == nil {
		return "", false
	}
	moduleName := Unparen(requireCall.Arguments()[0])
	if IsStringLiteral(moduleName) {
		return moduleName.Text(), true
	}
	return "", false
}

func getRequireCall(node *ast.Node) *ast.Node {
	if IsRequire(node) {
		return node
	}
	if IsMemberExpression(node) && IsRequire(MemberObject(node)) {
		return MemberObject(node)
	}
	return nil
}

func getDynamicImportModuleName(node *ast.Node) (string, bool) {
	dynamicImportExpression := getDynamicImportExpression(node)
	if dynamicImportExpression == nil {
		return "", false
	}
	arguments := dynamicImportExpression.Arguments()
	if len(arguments) == 0 {
		return "", false
	}
	moduleName := Unparen(arguments[0])
	if IsStringLiteral(moduleName) {
		return moduleName.Text(), true
	}
	return "", false
}

// isImportExpression is ESTree `node.type === 'ImportExpression'`.
func isImportExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression && node.Expression().Kind == ast.KindImportKeyword
}

func getDynamicImportExpression(node *ast.Node) *ast.Node {
	node = Unparen(node)
	if isImportExpression(node) {
		return node
	}
	if node != nil && node.Kind == ast.KindAwaitExpression && isImportExpression(Unparen(node.Expression())) {
		return Unparen(node.Expression())
	}
	return nil
}

// ImportsModule is the Go form of `importsModule(context, moduleNames)`: the file
// imports (import declaration, require, dynamic import) one of moduleNames.
func ImportsModule(ctx rule.RuleContext, moduleNames []string) bool {
	if len(moduleNames) == 0 {
		return false
	}
	imports := getCurrentFileImports(ctx)
	for _, name := range moduleNames {
		if _, ok := imports[name]; ok {
			return true
		}
	}
	return false
}

// ImportsOrDependsOnModule is the Go form of
// `importsOrDependsOnModule(context, imports, dependencies)`.
func ImportsOrDependsOnModule(ctx rule.RuleContext, imports []string, dependencies []string) bool {
	if ImportsModule(ctx, imports) {
		return true
	}
	sanitizedDeps := GetDependenciesSanitizePaths(ctx)
	for _, dependency := range dependencies {
		if sanitizedDeps.Has(dependency) {
			return true
		}
	}
	return false
}

// IsRequire is the Go form of `isRequire(node)`: `require(x)` with exactly one
// argument.
func IsRequire(node *ast.Node) bool {
	return node != nil &&
		node.Kind == ast.KindCallExpression &&
		Callee(node).Kind == ast.KindIdentifier &&
		Callee(node).Text() == "require" &&
		len(node.Arguments()) == 1
}

// getModuleNameFromRequire returns the Literal argument of `require(<literal>)`.
func getModuleNameFromRequire(node *ast.Node) *ast.Node {
	if IsRequire(node) {
		moduleName := Unparen(node.Arguments()[0])
		if IsLiteral(moduleName) {
			return moduleName
		}
	}
	return nil
}

// GetFullyQualifiedName is the Go form of `getFullyQualifiedName(context, node)`:
// the fully qualified name of node through imports / requires, `node:` prefix
// removed; ok=false for TS null.
func GetFullyQualifiedName(ctx rule.RuleContext, node *ast.Node) (string, bool) {
	fqn := []string{}
	visitedVars := []*Variable{}
	raw, ok := getFullyQualifiedNameRaw(ctx, node, &fqn, nil, &visitedVars)
	if !ok {
		return "", false
	}
	return RemoveNodePrefixIfExists(raw), true
}

func unshift(fqn *[]string, values ...string) {
	*fqn = append(append([]string{}, values...), *fqn...)
}

func getFullyQualifiedNameRaw(ctx rule.RuleContext, node *ast.Node, fqn *[]string, scope *Scope, visitedVars *[]*Variable) (string, bool) {
	node = Unparen(node)
	if node == nil {
		// TS: reduceTo reads `node.type` on undefined and throws; Go returns null.
		return "", false
	}
	nodeToCheck := reduceToIdentifier(node, fqn)

	if !IsIdentifier(nodeToCheck) {
		// require chaining, e.g. `require('lib')()` or `require('lib').prop()`
		if node.Kind == ast.KindCallExpression {
			qualifiers := []string{}
			maybeRequire := reduceTo(ast.KindCallExpression, Callee(node), &qualifiers)
			module := getModuleNameFromRequire(maybeRequire)
			if IsStringLiteral(module) {
				unshift(&qualifiers, module.Text())
				return strings.Join(qualifiers, "."), true
			}
		}
		return "", false
	}

	if scope == nil {
		scope = GetScope(ctx, node)
	}
	variable := GetVariableFromScope(scope, nodeToCheck.Text())

	if variable == nil || len(variable.Defs) > 1 {
		return "", false
	}

	// built-in variable
	if (variable.Writeable != nil && !*variable.Writeable) || slices.Contains(*visitedVars, variable) {
		unshift(fqn, nodeToCheck.Text())
		return strings.Join(*fqn, "."), true
	}

	var definition *Definition
	for _, def := range variable.Defs {
		if def.Type == DefinitionTypeImportBinding || def.Type == DefinitionTypeVariable {
			definition = def
			break
		}
	}
	if definition == nil {
		return "", false
	}

	// imports
	if fqnFromImport, ok := checkFqnFromImport(ctx, variable, definition, fqn, visitedVars); ok {
		return fqnFromImport, true
	}

	// requires
	if fqnFromRequire, ok := checkFqnFromRequire(ctx, variable, definition, fqn, visitedVars); ok {
		return fqnFromRequire, true
	}

	return "", false
}

func checkFqnFromImport(ctx rule.RuleContext, variable *Variable, definition *Definition, fqn *[]string, visitedVars *[]*Variable) (string, bool) {
	if definition.Type != DefinitionTypeImportBinding {
		return "", false
	}

	specifier := definition.Node
	importDeclaration := definition.Parent
	if isTypeOnlyImportBinding(specifier, importDeclaration) {
		return "", false
	}
	addImportSpecifierQualifier(specifier, fqn)
	if importDeclaration != nil && importDeclaration.Kind == ast.KindImportDeclaration {
		source := importDeclaration.AsImportDeclaration().ModuleSpecifier
		if IsStringLiteral(source) {
			unshift(fqn, strings.Split(source.Text(), "/")...)
			return strings.Join(*fqn, "."), true
		}
	}
	return checkFqnFromTsImportEquals(ctx, variable, importDeclaration, fqn, visitedVars)
}

func addImportSpecifierQualifier(specifier *ast.Node, fqn *[]string) {
	if specifier.Kind != ast.KindImportSpecifier {
		return
	}
	imported := specifier.PropertyNameOrName()
	if imported != nil && imported.Kind == ast.KindIdentifier && imported.Text() != "default" {
		unshift(fqn, imported.Text())
	}
}

func checkFqnFromTsImportEquals(ctx rule.RuleContext, variable *Variable, importDeclaration *ast.Node, fqn *[]string, visitedVars *[]*Variable) (string, bool) {
	if importDeclaration == nil || importDeclaration.Kind != ast.KindImportEqualsDeclaration {
		return "", false
	}

	importedModule := importDeclaration.AsImportEqualsDeclaration().ModuleReference
	if importedModule.Kind == ast.KindExternalModuleReference {
		expression := Unparen(importedModule.AsExternalModuleReference().Expression)
		if IsStringLiteral(expression) {
			unshift(fqn, strings.Split(expression.Text(), "/")...)
			return strings.Join(*fqn, "."), true
		}
	}
	if importedModule.Kind == ast.KindQualifiedName {
		*visitedVars = append(*visitedVars, variable)
		return getFullyQualifiedNameRaw(ctx, importedModule, fqn, variable.Scope, visitedVars)
	}
	return "", false
}

func isTypeOnlyImportBinding(specifier *ast.Node, importDeclaration *ast.Node) bool {
	return (importDeclaration != nil && importDeclaration.Kind == ast.KindImportDeclaration && IsTypeOnlyImport(importDeclaration)) ||
		(specifier.Kind == ast.KindImportSpecifier && specifier.IsTypeOnly()) ||
		(importDeclaration != nil && importDeclaration.Kind == ast.KindImportEqualsDeclaration && importDeclaration.IsTypeOnly())
}

func checkFqnFromRequire(ctx rule.RuleContext, variable *Variable, definition *Definition, fqn *[]string, visitedVars *[]*Variable) (string, bool) {
	value := GetUniqueWriteReference(variable)
	// requires
	if definition.Type == DefinitionTypeVariable && value != nil {
		// case for `const {Bucket} = require('aws-cdk-lib/aws-s3');`
		// case for `const {Bucket: foo} = require('aws-cdk-lib/aws-s3');`
		if id := definition.Node.Name(); id != nil && id.Kind == ast.KindObjectBindingPattern {
			for _, property := range id.AsBindingPattern().Elements.Nodes {
				element := property.AsBindingElement()
				// ESTree `property.value === definition.name`: a Property (not a
				// RestElement) without default value whose value is the identifier.
				if element.DotDotDotToken == nil && element.Initializer == nil && property.Name() == definition.Name {
					unshift(fqn, bindingPropertyKeyName(property))
				}
			}
		}
		nodeToCheck := reduceTo(ast.KindCallExpression, UnwrapTypeScriptExpression(value), fqn)
		module := getModuleNameFromRequire(nodeToCheck)
		if IsStringLiteral(module) {
			unshift(fqn, strings.Split(module.Text(), "/")...)
			return strings.Join(*fqn, "."), true
		}
		*visitedVars = append(*visitedVars, variable)
		return getFullyQualifiedNameRaw(ctx, nodeToCheck, fqn, variable.Scope, visitedVars)
	}
	return "", false
}

// bindingPropertyKeyName is `(property.key as estree.Identifier).name` for a
// BindingElement of an object binding pattern ("" for a non-identifier key).
func bindingPropertyKeyName(element *ast.Node) string {
	key := element.PropertyName()
	if key == nil {
		key = element.Name() // shorthand: key and value are the same identifier
	}
	if key.Kind == ast.KindComputedPropertyName {
		key = Unparen(key.AsComputedPropertyName().Expression)
	}
	if key.Kind == ast.KindIdentifier {
		return key.Text()
	}
	return ""
}

// RemoveNodePrefixIfExists is the Go form of `removeNodePrefixIfExists(fqn)` for
// a non-null fqn: `node:https.request` -> `https.request`.
func RemoveNodePrefixIfExists(fqn string) string {
	const nodeNamespace = "node:"
	if strings.HasPrefix(fqn, nodeNamespace) {
		return fqn[len(nodeNamespace):]
	}
	return fqn
}

func reduceToIdentifier(node *ast.Node, fqn *[]string) *ast.Node {
	return reduceTo(ast.KindIdentifier, node, fqn)
}

// reduceTo reduces node through member accesses, calls, tagged templates, `new`,
// non-null assertions and qualified names until a node of the given kind
// (KindIdentifier or KindCallExpression) is found, filling fqn with the accessed
// properties. The returned node still needs to be checked.
func reduceTo(kind ast.Kind, node *ast.Node, fqn *[]string) *ast.Node {
	nodeToCheck := node
	for nodeToCheck != nil && nodeToCheck.Kind != kind {
		if IsMemberExpression(nodeToCheck) {
			nodeToCheck = reduceMemberExpression(nodeToCheck, fqn)
		} else if nodeToCheck.Kind == ast.KindCallExpression && getModuleNameFromRequire(nodeToCheck) == nil {
			nodeToCheck = Callee(nodeToCheck)
		} else if nodeToCheck.Kind == ast.KindTaggedTemplateExpression {
			nodeToCheck = Unparen(nodeToCheck.AsTaggedTemplateExpression().Tag)
		} else if nodeToCheck.Kind == ast.KindNewExpression {
			nodeToCheck = Callee(nodeToCheck)
		} else if nodeToCheck.Kind == ast.KindNonNullExpression {
			nodeToCheck = Unparen(nodeToCheck.Expression())
		} else if nodeToCheck.Kind == ast.KindQualifiedName {
			qualified := nodeToCheck.AsQualifiedName()
			unshift(fqn, qualified.Right.Text())
			nodeToCheck = qualified.Left
		} else if nodeToCheck.Kind == ast.KindParenthesizedExpression {
			nodeToCheck = Unparen(nodeToCheck)
		} else {
			break
		}
	}
	return nodeToCheck
}

func reduceMemberExpression(node *ast.Node, fqn *[]string) *ast.Node {
	property := MemberProperty(node)
	if IsStringLiteral(property) {
		unshift(fqn, property.Text())
	} else if IsIdentifier(property) {
		unshift(fqn, property.Text())
	}
	return MemberObject(node)
}

// GetCurrentFileModuleReferences is the Go form of
// `getCurrentFileModuleReferences(sourceCode)`: all literal module references of the
// file, sorted and without duplicates.
//
// Supported patterns:
//
//	import foo from 'lodash';
//	const lodash = require('lodash');
//	const partition = require('lodash').partition;
//	const lodash = import('lodash');
//	const lodash = await import('lodash');
//	export { partition } from 'lodash';
//	export * from 'lodash';
//	import lodash = require('lodash');
//	require('lodash');
//	import('lodash').then(lodash => ...);
//	type Props = import('lodash').SomeType;
func GetCurrentFileModuleReferences(ctx rule.RuleContext) []string {
	references := make(map[string]struct{})
	pending := []*ast.Node{ctx.SourceFile.AsNode()}
	for len(pending) > 0 {
		node := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if moduleName, ok := getReferencedModuleName(ctx, node); ok {
			references[moduleName] = struct{}{}
		}
		node.ForEachChild(func(child *ast.Node) bool {
			if child != nil {
				pending = append(pending, child)
			}
			return false
		})
	}
	result := make([]string, 0, len(references))
	for name := range references {
		result = append(result, name)
	}
	slices.Sort(result)
	return result
}

func getReferencedModuleName(ctx rule.RuleContext, node *ast.Node) (string, bool) {
	switch node.Kind {
	case ast.KindImportDeclaration:
		if source := node.AsImportDeclaration().ModuleSpecifier; IsStringLiteral(source) {
			return source.Text(), true
		}
	case ast.KindExportDeclaration:
		if source := node.AsExportDeclaration().ModuleSpecifier; IsStringLiteral(source) {
			return source.Text(), true
		}
	case ast.KindImportEqualsDeclaration:
		moduleReference := node.AsImportEqualsDeclaration().ModuleReference
		if moduleReference != nil && moduleReference.Kind == ast.KindExternalModuleReference {
			if expression := Unparen(moduleReference.AsExternalModuleReference().Expression); IsStringLiteral(expression) {
				return expression.Text(), true
			}
		}
	case ast.KindImportType:
		argument := node.AsImportTypeNode().Argument
		if argument != nil && argument.Kind == ast.KindLiteralType && IsStringLiteral(argument.AsLiteralTypeNode().Literal) {
			return argument.AsLiteralTypeNode().Literal.Text(), true
		}
	}
	if name, ok := getUnshadowedRequireModuleName(ctx, node); ok {
		return name, true
	}
	return getDynamicImportModuleName(node)
}

func getUnshadowedRequireModuleName(ctx rule.RuleContext, node *ast.Node) (string, bool) {
	requireCall := getRequireCall(node)
	if requireCall == nil {
		return "", false
	}
	if isGlobalShadowed(ctx, requireCall, "require") {
		return "", false
	}
	moduleName := Unparen(requireCall.Arguments()[0])
	if IsStringLiteral(moduleName) {
		return moduleName.Text(), true
	}
	return "", false
}

// isGlobalShadowed is true when `name` resolves to a local binding in the scope of
// `node`, e.g., a test double named `require`, a local `function define(...) {}` or
// a mocked `sap` object, rather than to the ambient global of that name.
func isGlobalShadowed(ctx rule.RuleContext, node *ast.Node, name string) bool {
	variable := GetVariableFromScope(GetScope(ctx, node), name)
	return variable != nil && len(variable.Defs) > 0
}
