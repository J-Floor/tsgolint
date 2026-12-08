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
// Go translation of SonarJS rules/S4830/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4830/javascript
//
// DIVERGENCES:
//   - The TS rule uses a raw message; the Go rule uses the rule-local message id
//     "message".
//   - Secondary locations are labeled ranges (no sonar-runtime JSON encoding).
//     The TS secondary without a message (the argument object) gets an empty label.
//   - `import(x)` is an ESTree ImportExpression, not a CallExpression: skipped.
//   - tsgolint always provides type information, so getFullyQualifiedName always
//     takes its typed path (see CONTRACT.md).
//   - The reported node is the unparenthesised callee (ESTree callee ranges have no
//     parentheses).

package unverified_certificate

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const message = "Enable server certificate validation on this SSL/TLS connection."
const secondaryMessage = "Set \"rejectUnauthorized\" to \"true\"."

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{Id: "message", Description: message}
}

var UnverifiedCertificateRule = rule.Rule{
	Name: "unverified-certificate",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		checkSensitiveArgument := func(callExpression *ast.Node, sensitiveArgumentIndex int) {
			arguments := callExpression.Arguments()
			if len(arguments) < sensitiveArgumentIndex+1 {
				return
			}
			sensitiveArgument := arguments[sensitiveArgumentIndex]
			var secondaryLocations []sonar.IssueLocation
			argumentValue := sonar.GetValueOfExpression(ctx, sensitiveArgument, func(n *ast.Node) bool {
				return n.Kind == ast.KindObjectLiteralExpression
			}, false)
			if argumentValue == nil {
				return
			}
			if sonar.Unparen(sensitiveArgument) != argumentValue {
				secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocation(ctx.SourceFile, argumentValue, ""))
			}
			unsafeRejectUnauthorizedConfiguration := sonar.GetPropertyWithValue(ctx, argumentValue, "rejectUnauthorized", false)
			if unsafeRejectUnauthorizedConfiguration != nil {
				secondaryLocations = append(secondaryLocations,
					sonar.ToSecondaryLocation(ctx.SourceFile, unsafeRejectUnauthorizedConfiguration, secondaryMessage))
				sonar.Report(ctx, sonar.ReportDescriptor{
					Node:    sonar.Unparen(callExpression.Expression()),
					Message: buildMessage(),
				}, secondaryLocations)
			}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, _ := sonar.GetFullyQualifiedName(ctx, node)
				if fqn == "https.request" {
					checkSensitiveArgument(node, 0)
				}
				if fqn == "request.get" {
					checkSensitiveArgument(node, 0)
				}
				if fqn == "tls.connect" {
					checkSensitiveArgument(node, 2)
				}
			},
		}
	},
}
