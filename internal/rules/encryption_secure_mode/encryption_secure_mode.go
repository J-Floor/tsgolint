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
// Go translation of SonarJS rules/S5542/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5542/javascript
//
// DIVERGENCES:
//   - The TS patterns are JS RegExp objects built per create(). They are read-only
//     lookup data, so they are compiled once as package-level values.
//   - JS `/CBC/i` and `new RegExp("^alias$", "i")` (no `u` flag) fold only ASCII
//     letters against ASCII letters: a non-ASCII character never matches an ASCII
//     letter, so U+017F (long s) and U+212A (Kelvin sign) do not match `s` / `k`.
//     RE2 `(?i)` would fold both. The patterns are therefore rewritten with an
//     explicit `[xX]` class per ASCII letter (see asciiCaseInsensitive), with no
//     `(?i)` flag. The other characters are escaped with regexp.QuoteMeta.
//   - `RegExp.prototype.test` is an unanchored search, as regexp.MatchString is.
//     `$` without the `m` flag matches only at the end of the input in both JS and RE2.
//   - ESTree `Literal` is sonar.IsLiteral; `typeof value !== 'string'` is
//     sonar.IsStringLiteral (a NoSubstitutionTemplateLiteral is a TemplateLiteral in
//     ESTree, so it is not a Literal and is skipped, as in the TS).
//   - The reported node is the ESTree argument, which excludes parentheses, so it
//     is reported as sonar.Unparen(argument).
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression, so it is
//     skipped explicitly.
//   - The TS rule has no optional-chain check: `crypto?.createCipheriv(...)` is a
//     CallExpression in both ASTs and is checked the same way.
//   - The TS rule does not use type information, so the untyped and typed TS test
//     runs give the same results; only the typed run is ported.
//   - Message id "useSecureMode" is the TS messageId.

package encryption_secure_mode

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useSecureMode",
		Description: "Use a secure mode and padding scheme.",
	}
}

var aliases = []string{
	"AES128",
	"AES192",
	"AES256",
	"BF",
	"blowfish",
	"CAMELLIA128",
	"CAMELLIA192",
	"CAMELLIA256",
	"CAST",
	"DES",
	"DES-EDE",
	"DES-EDE3",
	"DES3",
	"DESX",
	"RC2",
	"RC2-40",
	"RC2-64",
	"RC2-128",
	"SEED",
}

// asciiCaseInsensitive rewrites a literal so that it matches case-insensitively
// for ASCII letters only, as JS `/i` without `u` does. Each ASCII letter becomes
// a two-character class such as `[cC]`; other characters are escaped.
func asciiCaseInsensitive(literal string) string {
	var b strings.Builder
	for _, c := range literal {
		switch {
		case c >= 'a' && c <= 'z':
			b.WriteString("[" + string(c-'a'+'A') + string(c) + "]")
		case c >= 'A' && c <= 'Z':
			b.WriteString("[" + string(c) + string(c-'A'+'a') + "]")
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return b.String()
}

// patterns is `[/CBC/i, /ECB/i]` followed by `^alias$` with the `i` flag for each alias.
var patterns = buildPatterns()

func buildPatterns() []*regexp.Regexp {
	result := []*regexp.Regexp{
		regexp.MustCompile(asciiCaseInsensitive("CBC")),
		regexp.MustCompile(asciiCaseInsensitive("ECB")),
	}
	for _, alias := range aliases {
		result = append(result, regexp.MustCompile("^"+asciiCaseInsensitive(alias)+"$"))
	}
	return result
}

var EncryptionSecureModeRule = rule.Rule{
	Name: "encryption-secure-mode",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				// `import(...)` is an ESTree ImportExpression, not a CallExpression.
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
				if !ok || fqn != "crypto.createCipheriv" {
					return
				}
				args := node.Arguments()
				var sensitiveArgument *ast.Node
				if len(args) > 0 {
					sensitiveArgument = args[0]
				}
				sensitiveArgumentValue := sonar.GetValueOfExpression(ctx, sensitiveArgument, sonar.IsLiteral, false)
				if sensitiveArgumentValue == nil {
					return
				}
				if !sonar.IsStringLiteral(sensitiveArgumentValue) {
					return
				}
				value := sensitiveArgumentValue.Text()
				for _, pattern := range patterns {
					if pattern.MatchString(value) {
						ctx.ReportNode(sonar.Unparen(sensitiveArgument), buildMessage())
						return
					}
				}
			},
		}
	},
}
