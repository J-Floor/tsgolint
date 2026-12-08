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
// Go translation of SonarJS rules/S5547/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5547/javascript
//
// DIVERGENCES:
//   - The TS `algorithm?.value?.toString()` is computed only for a string literal
//     here. The other ESTree Literal kinds (numbers, BigInt, true/false, null, regex)
//     stringify to text that never starts with `bf`, `blowfish`, `des`, `rc2` or
//     `rc4` (digits, `true`, `false`, `/.../`), so they never report. Equivalent.
//   - `toLowerCase()` uses toLocaleLowerCase (strings.ToLower plus the JS full
//     mapping of U+0130), as hashing.go does. Only the prefix test matters, and no
//     weak name starts with `i`, so the result is the same.
//   - `startsWith` runs on the cooked Go string (UTF-8). The compared prefixes are
//     ASCII, so the result matches the UTF-16 JS check.
//   - `arguments[0]` of an empty call is undefined in ESTree. The Go code passes nil
//     to GetValueOfExpression, which returns nil, instead of indexing an empty slice.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression, so it is
//     skipped before the FQN check.
//   - No ChainExpression check: the TS selector is `CallExpression`, which also
//     matches a call that ends an optional chain (`crypto?.createCipheriv(...)`), so
//     the Go listener matches it too.
//   - `getValueOfExpression` may return a literal in another place of the file (the
//     unique write of an identifier argument). The report is on that literal, as in
//     the TS (`node: algorithm`).
//   - Message id "strongerCipher" is the TS messageId.

package no_weak_cipher

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildStrongerCipherMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "strongerCipher",
		Description: "Use a strong cipher algorithm.",
	}
}

// WEAK_CIPHERS in the TS rule. Read-only lookup table.
var weakCiphers = []string{"bf", "blowfish", "des", "rc2", "rc4"}

// toLocaleLowerCase is JS toLowerCase(): strings.ToLower plus the JS full mapping of
// U+0130 (to "i" followed by U+0307), which Go maps to a plain "i".
func toLocaleLowerCase(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "İ", "i̇"))
}

var NoWeakCipherRule = rule.Rule{
	Name: "no-weak-cipher",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				callExpression := node
				if callExpression.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, ok := sonar.GetFullyQualifiedName(ctx, callExpression)
				if !ok || fqn != "crypto.createCipheriv" {
					return
				}
				var firstArgument *ast.Node
				if args := callExpression.Arguments(); len(args) > 0 {
					firstArgument = args[0]
				}
				algorithm := sonar.GetValueOfExpression(ctx, firstArgument, sonar.IsLiteral, false)
				algorithmValue := ""
				if sonar.IsStringLiteral(algorithm) {
					algorithmValue = toLocaleLowerCase(algorithm.Text())
				}
				if algorithm != nil && algorithmValue != "" {
					for _, cipher := range weakCiphers {
						if strings.HasPrefix(algorithmValue, cipher) {
							ctx.ReportNode(algorithm, buildStrongerCipherMessage())
							return
						}
					}
				}
			},
		}
	},
}
