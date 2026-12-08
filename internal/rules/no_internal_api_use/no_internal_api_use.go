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
// Go translation of SonarJS rules/S6627/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6627/javascript
//
// DIVERGENCES:
//   - The TS rule visits only CallExpression (through isRequire) and ImportDeclaration.
//     `import x = require(...)` (TSImportEqualsDeclaration), `export ... from` and
//     `import(...)` (ImportExpression) are not visited, so they are not reported.
//     The Go listeners are the same two kinds, so the behaviour is identical.
//   - ESTree has no parenthesis nodes, so the argument of require is unparenthesized
//     before the string literal check (`require(('x'))` is an ESTree Literal).
//   - String containment is JS `String.prototype.includes`; Go `strings.Contains`
//     on the UTF-8 text gives the same result for the ASCII needle "node_modules".
//     Lone surrogates in the source cannot match that needle either.

package no_internal_api_use

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "default",
		Description: "Do not use internal APIs of your dependencies",
	}
}

var NoInternalApiUseRule = rule.Rule{
	Name: "no-internal-api-use",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if sonar.IsRequire(node) {
					arg := sonar.Unparen(node.Arguments()[0])
					if sonar.IsStringLiteral(arg) && strings.Contains(arg.Text(), "node_modules") {
						ctx.ReportNode(node, buildMessage())
					}
				}
			},
			ast.KindImportDeclaration: func(node *ast.Node) {
				moduleName := node.ModuleSpecifier().Text()
				if strings.Contains(moduleName, "node_modules") {
					ctx.ReportNode(node, buildMessage())
				}
			},
		}
	},
}
