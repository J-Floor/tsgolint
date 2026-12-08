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
// Go translation of SonarJS rules/helpers/conditions.ts (master @ 7d097df4).
//
// Ported symbols: collectIfBranches, collectSwitchBranches, takeWithoutBreak.
//
// DIVERGENCES:
//   - Results: the TS object results `{ branches, endsWithElse }` / `{ branches,
//     endsWithDefault }` are Go multiple return values.
//   - Branches are the typescript-go statement nodes. An `if` branch that is a block is
//     the Block node (ESTree BlockStatement); the `else` of an `if` is the nested
//     IfStatement only when it is an IfStatement, as in TS.
//   - A switch clause is a CaseClause or DefaultClause (ESTree SwitchCase); `clause.test`
//     being null is "the clause is a DefaultClause", and `clause.consequent` is the
//     clause's statement list.
//   - TakeWithoutBreak returns a sub-slice of its argument (the TS `slice` copies); do not
//     append to it. A statement is a break when its kind is BreakStatement (labelled or
//     not), as in TS.

package equivalence

import "github.com/microsoft/typescript-go/shim/ast"

// CollectIfBranches is `collectIfBranches(node)`: the statements of an `if - else if - else`
// chain, and whether the chain ends with an `else`.
func CollectIfBranches(node *ast.Node) (branches []*ast.Node, endsWithElse bool) {
	ifStatement := node.AsIfStatement()
	branches = []*ast.Node{ifStatement.ThenStatement}
	statement := ifStatement.ElseStatement

	for statement != nil {
		if statement.Kind == ast.KindIfStatement {
			nested := statement.AsIfStatement()
			branches = append(branches, nested.ThenStatement)
			statement = nested.ElseStatement
		} else {
			branches = append(branches, statement)
			endsWithElse = true
			break
		}
	}

	return branches, endsWithElse
}

// CollectSwitchBranches is `collectSwitchBranches(node)`: the statement list of every
// `case` and `default` clause (without its trailing `break`), skipping clauses without
// statements, except the last one.
func CollectSwitchBranches(node *ast.Node) (branches [][]*ast.Node, endsWithDefault bool) {
	branches = [][]*ast.Node{} // the TS returns [], not undefined
	cases := node.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes
	for index, clause := range cases {
		if clause.Kind == ast.KindDefaultClause {
			endsWithDefault = true
		}
		// if a branch has no implementation, it's fall-through and it should not be considered
		// the only exception is the last case
		consequent := clause.AsCaseOrDefaultClause().Statements.Nodes
		isLast := index == len(cases)-1
		if isLast || len(consequent) > 0 {
			branches = append(branches, TakeWithoutBreak(consequent))
		}
	}
	return branches, endsWithDefault
}

// TakeWithoutBreak is `takeWithoutBreak(nodes)`: excludes the break statement from the list.
func TakeWithoutBreak(nodes []*ast.Node) []*ast.Node {
	if len(nodes) > 0 && nodes[len(nodes)-1].Kind == ast.KindBreakStatement {
		return nodes[:len(nodes)-1]
	}
	return nodes
}
