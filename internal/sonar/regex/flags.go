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
// Go translation of SonarJS rules/helpers/regex/flags.ts (master @ 7d097df4).
// Ported symbols: getFlags, getStaticFlagsValue (internal).
//
// DIVERGENCES:
//   - `context?: Rule.RuleContext` is optional in TS; in Go the context is
//     always available (pass hasContext=false for the TS call without it).
//   - The `string | null` result is (string, bool).
//   - The cooked value of a static template literal is null in TS when the
//     template contains an invalid escape; Go tests the
//     TokenFlagsContainsInvalidEscape template flag.

package regex

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// GetFlags is the Go form of `getFlags(callExpr, context)`. ok is false where
// TS returns null.
func GetFlags(callExpr *ast.Node, ctx rule.RuleContext, hasContext bool) (string, bool) {
	args := callExpr.Arguments()
	if len(args) < 2 {
		return "", true
	}

	flags := sonar.Unparen(args[1])
	if staticFlags, ok := getStaticFlagsValue(flags); ok {
		return staticFlags, true
	}

	if flags.Kind == ast.KindIdentifier && hasContext {
		// it's a variable, so we try to extract its value, but only if it's written once (const)
		variable := sonar.GetVariableFromIdentifier(flags, sonar.GetScope(ctx, callExpr))
		ref := sonar.GetUniqueWriteReference(variable)
		if ref != nil {
			return getStaticFlagsValue(ref)
		}
	}

	return "", false
}

func getStaticFlagsValue(flags *ast.Node) (string, bool) {
	// Matches flags in: new RegExp(pattern, 'u')
	if sonar.IsStringLiteral(flags) {
		return flags.Text(), true
	}
	// Matches flags with basic template literals as in: new RegExp(pattern, `u`)
	// but not: new RegExp(pattern, `${flag}`)
	// The cooked value should always be non-null in this case.
	if sonar.IsStaticTemplateLiteral(flags) &&
		flags.AsNoSubstitutionTemplateLiteral().TemplateFlags&ast.TokenFlagsContainsInvalidEscape == 0 {
		return flags.Text(), true
	}
	// Matches flags with simple raw strings as in: new RegExp(pattern, String.raw`u`)
	// but not: new RegExp(pattern, String.raw`${flag}`)
	if sonar.IsSimpleRawString(flags) {
		return sonar.GetSimpleRawStringValue(flags), true
	}
	return "", false
}
