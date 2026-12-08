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
// Go translation of SonarJS rules/S5527/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5527/javascript
//
// DIVERGENCES:
//   - The TS rule uses a raw message; the Go rule uses the rule-local message id
//     "message".
//   - Secondary locations are labeled ranges (no sonar-runtime JSON encoding).
//   - ESTree Property.value of a method / accessor is its FunctionExpression; the
//     Go code accepts the TS method / accessor node itself as a FunctionExpression
//     (sonar.PropertyValue returns the method).
//   - ReturnStatementsVisitor stops at every TS function-like kind (function
//     declaration / expression, arrow, method, accessor, constructor), as ESTree
//     stops at FunctionDeclaration / FunctionExpression / ArrowFunctionExpression.
//   - `import(x)` is an ESTree ImportExpression, not a CallExpression: skipped.
//   - tsgolint always provides type information, so getFullyQualifiedName always
//     takes its typed path (see CONTRACT.md).

package unverified_hostname

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const message = "Enable server hostname verification on this SSL/TLS connection."
const secondaryMessage = "Set \"rejectUnauthorized\" to \"true\"."

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{Id: "message", Description: message}
}

func isFunctionExpression(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

func isArrowFunctionExpression(node *ast.Node) bool {
	return node.Kind == ast.KindArrowFunction
}

// getReturnStatements is ReturnStatementsVisitor.getReturnStatements.
func getReturnStatements(root *ast.Node) []*ast.Node {
	var returnStatements []*ast.Node
	var visitNode func(node *ast.Node)
	visitNode = func(node *ast.Node) {
		switch {
		case node.Kind == ast.KindReturnStatement:
			returnStatements = append(returnStatements, node)
		case node.Kind == ast.KindFunctionDeclaration, node.Kind == ast.KindFunctionExpression,
			node.Kind == ast.KindArrowFunction, node.Kind == ast.KindMethodDeclaration,
			node.Kind == ast.KindGetAccessor, node.Kind == ast.KindSetAccessor,
			node.Kind == ast.KindConstructor:
			return
		}
		for _, childNode := range sonar.ChildrenOf(node) {
			visitNode(childNode)
		}
	}
	visitNode(root)
	return returnStatements
}

var UnverifiedHostnameRule = rule.Rule{
	Name: "unverified-hostname",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		shouldReportOnCheckServerIdentityCallBack := func(checkServerIdentityProperty *ast.Node) bool {
			value := sonar.PropertyValue(checkServerIdentityProperty)
			baseFunction := sonar.GetValueOfExpression(ctx, value, isFunctionExpression, false)
			if baseFunction == nil {
				baseFunction = sonar.GetValueOfExpression(ctx, value, isArrowFunctionExpression, false)
			}
			if baseFunction != nil && baseFunction.Body() != nil && baseFunction.Body().Kind == ast.KindBlock {
				returnStatements := getReturnStatements(baseFunction.Body())
				for _, r := range returnStatements {
					argument := r.Expression()
					if argument == nil {
						continue
					}
					literal := sonar.GetValueOfExpression(ctx, argument, sonar.IsLiteral, false)
					if literal == nil || literal.Kind != ast.KindTrueKeyword {
						return false
					}
				}
				return true
			}
			return false
		}

		checkSensitiveArgument := func(callExpression *ast.Node, sensitiveArgumentIndex int) {
			arguments := callExpression.Arguments()
			if len(arguments) < sensitiveArgumentIndex+1 {
				return
			}
			sensitiveArgument := arguments[sensitiveArgumentIndex]
			var secondaryLocations []sonar.IssueLocation
			shouldReport := false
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
				shouldReport = true
			}
			checkServerIdentityProperty, _ := sonar.GetProperty(ctx, argumentValue, "checkServerIdentity")
			if checkServerIdentityProperty != nil &&
				shouldReportOnCheckServerIdentityCallBack(checkServerIdentityProperty) {
				secondaryLocations = append(secondaryLocations,
					sonar.ToSecondaryLocation(ctx.SourceFile, checkServerIdentityProperty, ""))
				shouldReport = true
			}
			if shouldReport {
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
