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
// Go translation of SonarJS rules/helpers/ancestor.ts (master @ 7d097df4).
// Ported symbols: findFirstMatchingLocalAncestor, findFirstMatchingAncestor,
// localAncestorsChain (internal), ancestorsChain, getParent, childrenOf,
// isTsAncestor.
//
// DIVERGENCES:
//   - Ancestor chains are TS parent chains with ParenthesizedExpression removed;
//     TS-only intermediate nodes (VariableDeclarationList, VariableStatement,
//     CaseBlock, HeritageClause, ...) are present where ESTree has none, and ESTree's
//     ChainExpression wrapper is absent.
//   - The local-ancestor boundary (`functionLike`) is a function declaration with a
//     body, a function expression, an arrow function, or a non-abstract
//     method/accessor/constructor (ESTree MethodDefinition or the FunctionExpression
//     of an object-literal method).
//   - AncestorsChain / FindFirstMatchingAncestor chains are TS-shaped, like every chain
//     here: a predicate or boundary ported from ESTree type strings must be mapped
//     to TS kinds by hand.
//   - ancestorsChain's `boundaryTypes: Set<string>` of ESTree node types becomes
//     `boundaryKinds ...ast.Kind`: the TS kinds that stop the walk (the node of that
//     kind is the last element). Every SonarJS caller passes an empty set, which is
//     no argument. The internal function-like boundary of localAncestorsChain stays
//     a predicate (isFunctionLikeBoundary), because ESTree MethodDefinition has no
//     single TS kind.
//   - childrenOf has no visitor keys: it returns the typescript-go children
//     (ForEachChild order) minus the nodes ESTree does not have (punctuation
//     tokens, modifier and syntax keywords, the end-of-file token). Children are
//     therefore TS-shaped (e.g. VariableStatement -> VariableDeclarationList ->
//     VariableDeclaration, ParenthesizedExpression kept) and type annotations are
//     included, as with typescript-eslint's visitor keys.

package sonar

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// FindFirstMatchingLocalAncestor is the Go form of
// `findFirstMatchingLocalAncestor(node, predicate)`; nil for TS undefined.
func FindFirstMatchingLocalAncestor(node *ast.Node, predicate func(*ast.Node) bool) *ast.Node {
	for _, ancestor := range localAncestorsChain(node) {
		if predicate(ancestor) {
			return ancestor
		}
	}
	return nil
}

// FindFirstMatchingAncestor is the Go form of
// `findFirstMatchingAncestor(node, predicate)`; nil for TS undefined.
func FindFirstMatchingAncestor(node *ast.Node, predicate func(*ast.Node) bool) *ast.Node {
	for _, ancestor := range AncestorsChain(node) {
		if predicate(ancestor) {
			return ancestor
		}
	}
	return nil
}

func localAncestorsChain(node *ast.Node) []*ast.Node {
	return ancestorsChainUntil(node, isFunctionLikeBoundary)
}

// AncestorsChain is the Go form of `ancestorsChain(node, boundaryTypes)`: the
// ancestors of node, TS-shaped (only parentheses are skipped: VariableStatement,
// VariableDeclarationList, TemplateSpan, ... appear; ESTree-only nodes such as
// ChainExpression, MethodDefinition and TemplateElement do not), from its parent up to the first one whose kind is one of
// boundaryKinds (included), or up to the root when there are none.
func AncestorsChain(node *ast.Node, boundaryKinds ...ast.Kind) []*ast.Node {
	return ancestorsChainUntil(node, func(ancestor *ast.Node) bool {
		return slices.Contains(boundaryKinds, ancestor.Kind)
	})
}

func ancestorsChainUntil(node *ast.Node, isBoundary func(*ast.Node) bool) []*ast.Node {
	var chain []*ast.Node
	currentNode := ESTreeParent(node)
	for currentNode != nil {
		chain = append(chain, currentNode)
		if isBoundary(currentNode) {
			break
		}
		currentNode = ESTreeParent(currentNode)
	}
	return chain
}

// GetParent is the Go form of `getParent(context, node)` (the last of
// `sourceCode.getAncestors(node)`): the parent with parentheses skipped; nil for
// the SourceFile.
func GetParent(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	return ESTreeParent(node)
}

// ChildrenOf is the Go form of `childrenOf(node, visitorKeys)`.
func ChildrenOf(node *ast.Node) []*ast.Node {
	var children []*ast.Node
	node.ForEachChild(func(child *ast.Node) bool {
		if child != nil && !isNonESTreeChild(child) {
			children = append(children, child)
		}
		return false
	})
	return children
}

func isNonESTreeChild(child *ast.Node) bool {
	kind := child.Kind
	if kind == ast.KindEndOfFile || ast.IsPunctuationKind(kind) {
		return true
	}
	if ast.IsKeywordKind(kind) {
		switch kind {
		case ast.KindThisKeyword, ast.KindSuperKeyword, ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
			return false
		}
		return !ast.IsKeywordTypeKind(kind)
	}
	return false
}

// IsTsAncestor is the Go form of `isTsAncestor(candidate, node)`.
func IsTsAncestor(candidate *ast.Node, node *ast.Node) bool {
	current := node.Parent
	for current != nil {
		if current == candidate {
			return true
		}
		current = current.Parent
	}
	return false
}
