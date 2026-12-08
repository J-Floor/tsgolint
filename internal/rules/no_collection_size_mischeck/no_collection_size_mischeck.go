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
// Go translation of SonarJS rules/S3981/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S3981/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so the
//     isTypeCheckerAvailable guard is always true and the untyped branch (report every
//     `length` / `size` member compared with 0) never runs. A node whose type has no
//     symbol (an undeclared identifier, `any`) is therefore never reported.
//   - Operands are unparenthesised (ESTree has no ParenthesizedExpression). A left
//     operand that ends an optional chain (`a?.length < 0`) is an ESTree
//     ChainExpression, not a MemberExpression, so it does not match.
//   - `node.value === 0` reads a NumericLiteral through jsnum.FromString, so `0x0` and
//     `0.0` count; a BigInt `0n` does not.
//   - As in TS, `computed` is not checked: `a[length] < 0` matches.
//   - `getTokenAfter(left, token => token.value === operator)` is the operator token of
//     the BinaryExpression; it is read from the AST instead of scanned.
//   - Message ids are the TS ones (fixCollectionSizeCheck, suggestFixedSizeCheck).

package no_collection_size_mischeck

import (
	"fmt"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var collectionLike = map[string]struct{}{
	"Array": {}, "Map": {}, "Set": {}, "WeakMap": {}, "WeakSet": {},
}

var collectionSizeLike = map[string]struct{}{
	"length": {}, "size": {},
}

func buildFixCollectionSizeCheckMessage(propertyName string, objectName string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "fixCollectionSizeCheck",
		Description: fmt.Sprintf("Fix this expression; %s of \"%s\" is always greater or equal to zero.", propertyName, objectName),
	}
}

func buildSuggestFixedSizeCheckMessage(operator string, operation string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestFixedSizeCheck",
		Description: fmt.Sprintf("Use \"%s\" for %s check", operator, operation),
	}
}

var NoCollectionSizeMischeckRule = rule.Rule{
	Name: "no-collection-size-mischeck",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		isTypeCheckerAvailable := sonar.IsRequiredParserServices(ctx)
		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				binary := node.AsBinaryExpression()
				operatorKind := binary.OperatorToken.Kind
				if operatorKind == ast.KindLessThanToken || operatorKind == ast.KindGreaterThanEqualsToken {
					lhs := sonar.Unparen(binary.Left)
					rhs := sonar.Unparen(binary.Right)
					if isZeroLiteral(rhs) && sonar.IsMemberExpression(lhs) && !sonar.HasChainExpressionParent(lhs) {
						object := sonar.MemberObject(lhs)
						property := sonar.MemberProperty(lhs)
						if sonar.IsIdentifier(property) && isCollectionSizeLike(property.Text()) &&
							(!isTypeCheckerAvailable || isCollection(ctx, object)) {
							propertyName := property.Text()
							objectName := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, object, false)
							ctx.ReportNodeWithSuggestions(node, buildFixCollectionSizeCheckMessage(propertyName, objectName),
								func() []rule.RuleSuggestion {
									return getSuggestion(ctx, node, propertyName)
								})
						}
					}
				}
			},
		}
	},
}

func isCollectionSizeLike(name string) bool {
	_, ok := collectionSizeLike[name]
	return ok
}

func isZeroLiteral(node *ast.Node) bool {
	return node.Kind == ast.KindNumericLiteral && float64(jsnum.FromString(node.Text())) == 0
}

func isCollection(ctx rule.RuleContext, node *ast.Node) bool {
	tp := sonar.GetTypeFromTreeNode(ctx, node)
	symbol := tp.Symbol()
	if symbol == nil {
		return false
	}
	_, ok := collectionLike[symbol.Name]
	return ok
}

func getSuggestion(ctx rule.RuleContext, expr *ast.Node, operation string) []rule.RuleSuggestion {
	binary := expr.AsBinaryExpression()
	operatorToken := binary.OperatorToken
	fixedOperator := ">"
	if operatorToken.Kind == ast.KindLessThanToken {
		fixedOperator = "=="
	}
	return []rule.RuleSuggestion{{
		Message: buildSuggestFixedSizeCheckMessage(fixedOperator, operation),
		FixesArr: []rule.RuleFix{
			rule.RuleFixReplace(ctx.SourceFile, operatorToken, fixedOperator),
		},
	}}
}
