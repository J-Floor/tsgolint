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
// Go translation of SonarJS rules/S4030/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4030/javascript
//
// DIVERGENCES:
//   - 'Program:exit' is KindEndOfFile. The global scope is sourceCode.getScope(Program)
//     (sonar.GetScope on the SourceFile); the module scope is its child, as in
//     typescript-eslint with sourceType module.
//   - isExported: `definition.node.parent?.parent?.type.startsWith('Export')` is
//     true only for a Variable definition inside `export const|let|var ...`
//     (ESTree: VariableDeclarator, VariableDeclaration, ExportNamedDeclaration). In
//     TS terms: the definition's VariableDeclarationList is the declaration list of
//     a VariableStatement carrying the `export` modifier. For every other
//     definition type the ESTree grandparent is never an Export node (function,
//     class, enum, namespace and import declarations sit directly under the
//     Export node or the Program; a parameter's function sits under a non-Export
//     parent), so it is not exported.
//   - The issue range is the typescript-estree Identifier range, which spans the
//     type annotation of a typed declarator (`let x: number[];`): see identifierRange.
//   - The nearest KindVariableDeclaration ancestor match in isReferenceAssigningCollection
//     also matches a catch-clause binding (ESTree has no declarator there); it has no
//     initializer so the result is unchanged (no observable difference).
//   - ESTree `VariableDeclarator` is TS KindVariableDeclaration, `ExpressionStatement`
//     is KindExpressionStatement, `ArrayExpression` is KindArrayLiteralExpression.
//     Parentheses are skipped (sonar.Unparen / sonar.Init) as ESTree has none.
//   - ESTree `ChainExpression` has no TS node: `Array?.()` as an initializer or
//     assigned value, and `x?.push(1)` as a statement expression, are
//     ChainExpressions in ESTree and match no tested shape, so they are skipped
//     through sonar.HasChainExpressionParent. A parenthesised optional member
//     callee `(x?.push)(1)` is likewise a ChainExpression, not a MemberExpression.
//   - A computed callee property keeps the TS behaviour: `x[push](1)` has an
//     Identifier property in ESTree (computed is not checked), so it counts as a
//     writing method call; `x['push'](1)` has a Literal property and does not.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression, so it is
//     never a collection constructor call or a writing method call.
//   - The report uses the rule-local message id "unusedCollection" (as the TS).

package no_unused_collection

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildUnusedCollectionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unusedCollection",
		Description: "Either use this collection's contents or remove the collection.",
	}
}

var NoUnusedCollectionRule = rule.Rule{
	Name: "no-unused-collection",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindEndOfFile: func(node *ast.Node) {
				var unusedArrays []*sonar.Variable
				collectUnusedCollections(sonar.GetScope(ctx, ctx.SourceFile.AsNode()), &unusedArrays)

				for _, unusedArray := range unusedArrays {
					ctx.ReportRange(identifierRange(ctx.SourceFile, unusedArray.Identifiers[0]), buildUnusedCollectionMessage())
				}
			},
		}
	},
}

// identifierRange is the typescript-estree range of a declarator's Identifier,
// which includes its `!` marker and type annotation (`let x: number[]`).
func identifierRange(file *ast.SourceFile, name *ast.Node) core.TextRange {
	r := utils.TrimNodeTextRange(file, name)
	decl := name.Parent
	if decl != nil && decl.Kind == ast.KindVariableDeclaration && decl.Name() == name {
		d := decl.AsVariableDeclaration()
		if typeNode := sonar.ESTreeTypeAnnotation(d.Type); typeNode != nil {
			return r.WithEnd(typeNode.End())
		}
		if d.ExclamationToken != nil {
			return r.WithEnd(d.ExclamationToken.End())
		}
	}
	return r
}

func collectUnusedCollections(scope *sonar.Scope, unusedArray *[]*sonar.Variable) {
	if scope.Type != sonar.ScopeTypeGlobal {
		for _, v := range scope.Variables {
			if isUnusedCollection(v) {
				*unusedArray = append(*unusedArray, v)
			}
		}
	}

	for _, childScope := range scope.ChildScopes {
		collectUnusedCollections(childScope, unusedArray)
	}
}

func isExported(variable *sonar.Variable) bool {
	if len(variable.Defs) == 0 {
		return false
	}
	definition := variable.Defs[0]
	if definition.Type != sonar.DefinitionTypeVariable || definition.Parent == nil {
		return false
	}
	statement := definition.Parent.Parent
	return statement != nil && statement.Kind == ast.KindVariableStatement &&
		ast.HasSyntacticModifier(statement, ast.ModifierFlagsExport)
}

func isUnusedCollection(variable *sonar.Variable) bool {
	if isExported(variable) {
		return false
	}
	if len(variable.References) <= 1 {
		return false
	}
	assignCollection := false

	for _, ref := range variable.References {
		if ref.IsWriteOnly() {
			if isReferenceAssigningCollection(ref) {
				assignCollection = true
			} else {
				//One assignment is not a collection, we don't go further
				return false
			}
		} else if isRead(ref) {
			//Unfortunately, isRead (!isWrite) from Scope.Reference consider A[1] = 1; and A.xxx(); as a read operation, we need to filter further
			return false
		}
	}
	return assignCollection
}

func isReferenceAssigningCollection(ref *sonar.Reference) bool {
	declOrExprStmt := sonar.FindFirstMatchingAncestor(ref.Identifier, func(n *ast.Node) bool {
		return n.Kind == ast.KindVariableDeclaration || n.Kind == ast.KindExpressionStatement
	})
	if declOrExprStmt != nil {
		if declOrExprStmt.Kind == ast.KindVariableDeclaration && sonar.Init(declOrExprStmt) != nil {
			return isCollectionType(sonar.Init(declOrExprStmt))
		}

		if declOrExprStmt.Kind == ast.KindExpressionStatement {
			expression := sonar.Unparen(declOrExprStmt.Expression())
			return sonar.IsAssignmentExpression(expression) &&
				sonar.IsReferenceTo(ref, sonar.Unparen(expression.AsBinaryExpression().Left)) &&
				isCollectionType(sonar.Unparen(expression.AsBinaryExpression().Right))
		}
	}
	return false
}

func isCollectionType(node *ast.Node) bool {
	if node == nil {
		return false
	}
	if node.Kind == ast.KindArrayLiteralExpression {
		return true
	} else if node.Kind == ast.KindCallExpression || node.Kind == ast.KindNewExpression {
		if sonar.HasChainExpressionParent(node) {
			return false
		}
		return sonar.IsIdentifier(sonar.Callee(node), sonar.CollectionConstructor...)
	}
	return false
}

func isRead(ref *sonar.Reference) bool {
	expressionStatement := sonar.FindFirstMatchingAncestor(ref.Identifier, func(n *ast.Node) bool {
		return n.Kind == ast.KindExpressionStatement
	})

	if expressionStatement != nil {
		return !(sonar.IsElementWrite(expressionStatement, ref, false) ||
			isWritingMethodCall(expressionStatement, ref))
	}

	//All the write statement that we search are part of ExpressionStatement, if there is none, it's a read
	return true
}

/**
 * Detect expression statements like the following:
 * myArray.push(1);
 */
func isWritingMethodCall(statement *ast.Node, ref *sonar.Reference) bool {
	call := sonar.Unparen(statement.Expression())
	if call != nil && call.Kind == ast.KindCallExpression && !sonar.HasChainExpressionParent(call) &&
		call.Expression().Kind != ast.KindImportKeyword {
		callee := sonar.Callee(call)
		if sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) {
			property := sonar.MemberProperty(callee)
			return sonar.IsReferenceTo(ref, sonar.MemberObject(callee)) &&
				sonar.IsIdentifier(property, sonar.WritingMethods...)
		}
	}
	return false
}
