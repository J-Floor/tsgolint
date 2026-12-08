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
// Go translation of SonarJS rules/S1871/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1871/javascript
//
// DIVERGENCES:
//   - Message id: the single message keeps the TS messageId "sameConditionalBlock"; the
//     TS "sonarRuntime" id (settings: { sonarRuntime: true }) does not exist in Go, the
//     secondary location "Original" is always emitted as a labeled range.
//   - The TS `areEquivalent` / `getTokens` are the equivalence.TokenCache methods (one
//     cache per file, created in Run). `token.loc.start.line` is cache.Line(token.Start)
//     and `token.loc.end.line` is cache.Line(token.End-1).
//   - `branches` of allEquivalentWithoutDefault is either a list of nodes (if) or a list
//     of statement lists (switch); the Go function takes the count and an equivalence
//     callback over two indexes instead of a union type.
//   - `equivalentNode.loc.start.line` is sonar.GetLineAndColumn of the trimmed node start.
//   - The `if` parent test uses sonar.GetParent (parentheses skipped; an else-if is a
//     direct IfStatement child of its IfStatement in both trees).

package no_duplicated_branches

import (
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const message = "Merge this {{type}} with the identical one on line {{line}}, or update it if it should differ."

var NoDuplicatedBranchesRule = rule.Rule{
	Name: "no-duplicated-branches",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		cache := equivalence.NewTokenCache(ctx.SourceFile)

		reportIssue := func(node *ast.Node, equivalentNode *ast.Node, typ string) {
			equivalentRange := utils.TrimNodeTextRange(ctx.SourceFile, equivalentNode)
			line, _ := sonar.GetLineAndColumn(ctx.SourceFile, equivalentRange.Pos())
			sonar.Report(
				ctx,
				sonar.ReportDescriptor{
					Message: rule.RuleMessage{
						Id: "sameConditionalBlock",
						Description: sonar.ExpandMessage(message,
							sonar.MessageData{Key: "type", Value: typ},
							sonar.MessageData{Key: "line", Value: strconv.Itoa(line)}),
					},
					Node: node,
				},
				[]sonar.IssueLocation{sonar.ToSecondaryLocation(ctx.SourceFile, equivalentNode, "Original")},
			)
		}

		hasRequiredSize := func(nodes []*ast.Node) bool {
			if len(nodes) > 0 {
				var tokens []equivalence.Token
				for _, token := range cache.Tokens(nodes[0]) {
					if token.Value != "{" && token.Value != "}" {
						tokens = append(tokens, token)
					}
				}
				for _, token := range cache.Tokens(sonar.Last(nodes)) {
					if token.Value != "{" && token.Value != "}" {
						tokens = append(tokens, token)
					}
				}
				return len(tokens) > 0 && cache.Line(sonar.Last(tokens).End-1) > cache.Line(tokens[0].Start)
			}
			return false
		}

		compareIfBranches := func(a *ast.Node, b *ast.Node) bool {
			equivalent := cache.AreEquivalent(a, b, nil)
			if equivalent {
				reportIssue(a, b, "branch")
			}
			return equivalent
		}

		allEquivalentWithoutDefault := func(count int, endsWithDefault bool, equivalent func(index int) bool) bool {
			if endsWithDefault || count <= 1 {
				return false
			}
			for index := 0; index < count-1; index++ {
				if !equivalent(index) {
					return false
				}
			}
			return true
		}

		visitIfStatement := func(ifStmt *ast.Node) {
			if sonar.IsIfStatement(sonar.GetParent(ctx, ifStmt)) {
				return
			}
			branches, endsWithElse := equivalence.CollectIfBranches(ifStmt)

			// branches.slice(1).every((branch, index) => areEquivalent(branch, branches[index]))
			if allEquivalentWithoutDefault(len(branches), endsWithElse, func(index int) bool {
				return cache.AreEquivalent(branches[index+1], branches[index], nil)
			}) {
				for i, branch := range branches[1:] {
					reportIssue(branch, branches[i], "branch")
				}
				return
			}

			for i := 1; i < len(branches); i++ {
				if hasRequiredSize([]*ast.Node{branches[i]}) {
					for j := 0; j < i; j++ {
						if compareIfBranches(branches[i], branches[j]) {
							break
						}
					}
				}
			}
		}

		visitSwitchStatement := func(switchStmt *ast.Node) {
			cases := switchStmt.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes
			_, endsWithDefault := equivalence.CollectSwitchBranches(switchStmt)
			var nonEmptyCases []*ast.Node
			var casesWithoutBreak [][]*ast.Node
			for _, c := range cases {
				withoutBreak := equivalence.TakeWithoutBreak(expandSingleBlockStatement(consequent(c)))
				if len(withoutBreak) > 0 {
					nonEmptyCases = append(nonEmptyCases, c)
					casesWithoutBreak = append(casesWithoutBreak, withoutBreak)
				}
			}

			if allEquivalentWithoutDefault(len(casesWithoutBreak), endsWithDefault, func(index int) bool {
				return cache.AreEquivalentLists(casesWithoutBreak[index+1], casesWithoutBreak[index], nil)
			}) {
				for i, caseStmt := range nonEmptyCases[1:] {
					reportIssue(caseStmt, nonEmptyCases[i], "case")
				}
				return
			}

			for i := 1; i < len(cases); i++ {
				firstClauseWithoutBreak := equivalence.TakeWithoutBreak(
					expandSingleBlockStatement(consequent(cases[i])),
				)

				if hasRequiredSize(firstClauseWithoutBreak) {
					for j := 0; j < i; j++ {
						secondClauseWithoutBreak := equivalence.TakeWithoutBreak(
							expandSingleBlockStatement(consequent(cases[j])),
						)

						if cache.AreEquivalentLists(firstClauseWithoutBreak, secondClauseWithoutBreak, nil) {
							reportIssue(cases[i], cases[j], "case")
							break
						}
					}
				}
			}
		}

		return rule.RuleListeners{
			ast.KindIfStatement:     visitIfStatement,
			ast.KindSwitchStatement: visitSwitchStatement,
		}
	},
}

// consequent is ESTree `SwitchCase.consequent`.
func consequent(clause *ast.Node) []*ast.Node {
	return clause.AsCaseOrDefaultClause().Statements.Nodes
}

func expandSingleBlockStatement(nodes []*ast.Node) []*ast.Node {
	if len(nodes) == 1 {
		node := nodes[0]
		if node.Kind == ast.KindBlock {
			return node.AsBlock().Statements.Nodes
		}
	}
	return nodes
}
