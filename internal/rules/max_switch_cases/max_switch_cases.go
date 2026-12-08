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
// Go translation of SonarJS rules/S1479/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1479/javascript
//
// DIVERGENCES:
//   - Options: config.ts declares one integer `maximum` (default 30) and meta.ts
//     an array schema of at most one item. tsgolint passes a single value, so
//     UnmarshalJSON accepts an integer, `[ integer ]`, an empty array, or null.
//     A missing value (null, empty array) gives the default 30, as TS does with
//     `options[0] ?? DEFAULT`. A JSON `0` is kept as 0.
//   - The `switch` keyword: an ESTree SwitchStatement always starts with the
//     `switch` token, which starts the trimmed node range; the report range is
//     those six characters (ESLint `getFirstToken(switchStatement).loc`).
//   - SwitchStatement.cases is CaseBlock.clauses. A TS DefaultClause is an ESTree
//     SwitchCase with `test === null`; it is excluded from the count as in TS.
//   - "Non-empty" is `consequent.length > 0` in ESTree, i.e. the clause has at
//     least one statement in TS (`Statements`).

package max_switch_cases

import (
	"encoding/json"
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const defaultMaxSwitchCases = 30

// MaxSwitchCasesOptions mirrors config.ts: one integer `maximum` (default 30).
type MaxSwitchCasesOptions struct {
	Maximum int `json:"maximum"`
}

// UnmarshalJSON accepts an integer, `[ integer ]`, `[]`, `{ "maximum": n }` and null.
// A missing value gives the default.
func (o *MaxSwitchCasesOptions) UnmarshalJSON(value []byte) error {
	o.Maximum = defaultMaxSwitchCases
	var list []json.RawMessage
	if err := json.Unmarshal(value, &list); err == nil {
		if len(list) == 0 {
			return nil
		}
		value = list[0]
	}
	var n *int
	if err := json.Unmarshal(value, &n); err == nil {
		if n != nil {
			o.Maximum = *n
		}
		return nil
	}
	type plain MaxSwitchCasesOptions
	var p plain
	if err := json.Unmarshal(value, &p); err != nil {
		return err
	}
	*o = MaxSwitchCasesOptions(p)
	return nil
}

func buildReduceNumberOfNonEmptySwitchCasesMessage(numSwitchCases int, maxSwitchCases int) rule.RuleMessage {
	return rule.RuleMessage{
		Id: "reduceNumberOfNonEmptySwitchCases",
		Description: sonar.ExpandMessage(
			"Reduce the number of non-empty switch cases from {{numSwitchCases}} to at most {{maxSwitchCases}}.",
			sonar.MessageData{Key: "numSwitchCases", Value: strconv.Itoa(numSwitchCases)},
			sonar.MessageData{Key: "maxSwitchCases", Value: strconv.Itoa(maxSwitchCases)},
		),
	}
}

var MaxSwitchCasesRule = rule.Rule{
	Name: "max-switch-cases",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		maxSwitchCases := utils.UnmarshalOptions[MaxSwitchCasesOptions](options, "max-switch-cases").Maximum

		visitSwitchStatement := func(switchStatement *ast.Node) {
			// !switchCase.test is a DefaultClause; a non-empty consequent has statements.
			nonEmptyCases := 0
			for _, switchCase := range switchStatement.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes {
				if switchCase.Kind == ast.KindCaseClause && len(switchCase.AsCaseOrDefaultClause().Statements.Nodes) > 0 {
					nonEmptyCases++
				}
			}
			if nonEmptyCases > maxSwitchCases {
				// A SwitchStatement starts with its `switch` keyword (getFirstToken).
				start := utils.TrimNodeTextRange(ctx.SourceFile, switchStatement).Pos()
				ctx.ReportRange(
					core.NewTextRange(start, start+len("switch")),
					buildReduceNumberOfNonEmptySwitchCasesMessage(nonEmptyCases, maxSwitchCases),
				)
			}
		}

		return rule.RuleListeners{
			ast.KindSwitchStatement: visitSwitchStatement,
		}
	},
}
