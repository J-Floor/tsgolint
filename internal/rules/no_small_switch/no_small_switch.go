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
// Go translation of SonarJS rules/S1301/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1301/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so the
//     isRequiredParserServices guard in isExhaustivenessCheck always passes.
//   - `context.sourceCode.getFirstToken(node)` of a SwitchStatement is always the
//     `switch` keyword, which starts the trimmed node range; the report range is
//     those six characters (the token always exists).
//   - SwitchStatement.cases is CaseBlock.clauses (CaseClause / DefaultClause).
//     `!x.test` / `c.test === null` is a DefaultClause.
//   - isSameExpression works on unparenthesised nodes (ESTree has no parentheses).
//     A node ending an optional chain is an ESTree ChainExpression, which is
//     neither an Identifier nor a MemberExpression, so it never matches (the
//     identity check is made on the outermost node only, the inner links of a
//     chain are MemberExpressions in ESTree).
//   - The statement kinds of the default case are the ESTree ones: a TS
//     VariableStatement is VariableDeclaration; a call ending an optional chain
//     (ChainExpression) is not a CallExpression; `import(...)` is an
//     ImportExpression, not a CallExpression.
//   - `d.id.typeAnnotation.typeAnnotation.type === 'TSNeverKeyword'` is a
//     declaration type node of KindNeverKeyword.
//   - A non-computed member property is Identifier in ESTree; a private name
//     (`a.#b`) is PrivateIdentifier and does not match.

package no_small_switch

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildReplaceSwitchMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "replaceSwitch",
		Description: "Replace this \"switch\" statement by \"if\" statements to increase readability.",
	}
}

var NoSmallSwitchRule = rule.Rule{
	Name: "no-small-switch",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindSwitchStatement: func(node *ast.Node) {
				cases := node.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes
				hasDefault := false
				for _, x := range cases {
					if x.Kind == ast.KindDefaultClause {
						hasDefault = true
						break
					}
				}
				if len(cases) < 2 || (len(cases) == 2 && hasDefault) {
					if hasDefault && isExhaustivenessCheck(ctx, node) {
						return
					}
					start := utils.TrimNodeTextRange(ctx.SourceFile, node).Pos()
					ctx.ReportRange(core.NewTextRange(start, start+len("switch")), buildReplaceSwitchMessage())
				}
			},
		}
	},
}

/**
 * Returns true if the default case contains a TypeScript exhaustiveness pattern:
 * - A variable declaration typed as `never` where the init is the switch discriminant
 *   (e.g., `const _exhaustiveCheck: never = x` where `x` is the discriminant)
 * - A call expression whose argument is the switch discriminant narrowed to `never` by TypeScript
 *   (e.g., `assertNever(x)` where `x` is the discriminant narrowed to `never`)
 *
 * Both checks require the `never`-typed value to be the switch discriminant itself, not an
 * unrelated `never`-returning expression (e.g., `fail()`).
 */
func isExhaustivenessCheck(ctx rule.RuleContext, node *ast.Node) bool {
	var defaultCase *ast.Node
	for _, c := range node.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes {
		if c.Kind == ast.KindDefaultClause {
			defaultCase = c
			break
		}
	}
	if defaultCase == nil {
		return false
	}
	discriminant := sonar.Unparen(node.Expression())
	for _, stmt := range defaultCase.AsCaseOrDefaultClause().Statements.Nodes {
		if hasNeverTypeAnnotation(stmt, discriminant) {
			return true
		}
		if sonar.IsRequiredParserServices(ctx) && hasNeverTypedCallArg(ctx, stmt, discriminant) {
			return true
		}
	}
	return false
}

/**
 * Checks if a statement is `const _: never = <discriminant>`.
 * The init must syntactically match the switch discriminant to rule out patterns like
 * `const _: never = fail()` where `fail()` returns `never` but is unrelated to the discriminant.
 */
func hasNeverTypeAnnotation(stmt *ast.Node, discriminant *ast.Node) bool {
	if stmt.Kind != ast.KindVariableStatement {
		return false
	}
	for _, d := range stmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
		decl := d.AsVariableDeclaration()
		if decl.Name().Kind != ast.KindIdentifier {
			continue
		}
		if typeNode := sonar.ESTreeTypeAnnotation(decl.Type); typeNode == nil || typeNode.Kind != ast.KindNeverKeyword {
			continue
		}
		// The init must be the switch discriminant itself, not any other never-typed expression.
		if init := sonar.Init(d); init != nil && isSameExpression(init, discriminant) {
			return true
		}
	}
	return false
}

/**
 * Checks if a statement contains an exhaustiveness-sentinel call with the switch discriminant as argument.
 * All three conditions must hold:
 * - The call itself must return `never`, identifying it as a sentinel (e.g., `assertNever`).
 *   Plain helpers like `logValue(status)` or `console.log(status)` accept a `never`-typed
 *   argument only because `never` is assignable to every type — they are not sentinels.
 * - One argument must syntactically match the discriminant, narrowed to `never` by TypeScript's
 *   control flow, ruling out patterns like `assertNever(fail())` where `fail()` returns `never`
 *   but is not the discriminant.
 * - The parameter type at the matching argument position must itself be `never`. This rules out
 *   helpers like `failWith(x: unknown): never` where the parameter accepts any value — only an
 *   explicit `(x: never): never` signature proves the call is an exhaustiveness sentinel.
 */
func hasNeverTypedCallArg(ctx rule.RuleContext, stmt *ast.Node, discriminant *ast.Node) bool {
	var callExpr *ast.Node
	var expr *ast.Node
	switch stmt.Kind {
	case ast.KindExpressionStatement, ast.KindReturnStatement, ast.KindThrowStatement:
		if e := stmt.Expression(); e != nil {
			expr = sonar.Unparen(e)
		}
	}
	if expr != nil && expr.Kind == ast.KindCallExpression &&
		expr.Expression().Kind != ast.KindImportKeyword && !sonar.HasChainExpressionParent(expr) {
		callExpr = expr
	}
	if callExpr == nil {
		return false
	}
	// The call itself must return `never` to qualify as an exhaustiveness sentinel.
	callType := sonar.GetTypeFromTreeNode(ctx, callExpr)
	if callType.Flags()&checker.TypeFlagsNever == 0 {
		return false
	}
	signature := ctx.TypeChecker.GetResolvedSignature(callExpr)
	for index, arg := range callExpr.Arguments() {
		arg = sonar.Unparen(arg)
		// The argument must be the switch discriminant, narrowed to `never` by TypeScript's control flow.
		if !isSameExpression(arg, discriminant) {
			continue
		}
		argType := sonar.GetTypeFromTreeNode(ctx, arg)
		if argType.Flags()&checker.TypeFlagsNever == 0 {
			continue
		}
		// The declared parameter type must be `never`. This distinguishes an explicit exhaustiveness
		// sentinel like `assertNever(x: never)` from a helper that merely accepts `never` because
		// `never` is assignable to every type (e.g., `failWith(x: unknown)`).
		if signature == nil {
			continue
		}
		params := checker.Signature_parameters(signature)
		if index >= len(params) {
			continue
		}
		paramType := ctx.TypeChecker.GetTypeOfSymbol(params[index])
		if paramType.Flags()&checker.TypeFlagsNever != 0 {
			return true
		}
	}
	return false
}

/**
 * Returns true if two expressions refer to the same simple identifier or member expression.
 * Handles `x` (Identifier) and `obj.prop` (non-computed MemberExpression).
 */
func isSameExpression(a *ast.Node, b *ast.Node) bool {
	a, b = sonar.Unparen(a), sonar.Unparen(b)
	if sonar.HasChainExpressionParent(a) || sonar.HasChainExpressionParent(b) {
		return false
	}
	return isSameExpressionInner(a, b)
}

func isSameExpressionInner(a *ast.Node, b *ast.Node) bool {
	a, b = sonar.Unparen(a), sonar.Unparen(b)
	if a.Kind == ast.KindIdentifier && b.Kind == ast.KindIdentifier {
		return a.Text() == b.Text()
	}
	if a.Kind == ast.KindPropertyAccessExpression && b.Kind == ast.KindPropertyAccessExpression {
		pa, pb := a.Name(), b.Name()
		return pa.Kind == ast.KindIdentifier && pb.Kind == ast.KindIdentifier &&
			pa.Text() == pb.Text() &&
			isSameExpressionInner(a.Expression(), b.Expression())
	}
	return false
}
