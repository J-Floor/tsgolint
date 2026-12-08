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
// Go translation of SonarJS rules/S5842/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5842/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports a raw `message` string; the Go message carries the
//     rule-local id "message".
//   - The TS switch on node.type is a Go type switch over the regex AST types.

package empty_string_repetition

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var EmptyStringRepetitionRule = regex.CreateRegExpRule("empty-string-repetition",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		return regex.RegExpVisitorHandlers{
			OnQuantifierEnter: func(node *regex.Quantifier) {
				element := node.Element
				if matchEmptyString(element) {
					context.ReportRegExpNode(regex.RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "message", Description: "Rework this part of the regex to not match the empty string."},
						Node:       context.Node,
						RegexpNode: element,
					})
				}
			},
		}
	})

func matchEmptyString(node regex.Node) bool {
	switch n := node.(type) {
	case *regex.Alternative:
		for _, e := range n.Elements {
			if !matchEmptyString(e) {
				return false
			}
		}
		return true
	case *regex.Assertion:
		return true
	case *regex.CapturingGroup:
		return someEmpty(n.Alternatives)
	case *regex.Group:
		return someEmpty(n.Alternatives)
	case *regex.Pattern:
		return someEmpty(n.Alternatives)
	case *regex.Quantifier:
		return n.Min == 0
	default:
		return false
	}
}

func someEmpty(alternatives []*regex.Alternative) bool {
	for _, a := range alternatives {
		if matchEmptyString(a) {
			return true
		}
	}
	return false
}
