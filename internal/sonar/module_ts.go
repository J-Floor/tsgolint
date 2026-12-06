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
// Go translation of SonarJS rules/helpers/module-ts.ts (master @ 7d097df4).
// Ported symbols: getFullyQualifiedNameTS, and the internal isRequireCall and
// isCompilerModule. Not ported: importsModuleTS / getImportsOfSourceFile /
// FILE_IMPORTS_CACHE (not reached by the ported rules).
//
// DIVERGENCES:
//   - `string | null` is (string, bool).
//   - `'text' in node` is modelled as "node is an Identifier, PrivateIdentifier,
//     StringLiteral, NumericLiteral, BigIntLiteral or
//     NoSubstitutionTemplateLiteral", the TS nodes that carry a `text` property in
//     a property-name position.
//   - This helper already works on TS nodes; ParenthesizedExpression is not skipped,
//     exactly as in TS (it falls into the `default: return null` branch).

package sonar

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// GetFullyQualifiedNameTS is the Go form of `getFullyQualifiedNameTS(services, rootNode)`.
func GetFullyQualifiedNameTS(ctx rule.RuleContext, rootNode *ast.Node) (string, bool) {
	var result []string
	node := rootNode
	visitedNodes := make(map[*ast.Node]struct{}) // membership only
	returnResult := func() (string, bool) {
		slices.Reverse(result)
		return RemoveNodePrefixIfExists(strings.Join(result, ".")), true
	}
	for node != nil {
		if _, ok := visitedNodes[node]; ok {
			return "", false
		}
		visitedNodes[node] = struct{}{}

		switch node.Kind {
		case ast.KindCallExpression:
			if isRequireCall(node) {
				arguments := node.Arguments()
				if len(arguments) > 0 {
					node = arguments[0]
				} else {
					node = nil
				}
			} else {
				node = node.AsCallExpression().Expression
			}
		case ast.KindFunctionDeclaration:
			name := node.Name()
			if name == nil || name.Text() == "" {
				return "", false
			}
			result = append(result, name.Text())
			node = node.Parent
		case ast.KindPropertyAccessExpression:
			rhsFQN := node.Name().Text()
			if rhsFQN == "" {
				return "", false
			}
			result = append(result, rhsFQN)
			node = node.AsPropertyAccessExpression().Expression
		case ast.KindImportSpecifier:
			identifierName := node.PropertyNameOrName().Text()
			if identifierName == "" {
				return "", false
			}
			result = append(result, identifierName)
			node = node.Parent
		case ast.KindNamespaceImport:
			node = node.Parent
		case ast.KindImportDeclaration:
			node = node.AsImportDeclaration().ModuleSpecifier
		case ast.KindSourceFile:
			// Don't generate fqn for local files
			return "", false
		case ast.KindBindingElement:
			identifier := ""
			propertyName := node.PropertyName()
			if propertyName != nil && hasTextProperty(propertyName) {
				identifier = propertyName.Text()
			} else if hasTextProperty(node.Name()) {
				identifier = node.Name().Text()
			}
			if identifier == "" {
				return "", false
			}
			result = append(result, identifier)
			node = node.Parent
		case ast.KindVariableDeclaration:
			if initializer := node.AsVariableDeclaration().Initializer; initializer != nil {
				node = initializer
			} else {
				return "", false
			}
		case ast.KindIdentifier:
			identifierSymbol := ctx.TypeChecker.GetSymbolAtLocation(node)
			var declaration *ast.Node
			if identifierSymbol != nil && len(identifierSymbol.Declarations) > 0 {
				declaration = identifierSymbol.Declarations[0]
			}
			// Handle: no symbol info, compiler module, self-referential declaration (e.g.,
			// `module` in CommonJS), or declaration that contains the root node (e.g.,
			// `const geo = geo(request)` where import is shadowed)
			if isCompilerModule(identifierSymbol) ||
				declaration == nil ||
				declaration == node ||
				IsTsAncestor(declaration, rootNode) {
				result = append(result, node.Text())
				return returnResult()
			}
			node = declaration
		case ast.KindStringLiteral:
			result = append(result, node.Text())
			return returnResult()
		case ast.KindImportClause, ast.KindObjectBindingPattern, ast.KindBlock, ast.KindExpressionStatement,
			ast.KindNamedImports, ast.KindModuleBlock:
			node = node.Parent
		default:
			return "", false
		}
	}
	return "", false
}

func hasTextProperty(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindIdentifier, ast.KindPrivateIdentifier, ast.KindStringLiteral, ast.KindNumericLiteral,
		ast.KindBigIntLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return true
	}
	return false
}

func isRequireCall(callExpression *ast.Node) bool {
	expression := callExpression.AsCallExpression().Expression
	return expression.Kind == ast.KindIdentifier &&
		expression.Text() == "require" &&
		len(callExpression.Arguments()) == 1
}

func isCompilerModule(symbol *ast.Symbol) bool {
	return symbol != nil &&
		symbol.Flags&ast.SymbolFlagsModule != 0 &&
		symbol.Flags&ast.SymbolFlagsAssignment != 0
}
