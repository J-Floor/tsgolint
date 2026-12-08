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
// Go translation of SonarJS rules/S3923/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S3923/javascript
//
// DIVERGENCES:
//   - The two ConditionalExpression branches are unparenthesised before the
//     comparison (ESTree has no parentheses), so `a ? (x) : x` is reported.
//   - The `else if` check compares the TS parent with IfStatement, which is the
//     ESTree parent too (an IfStatement in a `then` position also counts).
//   - One equivalence.TokenCache is created per file in Run; allDuplicated is
//     split in two (nodes for `if` and `?:`, node lists for `switch`).

package no_all_duplicated_branches

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
)

func buildRemoveOrEditConditionalStructureMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "removeOrEditConditionalStructure",
		Description: "Remove this conditional structure or edit its code blocks so that they're not all the same.",
	}
}

func buildReturnsTheSameValueMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "returnsTheSameValue",
		Description: "This conditional operation returns the same value whether the condition is \"true\" or \"false\".",
	}
}

var NoAllDuplicatedBranchesRule = rule.Rule{
	Name: "no-all-duplicated-branches",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		cache := equivalence.NewTokenCache(ctx.SourceFile)

		allDuplicated := func(branches []*ast.Node) bool {
			if len(branches) <= 1 {
				return false
			}
			for index := 1; index < len(branches); index++ {
				if !cache.AreEquivalent(branches[index], branches[index-1], nil) {
					return false
				}
			}
			return true
		}
		allDuplicatedLists := func(branches [][]*ast.Node) bool {
			if len(branches) <= 1 {
				return false
			}
			for index := 1; index < len(branches); index++ {
				if !cache.AreEquivalentLists(branches[index], branches[index-1], nil) {
					return false
				}
			}
			return true
		}

		return rule.RuleListeners{
			ast.KindIfStatement: func(ifStmt *ast.Node) {
				// don't visit `else if` statements
				if !(ifStmt.Parent != nil && sonar.IsIfStatement(ifStmt.Parent)) {
					branches, endsWithElse := equivalence.CollectIfBranches(ifStmt)
					if endsWithElse && allDuplicated(branches) {
						ctx.ReportNode(ifStmt, buildRemoveOrEditConditionalStructureMessage())
					}
				}
			},

			ast.KindSwitchStatement: func(switchStmt *ast.Node) {
				branches, endsWithDefault := equivalence.CollectSwitchBranches(switchStmt)
				if endsWithDefault && allDuplicatedLists(branches) {
					ctx.ReportNode(switchStmt, buildRemoveOrEditConditionalStructureMessage())
				}
			},

			ast.KindConditionalExpression: func(conditional *ast.Node) {
				expr := conditional.AsConditionalExpression()
				branches := []*ast.Node{sonar.Unparen(expr.WhenTrue), sonar.Unparen(expr.WhenFalse)}
				if allDuplicated(branches) {
					ctx.ReportNode(conditional, buildReturnsTheSameValueMessage())
				}
			},
		}
	},
}
