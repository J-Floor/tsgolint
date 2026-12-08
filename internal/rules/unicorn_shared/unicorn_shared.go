// Go port of helpers from eslint-plugin-unicorn (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Shared by the unicorn-* rules. The ESTree shapes they test are mapped onto
// typescript-go kinds: methods, accessors and constructors are function-like.
package unicorn_shared

import (
	"github.com/microsoft/typescript-go/shim/ast"
)

// IsFunction is ESTree's function types: function declarations and
// expressions, arrow functions, and the methods and accessors that ESTree
// wraps in a FunctionExpression.
func IsFunction(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

// IsLoop is ESTree's loop types: do-while, for-in, for-of, for and while.
func IsLoop(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindDoStatement, ast.KindForInStatement, ast.KindForOfStatement,
		ast.KindForStatement, ast.KindWhileStatement:
		return true
	}
	return false
}

// Ancestors returns the parents of node, nearest first.
func Ancestors(node *ast.Node) []*ast.Node {
	var result []*ast.Node
	for parent := node.Parent; parent != nil; parent = parent.Parent {
		result = append(result, parent)
	}
	return result
}

// Unparen skips parentheses, which ESTree does not have.
func Unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}
