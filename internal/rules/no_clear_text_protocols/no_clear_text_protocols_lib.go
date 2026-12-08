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
// Go translation of SonarJS rules/S5332/rule.lib.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5332/javascript
//
// DIVERGENCES:
//   - ESTree `Literal` with a string value is KindStringLiteral (this includes import
//     sources, property keys, JSX attribute strings and literal types, as in ESTree). A
//     NoSubstitutionTemplateLiteral is a TemplateLiteral and is not visited.
//   - `CallExpression` is KindCallExpression minus `import(...)` (an ESTree
//     ImportExpression). `ImportDeclaration` is KindImportDeclaration; `import x =
//     require('telnet-client')` is a TSImportEqualsDeclaration and is not reported, as in TS.
//   - ESTree nodes are unparenthesised before they are compared or reported (callee,
//     arguments, property values). `secure.value.raw` is the source text of the value
//     node; a callee that is a parenthesised optional chain (an ESTree ChainExpression) is
//     not a MemberExpression or an Identifier, so the `connect` and `require` checks do
//     not apply to it.
//   - `getParent(context, node)` of a Literal is sonar.GetParent (parentheses skipped); a
//     `+=` is an AssignmentExpression, not a BinaryExpression, as in ESTree.
//   - The Literal value is the cooked text of the string (node.Text()). The JS regexes of the
//     exclusions are handled in cleartext_protocol_exclusions.go.
//   - String values cannot hold lone surrogates in Go; JS strings can.
//   - The TS `getMessageAndData` becomes insecureProtocolMessage (message id
//     `insecureProtocol`).

package no_clear_text_protocols

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/aws"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Message recommendations stay local; Commons supplies the recognized protocols and exclusions.
// Read-only after initialisation.
var cleartextProtocolAlternatives = map[string]string{
	"http":   "https",
	"ftp":    "sftp, scp or ftps",
	"ws":     "wss",
	"telnet": "ssh",
	"gopher": "https",
	"tftp":   "sftp",
	"smtp":   "smtps",
	"ldap":   "ldaps",
	"imap":   "imaps",
	"pop3":   "pop3s",
	"amqp":   "amqps",
	"mqtt":   "mqtts",
	"sip":    "sips",
	"rtmp":   "rtmps",
	"irc":    "ircs",
	"nntp":   "nntps",
	"stomp":  "stomps",
}

// insecureProtocolMessage is getMessageAndData(protocol).
func insecureProtocolMessage(protocol string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "insecureProtocol",
		Description: "Using " + protocol + " protocol is insecure. Use " + cleartextProtocolAlternatives[protocol] + " instead.",
	}
}

func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

func isNewExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindNewExpression
}

// rawOf is the ESTree `Literal.raw`: the source text of the node.
func rawOf(ctx rule.RuleContext, node *ast.Node) string {
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

// isLiteralWithRaw is `node.type === 'Literal' && node.raw === raw`.
func isLiteralWithRaw(ctx rule.RuleContext, node *ast.Node, raw string) bool {
	return sonar.IsLiteral(node) && rawOf(ctx, node) == raw
}

// getPropertyOrNil is getProperty(...) where TS null and undefined are both falsy.
func getPropertyOrNil(ctx rule.RuleContext, expr *ast.Node, key string) *ast.Node {
	property, _ := sonar.GetProperty(ctx, expr, key)
	return property
}

// firstArgument is `callExpression.arguments.length > 0 ? callExpression.arguments[0] : null`
// (unparenthesised).
func firstArgument(callExpression *ast.Node) *ast.Node {
	args := callExpression.Arguments()
	if len(args) == 0 {
		return nil
	}
	return sonar.Unparen(args[0])
}

var noClearTextProtocolsLibRule = rule.Rule{
	Name: "no-clear-text-protocols",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		var usesSesCommunication func(sesProperty *ast.Node) bool

		checkNodemailer := func(callExpression *ast.Node) {
			firstArg := firstArgument(callExpression)
			if firstArg == nil {
				return
			}

			firstArgValue := sonar.GetValueOfExpression(ctx, firstArg, isObjectExpression, false)

			ses := getPropertyOrNil(ctx, firstArgValue, "SES")
			if ses != nil && usesSesCommunication(ses) {
				return
			}

			secure := getPropertyOrNil(ctx, firstArgValue, "secure")
			if secure != nil && !isLiteralWithRaw(ctx, sonar.PropertyValue(secure), "false") {
				return
			}

			requireTls := getPropertyOrNil(ctx, firstArgValue, "requireTLS")
			if requireTls != nil && !isLiteralWithRaw(ctx, sonar.PropertyValue(requireTls), "false") {
				return
			}

			port := getPropertyOrNil(ctx, firstArgValue, "port")
			if port != nil {
				portValue := sonar.PropertyValue(port)
				if !sonar.IsLiteral(portValue) || rawOf(ctx, portValue) == "465" {
					return
				}
			}

			ctx.ReportNode(sonar.Callee(callExpression), insecureProtocolMessage("http"))
		}

		usesSesCommunication = func(sesProperty *ast.Node) bool {
			configuration := sonar.GetValueOfExpression(ctx, sonar.PropertyValue(sesProperty), isObjectExpression, false)
			if configuration == nil {
				return false
			}

			var sesValue *ast.Node
			if sesProp := getPropertyOrNil(ctx, configuration, "ses"); sesProp != nil {
				sesValue = sonar.PropertyValue(sesProp)
			}
			ses := sonar.GetValueOfExpression(ctx, sesValue, isNewExpression, false)
			if ses == nil {
				return false
			}
			if fqn, ok := sonar.GetFullyQualifiedName(ctx, ses); !ok || aws.NormalizeFQN(fqn) != "@aws_sdk.client_ses.SES" {
				return false
			}

			awsProperty := getPropertyOrNil(ctx, configuration, "aws")
			if awsProperty == nil {
				return false
			}
			if fqn, ok := sonar.GetFullyQualifiedName(ctx, sonar.PropertyValue(awsProperty)); !ok || aws.NormalizeFQN(fqn) != "@aws_sdk.client_ses" {
				return false
			}

			return true
		}

		checkCallToFtp := func(callExpression *ast.Node) {
			callee := sonar.Callee(callExpression)
			if sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
				sonar.IsIdentifier(sonar.MemberProperty(callee), "connect") {
				newExpression := sonar.GetValueOfExpression(ctx, sonar.MemberObject(callee), isNewExpression, false)
				if newExpression != nil {
					if fqn, ok := sonar.GetFullyQualifiedName(ctx, sonar.Callee(newExpression)); ok && fqn == "ftp" {
						firstArg := firstArgument(callExpression)
						if firstArg == nil {
							return
						}
						firstArgValue := sonar.GetValueOfExpression(ctx, firstArg, isObjectExpression, false)
						secure := getPropertyOrNil(ctx, firstArgValue, "secure")
						if secure != nil && isLiteralWithRaw(ctx, sonar.PropertyValue(secure), "false") {
							ctx.ReportNode(callee, insecureProtocolMessage("ftp"))
						}
					}
				}
			}
		}

		checkCallToRequire := func(callExpression *ast.Node) {
			callee := sonar.Callee(callExpression)
			if sonar.IsIdentifier(callee, "require") {
				firstArg := firstArgument(callExpression)
				if firstArg != nil && firstArg.Kind == ast.KindStringLiteral && firstArg.Text() == "telnet-client" {
					ctx.ReportNode(firstArg, insecureProtocolMessage("telnet"))
				}
			}
		}

		isExceptionUrl := func(value string, node *ast.Node) bool {
			for _, protocol := range CleartextProtocols {
				if protocol == jsLower(StripJavaWhitespace(value)) {
					parent := sonar.GetParent(ctx, node)
					return !(sonar.IsESTreeBinaryExpression(parent) && parent.AsBinaryExpression().OperatorToken.Kind == ast.KindPlusToken)
				}
			}
			return IsSafeWithoutTls(value)
		}

		return rule.RuleListeners{
			ast.KindStringLiteral: func(node *ast.Node) {
				value := jsLower(StripJavaWhitespace(node.Text()))
				insecure := ""
				for _, protocol := range CleartextProtocols {
					if strings.HasPrefix(value, protocol) {
						insecure = protocol
						break
					}
				}
				if insecure != "" && !isExceptionUrl(node.Text(), node) {
					protocol := insecure[:strings.Index(insecure, ":")]
					ctx.ReportNode(node, insecureProtocolMessage(protocol))
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				if fqn, ok := sonar.GetFullyQualifiedName(ctx, node); ok && fqn == "nodemailer.createTransport" {
					checkNodemailer(node)
				}
				checkCallToFtp(node)
				checkCallToRequire(node)
			},
			ast.KindImportDeclaration: func(node *ast.Node) {
				source := node.AsImportDeclaration().ModuleSpecifier
				if source.Kind == ast.KindStringLiteral && source.Text() == "telnet-client" {
					ctx.ReportNode(source, insecureProtocolMessage("telnet"))
				}
			},
		}
	},
}
