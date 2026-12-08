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
// Go translation of SonarJS rules/S4426/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4426/javascript
//
// DIVERGENCES:
//   - Message ids are the TS messageIds (modulusLength, divisorLength,
//     strongerCurve); the {{placeholders}} are filled with fmt.Sprintf.
//   - getProperty returns (node, found); an unresolved spread (TS undefined) is
//     handled like TS `undefined?.value`, i.e. no report.
//   - TS `literal.value?.toString()` of a namedCurve literal can only be in
//     WEAK_CURVES for a string literal, so only string literals are considered
//     (numbers, booleans, null, bigint and regex literals never match).
//   - The numeric literal value is jsnum.FromString(Text()) of a NumericLiteral;
//     a bigint literal is not `typeof 'number'` in TS and is ignored. A zero or
//     NaN value is falsy in TS and is ignored too.
//   - `import(...)` is an ESTree ImportExpression; its callee is never a member, so
//     no extra check is needed. `(a?.generateKeyPair)(...)` has a ChainExpression
//     callee (not a MemberExpression) and is skipped.
//   - `isObjectExpression` is the unexported sonar helper (ObjectExpression, not a
//     destructuring pattern), re-implemented locally.

package no_weak_keys

import (
	"fmt"
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const minimalModulusLength = 2048
const minimalDivisorLength = 224

var weakCurves = map[string]struct{}{
	"secp112r1":  {},
	"secp112r2":  {},
	"secp128r1":  {},
	"secp128r2":  {},
	"secp160k1":  {},
	"secp160r1":  {},
	"secp160r2":  {},
	"secp192k1":  {},
	"secp192r1":  {},
	"prime192v2": {},
	"prime192v3": {},
	"sect113r1":  {},
	"sect113r2":  {},
	"sect131r1":  {},
	"sect131r2":  {},
	"sect163k1":  {},
	"sect163r1":  {},
	"sect163r2":  {},
	"sect193r1":  {},
	"sect193r2":  {},
	"c2tnb191v1": {},
	"c2tnb191v2": {},
	"c2tnb191v3": {},
}

func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

func buildModulusLengthMessage(algorithm string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "modulusLength",
		Description: fmt.Sprintf("Use a modulus length of at least %s bits for %s cipher algorithm.", strconv.Itoa(minimalModulusLength), algorithm),
	}
}

func buildDivisorLengthMessage(algorithm string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "divisorLength",
		Description: fmt.Sprintf("Use a divisor length of at least %s bits for %s cipher algorithm.", strconv.Itoa(minimalDivisorLength), algorithm),
	}
}

func buildStrongerCurveMessage(curve string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "strongerCurve",
		Description: fmt.Sprintf("%s doesn't provide enough security. Use a stronger curve.", curve),
	}
}

var NoWeakKeysRule = rule.Rule{
	Name: "no-weak-keys",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		// getNumericValue returns (value, ok); ok is false for TS undefined.
		getNumericValue := func(node *ast.Node) (float64, bool) {
			literal := sonar.GetValueOfExpression(ctx, node, sonar.IsLiteral, false)
			if literal != nil && literal.Kind == ast.KindNumericLiteral {
				return float64(jsnum.FromString(literal.Text())), true
			}
			return 0, false
		}

		checkRsaAndDsaOptions := func(algorithm string, options *ast.Node) {
			modulusProperty, _ := sonar.GetProperty(ctx, options, "modulusLength")
			modulusLength, ok := getNumericValue(sonar.PropertyValue(modulusProperty))
			if modulusProperty != nil && ok && modulusLength != 0 && modulusLength == modulusLength && modulusLength < minimalModulusLength {
				ctx.ReportNode(modulusProperty, buildModulusLengthMessage(algorithm))
			}
			divisorProperty, _ := sonar.GetProperty(ctx, options, "divisorLength")
			divisorLength, ok := getNumericValue(sonar.PropertyValue(divisorProperty))
			if divisorProperty != nil && ok && divisorLength != 0 && divisorLength == divisorLength && divisorLength < minimalDivisorLength {
				ctx.ReportNode(divisorProperty, buildDivisorLengthMessage(algorithm))
			}
		}

		checkEcCurve := func(options *ast.Node) {
			namedCurveProperty, _ := sonar.GetProperty(ctx, options, "namedCurve")
			literal := sonar.GetValueOfExpression(ctx, sonar.PropertyValue(namedCurveProperty), sonar.IsLiteral, false)
			if namedCurveProperty != nil && sonar.IsStringLiteral(literal) {
				namedCurve := literal.Text()
				if _, weak := weakCurves[namedCurve]; namedCurve != "" && weak {
					ctx.ReportNode(namedCurveProperty, buildStrongerCurveMessage(namedCurve))
				}
			}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				callee := sonar.Callee(node)
				if sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
					sonar.IsIdentifier(sonar.MemberProperty(callee), "generateKeyPair", "generateKeyPairSync") {
					args := node.Arguments()
					if len(args) < 2 {
						return
					}
					algorithmArg, optionsNode := args[0], args[1]
					optionsArg := sonar.GetValueOfExpression(ctx, optionsNode, isObjectExpression, false)
					if optionsArg == nil {
						return
					}
					algorithmLiteral := sonar.GetValueOfExpression(ctx, algorithmArg, sonar.IsLiteral, false)
					if sonar.IsStringLiteral(algorithmLiteral) {
						algorithm := algorithmLiteral.Text()
						if algorithm == "rsa" || algorithm == "dsa" {
							checkRsaAndDsaOptions(algorithm, optionsArg)
						} else if algorithm == "ec" {
							checkEcCurve(optionsArg)
						}
					}
				}
			},
		}
	},
}
