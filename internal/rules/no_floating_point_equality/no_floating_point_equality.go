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
// Go translation of SonarJS rules/S1244/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1244/javascript
//
// DIVERGENCES:
//   - Number semantics are JS: literal values come from jsnum.FromString(node.Text())
//     (the normalised value, e.g. 255 for 0xFF), `%` and `**` use jsnum Remainder and
//     Exponentiate, `+ - * /` are float64 operations. The literal `raw` handed to
//     IsExactlyRepresentableAsBinaryFraction is the source text of the literal
//     (trimmed node range), not Node.Text().
//   - ESTree has no parentheses and no UnaryExpression/UpdateExpression split: operands
//     are unparenthesised with sonar.Unparen, and a TS PrefixUnaryExpression counts as
//     an ESTree UnaryExpression only for `+` and `-` (`++`/`--` are UpdateExpression,
//     which the TS code never treats as floating point either).
//   - ESTree BinaryExpression is sonar.IsESTreeBinaryExpression (a TS BinaryExpression
//     that is neither logical, assignment nor comma).
//   - A variable definition is a TS VariableDeclaration (ESTree VariableDeclarator)
//     whose Parent is the VariableDeclarationList carrying the `const` kind.
//   - SwitchCase is a TS CaseClause; a DefaultClause has no test. The reported test is
//     unparenthesised (ESTree range).
//   - CallExpression: `import(...)` is an ESTree ImportExpression and is skipped.
//   - The TS `visitedVariables` Set is a local map; the per-file token cache for
//     areEquivalent is created in Run.
//   - Message id: the TS messageId "noExactFloatEquality" is kept.

package no_floating_point_equality

import (
	"math"
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// floatingPointRawPattern is `/^\d*(?:\.\d*)?(?:e[+-]?\d+)?$/u`.
var floatingPointRawPattern = regexp.MustCompile(`^[0-9]*(?:\.[0-9]*)?(?:e[+-]?[0-9]+)?$`)

func isEqualityOperator(kind ast.Kind) bool {
	// ['===', '!==', '==', '!=']
	switch kind {
	case ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken,
		ast.KindEqualsEqualsToken, ast.KindExclamationEqualsToken:
		return true
	}
	return false
}

func isArithmeticOperator(kind ast.Kind) bool {
	// ['+', '-', '*', '%', '**']
	switch kind {
	case ast.KindPlusToken, ast.KindMinusToken, ast.KindAsteriskToken,
		ast.KindPercentToken, ast.KindAsteriskAsteriskToken:
		return true
	}
	return false
}

func isConstantArithmeticOperator(kind ast.Kind) bool {
	// ['+', '-', '*', '/', '%', '**']
	return kind == ast.KindSlashToken || isArithmeticOperator(kind)
}

var indirectEqualityOperators = []ast.Kind{ast.KindLessThanEqualsToken, ast.KindGreaterThanEqualsToken}
var indirectInequalityOperators = []ast.Kind{ast.KindLessThanToken, ast.KindGreaterThanToken}

func isNumberLiteral(node *ast.Node) bool {
	return sonar.IsNumberLiteral(node)
}

func numberLiteralValue(node *ast.Node) float64 {
	return float64(jsnum.FromString(node.Text()))
}

// isInteger is JS `Number.isInteger`.
func isInteger(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value == math.Trunc(value)
}

// isSafeInteger is JS `Number.isSafeInteger`.
func isSafeInteger(value float64) bool {
	return isInteger(value) && math.Abs(value) <= 1<<53-1
}

var NoFloatingPointEqualityRule = rule.Rule{
	Name: "no-floating-point-equality",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		cache := equivalence.NewTokenCache(ctx.SourceFile)

		report := func(node *ast.Node) {
			ctx.ReportNode(node, rule.RuleMessage{
				Id:          "noExactFloatEquality",
				Description: "Do not check floating point equality or inequality with exact values, use a range instead.",
			})
		}

		isFloatingPointLiteral := func(node *ast.Node) bool {
			textRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
			raw := strings.ToLower(strings.ReplaceAll(ctx.SourceFile.Text()[textRange.Pos():textRange.End()], "_", ""))
			if !strings.Contains(raw, ".") && !strings.Contains(raw, "e") {
				return false
			}
			if !floatingPointRawPattern.MatchString(raw) {
				return false
			}
			return !sonar.IsExactlyRepresentableAsBinaryFraction(raw)
		}

		var isFloatingPointExpression func(node *ast.Node, visitedVariables map[*sonar.Variable]struct{}) bool

		isFloatingPointConst := func(node *ast.Node, visitedVariables map[*sonar.Variable]struct{}) bool {
			variable := sonar.GetVariableFromName(ctx, node.Text(), node)
			if variable == nil {
				return false
			}
			if _, visited := visitedVariables[variable]; visited {
				return false
			}
			if len(variable.Defs) == 0 {
				return false
			}
			definition := variable.Defs[0]
			if definition.Type != sonar.DefinitionTypeVariable || definition.Node == nil || definition.Node.Kind != ast.KindVariableDeclaration {
				return false
			}
			declaration := definition.Parent
			if declaration == nil || declaration.Kind != ast.KindVariableDeclarationList ||
				definition.Kind != "const" ||
				definition.Node.Name().Kind != ast.KindIdentifier ||
				definition.Node.Initializer() == nil {
				return false
			}
			visitedVariables[variable] = struct{}{}
			return isFloatingPointExpression(definition.Node.Initializer(), visitedVariables)
		}

		isFloatingPointSensitive := func(node *ast.Node) bool {
			return isFloatingPointExpression(node, map[*sonar.Variable]struct{}{})
		}

		isFloatingPointExpression = func(node *ast.Node, visitedVariables map[*sonar.Variable]struct{}) bool {
			node = sonar.Unparen(node)
			if isNumberLiteral(node) {
				return isFloatingPointLiteral(node)
			}
			if node.Kind == ast.KindPrefixUnaryExpression {
				unary := node.AsPrefixUnaryExpression()
				return (unary.Operator == ast.KindPlusToken || unary.Operator == ast.KindMinusToken) &&
					isFloatingPointExpression(unary.Operand, visitedVariables)
			}
			if sonar.IsESTreeBinaryExpression(node) {
				binary := node.AsBinaryExpression()
				operator := binary.OperatorToken.Kind
				if numericValue, ok := numericExpressionValue(node); ok && isSafeInteger(numericValue) {
					return false
				}
				if operator == ast.KindSlashToken {
					return isFloatingPointExpression(binary.Left, visitedVariables) ||
						isFloatingPointExpression(binary.Right, visitedVariables) ||
						isFractionProducingDivision(node)
				}
				return isArithmeticOperator(operator) &&
					(isFloatingPointExpression(binary.Left, visitedVariables) ||
						isFloatingPointExpression(binary.Right, visitedVariables))
			}
			return sonar.IsIdentifier(node) && isFloatingPointConst(node, visitedVariables)
		}

		isIndirectExactComparison := func(node *ast.Node) bool {
			logical := node.AsBinaryExpression()
			acceptedOperators := acceptedIndirectOperators(logical.OperatorToken.Kind)
			leftComparison, rightComparison := sonar.Unparen(logical.Left), sonar.Unparen(logical.Right)
			if acceptedOperators == nil ||
				!isAcceptedComparison(leftComparison, acceptedOperators) ||
				!isAcceptedComparison(rightComparison, acceptedOperators) {
				return false
			}

			for _, left := range comparisonOrientations(leftComparison) {
				for _, right := range comparisonOrientations(rightComparison) {
					if left.isAbove != right.isAbove &&
						cache.AreEquivalent(left.expression, right.expression, nil) &&
						cache.AreEquivalent(left.threshold, right.threshold, nil) &&
						(isFloatingPointSensitive(left.expression) || isFloatingPointSensitive(left.threshold)) {
						return true
					}
				}
			}
			return false
		}

		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				if sonar.IsLogicalExpression(node) {
					if isIndirectExactComparison(node) {
						report(node)
					}
					return
				}
				if !sonar.IsESTreeBinaryExpression(node) {
					return
				}
				binary := node.AsBinaryExpression()
				if isEqualityOperator(binary.OperatorToken.Kind) &&
					(isFloatingPointSensitive(binary.Left) || isFloatingPointSensitive(binary.Right)) {
					report(node)
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					// ESTree ImportExpression, not a CallExpression
					return
				}
				assertion := sonartesting.ExtractTestAssertion(ctx, node)
				if assertion != nil &&
					assertion.Kind == sonartesting.KindComparison &&
					(isFloatingPointSensitive(assertion.Actual) || isFloatingPointSensitive(assertion.Expected)) {
					report(assertion.ReportNode)
				}
			},
			ast.KindCaseClause: func(node *ast.Node) {
				test := sonar.Unparen(node.Expression())
				if test != nil && isFloatingPointSensitive(test) {
					report(test)
				}
			},
		}
	},
}

func isFractionProducingDivision(node *ast.Node) bool {
	binary := node.AsBinaryExpression()
	leftValue, leftOk := numericLiteralValue(binary.Left)
	rightValue, rightOk := numericLiteralValue(binary.Right)
	if !leftOk || !rightOk || rightValue == 0 {
		return false
	}
	result := leftValue / rightValue
	return isInteger(leftValue) &&
		!isInteger(result) &&
		!sonar.IsExactlyRepresentableIntegerDivision(leftValue, rightValue)
}

func numericLiteralValue(node *ast.Node) (float64, bool) {
	node = sonar.Unparen(node)
	if isNumberLiteral(node) {
		return numberLiteralValue(node), true
	}
	if node.Kind == ast.KindPrefixUnaryExpression {
		unary := node.AsPrefixUnaryExpression()
		argument := sonar.Unparen(unary.Operand)
		if (unary.Operator == ast.KindPlusToken || unary.Operator == ast.KindMinusToken) && isNumberLiteral(argument) {
			if unary.Operator == ast.KindMinusToken {
				return -numberLiteralValue(argument), true
			}
			return numberLiteralValue(argument), true
		}
	}
	return 0, false
}

func numericExpressionValue(node *ast.Node) (float64, bool) {
	node = sonar.Unparen(node)
	if literalValue, ok := numericLiteralValue(node); ok {
		return literalValue, true
	}
	if !sonar.IsESTreeBinaryExpression(node) || !isConstantArithmeticOperator(node.AsBinaryExpression().OperatorToken.Kind) {
		return 0, false
	}
	binary := node.AsBinaryExpression()

	leftValue, leftOk := numericExpressionValue(binary.Left)
	rightValue, rightOk := numericExpressionValue(binary.Right)
	if !leftOk || !rightOk {
		return 0, false
	}

	switch binary.OperatorToken.Kind {
	case ast.KindPlusToken:
		return leftValue + rightValue, true
	case ast.KindMinusToken:
		return leftValue - rightValue, true
	case ast.KindAsteriskToken:
		return float64(leftValue * rightValue), true
	case ast.KindSlashToken:
		if rightValue == 0 {
			return 0, false
		}
		return leftValue / rightValue, true
	case ast.KindPercentToken:
		if rightValue == 0 {
			return 0, false
		}
		return float64(jsnum.Number(leftValue).Remainder(jsnum.Number(rightValue))), true
	case ast.KindAsteriskAsteriskToken:
		return float64(jsnum.Number(leftValue).Exponentiate(jsnum.Number(rightValue))), true
	}
	return 0, false
}

func acceptedIndirectOperators(operator ast.Kind) []ast.Kind {
	// && of two <=/>= comparisons collapses to equality; || of two strict </> comparisons
	// asserts inequality. Keep operator sets, this mapping, and comparisonOrientations in sync.
	if operator == ast.KindAmpersandAmpersandToken {
		return indirectEqualityOperators
	}
	if operator == ast.KindBarBarToken {
		return indirectInequalityOperators
	}
	return nil
}

func isAcceptedComparison(node *ast.Node, acceptedOperators []ast.Kind) bool {
	if !sonar.IsESTreeBinaryExpression(node) {
		return false
	}
	operator := node.AsBinaryExpression().OperatorToken.Kind
	for _, accepted := range acceptedOperators {
		if accepted == operator {
			return true
		}
	}
	return false
}

type comparisonOrientation struct {
	expression *ast.Node
	threshold  *ast.Node
	isAbove    bool
}

func comparisonOrientations(node *ast.Node) []comparisonOrientation {
	binary := node.AsBinaryExpression()
	left, right := sonar.Unparen(binary.Left), sonar.Unparen(binary.Right)
	switch binary.OperatorToken.Kind {
	case ast.KindLessThanToken, ast.KindLessThanEqualsToken:
		return []comparisonOrientation{
			{expression: left, threshold: right, isAbove: false},
			{expression: right, threshold: left, isAbove: true},
		}
	case ast.KindGreaterThanToken, ast.KindGreaterThanEqualsToken:
		return []comparisonOrientation{
			{expression: left, threshold: right, isAbove: true},
			{expression: right, threshold: left, isAbove: false},
		}
	}
	return nil
}
