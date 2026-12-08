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
// Go translation of SonarJS rules/S4322/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4322/javascript
//
// DIVERGENCES:
//   - The selector "MethodDefinition[kind='method'] FunctionExpression" becomes
//     listeners on every TS kind that plays an ESTree FunctionExpression
//     (KindFunctionExpression and the bodied KindMethodDeclaration / KindGetAccessor /
//     KindSetAccessor / KindConstructor, see CONTRACT.md). A node matches when it is
//     itself the value of a class method (a non-abstract KindMethodDeclaration whose
//     parent is a class) or has such a method among its ancestors, at any depth, as
//     the descendant combinator does.
//   - ESTree `returnType.typeAnnotation.type === 'TSTypePredicate'` is
//     `node.Type().Kind == KindTypePredicate`.
//   - The returnType replaced by the suggestion is the ESTree TSTypeAnnotation, whose
//     range starts at the colon: the range is the colon (the character before the type
//     node's Pos) up to the end of the type node.
//   - sourceCode.getTokenBefore(body, token => token.value === ')') is the first `)`
//     token met by the typescript-go scanner after the end of the parameter list (which
//     is the closing parenthesis of the parameters, as the last `)` before the body when
//     there is no return type).
//   - ESTree has no parentheses and typescript-estree drops ParenthesizedType: operands,
//     the cast expression and the cast type are unparenthesised before use and before
//     getText. A member or call ending an optional chain is an ESTree ChainExpression and
//     is not matched as MemberExpression / CallExpression.
//   - If getMainFunctionTokenLocation yields no location (TS: ESLint throws because
//     neither node nor loc is given), nothing is reported.
//   - tsgolint always has type information; the rule does not use it.

package prefer_type_guard

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildUseTypePredicateMessage(castedExpressionText string, castedTypeText string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useTypePredicate",
		Description: "Declare this function return type using type predicate \"" + castedExpressionText + " is " + castedTypeText + "\".",
	}
}

func buildSuggestTypePredicateMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestTypePredicate",
		Description: "Use type predicate",
	}
}

// isClassMethod is ESTree `MethodDefinition[kind='method']` for a TS node: a
// non-abstract class method (abstract ones are TSAbstractMethodDefinition).
func isClassMethod(node *ast.Node) bool {
	if node.Kind != ast.KindMethodDeclaration {
		return false
	}
	parent := node.Parent
	if parent == nil || (parent.Kind != ast.KindClassDeclaration && parent.Kind != ast.KindClassExpression) {
		return false
	}
	return !ast.HasSyntacticModifier(node, ast.ModifierFlagsAbstract)
}

// matchesSelector is "MethodDefinition[kind='method'] FunctionExpression" for the
// TS node standing for an ESTree FunctionExpression.
func matchesSelector(node *ast.Node) bool {
	if isClassMethod(node) {
		return true
	}
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if isClassMethod(ancestor) {
			return true
		}
	}
	return false
}

var PreferTypeGuardRule = rule.Rule{
	Name: "prefer-type-guard",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		onFunctionExpression := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) || !matchesSelector(node) {
				return
			}
			checkFunctionLikeDeclaration(node, ctx)
		}
		return rule.RuleListeners{
			ast.KindFunctionExpression: onFunctionExpression,
			ast.KindMethodDeclaration:  onFunctionExpression,
			ast.KindGetAccessor:        onFunctionExpression,
			ast.KindSetAccessor:        onFunctionExpression,
			ast.KindConstructor:        onFunctionExpression,
			ast.KindFunctionDeclaration: func(node *ast.Node) {
				if !sonar.IsFunctionNode(node) {
					return
				}
				checkFunctionLikeDeclaration(node, ctx)
			},
		}
	},
}

func checkFunctionLikeDeclaration(functionDeclaration *ast.Node, ctx rule.RuleContext) {
	if returnType := sonar.ESTreeTypeAnnotation(functionDeclaration.Type()); returnType != nil && returnType.Kind == ast.KindTypePredicate {
		return
	}

	returnedExpression := sonar.GetReturnedExpression(functionDeclaration)
	if returnedExpression == nil {
		return
	}

	if isInequalityBinaryExpression(returnedExpression) {
		binary := returnedExpression.AsBinaryExpression()
		left := sonar.Unparen(binary.Left)
		right := sonar.Unparen(binary.Right)
		if sonar.IsUndefined(right) {
			checkCastedType(functionDeclaration, left, ctx)
		} else if sonar.IsUndefined(left) {
			checkCastedType(functionDeclaration, right, ctx)
		}
	} else if isBooleanCall(returnedExpression) {
		checkCastedType(functionDeclaration, sonar.Unparen(returnedExpression.Arguments()[0]), ctx)
	} else if isNegation(returnedExpression) && isNegation(sonar.Unparen(returnedExpression.AsPrefixUnaryExpression().Operand)) {
		inner := sonar.Unparen(returnedExpression.AsPrefixUnaryExpression().Operand)
		checkCastedType(functionDeclaration, sonar.Unparen(inner.AsPrefixUnaryExpression().Operand), ctx)
	}
}

func isInequalityBinaryExpression(returnExpression *ast.Node) bool {
	if !sonar.IsESTreeBinaryExpression(returnExpression) {
		return false
	}
	operator := returnExpression.AsBinaryExpression().OperatorToken.Kind
	return operator == ast.KindExclamationEqualsEqualsToken || operator == ast.KindExclamationEqualsToken
}

func checkCastedType(node *ast.Node, expression *ast.Node, ctx rule.RuleContext) {
	castedExpression, castedTypeNode := getCastTupleFromMemberExpression(expression)
	if castedExpression != nil && castedTypeNode.Kind != ast.KindAnyKeyword {
		nOfParam := 0
		if params := node.ParameterList(); params != nil {
			nOfParam = len(params.Nodes)
		}
		if nOfParam == 1 || (nOfParam == 0 && castedExpression.Kind == ast.KindThisKeyword) {
			castedExpressionText := nodeText(ctx, castedExpression)
			castedTypeText := nodeText(ctx, castedTypeNode)
			predicate := ": " + castedExpressionText + " is " + castedTypeText
			loc := sonar.GetMainFunctionTokenLocation(ctx.SourceFile, node, sonar.GetParent(ctx, node))
			if loc.Pos() < 0 {
				return
			}
			ctx.ReportRangeWithSuggestions(loc, buildUseTypePredicateMessage(castedExpressionText, castedTypeText), func() []rule.RuleSuggestion {
				return getTypePredicateSuggestion(node, ctx, predicate)
			})
		}
	}
}

// nodeText is `sourceCode.getText(node)`.
func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

func getTypePredicateSuggestion(node *ast.Node, ctx rule.RuleContext, predicate string) []rule.RuleSuggestion {
	var fix rule.RuleFix
	if returnType := sonar.ESTreeTypeAnnotation(node.Type()); returnType != nil {
		// ESTree returnType is a TSTypeAnnotation: it starts at the colon.
		fix = rule.RuleFixReplaceRange(core.NewTextRange(returnType.Pos()-1, returnType.End()), predicate)
	} else {
		closingParenthesis, ok := getClosingParenthesis(ctx, node)
		if !ok {
			return nil
		}
		fix = rule.RuleFixReplaceRange(core.NewTextRange(closingParenthesis.End(), closingParenthesis.End()), predicate)
	}
	return []rule.RuleSuggestion{{
		Message:  buildSuggestTypePredicateMessage(),
		FixesArr: []rule.RuleFix{fix},
	}}
}

// getClosingParenthesis is `sourceCode.getTokenBefore(node.body, token => token.value === ')')`:
// the `)` closing the parameter list.
func getClosingParenthesis(ctx rule.RuleContext, node *ast.Node) (core.TextRange, bool) {
	start := node.Pos()
	if params := node.ParameterList(); params != nil {
		start = params.End()
	}
	s := scanner.GetScannerForSourceFile(ctx.SourceFile, start)
	for s.Token() != ast.KindEndOfFile && s.TokenStart() < node.End() {
		if s.Token() == ast.KindCloseParenToken {
			return core.NewTextRange(s.TokenStart(), s.TokenEnd()), true
		}
		s.Scan()
	}
	return core.TextRange{}, false
}

// getCastTupleFromMemberExpression returns the cast expression and the cast type of
// `(x as T).p` / `(<T>x).p`; (nil, nil) is TS undefined.
func getCastTupleFromMemberExpression(node *ast.Node) (*ast.Node, *ast.Node) {
	if sonar.IsMemberExpression(node) && !sonar.HasChainExpressionParent(node) {
		object := sonar.MemberObject(node)
		if object.Kind == ast.KindAsExpression || object.Kind == ast.KindTypeAssertionExpression {
			return sonar.Unparen(object.Expression()), ast.SkipTypeParentheses(object.Type())
		}
	}
	return nil, nil
}

func isNegation(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindPrefixUnaryExpression &&
		node.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken
}

func isBooleanCall(node *ast.Node) bool {
	if node.Kind == ast.KindCallExpression && node.Expression().Kind != ast.KindImportKeyword &&
		!sonar.HasChainExpressionParent(node) {
		callee := sonar.Callee(node)
		return len(node.Arguments()) == 1 && sonar.IsIdentifier(callee, "Boolean")
	}
	return false
}
