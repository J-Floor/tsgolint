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
// Go translation of SonarJS rules/S5443/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5443/javascript
//
// DIVERGENCES:
//   - `literal.raw` is the source text of the literal (quotes or slashes included)
//     taken from the trimmed node range, then `slice(1, -1)` as in TS, by UTF-16
//     code unit (`sonar.UTF16Length` / `sonar.UTF16IndexToByteOffset`), so an
//     unterminated literal ending in a non-ASCII character is sliced the same way.
//   - ESTree `object` is a MemberExpression only when it is not the outermost link
//     of an optional chain. `(process?.env).TMP` has a ChainExpression as `object`
//     in ESTree, so it is not reported, as in TS (`sonar.HasChainExpressionParent`).
//   - The TS `i` flag (non-Unicode mode) folds only ASCII letters. The patterns
//     are lowercased and the subject is lowercased with an ASCII-only fold, so a
//     non-ASCII character never matches an ASCII letter (Go's `(?i)` would also
//     fold U+017F and U+212A).
//   - The ESTree `Literal` listener is registered for every Literal kind (string,
//     numeric, bigint, regex, true, false, null). Only strings and regex literals
//     can match; the others are checked the same way as in TS.
//   - ESTree `TemplateLiteral` is not a `Literal`, so template literals are not
//     checked, as in TS.
//   - Parentheses are not part of the ESTree shape: the member object and the
//     member property are unparenthesised (`sonar.MemberObject`,
//     `sonar.MemberProperty`).
//   - The MemberExpression listener covers both `a.b` and `a[b]`. ESTree
//     `property.type === 'Identifier'` also holds for a computed identifier, so
//     `process.env[TMP]` is reported, as in TS. `process.env["TMP"]` (a Literal
//     property) is not.
//   - Message id is the TS `messageId` `safeDirectory`.

package publicly_writable_directories

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// The TS patterns are `new RegExp("^" + v, "i")`. Their text has no regex
// metacharacters, so a lowercase prefix check on the lowercased subject is
// equivalent.
var unixDirectories = []string{
	"/tmp/",
	"/var/tmp/",
	"/usr/tmp/",
	"/dev/shm/",
	"/dev/mqueue/",
	"/run/lock/",
	"/var/run/lock/",
	"/library/caches/",
	"/users/shared/",
	"/private/tmp/",
	"/private/var/tmp/",
}

// TS: new RegExp(String.raw`^[^\\]*(\\){1,2}(Windows(\\){1,2}Temp|Temp|TMP)(\\.*|$)`, 'i').
// Lowercased for the ASCII-only fold above. No lookaround or backreference is
// used, so RE2 matches the same strings.
var windowsDirectoriesPattern = regexp.MustCompile(`^[^\\]*(\\){1,2}(windows(\\){1,2}temp|temp|tmp)(\\.*|$)`)

func isSensitiveEnvVariable(name string) bool {
	switch name {
	case "TMPDIR", "TMP", "TEMPDIR", "TEMP":
		return true
	}
	return false
}

// asciiLower lowercases only the ASCII letters A-Z (JS `i` flag semantics).
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + ('a' - 'A')
		}
	}
	return string(b)
}

// jsSliceOneMinusOne is `s.slice(1, -1)` on a JS string: the slice is taken by
// UTF-16 code unit, then mapped back to byte offsets.
func jsSliceOneMinusOne(s string) string {
	n := sonar.UTF16Length(s)
	if n <= 1 {
		return ""
	}
	return s[sonar.UTF16IndexToByteOffset(s, 1):sonar.UTF16IndexToByteOffset(s, n-1)]
}

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "safeDirectory",
		Description: "Make sure publicly writable directories are used safely here.",
	}
}

var PubliclyWritableDirectoriesRule = rule.Rule{
	Name: "publicly-writable-directories",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		literal := func(node *ast.Node) {
			// Using literal.raw instead of literal.value as the latter escapes backslashes
			r := utils.TrimNodeTextRange(ctx.SourceFile, node)
			value := jsSliceOneMinusOne(ctx.SourceFile.Text()[r.Pos():r.End()])
			if value == "" {
				return
			}
			lower := asciiLower(value)
			matched := windowsDirectoriesPattern.MatchString(lower)
			for _, dir := range unixDirectories {
				if strings.HasPrefix(lower, dir) {
					matched = true
					break
				}
			}
			if matched {
				ctx.ReportNode(node, buildMessage())
			}
		}

		memberExpression := func(node *ast.Node) {
			object := sonar.MemberObject(node)
			property := sonar.MemberProperty(node)
			if !sonar.IsIdentifier(property) || !isSensitiveEnvVariable(property.Text()) || !sonar.IsMemberExpression(object) || sonar.HasChainExpressionParent(object) {
				return
			}
			if sonar.IsIdentifier(sonar.MemberProperty(object), "env") && sonar.IsIdentifier(sonar.MemberObject(object), "process") {
				ctx.ReportNode(node, buildMessage())
			}
		}

		return rule.RuleListeners{
			ast.KindStringLiteral:            literal,
			ast.KindNumericLiteral:           literal,
			ast.KindBigIntLiteral:            literal,
			ast.KindRegularExpressionLiteral: literal,
			ast.KindTrueKeyword:              literal,
			ast.KindFalseKeyword:             literal,
			ast.KindNullKeyword:              literal,
			ast.KindPropertyAccessExpression: memberExpression,
			ast.KindElementAccessExpression:  memberExpression,
		}
	},
}
