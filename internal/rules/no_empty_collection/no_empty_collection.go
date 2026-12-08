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
// Go translation of SonarJS rules/S4158/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4158/javascript
//
// DIVERGENCES:
//   - ESTree `ChainExpression` has no TS node. A link that ends an optional chain sits
//     under a ChainExpression in ESTree, so its parent is not a CallExpression. In
//     isStrictlyReadingMethodCall the member `(a?.map)` in `(a?.map)(x)` has such a
//     parent, so the Go code bails on sonar.HasChainExpressionParent(member), while
//     `a?.map(x)` (ChainExpression > CallExpression > MemberExpression) still matches.
//     In isEmptyCollectionType a call such as `Array?.()` is a ChainExpression, not a
//     CallExpression, and is rejected the same way.
//   - Files are always ES modules here, so the `scope.type !== 'global'` skip in
//     reportEmptyCollectionsUsage never hides top-level variables (they live in the
//     module scope).
//   - `import(x)` is ESTree `ImportExpression`, not a CallExpression: it is excluded
//     from the CallExpression parent test and from isEmptyCollectionType.
//   - ESTree `AssignmentPattern` (a default `[b = a[0]] = x` inside a destructuring
//     assignment target) is a TS `=` BinaryExpression. isElementWrite must not take it
//     for an AssignmentExpression, so the Go code skips such elements
//     (isAssignmentPattern).
//   - The report uses the TS message id "reviewUsageOfIdentifier" with the text
//     'Review this usage of "{{identifierName}}" as it can only be empty here.'.
//   - Parentheses are skipped (ESTree has none): sonar.Unparen / sonar.GetParent.

package no_empty_collection

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// Methods that mutate the collection but can't add elements
var nonAdditiveMutatorMethods = []string{
	// array methods
	"copyWithin",
	"pop",
	"reverse",
	"shift",
	"sort",
	// map, set methods
	"clear",
	"delete",
}

var accessorMethods = []string{
	// array methods
	"concat",
	"flat",
	"flatMap",
	"includes",
	"indexOf",
	"join",
	"lastIndexOf",
	"slice",
	"toSource",
	"toString",
	"toLocaleString",
	// map, set methods
	"get",
	"has",
}

var iterationMethods = []string{
	"entries",
	"every",
	"filter",
	"find",
	"findIndex",
	"forEach",
	"keys",
	"map",
	"reduce",
	"reduceRight",
	"some",
	"values",
}

// strictlyReadingMethods is the union of the three lists above (read-only table).
var strictlyReadingMethods = slices.Concat(nonAdditiveMutatorMethods, accessorMethods, iterationMethods)

func buildReviewUsageOfIdentifierMessage(identifierName string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "reviewUsageOfIdentifier",
		Description: "Review this usage of \"" + identifierName + "\" as it can only be empty here.",
	}
}

var NoEmptyCollectionRule = rule.Rule{
	Name: "no-empty-collection",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			// 'Program:exit'
			ast.KindEndOfFile: func(node *ast.Node) {
				reportEmptyCollectionsUsage(sonar.GetScope(ctx, ctx.SourceFile.AsNode()), ctx)
			},
		}
	},
}

func reportEmptyCollectionsUsage(scope *sonar.Scope, ctx rule.RuleContext) {
	if scope.Type != sonar.ScopeTypeGlobal {
		for _, v := range scope.Variables {
			reportEmptyCollectionUsage(v, ctx)
		}
	}

	for _, childScope := range scope.ChildScopes {
		reportEmptyCollectionsUsage(childScope, ctx)
	}
}

func reportEmptyCollectionUsage(variable *sonar.Variable, ctx rule.RuleContext) {
	if len(variable.References) <= 1 {
		return
	}

	if slices.ContainsFunc(variable.Defs, func(d *sonar.Definition) bool {
		return d.Type == sonar.DefinitionTypeParameter || d.Type == sonar.DefinitionTypeImportBinding
	}) {
		// Bound value initialized elsewhere, could be non-empty.
		return
	}

	var readingUsages []*sonar.Reference
	hasAssignmentOfEmptyCollection := false

	for _, ref := range variable.References {
		if ref.IsWriteOnly() {
			if isReferenceAssigningEmptyCollection(ref) {
				hasAssignmentOfEmptyCollection = true
			} else {
				// There is at least one operation that might make the collection non-empty.
				// We ignore the order of usages, and consider all reads to be safe.
				return
			}
		} else if isReadingCollectionUsage(ref) {
			readingUsages = append(readingUsages, ref)
		} else {
			// some unknown operation on the collection.
			// To avoid any FPs, we assume that it could make the collection non-empty.
			return
		}
	}

	if hasAssignmentOfEmptyCollection {
		for _, ref := range readingUsages {
			ctx.ReportNode(ref.Identifier, buildReviewUsageOfIdentifierMessage(ref.Identifier.Text()))
		}
	}
}

func isReferenceAssigningEmptyCollection(ref *sonar.Reference) bool {
	declOrExprStmt := sonar.FindFirstMatchingAncestor(ref.Identifier, func(n *ast.Node) bool {
		return n.Kind == ast.KindVariableDeclaration || n.Kind == ast.KindExpressionStatement
	})
	if declOrExprStmt != nil {
		if declOrExprStmt.Kind == ast.KindVariableDeclaration && sonar.Init(declOrExprStmt) != nil {
			return isEmptyCollectionType(sonar.Init(declOrExprStmt))
		}

		if declOrExprStmt.Kind == ast.KindExpressionStatement {
			expression := sonar.Unparen(declOrExprStmt.AsExpressionStatement().Expression)
			if !sonar.IsAssignmentExpression(expression) {
				return false
			}
			assignment := expression.AsBinaryExpression()
			return sonar.IsReferenceTo(ref, sonar.Unparen(assignment.Left)) &&
				isEmptyCollectionType(sonar.Unparen(assignment.Right))
		}
	}
	return false
}

func isEmptyCollectionType(node *ast.Node) bool {
	if node == nil {
		return false
	}
	if sonar.IsArrayExpression(node) {
		return len(node.AsArrayLiteralExpression().Elements.Nodes) == 0
	} else if node.Kind == ast.KindCallExpression || node.Kind == ast.KindNewExpression {
		if node.Kind == ast.KindCallExpression && node.Expression().Kind == ast.KindImportKeyword {
			return false
		}
		if sonar.HasChainExpressionParent(node) {
			return false
		}
		return sonar.IsIdentifier(sonar.Callee(node), sonar.CollectionConstructor...) && len(node.Arguments()) == 0
	}
	return false
}

func isReadingCollectionUsage(ref *sonar.Reference) bool {
	return isStrictlyReadingMethodCall(ref) || isForIterationPattern(ref) || isElementRead(ref)
}

func isStrictlyReadingMethodCall(usage *sonar.Reference) bool {
	parent := sonar.ESTreeParent(usage.Identifier)
	if sonar.IsMemberExpression(parent) {
		memberExpressionParent := sonar.ESTreeParent(parent)
		if memberExpressionParent != nil && memberExpressionParent.Kind == ast.KindCallExpression &&
			memberExpressionParent.Expression().Kind != ast.KindImportKeyword &&
			!sonar.HasChainExpressionParent(parent) {
			return sonar.IsIdentifier(sonar.MemberProperty(parent), strictlyReadingMethods...)
		}
	}
	return false
}

func isForIterationPattern(ref *sonar.Reference) bool {
	forInOrOfStatement := sonar.FindFirstMatchingAncestor(ref.Identifier, func(n *ast.Node) bool {
		return n.Kind == ast.KindForOfStatement || n.Kind == ast.KindForInStatement
	})

	return forInOrOfStatement != nil &&
		sonar.Unparen(forInOrOfStatement.AsForInOrOfStatement().Expression) == ref.Identifier
}

func isElementRead(ref *sonar.Reference) bool {
	parent := sonar.ESTreeParent(ref.Identifier)
	return parent != nil &&
		sonar.IsMemberExpression(parent) &&
		sonar.IsComputedMember(parent) &&
		!isElementWrite(parent)
}

func isWritingAssignmentOperator(kind ast.Kind) bool {
	switch kind {
	case ast.KindEqualsToken, ast.KindBarBarEqualsToken, ast.KindAmpersandAmpersandEqualsToken, ast.KindQuestionQuestionEqualsToken:
		return true
	}
	return false
}

// isAssignmentPattern: a `=` BinaryExpression that is ESTree's AssignmentPattern, i.e.
// a default value inside a destructuring assignment target.
func isAssignmentPattern(node *ast.Node) bool {
	if node.Kind != ast.KindBinaryExpression || node.AsBinaryExpression().OperatorToken.Kind != ast.KindEqualsToken {
		return false
	}
	parent := sonar.ESTreeParent(node)
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindArrayLiteralExpression:
		return sonar.IsDestructuringPattern(parent)
	case ast.KindPropertyAssignment:
		return sonar.IsDestructuringPattern(parent.Parent)
	}
	return false
}

func isElementWrite(memberExpression *ast.Node) bool {
	ancestors := sonar.AncestorsChain(memberExpression)
	var assignment *ast.Node
	for _, n := range ancestors {
		if sonar.IsAssignmentExpression(n) && !isAssignmentPattern(n) {
			assignment = n
			break
		}
	}
	if assignment != nil && isWritingAssignmentOperator(assignment.AsBinaryExpression().OperatorToken.Kind) {
		left := sonar.Unparen(assignment.AsBinaryExpression().Left)
		return left == memberExpression || slices.Contains(ancestors, left)
	}
	return false
}
