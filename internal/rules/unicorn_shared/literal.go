// Go port of eslint-plugin-unicorn's ESTree literal checks (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_shared

import (
	"github.com/microsoft/typescript-go/shim/ast"
)

// IsLiteral is ESTree's Literal: string, number, bigint, regex, boolean and null.
func IsLiteral(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral,
		ast.KindRegularExpressionLiteral, ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		return true
	}
	return false
}

// IsTemplateLiteral is ESTree's TemplateLiteral, with or without substitutions.
func IsTemplateLiteral(node *ast.Node) bool {
	return node.Kind == ast.KindNoSubstitutionTemplateLiteral || node.Kind == ast.KindTemplateExpression
}

// StaticStringValue is getStaticStringValue: the value of a string literal, or
// of a template literal without substitutions.
func StaticStringValue(node *ast.Node) (string, bool) {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return node.Text(), true
	}
	return "", false
}
