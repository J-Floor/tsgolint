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
// Go translation of SonarJS rules/S6323/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6323/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex
//     (see its DIVERGENCES), not by the JS engine plus regexpp. Report locations
//     are UTF-16 offsets converted to byte ranges by regex.CreateRegExpRule.
//   - The TS rule reports a raw `message` string; the Go message has the
//     rule-local id "message".
//   - The TS handler is shared by onPatternEnter, onGroupEnter and
//     onCapturingGroupEnter; Go uses one function over regex.Alternation plus
//     one closure per field.
//   - TS `group.parent.type !== 'Quantifier'` is `group.NodeParent().Type()`;
//     the parent of a Group or CapturingGroup is never nil.

package no_empty_alternatives

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var NoEmptyAlternativesRule = regex.CreateRegExpRule("no-empty-alternatives",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		checkAlternation := func(alternation regex.Alternation) {
			alts := alternation.GetAlternatives()
			if len(alts) <= 1 {
				return
			}
			for i := 0; i < len(alts); i++ {
				alt := alts[i]
				if len(alt.Elements) == 0 && !isLastEmptyInGroup(alt) {
					offset := [2]int{0, 1} // we want to raise the issue on the |
					if i == len(alts)-1 {
						offset = [2]int{-1, 0}
					}
					context.ReportRegExpNode(regex.RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "message", Description: "Remove this empty alternative."},
						RegexpNode: alt,
						Offset:     offset,
					})
				}
			}
		}
		return regex.RegExpVisitorHandlers{
			OnPatternEnter:        func(n *regex.Pattern) { checkAlternation(n) },
			OnGroupEnter:          func(n *regex.Group) { checkAlternation(n) },
			OnCapturingGroupEnter: func(n *regex.CapturingGroup) { checkAlternation(n) },
		}
	})

func isLastEmptyInGroup(alt *regex.Alternative) bool {
	switch group := alt.Parent.(type) {
	case *regex.Group:
		return sonar.Last(group.Alternatives) == alt && group.Parent.Type() != "Quantifier"
	case *regex.CapturingGroup:
		return sonar.Last(group.Alternatives) == alt && group.Parent.Type() != "Quantifier"
	}
	return false
}
