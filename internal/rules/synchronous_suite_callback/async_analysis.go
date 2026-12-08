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
// Go translation of SonarJS rules/S8785/async-analysis.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - FunctionLike is a typescript-go node: a FunctionDeclaration, FunctionExpression
//     or ArrowFunction. ESTree `FunctionDeclaration` excludes a declaration without
//     a body (TSDeclareFunction), so isFunctionLike requires a body. A method,
//     accessor or constructor with a body is accepted as its ESTree
//     FunctionExpression (typescript-estree registers the inner FunctionExpression
//     first in tsNodeToESTreeNodeMap).
//   - `callback.body` is `Body()`: a Block (ESTree BlockStatement) or, for an arrow
//     function, the concise-body expression.
//   - ESTree has no parenthesis nodes and wraps an optional chain in a
//     ChainExpression: operands are unparenthesised, and a call that ends an
//     optional chain is not an ESTree CallExpression (isESTreeCall).
//   - `for await...of` is a ForOfStatement with an await modifier.
//   - Node ranges (`sourceCode.getRange`) are the trimmed text ranges.
//   - `childrenOf(node, visitorKeys)` is sonar.ChildrenOf, which is TS-shaped; the
//     stack walks only look for statements and await nodes, so the result is
//     equivalent.

package synchronous_suite_callback

import (
	"sort"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// isFunctionLike is the type guard for any function-like node, including named
// function declarations used as helpers.
func isFunctionLike(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return node.Body() != nil
	}
	return false
}

// isESTreeCall is ESTree `type === 'CallExpression'`: not an `import(...)` and not
// a call that ends an optional chain (ChainExpression).
func isESTreeCall(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression &&
		node.Expression().Kind != ast.KindImportKeyword &&
		!sonar.HasChainExpressionParent(node)
}

// getAwaitedCall: if awaitNode is an AwaitExpression whose argument is a
// CallExpression, returns that CallExpression; otherwise nil.
func getAwaitedCall(awaitNode *ast.Node) *ast.Node {
	if awaitNode.Kind == ast.KindAwaitExpression {
		argument := sonar.Unparen(awaitNode.Expression())
		if isESTreeCall(argument) {
			return argument
		}
	}
	return nil
}

func nodeStart(ctx rule.RuleContext, node *ast.Node) int {
	return utils.TrimNodeTextRange(ctx.SourceFile, node).Pos()
}

func nodeEnd(ctx rule.RuleContext, node *ast.Node) int {
	return utils.TrimNodeTextRange(ctx.SourceFile, node).End()
}

func isTopLevelAwait(node *ast.Node) bool {
	return node.Kind == ast.KindAwaitExpression ||
		(node.Kind == ast.KindForOfStatement && node.AsForInOrOfStatement().AwaitModifier != nil)
}

// findFirstTopLevelAwait finds the earliest `await` (or `for await...of`) that runs
// directly in the function's body, i.e. not nested inside another function. Returns
// nil when there is none.
func findFirstTopLevelAwait(ctx rule.RuleContext, callback *ast.Node) *ast.Node {
	body := callback.Body()
	if body == nil {
		return nil
	}
	stack := []*ast.Node{body}
	var earliest *ast.Node
	earliestStart := int(^uint(0) >> 1)
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current == nil || sonar.IsFunctionNode(current) {
			// A nested function has its own execution context; its awaits are not top-level here.
			continue
		}
		if isTopLevelAwait(current) {
			start := nodeStart(ctx, current)
			if start < earliestStart {
				earliest = current
				earliestStart = start
			}
		}
		stack = append(stack, sonar.ChildrenOf(current)...)
	}
	return earliest
}

// findTestsRegisteredAfter collects the test/suite registrations declared in the
// function body after the given await node. Returns the callee of each such call, to
// be used as a secondary location.
//
// The walk descends into nested blocks (`if`, `try`, loops, ...) because a
// registration there is dropped just like a top-level one: once the callback
// suspends on the await, everything that runs afterwards does so too late to be
// registered. It stops at nested function boundaries — a test inside a dropped
// nested suite's own callback belongs to that suite's registration, not to a
// separate dropped registration, so only the nested suite's callee is collected.
func findTestsRegisteredAfter(ctx rule.RuleContext, callback *ast.Node, awaitNode *ast.Node, testAndSuiteNames map[string]struct{}, beforeNode *ast.Node) []*ast.Node {
	body := callback.Body()
	if body == nil || body.Kind != ast.KindBlock {
		return []*ast.Node{}
	}
	// The offset at which the callback suspends. A `for await...of` suspends at the loop itself (the
	// first `iterator.next()` call, even for a synchronous iterable), so its entire body is dropped
	// too — use the loop's start. A plain `await` only drops what follows it — use the await's end.
	var suspendOffset int
	if awaitNode.Kind == ast.KindForOfStatement {
		suspendOffset = nodeStart(ctx, awaitNode)
	} else {
		suspendOffset = nodeEnd(ctx, awaitNode)
	}
	endOffset := int(^uint(0) >> 1)
	if beforeNode != nil {
		endOffset = nodeStart(ctx, beforeNode)
	}
	tests := []*ast.Node{}
	stack := append([]*ast.Node{}, sonar.ChildrenOf(body)...)
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current == nil || sonar.IsFunctionNode(current) {
			continue
		}
		start := nodeStart(ctx, current)
		if current.Kind == ast.KindExpressionStatement {
			expression := sonar.Unparen(current.Expression())
			if isESTreeCall(expression) && start >= suspendOffset && start < endOffset {
				parts := sonartesting.GetMochaCalleeParts(sonar.Callee(expression))
				if parts != nil {
					if _, ok := testAndSuiteNames[parts.Base.Text()]; ok {
						tests = append(tests, sonar.Callee(expression))
						// Don't descend into the registered call: its own callback is a function boundary and any
						// tests it contains belong to its registration, not to a separate dropped one.
						continue
					}
				}
			}
		}
		stack = append(stack, sonar.ChildrenOf(current)...)
	}
	// The stack-based walk yields nodes out of source order; sort so secondary locations are emitted
	// deterministically (asserted in unit tests, dumped in ruling).
	sort.SliceStable(tests, func(i, j int) bool { return nodeStart(ctx, tests[i]) < nodeStart(ctx, tests[j]) })
	return tests
}
