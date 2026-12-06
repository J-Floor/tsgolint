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
// Go translation of SonarJS rules/helpers/parser-services.ts (master @ 7d097df4).
// Ported symbols: RequiredParserServices (as a convention), isRequiredParserServices.
// getTypeScriptDiagnosticLocation is not ported (Vue SFC mapping, unused here).
//
// DIVERGENCES:
//   - There are no ESLint parser services in tsgolint: rule.RuleContext always
//     carries the Program and the TypeChecker, and TS nodes are the AST, so
//     `esTreeNodeToTSNodeMap.get(node)` is the identity. Every TS helper parameter
//     `services: RequiredParserServices` becomes `ctx rule.RuleContext` in Go, and
//     `services.program.getTypeChecker()` is `ctx.TypeChecker`.
//   - IsRequiredParserServices only checks that ctx.Program and ctx.TypeChecker are
//     non-nil; in a tsgolint run it is always true. Rules keep the check where the
//     TS rule returns `{}` so that the control flow stays identical.

package sonar

import (
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// IsRequiredParserServices is the Go form of
// `isRequiredParserServices(context.sourceCode.parserServices)`.
func IsRequiredParserServices(ctx rule.RuleContext) bool {
	return ctx.Program != nil && ctx.TypeChecker != nil
}
