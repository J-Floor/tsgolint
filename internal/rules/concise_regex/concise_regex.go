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
// Go translation of SonarJS rules/S6353/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6353/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     not by the JS engine plus regexpp. Report locations are UTF-16 offsets
//     inside the regex converted to UTF-8 byte ranges by the rule template.
//   - The TS rule reports a raw `message` string; the Go message carries the
//     rule-local id "message".
//   - The backreference pattern /\{(\d+),\1\}\??$/ is not supported by Go's RE2
//     engine; it is matched with /\{(\d+),(\d+)\}\??$/ plus a comparison of the
//     two captured groups. The other patterns are unchanged.
//   - `${node.min}` uses jsnum.Number.String (ECMAScript Number::toString), so
//     1e21 prints as `1e+21` and an overflowed bound as `Infinity`, as in JS.
//   - TS keeps `flags` in a closure variable set by onRegExpLiteralEnter; so does Go.

package concise_regex

import (
	"github.com/microsoft/typescript-go/shim/jsnum"
	"regexp"

	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

var (
	reZeroOne    = regexp.MustCompile(`\{0,1\}\??$`)
	reZeroZero   = regexp.MustCompile(`\{0,0\}\??$`)
	reZero       = regexp.MustCompile(`\{0\}\??$`)
	reOneOne     = regexp.MustCompile(`\{1,1\}\??$`)
	reOne        = regexp.MustCompile(`\{1\}\??$`)
	reZeroOpen   = regexp.MustCompile(`\{0,\}\??$`)
	reOneOpen    = regexp.MustCompile(`\{1,\}\??$`)
	reSameBounds = regexp.MustCompile(`\{(\d+),(\d+)\}\??$`)
)

var ConciseRegexRule = regex.CreateRegExpRule("concise-regex",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		var flags *regex.Flags
		return regex.RegExpVisitorHandlers{
			OnRegExpLiteralEnter: func(node *regex.RegExpLiteral) {
				flags = node.Flags
			},
			OnCharacterClassEnter: func(node *regex.CharacterClass) {
				checkBulkyAnyCharacterClass(node, flags, context)
				checkBulkyNumericCharacterClass(node, context)
				checkBulkyAlphaNumericCharacterClass(node, context)
			},
			OnQuantifierEnter: func(node *regex.Quantifier) {
				checkBulkyQuantifier(node, context)
			},
		}
	})

func report(context *regex.RegexRuleContext, node regex.Node, message string) {
	context.ReportRegExpNode(regex.RegexReportDescriptor{
		Message:    rule.RuleMessage{Id: "message", Description: message},
		RegexpNode: node,
	})
}

func checkBulkyAnyCharacterClass(node *regex.CharacterClass, flags *regex.Flags, context *regex.RegexRuleContext) {
	if node.Negate || len(node.Elements) != 2 {
		return
	}
	hasLowerEscapeW := false
	hasUpperEscapeW := false
	hasLowerEscapeD := false
	hasUpperEscapeD := false
	hasLowerEscapeS := false
	hasUpperEscapeS := false
	for _, element := range node.Elements {
		cs, ok := element.(*regex.CharacterSet)
		if !ok {
			continue
		}
		hasLowerEscapeW = hasLowerEscapeW || (cs.Kind == "word" && !cs.Negate)
		hasUpperEscapeW = hasUpperEscapeW || (cs.Kind == "word" && cs.Negate)
		hasLowerEscapeD = hasLowerEscapeD || (cs.Kind == "digit" && !cs.Negate)
		hasUpperEscapeD = hasUpperEscapeD || (cs.Kind == "digit" && cs.Negate)
		hasLowerEscapeS = hasLowerEscapeS || (cs.Kind == "space" && !cs.Negate)
		hasUpperEscapeS = hasUpperEscapeS || (cs.Kind == "space" && cs.Negate)
	}
	isBulkyAnyCharacterClass := (hasLowerEscapeW && hasUpperEscapeW) ||
		(hasLowerEscapeD && hasUpperEscapeD) ||
		(hasLowerEscapeS && hasUpperEscapeS && flags != nil && flags.DotAll)
	if isBulkyAnyCharacterClass {
		report(context, node, "Use concise character class syntax '.' instead of '"+node.Raw+"'.")
	}
}

func isRange(element regex.Node, raw string) bool {
	r, ok := element.(*regex.CharacterClassRange)
	return ok && r.Raw == raw
}

func checkBulkyNumericCharacterClass(node *regex.CharacterClass, context *regex.RegexRuleContext) {
	if len(node.Elements) == 1 {
		element := node.Elements[0]
		hasDigit := isRange(element, "0-9")
		if hasDigit {
			expected := `\d`
			if node.Negate {
				expected = `\D`
			}
			actual := node.Raw
			report(context, node, "Use concise character class syntax '"+expected+"' instead of '"+actual+"'.")
		}
	}
}

func checkBulkyAlphaNumericCharacterClass(node *regex.CharacterClass, context *regex.RegexRuleContext) {
	if len(node.Elements) == 4 {
		hasDigit, hasLowerCase, hasUpperCase, hasUnderscore := false, false, false, false
		for _, element := range node.Elements {
			hasDigit = hasDigit || isRange(element, "0-9")
			hasLowerCase = hasLowerCase || isRange(element, "a-z")
			hasUpperCase = hasUpperCase || isRange(element, "A-Z")
			if c, ok := element.(*regex.Character); ok {
				hasUnderscore = hasUnderscore || c.Raw == "_"
			}
		}
		if hasDigit && hasLowerCase && hasUpperCase && hasUnderscore {
			expected := `\w`
			if node.Negate {
				expected = `\W`
			}
			actual := node.Raw
			report(context, node, "Use concise character class syntax '"+expected+"' instead of '"+actual+"'.")
		}
	}
}

func checkBulkyQuantifier(node *regex.Quantifier, context *regex.RegexRuleContext) {
	raw := node.Raw
	message := ""
	var concise, verbose string
	hasBulky := false

	if reZeroOne.MatchString(raw) {
		concise, verbose, hasBulky = "?", "{0,1}", true
	} else if reZeroZero.MatchString(raw) {
		message = "Remove redundant " + node.Element.NodeRaw() + "{0,0}."
	} else if reZero.MatchString(raw) {
		message = "Remove redundant " + node.Element.NodeRaw() + "{0}."
	} else if reOneOne.MatchString(raw) {
		message = "Remove redundant quantifier {1,1}."
	} else if reOne.MatchString(raw) {
		message = "Remove redundant quantifier {1}."
	} else if reZeroOpen.MatchString(raw) {
		concise, verbose, hasBulky = "*", "{0,}", true
	} else if reOneOpen.MatchString(raw) {
		concise, verbose, hasBulky = "+", "{1,}", true
	} else if m := reSameBounds.FindStringSubmatch(raw); m != nil && m[1] == m[2] {
		min := jsnum.Number(node.Min).String()
		concise, verbose, hasBulky = "{"+min+"}", "{"+min+","+min+"}", true
	}

	if hasBulky {
		message = "Use concise quantifier syntax '" + concise + "' instead of '" + verbose + "'."
	}

	if message != "" {
		report(context, node, message)
	}
}
