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
// Go translation of SonarJS rules/S4423/rule.lib.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4423/javascript
//
// DIVERGENCES:
//   - The TS message data (`{{option}}`) is interpolated into the Go message text; the
//     message ids are the TS ones (useMinimumTLS, useSecureTLS).
//   - `flags` of isValidSecureOptions is a []*string: a nil entry is the JS `null` that
//     collectIdentifiersFromBinary stores at index 0.
//   - `secureProtocol?.value?.toString() ?? ''` is computed by literalToString: only a
//     string literal can equal an allowed value, so the other literal kinds are
//     rendered with their JS toString only as far as they differ from every allowed
//     value (they never match).
//   - ESTree has no parentheses and wraps an optional chain in a ChainExpression:
//     collectIdentifiersFromBinary unparenthesises its node and treats a chain as
//     neither BinaryExpression nor MemberExpression.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression: skipped.

package weak_ssl

import (
	"fmt"
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var secureProtocolAllowedValues = []string{
	"TLSv1_2_method",
	"TLSv1_2_client_method",
	"TLSv1_2_server_method",
	"TLS_method",
	"TLS_client_method",
	"TLS_server_method",
}

func buildUseMinimumTLSMessage(option string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useMinimumTLS",
		Description: fmt.Sprintf("Change '%s' to use at least TLS v1.2.", option),
	}
}

func buildUseSecureTLSMessage(option string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useSecureTLS",
		Description: fmt.Sprintf("Change '%s' to allow only secure TLS versions.", option),
	}
}

func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

// literalToString is `literal.value?.toString() ?? ”` for the literal kinds that can
// carry a string; any other literal never equals an allowed value.
func literalToString(node *ast.Node) string {
	switch node.Kind {
	case ast.KindStringLiteral:
		return node.Text()
	case ast.KindNullKeyword:
		return ""
	case ast.KindTrueKeyword:
		return "true"
	case ast.KindFalseKeyword:
		return "false"
	}
	return node.Text()
}

var weakSslLibRule = rule.Rule{
	Name: "weak-ssl",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		getValueOfProperty := func(objectExpression *ast.Node, propertyName string) *ast.Node {
			var unsafeProperty *ast.Node
			if objectExpression != nil {
				unsafeProperty, _ = sonar.GetProperty(ctx, objectExpression, propertyName)
			}
			if unsafeProperty != nil {
				return sonar.GetValueOfExpression(ctx, sonar.PropertyValue(unsafeProperty), sonar.IsLiteral, false)
			}
			return nil
		}

		checkMinMaxVersion := func(propertyName string, property *ast.Node) {
			if property != nil && property.Kind == ast.KindStringLiteral &&
				(property.Text() == "TLSv1.1" || property.Text() == "TLSv1") {
				ctx.ReportNode(property, buildUseMinimumTLSMessage(propertyName))
			}
		}

		var collectIdentifiersFromBinary func(node *ast.Node, acc *[]*string)
		collectIdentifiersFromBinary = func(node *ast.Node, acc *[]*string) {
			node = sonar.Unparen(node)
			if sonar.IsESTreeBinaryExpression(node) && !sonar.HasChainExpressionParent(node) {
				binary := node.AsBinaryExpression()
				collectIdentifiersFromBinary(binary.Left, acc)
				collectIdentifiersFromBinary(binary.Right, acc)
				return
			}
			if sonar.IsMemberExpression(node) && !sonar.HasChainExpressionParent(node) {
				if fqn, ok := sonar.GetFullyQualifiedName(ctx, sonar.MemberObject(node)); ok && fqn == "constants" &&
					sonar.IsIdentifier(sonar.MemberProperty(node)) {
					name := sonar.MemberProperty(node).Text()
					*acc = append(*acc, &name)
					return
				}
			}
			// if part of expression is some complex node like function call, we set null on index 0
			if len(*acc) == 0 {
				*acc = append(*acc, nil)
			} else {
				(*acc)[0] = nil
			}
		}

		isValidSecureOptions := func(options *ast.Node) bool {
			flags := []*string{}
			collectIdentifiersFromBinary(options, &flags)
			includes := func(name string) bool {
				return slices.ContainsFunc(flags, func(flag *string) bool { return flag != nil && *flag == name })
			}
			return (len(flags) > 0 && flags[0] == nil) ||
				(includes("SSL_OP_NO_TLSv1") && includes("SSL_OP_NO_TLSv1_1"))
		}

		checkSslOptions := func(optionsNode *ast.Node) {
			options := sonar.GetValueOfExpression(ctx, optionsNode, isObjectExpression, false)
			minVersion := getValueOfProperty(options, "minVersion")
			maxVersion := getValueOfProperty(options, "maxVersion")
			checkMinMaxVersion("minVersion", minVersion)
			checkMinMaxVersion("maxVersion", maxVersion)

			secureProtocol := getValueOfProperty(options, "secureProtocol")
			if secureProtocol != nil &&
				!(secureProtocol.Kind == ast.KindStringLiteral && slices.Contains(secureProtocolAllowedValues, literalToString(secureProtocol))) {
				ctx.ReportNode(secureProtocol, buildUseMinimumTLSMessage("secureProtocol"))
			}

			var secureOptions *ast.Node
			if options != nil {
				secureOptions, _ = sonar.GetProperty(ctx, options, "secureOptions")
			}
			if secureOptions != nil && !isValidSecureOptions(sonar.PropertyValue(secureOptions)) {
				ctx.ReportNode(secureOptions, buildUseSecureTLSMessage("secureOptions"))
			}
		}

		argument := func(callExpression *ast.Node, index int) *ast.Node {
			args := callExpression.Arguments()
			if index < len(args) {
				return args[index]
			}
			return nil
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(callExpression *ast.Node) {
				if callExpression.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, _ := sonar.GetFullyQualifiedName(ctx, callExpression)
				// https://nodejs.org/api/https.html#https_https_get_options_callback
				if fqn == "https.request" {
					checkSslOptions(argument(callExpression, 0))
					checkSslOptions(argument(callExpression, 1))
				}
				// https://github.com/request/request#tlsssl-protocol
				if fqn == "request.get" {
					checkSslOptions(argument(callExpression, 0))
				}
				// https://nodejs.org/api/tls.html#tls_tls_connect_options_callback
				if fqn == "tls.connect" {
					checkSslOptions(argument(callExpression, 0))
					checkSslOptions(argument(callExpression, 1))
					checkSslOptions(argument(callExpression, 2))
				}
				// https://nodejs.org/api/tls.html#tls_tls_createsecurecontext_options
				if fqn == "tls.createSecureContext" {
					checkSslOptions(argument(callExpression, 0))
				}
			},
		}
	},
}
