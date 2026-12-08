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
// Go translation of SonarJS rules/S6035/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6035/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports a raw `message` string; the Go message carries the
//     rule-local id "message".
//   - The TS handler shared by four node types is one function over
//     regex.Alternation plus one closure per handler field.

package single_character_alternation

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var SingleCharacterAlternationRule = regex.CreateRegExpRule("single-character-alternation",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		checkAlternation := func(alternation regex.Alternation) {
			alternatives := alternation.GetAlternatives()
			if len(alternatives) <= 1 {
				return
			}
			every := true
			for _, alt := range alternatives {
				if len(alt.Elements) != 1 {
					every = false
					break
				}
				if _, ok := alt.Elements[0].(*regex.Character); !ok {
					every = false
					break
				}
			}
			if every {
				context.ReportRegExpNode(regex.RegexReportDescriptor{
					Message:    rule.RuleMessage{Id: "message", Description: "Replace this alternation with a character class."},
					RegexpNode: alternation,
				})
			}
		}
		return regex.RegExpVisitorHandlers{
			OnPatternEnter:        func(n *regex.Pattern) { checkAlternation(n) },
			OnGroupEnter:          func(n *regex.Group) { checkAlternation(n) },
			OnCapturingGroupEnter: func(n *regex.CapturingGroup) { checkAlternation(n) },
			OnAssertionEnter: func(n *regex.Assertion) {
				if n.Kind == "lookahead" || n.Kind == "lookbehind" {
					checkAlternation(n)
				}
			},
		}
	})
