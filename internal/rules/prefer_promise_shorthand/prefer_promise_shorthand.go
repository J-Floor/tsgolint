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
// Go translation of SonarJS rules/S4634/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4634/javascript
//
// DIVERGENCES:
//   - Operands are read unparenthesised, as in ESTree (callee, executor, body
//     expression, call callee and argument).
//   - `new Promise(...)` callee is an Identifier whose text is `Promise`
//     (getText over the unparenthesised identifier is its name).
//   - ESTree Identifier parameters: a parameter name only counts when the TS
//     parameter is a plain identifier binding, without a default value or `...`
//     (those are AssignmentPattern / RestElement in ESTree). A type annotation or
//     `?` does not change that.
//   - The body expression must be an ESTree CallExpression: `import(...)`
//     (ImportExpression) and an optional chain `resolve?.(x)` (ChainExpression) do
//     not match.
//   - The executor is a function per sonar.IsFunctionNode (function expression or
//     arrow function; a method, accessor or constructor is one function node).
//   - The suggestion replaces the trimmed range of the NewExpression with
//     `Promise.<action>(<text of the unparenthesised argument>)`.
//   - Message ids `promiseAction` and `suggestPromiseAction` are the TS ids.

package prefer_promise_shorthand

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildPromiseActionMessage(action string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "promiseAction",
		Description: `Replace this trivial promise with "Promise.` + action + `".`,
	}
}

func buildSuggestPromiseActionMessage(action string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestPromiseAction",
		Description: `Replace with "Promise.` + action + `"`,
	}
}

var PreferPromiseShorthandRule = rule.Rule{
	Name: "prefer-promise-shorthand",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindNewExpression: func(node *ast.Node) {
				executor := getPromiseExecutor(node)
				if executor != nil {
					checkExecutor(node, executor, ctx)
				}
			},
		}
	},
}

func getPromiseExecutor(node *ast.Node) *ast.Node {
	callee := sonar.Callee(node)
	args := node.Arguments()
	if callee != nil && callee.Kind == ast.KindIdentifier && callee.Text() == "Promise" && len(args) == 1 {
		return sonar.Unparen(args[0])
	}
	return nil
}

func checkExecutor(newExpr *ast.Node, executor *ast.Node, ctx rule.RuleContext) {
	if !sonar.IsFunctionNode(executor) {
		return
	}
	params := executor.Parameters()
	body := executor.Body()
	var resolveParameterDeclaration, rejectParameterDeclaration *ast.Node
	if len(params) > 0 {
		resolveParameterDeclaration = params[0]
	}
	if len(params) > 1 {
		rejectParameterDeclaration = params[1]
	}

	resolveParameterName, hasResolve := getParameterName(resolveParameterDeclaration)
	rejectParameterName, hasReject := getParameterName(rejectParameterDeclaration)

	bodyExpression := getOnlyBodyExpression(body)
	if bodyExpression != nil && bodyExpression.Kind == ast.KindCallExpression &&
		bodyExpression.Expression().Kind != ast.KindImportKeyword &&
		!sonar.HasChainExpressionParent(bodyExpression) {
		callee := sonar.Callee(bodyExpression)
		args := bodyExpression.Arguments()
		if callee.Kind == ast.KindIdentifier {
			action := getPromiseAction(callee.Text(), resolveParameterName, hasResolve, rejectParameterName, hasReject)
			if action != "" && len(args) == 1 {
				arg := sonar.Unparen(args[0])
				ctx.ReportNodeWithSuggestions(sonar.Callee(newExpr), buildPromiseActionMessage(action), func() []rule.RuleSuggestion {
					argRange := utils.TrimNodeTextRange(ctx.SourceFile, arg)
					argText := ctx.SourceFile.Text()[argRange.Pos():argRange.End()]
					return []rule.RuleSuggestion{{
						Message: buildSuggestPromiseActionMessage(action),
						FixesArr: []rule.RuleFix{
							rule.RuleFixReplace(ctx.SourceFile, newExpr, "Promise."+action+"("+argText+")"),
						},
					}}
				})
			}
		}
	}
}

func getOnlyBodyExpression(node *ast.Node) *ast.Node {
	var bodyExpression *ast.Node
	if node == nil {
		return nil
	}
	if node.Kind == ast.KindBlock {
		statements := node.Statements()
		if len(statements) == 1 {
			statement := statements[0]
			if statement.Kind == ast.KindExpressionStatement {
				bodyExpression = sonar.Unparen(statement.Expression())
			}
		}
	} else {
		bodyExpression = sonar.Unparen(node)
	}
	return bodyExpression
}

func getPromiseAction(
	callee string,
	resolveParameterName string, hasResolve bool,
	rejectParameterName string, hasReject bool,
) string {
	switch {
	case hasResolve && callee == resolveParameterName:
		return "resolve"
	case hasReject && callee == rejectParameterName:
		return "reject"
	default:
		return ""
	}
}

func getParameterName(node *ast.Node) (string, bool) {
	if node == nil {
		return "", false
	}
	param := node.AsParameterDeclaration()
	if param.DotDotDotToken != nil || param.Initializer != nil || param.Name().Kind != ast.KindIdentifier {
		return "", false
	}
	return param.Name().Text(), true
}
