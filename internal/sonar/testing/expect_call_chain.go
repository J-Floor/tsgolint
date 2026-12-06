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
// Go translation of SonarJS rules/helpers/expect-call-chain.ts at commit 7d097df4.
// Ported symbols: unwrapChainExpression, collectCallChain.
// Not ported (no caller in the ported rules): getRootCall.
// This file also holds the package-internal ESTree shape helpers (isCallNode,
// isCallExpression, isMemberExpression).
//
// DIVERGENCES:
//   - typescript-go has no ChainExpression node. UnwrapChainExpression returns
//     sonar.Unparen(node): the ESTree accessors (sonar.Callee, sonar.MemberObject)
//     already skip the parentheses that, around an optional chain, are where ESTree
//     puts a ChainExpression. Walking through it is therefore implicit.
//   - Where the TS helpers test `child.type === 'CallExpression' | 'MemberExpression'`
//     WITHOUT unwrapping a ChainExpression first, the Go code calls the
//     chain-aware isCallExpression / isMemberExpression helpers below, which return
//     false for an optional chain reached as a child that its parent does not
//     continue (sonar.HasChainExpressionParent: ESTree would see a ChainExpression
//     there; `a?.b` inside `a?.b?.c` stays inside the one ChainExpression).
//   - `import(...)` is a CallExpression in typescript-go but an ImportExpression in
//     ESTree; the call helpers below exclude it.

package sonartesting

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// UnwrapChainExpression is the Go form of `unwrapChainExpression(node)`.
// typescript-go has no ChainExpression node; parentheses (where ESTree would put a
// ChainExpression around an optional chain) are skipped instead.
func UnwrapChainExpression(node *ast.Node) *ast.Node {
	return sonar.Unparen(node)
}

// CallChainSegment is one `{ name, node }` entry of collectCallChain's result.
type CallChainSegment struct {
	Name string
	Node *ast.Node
}

// CallChain is the result of collectCallChain.
type CallChain struct {
	Segments []CallChainSegment
	Complete bool
}

// CollectCallChain is the Go form of `collectCallChain(call)`.
//
// Collects the chain of member names hung off `call`, furthest from the root
// call first, e.g. for `expect(x).not.resolves.toBe(y)` called with the `toBe(y)`
// node, returns
// `{ segments: [{name: 'toBe', ...}, {name: 'resolves', ...}, {name: 'not', ...}], complete: true }`.
// `complete` is `false` when a computed member or non-identifier property was hit
// before reaching the root call, in which case `segments` only holds the
// well-formed prefix collected so far — callers that need the full chain to be
// a recognised, closed set of names (rather than just searching the collected
// prefix for one specific name) should treat an incomplete chain as unresolved.
func CollectCallChain(call *ast.Node) CallChain {
	segments := []CallChainSegment{}
	current := call

	for isCallNode(current) || sonar.IsMemberExpression(current) {
		if current.Kind == ast.KindCallExpression {
			current = UnwrapChainExpression(sonar.Callee(current))
			continue
		}

		property := sonar.MemberProperty(current)
		if sonar.IsComputedMember(current) || !sonar.IsIdentifier(property) {
			return CallChain{Segments: segments, Complete: false}
		}

		segments = append(segments, CallChainSegment{Name: property.Text(), Node: property})
		current = UnwrapChainExpression(sonar.MemberObject(current))
	}

	return CallChain{Segments: segments, Complete: true}
}

// isCallNode is ESTree `node.type === 'CallExpression'` for a node that is not
// reached as a child (e.g. the node a listener fires on): `import(...)` excluded,
// no ChainExpression check.
func isCallNode(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression && node.Expression().Kind != ast.KindImportKeyword
}

// isCallExpression is ESTree `child.type === 'CallExpression'` for a node reached
// through an ESTree child accessor.
func isCallExpression(child *ast.Node) bool {
	return isCallNode(child) && !sonar.HasChainExpressionParent(child)
}

// isMemberExpression is ESTree `child.type === 'MemberExpression'` for a node
// reached through an ESTree child accessor.
func isMemberExpression(child *ast.Node) bool {
	return sonar.IsMemberExpression(child) && !sonar.HasChainExpressionParent(child)
}
