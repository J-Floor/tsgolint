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
// Go translation of SonarJS rules/helpers/testing-library.ts (master @ 7d097df4).
// Ported symbols: TESTING_LIBRARY_MODULES (as TestingLibraryModules),
// DirectTestingLibraryBindingOptions, isDirectTestingLibraryBinding, importsTestingLibrary,
// and the internal isDirectNamedImport, isDirectNamespaceImport, isTestingLibraryModule.
// Not ported: withStrictImportResolution and STRICT_IMPORT_RESOLUTION_SETTINGS.
//
// DIVERGENCES:
//   - withStrictImportResolution wraps an eslint-plugin-testing-library rule so that it
//     sees forced `testing-library/*` settings. It has no consumer among the ported rules
//     (S9027 and S9153 do not call it) and no Go counterpart, since the Go rules are not
//     wrappers around the upstream plugin.
//   - TESTING_LIBRARY_MODULES is a read-only package-level slice, never written after
//     initialisation.
//   - isDirectTestingLibraryBinding unparenthesises node first (ESTree has no
//     parenthesis nodes). A member expression that ends an optional chain
//     (`screen?.x`) is an ESTree ChainExpression, not a MemberExpression, so it never
//     matches the namespace form.
//   - ESTree `imported` of an ImportSpecifier is the PropertyName of `a as b`, else the
//     name; a string-literal imported name (`import { "x" as y }`) is not an Identifier
//     and never matches, as in TS.
//   - importsTestingLibrary iterates sonar.GetCurrentFileImports (a sorted copy of
//     getCurrentFileImports' Set; only `some` is used, so order does not matter).

package testinglibrary

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// TestingLibraryModules is TESTING_LIBRARY_MODULES. Do not modify it.
var TestingLibraryModules = []string{
	"@testing-library/dom",
	"@testing-library/react",
	"@testing-library/vue",
	"@testing-library/angular",
	"@testing-library/svelte",
}

// DirectTestingLibraryBindingOptions is the TS interface of the same name.
type DirectTestingLibraryBindingOptions struct {
	AllowNamespaceImport bool
	AllowSubpathImport   bool
}

// IsDirectTestingLibraryBinding is isDirectTestingLibraryBinding. node is an
// identifier bound by a named import of importedName, or (when AllowNamespaceImport)
// `ns.importedName` where ns is a namespace import, from a Testing Library module.
func IsDirectTestingLibraryBinding(ctx rule.RuleContext, node *ast.Node, importedName string, options DirectTestingLibraryBindingOptions) bool {
	node = sonar.Unparen(node)
	if node == nil {
		return false
	}
	if sonar.IsIdentifier(node) {
		return isDirectNamedImport(ctx, node, importedName, options.AllowSubpathImport)
	}

	if !options.AllowNamespaceImport || node.Kind != ast.KindPropertyAccessExpression || sonar.HasChainExpressionParent(node) {
		return false
	}
	object := sonar.MemberObject(node)
	return !sonar.IsComputedMember(node) &&
		sonar.IsIdentifier(object) &&
		sonar.IsIdentifier(sonar.MemberProperty(node), importedName) &&
		isDirectNamespaceImport(ctx, object, options.AllowSubpathImport)
}

func isDirectNamedImport(ctx rule.RuleContext, node *ast.Node, importedName string, allowSubpathImport bool) bool {
	variable := sonar.GetVariableFromName(ctx, node.Text(), node)
	if variable == nil || len(variable.Defs) != 1 {
		return false
	}
	definition := variable.Defs[0]
	if definition.Type != sonar.DefinitionTypeImportBinding || definition.Node == nil || definition.Node.Kind != ast.KindImportSpecifier {
		return false
	}
	specifier := definition.Node.AsImportSpecifier()
	imported := specifier.PropertyName
	if imported == nil {
		imported = specifier.Name()
	}
	return sonar.IsIdentifier(imported, importedName) && importSourceIsTestingLibrary(definition.Parent, allowSubpathImport)
}

func isDirectNamespaceImport(ctx rule.RuleContext, node *ast.Node, allowSubpathImport bool) bool {
	variable := sonar.GetVariableFromName(ctx, node.Text(), node)
	if variable == nil || len(variable.Defs) != 1 {
		return false
	}
	definition := variable.Defs[0]
	return definition.Type == sonar.DefinitionTypeImportBinding &&
		definition.Node != nil && definition.Node.Kind == ast.KindNamespaceImport &&
		importSourceIsTestingLibrary(definition.Parent, allowSubpathImport)
}

// importSourceIsTestingLibrary is `definition.parent.type === 'ImportDeclaration' &&
// typeof definition.parent.source.value === 'string' && isTestingLibraryModule(...)`.
func importSourceIsTestingLibrary(parent *ast.Node, allowSubpathImport bool) bool {
	if parent == nil || parent.Kind != ast.KindImportDeclaration {
		return false
	}
	source := parent.AsImportDeclaration().ModuleSpecifier
	return sonar.IsStringLiteral(source) && isTestingLibraryModule(source.Text(), allowSubpathImport)
}

func isTestingLibraryModule(moduleName string, allowSubpathImport bool) bool {
	for _, module := range TestingLibraryModules {
		if moduleName == module || (allowSubpathImport && strings.HasPrefix(moduleName, module+"/")) {
			return true
		}
	}
	return false
}

// ImportsTestingLibrary is importsTestingLibrary.
func ImportsTestingLibrary(ctx rule.RuleContext) bool {
	for _, moduleName := range sonar.GetCurrentFileImports(ctx) {
		if isTestingLibraryModule(moduleName, true) {
			return true
		}
	}
	return false
}
