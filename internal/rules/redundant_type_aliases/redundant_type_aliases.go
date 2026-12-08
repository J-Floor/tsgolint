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

// Go translation of SonarJS rules/S6564/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6564/javascript
//
// DIVERGENCES:
//   - ESTree has no ParenthesizedType (typescript-estree drops it). The alias body
//     is unwrapped with ast.SkipTypeParentheses before the checks and before its text
//     is read, so `type A = (string)` is reported as in ESTree.
//   - ESTree TSNullKeyword is a TS LiteralType holding `null`, not a NullKeyword.
//   - `tpe.value` is the first token of the annotation (sourceCode.getTokens(...)[0]).
//     Every annotation that reaches the report is one keyword or one plain type
//     reference without type arguments, so that token is the whole trimmed text and
//     the Go code uses the trimmed text of the annotation.
//   - The report is on the alias name (`node: id`). The identifier range is the same
//     for exported and non-exported aliases; in ESTree the TSTypeAliasDeclaration
//     itself starts at `type` for an exported alias, but it is not reported.
//   - isTypeAlias is sonar.IsTypeAlias (see its DIVERGENCES).

package redundant_type_aliases

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// COMMON_NODE_TYPES: the keyword types of typescript-estree. The `null` type is
// handled in isCommonNodeType, because it is a LiteralType in TypeScript.
var commonNodeKinds = map[ast.Kind]bool{
	ast.KindAnyKeyword:       true,
	ast.KindBigIntKeyword:    true,
	ast.KindBooleanKeyword:   true,
	ast.KindNeverKeyword:     true,
	ast.KindNumberKeyword:    true,
	ast.KindStringKeyword:    true,
	ast.KindSymbolKeyword:    true,
	ast.KindUndefinedKeyword: true,
	ast.KindUnknownKeyword:   true,
	ast.KindVoidKeyword:      true,
}

func isCommonNodeType(typeAnnotation *ast.Node) bool {
	if typeAnnotation.Kind == ast.KindLiteralType {
		// TSNullKeyword
		return typeAnnotation.AsLiteralTypeNode().Literal.Kind == ast.KindNullKeyword
	}
	return commonNodeKinds[typeAnnotation.Kind]
}

// nodeText is `sourceCode.getText(node)`: the source text over the trimmed range.
func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

func buildMessage(typeText string) rule.RuleMessage {
	return rule.RuleMessage{
		Id: "redundantTypeAlias",
		Description: sonar.ExpandMessage(
			`Remove this redundant type alias and replace its occurrences with "{{type}}".`,
			sonar.MessageData{Key: "type", Value: typeText},
		),
	}
}

var RedundantTypeAliasesRule = rule.Rule{
	Name: "redundant-type-aliases",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindTypeAliasDeclaration: func(node *ast.Node) {
				decl := node.AsTypeAliasDeclaration()
				typeAnnotation := ast.SkipTypeParentheses(decl.Type)
				if isCommonNodeType(typeAnnotation) || sonar.IsTypeAlias(ctx, typeAnnotation) {
					tpe := nodeText(ctx, typeAnnotation)
					ctx.ReportNode(decl.Name(), buildMessage(tpe))
				}
			},
		}
	},
}
