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
// Go translation of SonarJS rules/S6437/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6437/javascript
//
// DIVERGENCES:
//   - Rule-local message id "message" (the TS uses a raw `message`).
//   - The primary location is the callee (ESTree `callee.loc`, parentheses excluded):
//     sonar.Callee unparenthesises, and the range is the trimmed callee range.
//   - ESTree `Literal` with a string value is a TS StringLiteral; ESTree
//     `TemplateLiteral` without expressions is a NoSubstitutionTemplateLiteral. A
//     TemplateExpression always has a substitution, so it is never hardcoded.
//   - The cooked template text is sonar.CookTemplateLiteral; a template with an
//     invalid escape has a null cooked part in ESTree, so its value is undefined
//     and the exclusion check is skipped (the issue is reported), as in TS.
//   - Arguments and property values are unparenthesised (ESTree has no parentheses).
//     An omitted array element (`[, a]`) is falsy in ESTree and is skipped.
//   - sonar.GetProperty returns (node, found); found=false (TS undefined) and
//     node=nil (TS null) both mean "no secret property".
//   - `Object.hasOwn(record, fqn)` is a Go map lookup; Go maps have no prototype
//     members, so the guard is implicit.
//   - The secondary location comes through sonar.Report as a labeled range.
//   - No regular expression is used by the rule itself; the secret exclusion
//     patterns live in internal/sonar/secrets.

package hardcoded_secret_signatures

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/secrets"
)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: "Revoke and change this password, as it is compromised.",
	}
}

// Dictionary with fully qualified names of functions and indices of their
// parameters to analyze for hardcoded credentials.
var secretSignatures = map[string][]int{
	"cookie-parser":                            {0},
	"cookie-parser.JSONCookie":                 {1},
	"cookie-parser.signedCookies":              {1},
	"cookie-parser.signedCookie":               {1},
	"crypto.X509Certificate.checkPrivateKey":   {0},
	"crypto.createDiffieHellman.setPrivateKey": {0},
	"crypto.createECDH.setPrivateKey":          {0},
	"crypto.createHmac":                        {1},
	"crypto.createSecretKey":                   {0},
	"crypto.createSign.sign":                   {0},
	"crypto.createVerify.verify":               {0},
	"crypto.privateDecrypt":                    {0},
	"crypto.privateEncrypt":                    {0},
	"crypto.sign":                              {2},
	"crypto.verify":                            {2},
	"jose.SignJWT":                             {0},
	"jose.jwtVerify":                           {1},
	"jsonwebtoken.sign":                        {1},
	"jsonwebtoken.verify":                      {1},
	"ldapjs.createClient.bind":                 {1},
	"node-jose.JWK.asKey":                      {0},
	"superagent.auth":                          {0},
}

type secretObjectSignature struct {
	argIndex     int
	propertyName string
}

// Dictionary with fully qualified names of functions, argument index containing
// the options object, and property name(s) that hold the secret.
var secretObjectSignatures = map[string]secretObjectSignature{
	"cookie-session":           {0, "keys"},
	"express-session":          {0, "secret"},
	"typeorm.createConnection": {0, "password"},
	"mysql.createConnection":   {0, "password"},
	"mysql.createPool":         {0, "password"},
	"mysql2.createConnection":  {0, "password"},
	"mysql2.createPool":        {0, "password"},
}

// isLiteralStringOrTemplate: a string Literal or an expression-free TemplateLiteral.
func isLiteralStringOrTemplate(node *ast.Node) bool {
	return sonar.IsStringLiteral(node) || sonar.IsStaticTemplateLiteral(node)
}

func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

var HardcodedSecretSignaturesRule = rule.Rule{
	Name: "hardcoded-secret-signatures",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		// Scope-aware resolution avoids the infinite recursion and misresolution that a
		// name-only lookup would hit with shadowed variables and aliasing.
		resolveHardcodedNode := func(expr *ast.Node) *ast.Node {
			resolved := sonar.GetUniqueWriteUsageOrNode(ctx, expr, true)
			if isLiteralStringOrTemplate(resolved) {
				return resolved
			}
			return nil
		}

		isHardcodedString := func(expr *ast.Node) bool {
			return resolveHardcodedNode(expr) != nil
		}

		getSecondaryLocations := func(expr *ast.Node) []sonar.IssueLocation {
			if sonar.IsIdentifier(expr) {
				resolved := sonar.GetUniqueWriteUsageOrNode(ctx, expr, true)
				if resolved != expr {
					return []sonar.IssueLocation{sonar.ToSecondaryLocation(ctx.SourceFile, resolved, "Hardcoded value assigned here")}
				}
			}
			return nil
		}

		getHardcodedStringValue := func(expr *ast.Node) (string, bool) {
			resolved := resolveHardcodedNode(expr)
			if resolved == nil {
				return "", false
			}
			if resolved.Kind == ast.KindStringLiteral {
				return resolved.Text(), true
			}
			return sonar.CookTemplateLiteral(resolved)
		}

		reportIssue := func(callExpression *ast.Node, secretExpr *ast.Node) {
			if value, ok := getHardcodedStringValue(secretExpr); ok && secrets.IsExcludedSecretValue(value) {
				return
			}
			callee := sonar.Callee(callExpression)
			sonar.Report(ctx, sonar.ReportDescriptor{
				Node:    callee,
				Message: buildMessage(),
			}, getSecondaryLocations(secretExpr))
		}

		checkSecretArgument := func(callExpression *ast.Node, fqn string) {
			args := callExpression.Arguments()
			for _, index := range secretSignatures[fqn] {
				if index >= len(args) {
					continue
				}
				arg := sonar.Unparen(args[index])
				if arg.Kind != ast.KindSpreadElement && isHardcodedString(arg) {
					reportIssue(callExpression, arg)
				}
			}
		}

		checkSecretProperty := func(callExpression *ast.Node, fqn string) {
			signature := secretObjectSignatures[fqn]
			args := callExpression.Arguments()
			if signature.argIndex >= len(args) {
				return
			}
			arg := sonar.Unparen(args[signature.argIndex])
			objectExpr := sonar.GetValueOfExpression(ctx, arg, isObjectExpression, false)
			if objectExpr == nil {
				return
			}
			secretProperty, _ := sonar.GetProperty(ctx, objectExpr, signature.propertyName)
			if secretProperty == nil {
				return
			}
			secretValue := sonar.PropertyValue(secretProperty)
			if secretValue == nil {
				return
			}
			if isHardcodedString(secretValue) {
				reportIssue(callExpression, secretValue)
			} else if sonar.IsArrayExpression(secretValue) {
				for _, element := range secretValue.AsArrayLiteralExpression().Elements.Nodes {
					element = sonar.Unparen(element)
					if element.Kind != ast.KindOmittedExpression && element.Kind != ast.KindSpreadElement && isHardcodedString(element) {
						reportIssue(callExpression, element)
					}
				}
			}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
				if !ok {
					return
				}
				if len(node.Arguments()) > 0 {
					if _, has := secretSignatures[fqn]; has {
						checkSecretArgument(node, fqn)
					}
				}
				if _, has := secretObjectSignatures[fqn]; has {
					checkSecretProperty(node, fqn)
				}
			},
		}
	},
}
