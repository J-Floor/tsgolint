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
// Go translation of SonarJS rules/S7059/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S7059/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so the
//     isRequiredParserServices guard always passes.
//   - The module-level `flaggedStatements` set, cleared on 'Program:exit', is a
//     per-file map created in Run.
//   - `sourceCode.getAncestors(node)` is the TS parent chain, root first, with
//     the ESTree types the loop tests mapped from TS kinds:
//       * `MethodDefinition` with kind 'constructor' is KindConstructor. That TS
//         node also stands for ESTree's inner FunctionExpression, so it is
//         processed as the MethodDefinition and then as the function node.
//       * `isFunctionNode` is sonar.IsFunctionNode. A method, accessor or
//         constructor counts as the function node only when the call sits in
//         its parameters, type parameters, return type or body, not in its
//         name (computed key) or decorators.
//       * `type.endsWith('Statement')` is the TS statement kinds whose ESTree type
//         ends in "Statement": ExpressionStatement, Block (BlockStatement, but not
//         the body of a class static block, which ESTree's StaticBlock holds
//         directly), Empty, Debugger, With, Return, Labeled, Break, Continue, If,
//         Switch, Throw, Try, While, Do (DoWhileStatement), For, ForIn and ForOf.
//         VariableStatement (ESTree VariableDeclaration) does not count.
//     TS-only intermediate nodes (VariableDeclarationList, CaseBlock,
//     ParenthesizedExpression, ...) match none of these tests, so they change
//     nothing.
//   - `services.program.isSourceFileDefaultLibrary(sf)` is
//     ctx.Program.IsSourceFileDefaultLibrary(sf.Path()).
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression, and is
//     skipped.
//   - `unwrapTypeScriptExpression(assignment.right) !== node` is false in ESTree
//     when the call ends an optional chain (the right side is a ChainExpression).
//     sonar.UnwrapTypeScriptExpression cannot see that wrapper, so the sentinel
//     check returns false for any call that is part of an optional chain
//     (ast.IsOptionalChain).

package no_async_constructor

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildNoAsyncConstructorMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "noAsyncConstructor",
		Description: "Refactor this asynchronous operation outside of the constructor.",
	}
}

// isESTreeStatement is `ancestor.type.endsWith('Statement')`.
func isESTreeStatement(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindExpressionStatement, ast.KindEmptyStatement, ast.KindDebuggerStatement,
		ast.KindWithStatement, ast.KindReturnStatement, ast.KindLabeledStatement,
		ast.KindBreakStatement, ast.KindContinueStatement, ast.KindIfStatement,
		ast.KindSwitchStatement, ast.KindThrowStatement, ast.KindTryStatement,
		ast.KindWhileStatement, ast.KindDoStatement, ast.KindForStatement,
		ast.KindForInStatement, ast.KindForOfStatement:
		return true
	case ast.KindBlock:
		return node.Parent == nil || node.Parent.Kind != ast.KindClassStaticBlockDeclaration
	}
	return false
}

// isFunctionAncestor is `isFunctionNode(ancestor)` for the ancestor whose child
// on the path to the call is child.
func isFunctionAncestor(ancestor *ast.Node, child *ast.Node) bool {
	if !sonar.IsFunctionNode(ancestor) {
		return false
	}
	switch ancestor.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		// ESTree: the key and decorators belong to the MethodDefinition/Property,
		// not to its FunctionExpression value.
		return child != ancestor.Name() && !ast.IsDecorator(child) && !ast.IsModifier(child)
	}
	return true
}

var NoAsyncConstructorRule = rule.Rule{
	Name: "no-async-constructor",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		flaggedStatements := map[*ast.Node]struct{}{}

		/**
		 * Given a Promise call, get the parent statement of the async call.
		 * We want to ensure that it is inside a constructor, but not part of a function declaration:
		 * constructor() {
		 *  foo();
		 * }
		 * and not
		 * constructor() {
		 *  myFunction = () => { foo() }
		 * }
		 */
		asyncStatementInsideConstructor := func(node *ast.Node) *ast.Node {
			// Root first, as sourceCode.getAncestors; children[i] is the child of
			// ancestors[i] on the path to node.
			var ancestors, children []*ast.Node
			for child, ancestor := node, node.Parent; ancestor != nil; child, ancestor = ancestor, ancestor.Parent {
				ancestors = append(ancestors, ancestor)
				children = append(children, child)
			}
			var classConstructor, statement *ast.Node
			for i := len(ancestors) - 1; i >= 0; i-- {
				ancestor, child := ancestors[i], children[i]
				if ancestor.Kind == ast.KindConstructor {
					classConstructor = ancestor
				}
				if classConstructor != nil && isESTreeStatement(ancestor) {
					statement = ancestor
				}
				// If we find a function declaration it should not be considered as part of the constructor
				if classConstructor != nil && statement != nil && isFunctionAncestor(ancestor, child) {
					statement = nil
					classConstructor = nil
				}
			}
			return statement
		}

		isDefaultLibrarySymbol := func(node *ast.Node) bool {
			symbol := ctx.TypeChecker.GetSymbolAtLocation(node)
			if symbol == nil || len(symbol.Declarations) == 0 {
				return false
			}
			for _, declaration := range symbol.Declarations {
				sourceFile := ast.GetSourceFileOfNode(declaration)
				if sourceFile == nil || !ctx.Program.IsSourceFileDefaultLibrary(sourceFile.Path()) {
					return false
				}
			}
			return true
		}

		isResolvedPromiseSentinel := func(node *ast.Node, statement *ast.Node) bool {
			if statement.Kind != ast.KindExpressionStatement {
				return false
			}
			assignment := sonar.Unparen(statement.Expression())
			if assignment.Kind != ast.KindBinaryExpression ||
				assignment.AsBinaryExpression().OperatorToken.Kind != ast.KindEqualsToken {
				return false
			}
			binary := assignment.AsBinaryExpression()
			left := sonar.Unparen(binary.Left)
			if sonar.UnwrapTypeScriptExpression(binary.Right) != node ||
				!sonar.IsMemberExpression(left) ||
				sonar.MemberObject(left).Kind != ast.KindThisKeyword {
				return false
			}
			property := sonar.MemberProperty(left)
			if sonar.IsComputedMember(left) {
				if !sonar.IsLiteral(property) {
					return false
				}
			} else if property.Kind != ast.KindIdentifier && property.Kind != ast.KindPrivateIdentifier {
				return false
			}
			// ESTree: an optional call (`Promise?.resolve()`, `Promise.resolve?.()`) ends
			// in a ChainExpression, so the unwrapped right side is not the call itself.
			if ast.IsOptionalChain(node) {
				return false
			}
			if len(node.Arguments()) != 0 || !sonar.IsStaticMethodCall(node, "Promise", "resolve") {
				return false
			}
			callee := sonar.Callee(node)
			return isDefaultLibrarySymbol(sonar.MemberObject(callee)) && isDefaultLibrarySymbol(sonar.MemberProperty(callee))
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				if !sonar.IsThenable(ctx, node) {
					return
				}
				// we want to raise on the parent statement
				statement := asyncStatementInsideConstructor(node)
				if statement == nil {
					return
				}
				if _, flagged := flaggedStatements[statement]; flagged || isResolvedPromiseSentinel(node, statement) {
					return
				}
				flaggedStatements[statement] = struct{}{}
				ctx.ReportNode(statement, buildNoAsyncConstructorMessage())
			},
		}
	},
}
