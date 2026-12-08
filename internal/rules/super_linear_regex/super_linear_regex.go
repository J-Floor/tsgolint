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
// Go translation of SonarJS rules/S8786/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S8786/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex,
//     and analysed by the scslre port in internal/sonar/scslre.
//   - The TS rule reports a raw `message` string; the Go message carries the
//     rule-local id "message".
//   - The TS try/catch around `analyse` becomes `err != nil` -> skip. The
//     error is a TS throw (e.g. unknown `\p{...}` property, ambiguous
//     backreference) or scslre.ErrUnsupportedStrings (v-flag string sets such as
//     `\p{RGI_Emoji}`, which the Go scslre port does not analyse; TS would analyse them).
//   - `context.report({node: context.node})` reports the whole node holding the
//     regex (the literal, or the first argument of `new RegExp(...)` / `RegExp(...)`,
//     as rule-template.ts sets context.node), as ctx.ReportNode does.

package super_linear_regex

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre"
)

const message = `Simplify this regular expression to reduce its runtime, as it has super-linear performance due to backtracking.`

var SuperLinearRegexRule = regex.CreateRegExpRule("super-linear-regex",
	func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
		return regex.RegExpVisitorHandlers{
			OnRegExpLiteralEnter: func(node *regex.RegExpLiteral) {
				result, err := scslre.Analyse(node, scslre.Options{})
				if err != nil {
					return
				}
				reports := result.Reports
				hasExponential := false
				hasNonExponential := false
				for _, r := range reports {
					if r.Exponential {
						hasExponential = true
					} else {
						hasNonExponential = true
					}
				}
				if hasNonExponential && !hasExponential {
					context.ReportNode(context.Node, rule.RuleMessage{Id: "message", Description: message})
				}
			},
		}
	})
