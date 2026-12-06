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
// Go translation of SonarJS rules/S6439/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6439/javascript
//
// DIVERGENCES:
//   - The esquery selector
//     `:matches(CallExpression[callee.name="require"][arguments.0.value="react-native"],
//     ImportDeclaration[source.value="react-native"])` is split into a CallExpression
//     and an ImportDeclaration listener. `arguments.0.value` only exists on an ESTree
//     Literal, so only a string literal argument matches (a template literal has no
//     `value`). Callee and argument are read unparenthesised, as in ESTree.
//   - `JSXExpressionContainer > LogicalExpression[operator="&&"]` is a `&&`
//     BinaryExpression whose ESTree parent (parentheses skipped) is a JsxExpression
//     without `...` (a JsxExpression with `...` is an ESTree JSXSpreadChild).
//   - The suggestion removes the `(` / `)` tokens around the reported node when
//     `getTokenBefore(node)` is `(` and `getTokenAfter(node)` is `)`. The reported
//     node is an operand of a logical chain directly under the container, so those
//     two tokens surround it exactly when its TS parent is a ParenthesizedExpression;
//     the Go fix removes that ParenthesizedExpression's own parentheses.
//   - Type checks run on the unparenthesised operand (the ESTree node).

package jsx_no_leaked_render

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildNonBooleanMightRenderMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "nonBooleanMightRender",
		Description: "Convert the conditional to a boolean to avoid leaked value",
	}
}

func buildSuggestConversionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestConversion",
		Description: "Convert the conditional to a boolean",
	}
}

// isReactNativeRequire is
// `CallExpression[callee.name="require"][arguments.0.value="react-native"]`.
func isReactNativeRequire(node *ast.Node) bool {
	callee := sonar.Callee(node)
	if callee == nil || callee.Kind != ast.KindIdentifier || callee.Text() != "require" {
		return false
	}
	args := node.Arguments()
	if len(args) == 0 {
		return false
	}
	arg := sonar.Unparen(args[0])
	return arg.Kind == ast.KindStringLiteral && arg.Text() == "react-native"
}

// isReactNativeImport is `ImportDeclaration[source.value="react-native"]`.
func isReactNativeImport(node *ast.Node) bool {
	source := node.AsImportDeclaration().ModuleSpecifier
	return source != nil && source.Kind == ast.KindStringLiteral && source.Text() == "react-native"
}

var JsxNoLeakedRenderRule = rule.Rule{
	Name: "jsx-no-leaked-render",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		usesReactNative := false

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if isReactNativeRequire(node) {
					usesReactNative = true
				}
			},
			ast.KindImportDeclaration: func(node *ast.Node) {
				if isReactNativeImport(node) {
					usesReactNative = true
				}
			},
			// 'JSXExpressionContainer > LogicalExpression[operator="&&"]'
			ast.KindBinaryExpression: func(node *ast.Node) {
				binary := node.AsBinaryExpression()
				if binary.OperatorToken.Kind != ast.KindAmpersandAmpersandToken {
					return
				}
				parent := sonar.ESTreeParent(node)
				if parent == nil || parent.Kind != ast.KindJsxExpression || parent.AsJsxExpression().DotDotDotToken != nil {
					return
				}
				leftSide := sonar.Unparen(binary.Left)
				isLeakingType := isNumber
				if usesReactNative {
					isLeakingType = isStringOrNumber
				}
				checkNonBoolean(ctx, isLeakingType, leftSide)
			},
		}
	},
}

func report(node *ast.Node, ctx rule.RuleContext) {
	ctx.ReportNodeWithSuggestions(node, buildNonBooleanMightRenderMessage(), func() []rule.RuleSuggestion {
		var fixes []rule.RuleFix
		// previousToken.value === '(' && nextToken.value === ')'
		if parent := node.Parent; parent != nil && parent.Kind == ast.KindParenthesizedExpression {
			parenRange := utils.TrimNodeTextRange(ctx.SourceFile, parent)
			fixes = append(fixes,
				rule.RuleFixRemoveRange(core.NewTextRange(parenRange.Pos(), parenRange.Pos()+1)),
				rule.RuleFixRemoveRange(core.NewTextRange(parenRange.End()-1, parenRange.End())),
			)
		}
		text := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, node, false)
		fixes = append(fixes, rule.RuleFixReplace(ctx.SourceFile, node, "!!("+text+")"))
		return []rule.RuleSuggestion{{
			Message:  buildSuggestConversionMessage(),
			FixesArr: fixes,
		}}
	})
}

func isStringOrNumber(node *ast.Node, ctx rule.RuleContext) bool {
	t := sonar.GetTypeFromTreeNode(ctx, node)
	return sonar.IsStringType(t) || sonar.IsBigIntType(t) || sonar.IsNumberType(t)
}

func isNumber(node *ast.Node, ctx rule.RuleContext) bool {
	t := sonar.GetTypeFromTreeNode(ctx, node)
	return sonar.IsBigIntType(t) || sonar.IsNumberType(t)
}

func checkNonBoolean(
	ctx rule.RuleContext,
	isLeakingType func(node *ast.Node, ctx rule.RuleContext) bool,
	node *ast.Node,
) {
	if sonar.IsLogicalExpression(node) {
		binary := node.AsBinaryExpression()
		checkNonBoolean(ctx, isLeakingType, sonar.Unparen(binary.Left))
		checkNonBoolean(ctx, isLeakingType, sonar.Unparen(binary.Right))
	} else if isLeakingType(node, ctx) {
		report(node, ctx)
	}
}
