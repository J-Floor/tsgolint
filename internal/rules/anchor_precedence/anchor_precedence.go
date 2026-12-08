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
// Go translation of SonarJS rules/S5850/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5850/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports a raw `message` string; the Go message carries the
//     rule-local id "message".
//   - `last(alternatives)` is sonar.Last (a nil pointer on an empty slice, which
//     cannot happen here: at least two alternatives are checked first).

package anchor_precedence

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

type position int

const (
	positionBeginning position = iota
	positionEnd
)

var AnchorPrecedenceRule = regex.CreateRegExpRule("anchor-precedence",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		return regex.RegExpVisitorHandlers{
			OnPatternEnter: func(pattern *regex.Pattern) {
				alternatives := pattern.Alternatives
				if len(alternatives) < 2 {
					return
				}
				// Complementary anchor pattern: exactly 2 alternatives where first starts with ^
				// and second ends with $. This is a valid "match at start OR end" idiom used for
				// trimming (e.g., /^\s+|\s+$/g) and should not be flagged.
				if len(alternatives) == 2 &&
					isAnchored(alternatives[0], positionBeginning) &&
					isAnchored(alternatives[1], positionEnd) {
					return
				}
				if (anchoredAt(alternatives, positionBeginning) || anchoredAt(alternatives, positionEnd)) &&
					notAnchoredElseWhere(alternatives) {
					context.ReportRegExpNode(regex.RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "message", Description: "Group parts of the regex together to make the intended operator precedence explicit."},
						RegexpNode: pattern,
					})
				}
			},
		}
	})

func anchoredAt(alternatives []*regex.Alternative, pos position) bool {
	itemIndex := len(alternatives) - 1
	if pos == positionBeginning {
		itemIndex = 0
	}
	firstOrLast := alternatives[itemIndex]
	return isAnchored(firstOrLast, pos)
}

func notAnchoredElseWhere(alternatives []*regex.Alternative) bool {
	if isAnchored(alternatives[0], positionEnd) ||
		isAnchored(sonar.Last(alternatives), positionBeginning) {
		return false
	}
	for _, alternative := range alternatives[1 : len(alternatives)-1] {
		if isAnchored(alternative, positionBeginning) || isAnchored(alternative, positionEnd) {
			return false
		}
	}
	return true
}

func isAnchored(alternative *regex.Alternative, pos position) bool {
	elements := alternative.Elements
	if len(elements) == 0 {
		return false
	}
	index := len(elements) - 1
	if pos == positionBeginning {
		index = 0
	}
	firstOrLast := elements[index]
	return isAnchor(firstOrLast)
}

func isAnchor(element regex.Node) bool {
	assertion, ok := element.(*regex.Assertion)
	return ok && (assertion.Kind == "start" || assertion.Kind == "end")
}
