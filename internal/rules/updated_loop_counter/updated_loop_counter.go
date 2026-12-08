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
// Go translation of SonarJS rules/S2310/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2310/javascript
//
// DIVERGENCES:
//   - The TS rule has one raw message; the Go rule gives it the rule-local id
//     "message". The secondary location "Counter variable update" is a tsgolint
//     labeled range (no sonar-runtime JSON encoding).
//   - ESTree `ForStatement > BlockStatement` is a `KindBlock` listener whose
//     ESTree parent is a `KindForStatement`. A class static block body (a TS
//     `Block`, ESTree `StaticBlock`) is not a BlockStatement: findEnclosingBlock
//     skips it, as the TS `current.type === 'BlockStatement'` test does.
//   - A TS `BinaryExpression` `=` that is the default of a destructuring element
//     (`[i = 1] = a`, `({k: i = 1} = o)`) is ESTree `AssignmentPattern`, not
//     `AssignmentExpression`: isIntentionalSkipAhead does not treat it as one
//     (isAssignmentExpressionNode).
//   - A call that ends an optional chain (`a?.splice(i, 1)`) is an ESTree
//     `ChainExpression`, not a `CallExpression`: it is not a splice call here either
//     (isCallExpressionNode).
//   - Ranges (`range`) are the trimmed typescript-go node ranges (UTF-8 byte
//     offsets); parentheses around a for-loop update expression are skipped.

package updated_loop_counter

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildMessage(name string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: `Remove this assignment of "` + name + `".`,
	}
}

var UpdatedLoopCounterRule = rule.Rule{
	Name: "updated-loop-counter",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		checkCounter := func(counter *ast.Node, block *ast.Node) {
			variable := sonar.GetVariableFromName(ctx, counter.Text(), block)
			if variable == nil {
				return
			}
			for _, ref := range variable.References {
				if ref.IsWrite() && isUsedInsideBody(ctx, ref.Identifier, block) {
					if isIntentionalSkipAhead(ctx, ref.Identifier, block) {
						continue
					}
					sonar.Report(
						ctx,
						sonar.ReportDescriptor{
							Node:    ref.Identifier,
							Message: buildMessage(counter.Text()),
						},
						[]sonar.IssueLocation{sonar.ToSecondaryLocation(ctx.SourceFile, counter, "Counter variable update")},
					)
				}
			}
		}

		checkLoop := func(updateNode *ast.Node, loopBody *ast.Node) {
			var counters []*ast.Node
			collectCountersFor(updateNode, &counters)
			for _, counter := range counters {
				checkCounter(counter, loopBody)
			}
		}

		return rule.RuleListeners{
			// 'ForStatement > BlockStatement'
			ast.KindBlock: func(node *ast.Node) {
				forLoop := sonar.GetParent(ctx, node)
				if forLoop == nil || forLoop.Kind != ast.KindForStatement {
					return
				}
				update := forLoop.AsForStatement().Incrementor
				if update != nil {
					checkLoop(update, node)
				}
			},
			// Note: for-of and for-in loops are not checked because reassigning
			// the iterator variable does not affect loop iteration (the iterator
			// protocol controls progression, not the variable value)
		}
	},
}

func collectCountersFor(updateExpression *ast.Node, counters *[]*ast.Node) {
	updateExpression = sonar.Unparen(updateExpression)
	var counter *ast.Node

	if sonar.IsAssignmentExpression(updateExpression) {
		counter = updateExpression.AsBinaryExpression().Left
	} else if isUpdateExpression(updateExpression) {
		counter = updateExpressionArgument(updateExpression)
	} else if sonar.IsSequenceExpression(updateExpression) {
		// ESTree SequenceExpression.expressions (flat, in source order).
		binary := updateExpression.AsBinaryExpression()
		collectCountersFor(binary.Left, counters)
		collectCountersFor(binary.Right, counters)
	}

	counter = sonar.Unparen(counter)
	if sonar.IsIdentifier(counter) {
		*counters = append(*counters, counter)
	}
}

// isUpdateExpression is ESTree `node.type === 'UpdateExpression'` (`++x`, `--x`, `x++`, `x--`).
func isUpdateExpression(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindPostfixUnaryExpression:
		return true
	case ast.KindPrefixUnaryExpression:
		op := node.AsPrefixUnaryExpression().Operator
		return op == ast.KindPlusPlusToken || op == ast.KindMinusMinusToken
	}
	return false
}

// updateExpressionArgument is ESTree `UpdateExpression.argument`.
func updateExpressionArgument(node *ast.Node) *ast.Node {
	if node.Kind == ast.KindPostfixUnaryExpression {
		return node.AsPostfixUnaryExpression().Operand
	}
	return node.AsPrefixUnaryExpression().Operand
}

// isAssignmentExpressionNode is ESTree `node.type === 'AssignmentExpression'`: a TS
// assignment BinaryExpression that is not the default of a destructuring element
// (ESTree AssignmentPattern).
func isAssignmentExpressionNode(node *ast.Node) bool {
	if !sonar.IsAssignmentExpression(node) {
		return false
	}
	if node.AsBinaryExpression().OperatorToken.Kind != ast.KindEqualsToken {
		return true
	}
	parent := node.Parent
	if parent == nil {
		return true
	}
	switch parent.Kind {
	case ast.KindArrayLiteralExpression:
		return !sonar.IsDestructuringPattern(parent)
	case ast.KindPropertyAssignment:
		return !(parent.Parent != nil && sonar.IsDestructuringPattern(parent.Parent) &&
			parent.AsPropertyAssignment().Initializer == node)
	}
	return true
}

// isCallExpressionNode is ESTree `node.type === 'CallExpression'`.
func isCallExpressionNode(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression &&
		node.Expression().Kind != ast.KindImportKeyword &&
		!sonar.HasChainExpressionParent(node)
}

/**
 * Checks if a loop counter modification is an intentional skip-ahead pattern
 * (UpdateExpression or compound assignment) rather than a simple assignment.
 * Simple assignments (=) are allowed when a splice() call using the same
 * counter variable exists in the enclosing block (splice compensation pattern).
 * Modifications in nested for-loop update clauses are not considered skip-ahead.
 */
func isIntentionalSkipAhead(ctx rule.RuleContext, id *ast.Node, outerLoopBody *ast.Node) bool {
	if isInNestedForLoopUpdate(ctx, id, outerLoopBody) {
		return false
	}
	parent := sonar.ESTreeParent(id)
	if isUpdateExpression(parent) {
		return true
	}
	if isAssignmentExpressionNode(parent) && parent.AsBinaryExpression().OperatorToken.Kind != ast.KindEqualsToken {
		return true
	}
	if isAssignmentExpressionNode(parent) && parent.AsBinaryExpression().OperatorToken.Kind == ast.KindEqualsToken {
		block := findEnclosingBlock(id)
		if block != nil && blockContainsSpliceWithCounter(block, id.Text()) {
			return true
		}
	}
	return false
}

/**
 * Walks up the AST from the given node to find the nearest enclosing BlockStatement.
 */
func findEnclosingBlock(node *ast.Node) *ast.Node {
	current := sonar.ESTreeParent(node)
	for current != nil {
		// A class static block body is ESTree StaticBlock, not BlockStatement.
		if current.Kind == ast.KindBlock && !(current.Parent != nil && current.Parent.Kind == ast.KindClassStaticBlockDeclaration) {
			return current
		}
		current = sonar.ESTreeParent(current)
	}
	return nil
}

/**
 * Checks whether a block contains a splice() call whose first argument
 * is an Identifier matching the given counter variable name.
 */
func blockContainsSpliceWithCounter(block *ast.Node, counterName string) bool {
	for _, stmt := range block.AsBlock().Statements.Nodes {
		if containsSpliceWithCounter(stmt, counterName) {
			return true
		}
	}
	return false
}

/**
 * Checks whether a statement contains a splice() call whose first argument
 * references the given counter variable name. Only checks direct statements
 * in the block — not ones nested inside conditional branches.
 */
func containsSpliceWithCounter(node *ast.Node, counterName string) bool {
	if node.Kind == ast.KindExpressionStatement {
		return expressionContainsSplice(sonar.Unparen(node.Expression()), counterName)
	}
	if node.Kind == ast.KindVariableStatement {
		declarations := node.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes
		for _, d := range declarations {
			init := sonar.Init(d)
			if isCallExpressionNode(init) && isSpliceCallWithCounter(init, counterName) {
				return true
			}
		}
	}
	return false
}

/**
 * Checks whether an expression is or contains a splice() call whose first argument
 * matches the given counter variable name. Handles both direct splice calls
 * and splice calls on the right side of assignments (e.g., removed = arr.splice(i, 1)).
 */
func expressionContainsSplice(expr *ast.Node, counterName string) bool {
	if isCallExpressionNode(expr) {
		return isSpliceCallWithCounter(expr, counterName)
	}
	if !isAssignmentExpressionNode(expr) {
		return false
	}
	right := sonar.Unparen(expr.AsBinaryExpression().Right)
	return isCallExpressionNode(right) && isSpliceCallWithCounter(right, counterName)
}

/**
 * Checks if a CallExpression is a .splice() call whose first argument
 * is an Identifier matching the counter variable name.
 */
func isSpliceCallWithCounter(call *ast.Node, counterName string) bool {
	callee := sonar.Callee(call)
	if !sonar.IsMemberExpression(callee) || sonar.HasChainExpressionParent(callee) {
		return false
	}
	if !sonar.IsIdentifier(sonar.MemberProperty(callee), "splice") {
		return false
	}
	args := call.Arguments()
	return len(args) >= 1 && sonar.IsIdentifier(sonar.Unparen(args[0]), counterName)
}

func isUsedInsideBody(ctx rule.RuleContext, id *ast.Node, loopBody *ast.Node) bool {
	bodyRange := utils.TrimNodeTextRange(ctx.SourceFile, loopBody)
	idRange := utils.TrimNodeTextRange(ctx.SourceFile, id)
	return idRange.Pos() > bodyRange.Pos() && idRange.End() < bodyRange.End()
}

func isInNestedForLoopUpdate(ctx rule.RuleContext, id *ast.Node, outerLoopBody *ast.Node) bool {
	node := id
	parent := sonar.ESTreeParent(node)
	for parent != nil {
		// Stop if we've reached the outer loop body
		if parent == outerLoopBody {
			return false
		}
		// Check if we're in a nested for-loop's update clause
		if parent.Kind == ast.KindForStatement && parent.AsForStatement().Incrementor != nil {
			updateRange := utils.TrimNodeTextRange(ctx.SourceFile, sonar.Unparen(parent.AsForStatement().Incrementor))
			idRange := utils.TrimNodeTextRange(ctx.SourceFile, id)
			if idRange.Pos() >= updateRange.Pos() && idRange.End() <= updateRange.End() {
				return true
			}
		}
		node = parent
		parent = sonar.ESTreeParent(node)
	}
	return false
}
