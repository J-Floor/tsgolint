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
// Go translation of SonarJS rules/S4143/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4143/javascript
//
// DIVERGENCES:
//   - Message id: the TS has `verifyIntendedIndex` (and `sonarRuntime` when
//     settings.sonarRuntime is on); Go always uses `verifyIntendedIndex`. Secondary
//     locations are always emitted as labeled ranges (see sonar/location.go).
//   - Statement lists: ESTree SwitchCase.consequent is CaseClause/DefaultClause
//     statements; BlockStatement is KindBlock except the body of a class static
//     block (ESTree StaticBlock, not visited); Program is the SourceFile with
//     sonar.GetProgramStatements. TSModuleBlock is not visited (as in TS).
//   - ESTree has no parentheses and wraps optional chains in ChainExpression:
//     operands are unparenthesised, and a call that ends an optional chain
//     (`a?.set(k, v)`) is a ChainExpression statement, hence not matched.
//   - isUsed / areEquivalent compare scanner tokens from the equivalence package
//     (one TokenCache per file); token values for template literal parts can
//     differ from ESLint's tokens.
//   - extractIndex: a number literal is printed with the JS Number-to-string
//     algorithm (jsnum); bigint, regex, boolean and null literals give no key.
//   - The map/set key is computed with `MemberProperty`, so `a[add](x)` (computed
//     with identifier `add`) matches as in TS.

package no_element_overwrite

import (
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const message = "Verify this is the index that was intended; \"{{index}}\" was already set on line {{line}}."

type keyWriteCollectionUsage struct {
	collectionNode *ast.Node
	indexOrKey     string
	node           *ast.Node
}

var NoElementOverwriteRule = rule.Rule{
	Name: "no-element-overwrite",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		tokens := equivalence.NewTokenCache(ctx.SourceFile)

		isUsed := func(value *ast.Node, expression *ast.Node) bool {
			valueTokens := tokens.Tokens(value)
			expressionTokens := tokens.Tokens(expression)
			if len(valueTokens) == 0 {
				return false
			}

			for index, token := range expressionTokens {
				if eq(token, valueTokens[0]) {
					for expressionIndex, valueIndex := index, 0; expressionIndex < len(expressionTokens) && valueIndex < len(valueTokens); expressionIndex, valueIndex = expressionIndex+1, valueIndex+1 {
						if !eq(expressionTokens[expressionIndex], valueTokens[valueIndex]) {
							break
						} else if valueIndex == len(valueTokens)-1 {
							return true
						}
					}
				}
			}
			return false
		}

		arrayKeyWriteUsage := func(node *ast.Node) *keyWriteCollectionUsage {
			// a[b] = ...
			if isSimpleAssignment(node) {
				binary := node.AsBinaryExpression()
				left := sonar.Unparen(binary.Left)
				if left.Kind == ast.KindElementAccessExpression {
					right := sonar.Unparen(binary.Right)
					index, ok := extractIndex(sonar.MemberProperty(left))
					if ok && !isUsed(sonar.MemberObject(left), right) {
						return &keyWriteCollectionUsage{
							collectionNode: sonar.MemberObject(left),
							indexOrKey:     index,
							node:           node,
						}
					}
				}
			}
			return nil
		}

		getKeyWriteUsage := func(node *ast.Node) *keyWriteCollectionUsage {
			if node.Kind == ast.KindExpressionStatement {
				expression := sonar.Unparen(node.Expression())
				if usage := arrayKeyWriteUsage(expression); usage != nil {
					return usage
				}
				return mapOrSetKeyWriteUsage(expression)
			}
			return nil
		}

		checkStatements := func(statements []*ast.Node) {
			usedKeys := map[string]*keyWriteCollectionUsage{}
			var collection *ast.Node
			for _, statement := range statements {
				keyWriteUsage := getKeyWriteUsage(statement)
				if keyWriteUsage != nil {
					if collection != nil &&
						!tokens.AreEquivalent(keyWriteUsage.collectionNode, collection, nil) {
						clear(usedKeys)
					}
					sameKeyWriteUsage := usedKeys[keyWriteUsage.indexOrKey]
					if sameKeyWriteUsage != nil {
						secondaryLocations := []sonar.IssueLocation{
							sonar.ToSecondaryLocation(ctx.SourceFile, sameKeyWriteUsage.node, "Original value"),
						}
						startLine, _ := sonar.GetLineAndColumn(ctx.SourceFile, utils.TrimNodeTextRange(ctx.SourceFile, sameKeyWriteUsage.node).Pos())
						sonar.Report(
							ctx,
							sonar.ReportDescriptor{
								Node: keyWriteUsage.node,
								Message: rule.RuleMessage{
									Id: "verifyIntendedIndex",
									Description: sonar.ExpandMessage(message,
										sonar.MessageData{Key: "index", Value: keyWriteUsage.indexOrKey},
										sonar.MessageData{Key: "line", Value: strconv.Itoa(startLine)}),
								},
							},
							secondaryLocations,
						)
					}
					usedKeys[keyWriteUsage.indexOrKey] = keyWriteUsage
					collection = keyWriteUsage.collectionNode
				} else {
					clear(usedKeys)
				}
			}
		}

		// Program (enter): no SourceFile listener fires (CONTRACT.md section 3).
		checkStatements(sonar.GetProgramStatements(ctx.SourceFile))

		return rule.RuleListeners{
			// SwitchCase
			ast.KindCaseClause:    checkClauseStatements(checkStatements),
			ast.KindDefaultClause: checkClauseStatements(checkStatements),

			// BlockStatement
			ast.KindBlock: func(node *ast.Node) {
				// The body of a class static block is an ESTree StaticBlock.
				if node.Parent != nil && node.Parent.Kind == ast.KindClassStaticBlockDeclaration {
					return
				}
				checkStatements(node.AsBlock().Statements.Nodes)
			},
		}
	},
}

func checkClauseStatements(checkStatements func([]*ast.Node)) func(*ast.Node) {
	return func(node *ast.Node) {
		checkStatements(node.AsCaseOrDefaultClause().Statements.Nodes)
	}
}

func eq(token1 equivalence.Token, token2 equivalence.Token) bool {
	return token1.Value == token2.Value
}

func isSimpleAssignment(node *ast.Node) bool {
	return node.Kind == ast.KindBinaryExpression &&
		node.AsBinaryExpression().OperatorToken.Kind == ast.KindEqualsToken
}

// extractIndex returns the key and true, or false for TS `undefined`.
func extractIndex(node *ast.Node) (string, bool) {
	if sonar.IsLiteral(node) {
		switch node.Kind {
		case ast.KindNumericLiteral:
			return jsnum.FromString(node.Text()).String(), true
		case ast.KindStringLiteral:
			return node.Text(), true
		}
		return "", false
	} else if sonar.IsIdentifier(node) {
		return node.Text(), true
	}
	return "", false
}

func mapOrSetKeyWriteUsage(node *ast.Node) *keyWriteCollectionUsage {
	// A call ending an optional chain is a ChainExpression in ESTree.
	if node.Kind == ast.KindCallExpression && !sonar.HasChainExpressionParent(node) &&
		node.Expression().Kind != ast.KindImportKeyword && sonar.IsMemberExpression(sonar.Callee(node)) &&
		// `(a?.b.set)(k, v)`: the ESTree callee is a ChainExpression, not a MemberExpression.
		!sonar.HasChainExpressionParent(sonar.Callee(node)) {
		propertyAccess := sonar.Callee(node)
		property := sonar.MemberProperty(propertyAccess)
		if sonar.IsIdentifier(property) {
			methodName := property.Text()
			arguments := node.Arguments()
			addMethod := methodName == "add" && len(arguments) == 1
			setMethod := methodName == "set" && len(arguments) == 2

			if addMethod || setMethod {
				key, ok := extractIndex(sonar.Unparen(arguments[0]))
				if ok && key != "" {
					return &keyWriteCollectionUsage{
						collectionNode: sonar.MemberObject(propertyAccess),
						indexOrKey:     key,
						node:           node,
					}
				}
			}
		}
	}
	return nil
}
