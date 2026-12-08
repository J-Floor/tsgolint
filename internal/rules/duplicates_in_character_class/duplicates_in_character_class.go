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
// Go translation of SonarJS rules/S5869/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5869/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports a raw `message` string; the Go message carries the
//     rule-local id "message".
//   - Secondary locations are emitted as tsgolint labeled ranges instead of the
//     JSON-encoded sonar-runtime message.
//   - The TS `Set<Node>` (insertion ordered) is a slice plus a set of node
//     pointers.

package duplicates_in_character_class

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var DuplicatesInCharacterClassRule = regex.CreateRegExpRule("duplicates-in-character-class",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		var flags *regex.Flags
		return regex.RegExpVisitorHandlers{
			OnRegExpLiteralEnter: func(node *regex.RegExpLiteral) {
				flags = node.Flags
			},
			OnCharacterClassEnter: func(node *regex.CharacterClass) {
				var duplicates []regex.Node
				seen := map[regex.Node]bool{}
				addDuplicate := func(n regex.Node) {
					if !seen[n] {
						seen[n] = true
						duplicates = append(duplicates, n)
					}
				}
				characterClass := regex.NewSimplifiedRegexCharacterClass(flags)
				for _, element := range node.Elements {
					intersections := regex.NewSimplifiedRegexCharacterClass(flags, element).FindIntersections(characterClass)
					if len(intersections) > 0 {
						for _, intersection := range intersections {
							addDuplicate(intersection)
						}
						addDuplicate(element)
					}
					characterClass.Add(element)
				}
				if len(duplicates) > 0 {
					primary, secondaries := duplicates[0], duplicates[1:]
					var secondaryLocations []sonar.IssueLocation
					for _, secondary := range secondaries {
						loc := regex.GetRegexpLocation(context.Node, secondary, context.RuleContext, [2]int{})
						if loc != nil {
							secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocationRange(*loc, "Additional duplicate"))
						}
					}
					context.ReportRegExpNode(regex.RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "message", Description: "Remove duplicates in this character class."},
						Node:       context.Node,
						RegexpNode: primary,
					}, secondaryLocations...)
				}
			},
		}
	})
