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
// Go translation of SonarJS rules/S6397/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6397/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports through messageId 'issue'; the Go message keeps the id "issue".
//   - TS FORBIDDEN_TYPES (EscapeCharacterSet, UnicodePropertyCharacterSet,
//     Character, CharacterSet) are regexpp's Character and CharacterSet node
//     types; the Go AST has one CharacterSet type for all three set kinds.
//   - TS `EXCEPTION_META_CHARACTERS.includes(raw)` is a String.prototype.includes
//     (substring test), kept as strings.Contains.

package single_char_in_character_classes

import (
	"strings"

	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

const exceptionMetaCharacters = "[{(.?+*$^\\\\"

var SingleCharInCharacterClassesRule = regex.CreateRegExpRule("single-char-in-character-classes",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		return regex.RegExpVisitorHandlers{
			OnCharacterClassEnter: func(node *regex.CharacterClass) {
				if hasSingleForbiddenCharacter(node.Elements) && !node.Negate {
					context.ReportRegExpNode(regex.RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "issue", Description: "Replace this character class by the character itself."},
						RegexpNode: node,
					})
				}
			},
		}
	})

func hasSingleForbiddenCharacter(elems []regex.Node) bool {
	if len(elems) != 1 {
		return false
	}
	switch elems[0].(type) {
	case *regex.Character, *regex.CharacterSet:
		return !strings.Contains(exceptionMetaCharacters, elems[0].NodeRaw())
	}
	return false
}
