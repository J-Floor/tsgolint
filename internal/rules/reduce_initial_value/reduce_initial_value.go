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
// Go translation of SonarJS rules/S6959/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6959/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so isArray always uses
//     the checker (sonar.IsArray). The untyped branch (isArrayExpression of the
//     unique write usage) is translated but never runs.
//   - `import(...)` is an ESTree ImportExpression; its callee is never a member, so
//     no extra check is needed.

package reduce_initial_value

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: `Add an initial value to this "reduce()" call.`,
	}
}

var ReduceInitialValueRule = rule.Rule{
	Name: "reduce-initial-value",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		isArray := func(node *ast.Node) bool {
			if sonar.IsRequiredParserServices(ctx) {
				return sonar.IsArray(ctx, node)
			} else {
				return sonar.IsArrayExpression(sonar.GetUniqueWriteUsageOrNode(ctx, node, false))
			}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				callee := sonar.Callee(node)
				if sonar.IsCallingMethod(node, 1, "reduce") && isArray(sonar.MemberObject(callee)) {
					ctx.ReportNode(sonar.MemberProperty(callee), buildMessage())
				}
			},
		}
	},
}
