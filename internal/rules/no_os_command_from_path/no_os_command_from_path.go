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
// Go translation of SonarJS rules/S4036/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4036/javascript
//
// DIVERGENCES:
//   - The TS `CallExpression` listener is the Go listener on ast.KindCallExpression. An
//     `import(...)` call is an ESTree ImportExpression, not a CallExpression, so it is skipped
//     (the callee is ast.KindImportKeyword).
//   - `node.arguments` is read through Arguments(). The first argument is unparenthesised
//     (ESTree has no parentheses): getValueOfExpression unparenthesises its input, and the
//     reported node is sonar.Unparen(pathArg), so the range is the ESTree range without the
//     parentheses of `exec(('x'))`.
//   - getFullyQualifiedName returns (string, bool): `fqn === "child_process.<m>"` is false when
//     ok is false (TS null).
//   - The TS `messageId: 'issue'` is kept as the message id "issue".
//   - SENSITIVE_METHODS and REQUIRED_PATH_PREFIXES are read-only package-level lookup tables.
//   - `value.startsWith(prefix)` on a JS string is a UTF-16 code unit comparison. Every prefix is
//     ASCII, so strings.HasPrefix on the UTF-8 cooked value gives the same answer.
//   - An argument that is not an ESTree Literal string (a template literal, a regex, a spread,
//     an identifier without a unique string write) is not reported, as in TS.
//   - The optional-chain form `cp?.exec(...)` is still an ESTree CallExpression (the call is
//     the link inside the ChainExpression), so the Go listener also reports it; no
//     HasChainExpressionParent test is needed.

package no_os_command_from_path

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var sensitiveMethods = []string{"exec", "execSync", "spawn", "spawnSync", "execFile", "execFileSync"}
var requiredPathPrefixes = []string{"./", ".\\", "..", "..\\", "/", "\\", "C:\\"}

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "issue",
		Description: `Make sure the "PATH" variable only contains fixed, unwriteable directories.`,
	}
}

func findSensitiveArgument(ctx rule.RuleContext, functionArgs []*ast.Node) *ast.Node {
	if len(functionArgs) == 0 {
		return nil
	}
	pathArg := sonar.Unparen(functionArgs[0]) // we know this for the SENSITIVE_METHODS
	literalInExpression := sonar.GetValueOfExpression(ctx, pathArg, sonar.IsLiteral, false)
	var stringLiteral *ast.Node
	if literalInExpression != nil && sonar.IsStringLiteral(literalInExpression) {
		stringLiteral = literalInExpression
	} else {
		return nil
	}
	value := stringLiteral.Text()
	startsWithRequiredPrefix := slices.ContainsFunc(requiredPathPrefixes, func(prefix string) bool {
		return strings.HasPrefix(value, prefix)
	})
	if startsWithRequiredPrefix {
		return nil
	}
	return pathArg
}

var NoOsCommandFromPathRule = rule.Rule{
	Name: "no-os-command-from-path",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				// `import(...)` is an ESTree ImportExpression, not a CallExpression.
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
				if !ok {
					return
				}
				if slices.ContainsFunc(sensitiveMethods, func(method string) bool {
					return fqn == "child_process."+method
				}) {
					sensitiveArg := findSensitiveArgument(ctx, node.Arguments())
					if sensitiveArg != nil {
						ctx.ReportNode(sensitiveArg, buildMessage())
					}
				}
			},
		}
	},
}
