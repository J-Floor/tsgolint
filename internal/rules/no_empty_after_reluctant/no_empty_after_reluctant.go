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
// Go translation of SonarJS rules/S6019/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6019/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports raw `message` strings; the Go messages carry the
//     rule-local ids "fixReluctantQuantifier" and "removeReluctance".
//   - `elements.at(-2)!` is `elements[len(elements)-2]` (len >= 2 is guaranteed by
//     the preceding length check).

package no_empty_after_reluctant

import (
	"fmt"
	"strconv"

	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var NoEmptyAfterReluctantRule = regex.CreateRegExpRule("no-empty-after-reluctant",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		return regex.RegExpVisitorHandlers{
			OnRegExpLiteralEnter: func(node *regex.RegExpLiteral) {
				for _, alternative := range node.Pattern.Alternatives {
					checkElements(alternative.Elements, context)
				}
			},
		}
	})

func report(quantifier *regex.Quantifier, context *regex.RegexRuleContext) {
	ending := "s"
	if quantifier.Min == 1 {
		ending = ""
	}
	message := fmt.Sprintf("Fix this reluctant quantifier that will only ever match %s repetition%s.",
		strconv.FormatFloat(quantifier.Min, 'f', -1, 64), ending)
	context.ReportRegExpNode(regex.RegexReportDescriptor{
		Message:    rule.RuleMessage{Id: "fixReluctantQuantifier", Description: message},
		RegexpNode: quantifier,
	})
}

func checkElements(elements []regex.Node, context *regex.RegexRuleContext) {
	if len(elements) == 0 {
		return
	}

	lastElement := sonar.Last(elements)
	if q, ok := lastElement.(*regex.Quantifier); ok && !q.Greedy {
		report(q, context)
		return
	}

	if len(elements) == 1 {
		return
	}

	lastButOneElement := elements[len(elements)-2]
	if q, ok := lastButOneElement.(*regex.Quantifier); ok && !q.Greedy {
		if a, ok := lastElement.(*regex.Assertion); ok && a.Kind == "end" {
			context.ReportRegExpNode(regex.RegexReportDescriptor{
				Message:    rule.RuleMessage{Id: "removeReluctance", Description: "Remove the '?' from this unnecessarily reluctant quantifier."},
				RegexpNode: q,
			})
		} else if lq, ok := lastElement.(*regex.Quantifier); ok && lq.Min == 0 {
			report(q, context)
		}
	}
}
