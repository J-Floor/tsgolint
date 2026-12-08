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
// Go translation of SonarJS rules/S7639/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S7639/javascript
//
// DIVERGENCES:
//   - The per-file state (isBlockchainModuleImported, hardcodedVariables) is created
//     in Run instead of being reset by a Program listener.
//   - ESTree Literal with a string value is KindStringLiteral; a TemplateLiteral
//     without expressions is KindNoSubstitutionTemplateLiteral.
//   - Operands read from the AST (callee, first argument, initializer) are
//     unparenthesised, as ESTree has no parentheses. The reported node is the
//     unparenthesised expression (or the stored initializer).
//   - import(...) is an ESTree ImportExpression, not a CallExpression, and is skipped.
//   - The single message has id "reviewBlockchainSeedPhrase" (the TS messageId).

package review_blockchain_mnemonic

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var blockchainModules = []string{"ethers", "viem/accounts", "tronweb"}
var mnemonicFunctions = []string{"fromPhrase", "mnemonicToAccount", "fromMnemonic"}

func buildReviewBlockchainSeedPhraseMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "reviewBlockchainSeedPhrase",
		Description: "Revoke and change this seed phrase, as it is compromised.",
	}
}

var ReviewBlockchainMnemonicRule = rule.Rule{
	Name: "review-blockchain-mnemonic",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		isBlockchainModuleImported := false
		hardcodedVariables := map[string]*ast.Node{}

		isHardcodedString := func(expr *ast.Node) bool {
			switch expr.Kind {
			case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
				return true
			case ast.KindIdentifier:
				_, ok := hardcodedVariables[expr.Text()]
				return ok
			}
			return false
		}

		getReportNode := func(expr *ast.Node) *ast.Node {
			// If it's an identifier that references a hardcoded string, report the original declaration
			if expr.Kind == ast.KindIdentifier {
				if nodeName, ok := hardcodedVariables[expr.Text()]; ok && nodeName != nil {
					return nodeName
				}
			}
			return expr
		}

		isMnemonicFunction := func(callee *ast.Node) bool {
			return slices.ContainsFunc(mnemonicFunctions, func(fn string) bool {
				return sonar.IsMemberWithProperty(callee, fn) || sonar.IsIdentifier(callee, fn)
			})
		}

		return rule.RuleListeners{
			ast.KindImportDeclaration: func(node *ast.Node) {
				source := node.AsImportDeclaration().ModuleSpecifier
				if source != nil && source.Kind == ast.KindStringLiteral && slices.Contains(blockchainModules, source.Text()) {
					isBlockchainModuleImported = true
				}
			},

			ast.KindVariableDeclaration: func(node *ast.Node) {
				name := node.Name()
				init := sonar.Init(node)
				if isBlockchainModuleImported &&
					name != nil && name.Kind == ast.KindIdentifier &&
					init != nil &&
					(init.Kind == ast.KindStringLiteral || init.Kind == ast.KindNoSubstitutionTemplateLiteral) {
					hardcodedVariables[name.Text()] = init
				}
			},

			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				if sonar.IsRequireModule(node, blockchainModules...) {
					isBlockchainModuleImported = true
					return
				}

				arguments := node.Arguments()
				if isBlockchainModuleImported &&
					isMnemonicFunction(sonar.Callee(node)) &&
					len(arguments) > 0 {
					first := sonar.Unparen(arguments[0])
					if first.Kind != ast.KindSpreadElement && isHardcodedString(first) {
						ctx.ReportNode(getReportNode(first), buildReviewBlockchainSeedPhraseMessage())
					}
				}
			},
		}
	},
}
