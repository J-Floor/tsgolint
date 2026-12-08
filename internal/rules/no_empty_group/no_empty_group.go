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
// Go translation of SonarJS rules/S6331/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6331/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex
//     (see its DIVERGENCES), not by the JS engine plus regexpp. Report locations
//     are UTF-16 offsets converted to byte ranges by regex.CreateRegExpRule.
//   - The TS rule reports a raw `message` string; the Go message has the
//     rule-local id "message".
//   - The TS handler is shared by onGroupEnter and onCapturingGroupEnter; Go
//     uses one function over regex.Alternation plus one closure per field.

package no_empty_group

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var NoEmptyGroupRule = regex.CreateRegExpRule("no-empty-group",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		checkEmptyGroup := func(group regex.Alternation) {
			alternatives := group.GetAlternatives()
			every := true
			for _, alt := range alternatives {
				if len(alt.Elements) != 0 {
					every = false
					break
				}
			}
			if every {
				context.ReportRegExpNode(regex.RegexReportDescriptor{
					Message:    rule.RuleMessage{Id: "message", Description: "Remove this empty group."},
					RegexpNode: group,
				})
			}
		}
		return regex.RegExpVisitorHandlers{
			OnGroupEnter:          func(n *regex.Group) { checkEmptyGroup(n) },
			OnCapturingGroupEnter: func(n *regex.CapturingGroup) { checkEmptyGroup(n) },
		}
	})
