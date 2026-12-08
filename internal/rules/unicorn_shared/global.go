// Go port of eslint-plugin-unicorn's global-reference and process.exit checks (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_shared

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// isGlobalReference: the identifier resolves to no declaration in the source,
// only to declarations from declaration files, or to nothing. A binder scope
// (a block, function or the script's top level) that declares the name shadows
// the global, even when the checker resolves the name to the global symbol.
func IsGlobalReference(checker *checker.Checker, node *ast.Node) bool {
	if checker == nil {
		return true
	}
	name := node.AsIdentifier().Text
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if data := ancestor.LocalsContainerData(); data != nil {
			if _, declared := data.Locals[name]; declared {
				return false
			}
		}
	}
	symbol := checker.GetSymbolAtLocation(node)
	if symbol == nil {
		return true
	}
	for _, declaration := range symbol.Declarations {
		if !ast.GetSourceFileOfNode(declaration).IsDeclarationFile {
			return false
		}
	}
	return true
}

// IsProcessExitCall is `process.exit(...)` with a global `process`, without optional chaining.
func IsProcessExitCall(node *ast.Node, c *checker.Checker) bool {
	if node == nil || node.Kind != ast.KindCallExpression || node.QuestionDotToken() != nil {
		return false
	}
	callee := UnwrapExpression(node.Expression())
	if callee == nil || callee.Kind != ast.KindPropertyAccessExpression || callee.QuestionDotToken() != nil {
		return false
	}
	object := callee.Expression()
	name := callee.Name()
	return object.Kind == ast.KindIdentifier && object.AsIdentifier().Text == "process" &&
		name.Kind == ast.KindIdentifier && name.AsIdentifier().Text == "exit" &&
		IsGlobalReference(c, object)
}

// ContainsNode reports whether the node or any node inside it matches.
func ContainsNode(node *ast.Node, predicate func(*ast.Node) bool) bool {
	if predicate(node) {
		return true
	}
	found := false
	node.ForEachChild(func(child *ast.Node) bool {
		if ContainsNode(child, predicate) {
			found = true
		}
		return found
	})
	return found
}

// TrimmedText is the node's source text without leading trivia, as ESTree ranges have it.
func TrimmedText(file *ast.SourceFile, node *ast.Node) string {
	r := utils.TrimNodeTextRange(file, node)
	return file.Text()[r.Pos():r.End()]
}

// TrimmedRange is the node's range without leading trivia, as ESTree ranges have it.
func TrimmedRange(file *ast.SourceFile, node *ast.Node) core.TextRange {
	return utils.TrimNodeTextRange(file, node)
}
