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
// Go translation of SonarJS rules/S888/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S888/javascript
//
// DIVERGENCES:
//   - ESTree has no parentheses: the test, update, init, operands and literals are
//     unparenthesised with sonar.Unparen before any kind test. The report range is the
//     trimmed range of the unparenthesised test (the ESTree range).
//   - ESTree `UpdateExpression` is a TS Prefix/PostfixUnaryExpression whose operator is
//     `++` or `--`; `AssignmentExpression` with `+=`/`-=` is a TS BinaryExpression with
//     that operator token. A `SequenceExpression` is a left-nested comma
//     BinaryExpression; `expressions.every(...)` and the counter collection recurse
//     over both sides, which visits the same leaves.
//   - ESTree `Literal` with a numeric value is a NumericLiteral (a BigInt, string or
//     keyword literal has a non-number value). The value is
//     jsnum.FromString(node.Text()), so `0x10`, `1.0` and `1e999` follow JS.
//     Math.sign(endValue - beginValue) is reproduced on float64 (NaN stays NaN).
//   - `init` is the TS ForStatement initializer: a VariableDeclarationList (ESTree
//     VariableDeclaration, `declarations.length === 1`) or an expression.
//   - `isInBody` compares the trimmed ranges of the reference identifier and of the loop
//     body statement with strict inequalities, as the TS compares ESTree ranges.
//   - The report uses the TS messageId `replaceOperator`.

package no_equals_in_for_termination

import (
	"math"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildReplaceOperatorMessage(operator string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "replaceOperator",
		Description: "Replace '" + operator + "' operator with one of '<=', '>=', '<', or '>' comparison operators.",
	}
}

// equalityOperator returns the operator text when kind is one of
// ['!=', '==', '!==', '===']; ok is false otherwise.
func equalityOperator(kind ast.Kind) (string, bool) {
	switch kind {
	case ast.KindExclamationEqualsToken:
		return "!=", true
	case ast.KindEqualsEqualsToken:
		return "==", true
	case ast.KindExclamationEqualsEqualsToken:
		return "!==", true
	case ast.KindEqualsEqualsEqualsToken:
		return "===", true
	}
	return "", false
}

var NoEqualsInForTerminationRule = rule.Rule{
	Name: "no-equals-in-for-termination",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		isInBody := func(id *ast.Node, bodyRange core.TextRange) bool {
			idRange := utils.TrimNodeTextRange(ctx.SourceFile, id)
			return idRange.Pos() > bodyRange.Pos() && idRange.End() < bodyRange.End()
		}

		isUsedInsideBody := func(id *ast.Node, loopBody *ast.Node) bool {
			if id.Kind == ast.KindIdentifier {
				variable := sonar.GetVariableFromName(ctx, id.Text(), id)
				bodyRange := utils.TrimNodeTextRange(ctx.SourceFile, loopBody)
				if variable != nil {
					for _, ref := range variable.References {
						if isInBody(ref.Identifier, bodyRange) {
							return true
						}
					}
				}
			}
			return false
		}

		isUpdateByOne := func(update *ast.Node, loopBody *ast.Node) bool {
			if argument, ok := updateExpressionArgument(update); ok {
				if !isUsedInsideBody(argument, loopBody) {
					return true
				}
			}
			return isUpdateOnOneWithAssign(update) &&
				!isUsedInsideBody(sonar.Unparen(update.AsBinaryExpression().Left), loopBody)
		}

		checkForUpdateByOne := func(update *ast.Node, loopBody *ast.Node) int {
			if isUpdateByOne(update, loopBody) {
				operator := updateOperatorKind(update)
				if operator == ast.KindPlusPlusToken || operator == ast.KindPlusEqualsToken {
					return +1
				}
				if operator == ast.KindMinusMinusToken || operator == ast.KindMinusEqualsToken {
					return -1
				}
			}
			return 0
		}

		isTrivialIteratorException := func(forStatement *ast.ForStatement) bool {
			init := sonar.Unparen(forStatement.Initializer)
			condition := sonar.Unparen(forStatement.Condition)

			if init != nil && isNotEqual(condition) {
				updatedByOne := checkForUpdateByOne(sonar.Unparen(forStatement.Incrementor), forStatement.Statement)
				if updatedByOne != 0 {
					beginValue, hasBegin := getValue(init)
					endValue, hasEnd := getValue(condition)
					return hasBegin && hasEnd &&
						float64(updatedByOne) == mathSign(float64(endValue)-float64(beginValue))
				}
			}

			return false
		}

		isException := func(forStatement *ast.ForStatement) bool {
			return isNontrivialConditionException(forStatement) || isTrivialIteratorException(forStatement)
		}

		return rule.RuleListeners{
			ast.KindForStatement: func(node *ast.Node) {
				forStatement := node.AsForStatement()
				if forStatement.Condition == nil || forStatement.Incrementor == nil {
					return
				}
				condition := sonar.Unparen(forStatement.Condition)
				if operator, ok := equalityExpressionOperator(condition); ok &&
					isUpdateIncDec(sonar.Unparen(forStatement.Incrementor)) &&
					!isException(forStatement) {
					ctx.ReportNode(condition, buildReplaceOperatorMessage(operator))
				}
			},
		}
	},
}

// equalityExpressionOperator is `isEquality(expression)`; it returns the operator.
func equalityExpressionOperator(expression *ast.Node) (string, bool) {
	if sonar.IsESTreeBinaryExpression(expression) {
		return equalityOperator(expression.AsBinaryExpression().OperatorToken.Kind)
	}
	return "", false
}

func isUpdateIncDec(expression *ast.Node) bool {
	if isIncDec(expression) || isUpdateExpression(expression) {
		return true
	} else if sonar.IsSequenceExpression(expression) {
		binary := expression.AsBinaryExpression()
		return isUpdateIncDec(sonar.Unparen(binary.Left)) && isUpdateIncDec(sonar.Unparen(binary.Right))
	}
	return false
}

// isIncDec is `expression.type === 'AssignmentExpression' && ['+=', '-='].has(operator)`.
func isIncDec(expression *ast.Node) bool {
	if !sonar.IsAssignmentExpression(expression) {
		return false
	}
	switch expression.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindPlusEqualsToken, ast.KindMinusEqualsToken:
		return true
	}
	return false
}

// updateExpressionArgument is ESTree `UpdateExpression.argument` (unparenthesised).
func updateExpressionArgument(expression *ast.Node) (*ast.Node, bool) {
	switch expression.Kind {
	case ast.KindPrefixUnaryExpression:
		prefix := expression.AsPrefixUnaryExpression()
		if prefix.Operator == ast.KindPlusPlusToken || prefix.Operator == ast.KindMinusMinusToken {
			return sonar.Unparen(prefix.Operand), true
		}
	case ast.KindPostfixUnaryExpression:
		postfix := expression.AsPostfixUnaryExpression()
		return sonar.Unparen(postfix.Operand), true
	}
	return nil, false
}

func isUpdateExpression(expression *ast.Node) bool {
	_, ok := updateExpressionArgument(expression)
	return ok
}

// updateOperatorKind is `update.operator` of an UpdateExpression or AssignmentExpression.
func updateOperatorKind(update *ast.Node) ast.Kind {
	switch update.Kind {
	case ast.KindPrefixUnaryExpression:
		return update.AsPrefixUnaryExpression().Operator
	case ast.KindPostfixUnaryExpression:
		return update.AsPostfixUnaryExpression().Operator
	}
	return update.AsBinaryExpression().OperatorToken.Kind
}

func isNontrivialConditionException(forStatement *ast.ForStatement) bool {
	// If we reach this point, we know that test is an equality kind
	condition := sonar.Unparen(forStatement.Condition)
	var counters []string
	collectCounters(sonar.Unparen(forStatement.Incrementor), &counters)
	left := sonar.Unparen(condition.AsBinaryExpression().Left)
	if left.Kind != ast.KindIdentifier {
		return true
	}
	for _, counter := range counters {
		if counter == left.Text() {
			return false
		}
	}
	return true
}

func collectCounters(expression *ast.Node, counters *[]string) {
	var counter *ast.Node

	if isIncDec(expression) {
		counter = sonar.Unparen(expression.AsBinaryExpression().Left)
	} else if argument, ok := updateExpressionArgument(expression); ok {
		counter = argument
	} else if sonar.IsSequenceExpression(expression) {
		binary := expression.AsBinaryExpression()
		collectCounters(sonar.Unparen(binary.Left), counters)
		collectCounters(sonar.Unparen(binary.Right), counters)
	}

	if counter != nil && counter.Kind == ast.KindIdentifier {
		*counters = append(*counters, counter.Text())
	}
}

func isNotEqual(node *ast.Node) bool {
	if !sonar.IsESTreeBinaryExpression(node) {
		return false
	}
	switch node.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindExclamationEqualsEqualsToken, ast.KindExclamationEqualsToken:
		return true
	}
	return false
}

// getValue returns the number `getInteger` finds, ok false for undefined.
func getValue(node *ast.Node) (jsnum.Number, bool) {
	if isNotEqual(node) {
		return getInteger(sonar.Unparen(node.AsBinaryExpression().Right))
	} else if isOneVarDeclaration(node) {
		variable := node.AsVariableDeclarationList().Declarations.Nodes[0]
		return getInteger(sonar.Init(variable))
	} else if sonar.IsAssignmentExpression(node) {
		return getInteger(sonar.Unparen(node.AsBinaryExpression().Right))
	}
	return 0, false
}

func getInteger(node *ast.Node) (jsnum.Number, bool) {
	if node != nil && node.Kind == ast.KindNumericLiteral {
		return jsnum.FromString(node.Text()), true
	}
	return 0, false
}

func isOneVarDeclaration(node *ast.Node) bool {
	return node.Kind == ast.KindVariableDeclarationList && len(node.AsVariableDeclarationList().Declarations.Nodes) == 1
}

// isUpdateOnOneWithAssign is `isIncDec(expression) && right.type === 'Literal' && right.value === 1`.
func isUpdateOnOneWithAssign(expression *ast.Node) bool {
	if isIncDec(expression) {
		right := sonar.Unparen(expression.AsBinaryExpression().Right)
		return right.Kind == ast.KindNumericLiteral && float64(jsnum.FromString(right.Text())) == 1
	}
	return false
}

// mathSign is JS Math.sign.
func mathSign(value float64) float64 {
	switch {
	case math.IsNaN(value):
		return value
	case value > 0:
		return 1
	case value < 0:
		return -1
	}
	return value
}
