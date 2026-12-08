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
// Go translation of SonarJS rules/S8998/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S8998/javascript
//
// DIVERGENCES:
//   - The `CallExpression` listener is the KindCallExpression listener. The callee
//     (an inner call), its callee (a member), the dataset and the reference
//     identifiers are read unparenthesised (ESTree has no parenthesis nodes).
//   - ESTree `ChainExpression`: where the TS tests `node.callee.type !==
//     'CallExpression'` or `callee.type !== 'MemberExpression'`, a ChainExpression
//     (`(a?.each([]))(...)`, `(a?.each)([])(...)`) fails the test. Go checks
//     sonar.HasChainExpressionParent on the unparenthesised inner call / member.
//   - `import(...)` (ESTree ImportExpression) is never a CallExpression with a
//     CallExpression callee, so it needs no explicit guard.
//   - `range?.[0]` is `undefined` only for synthetic nodes in ESLint; Go nodes
//     always have a position, so the `undefined` branches are dropped. The start
//     is the trimmed node start (utils.TrimNodeTextRange), equal to the ESTree one.
//   - A reported dataset in parentheses is reported without them (ESTree range).
//   - The message id is the TS one, `emptyDataset`.

package no_empty_parameterized_test_dataset

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildEmptyDatasetMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "emptyDataset",
		Description: "This parameterized test has no cases, so its body never runs.",
	}
}

var NoEmptyParameterizedTestDatasetRule = rule.Rule{
	Name: "no-empty-parameterized-test-dataset",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		activeFrameworks := sonartesting.GetParameterizedTestFrameworks(ctx)

		if !activeFrameworks.Bun && !activeFrameworks.Jest && !activeFrameworks.Vitest {
			return rule.RuleListeners{}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				dataset := getDataset(node)
				if dataset == nil ||
					!sonartesting.HasSupportedParameterizedCallback(ctx, node) ||
					len(node.Arguments()) < 2 ||
					!sonartesting.IsSupportedParameterizedDeclaration(ctx, node, activeFrameworks) {
					return
				}

				if isEmptyArray(dataset) || isKnownEmptyDataset(ctx, dataset) {
					ctx.ReportNode(dataset, buildEmptyDatasetMessage())
				}
			},
		}
	},
}

// getDataset returns the unparenthesised first argument of the `.each(...)` call
// that is the callee of node, or nil.
func getDataset(node *ast.Node) *ast.Node {
	inner := sonar.Callee(node)
	if inner == nil || inner.Kind != ast.KindCallExpression || sonar.HasChainExpressionParent(inner) {
		return nil
	}

	callee := sonar.Callee(inner)
	args := inner.Arguments()
	if callee == nil ||
		callee.Kind != ast.KindPropertyAccessExpression ||
		sonar.HasChainExpressionParent(callee) ||
		!sonar.IsIdentifier(callee.Name(), "each") ||
		len(args) == 0 {
		return nil
	}

	dataset := sonar.Unparen(args[0])
	if dataset.Kind == ast.KindSpreadElement {
		return nil
	}
	return dataset
}

func isEmptyArray(node *ast.Node) bool {
	if node == nil {
		return false
	}

	unwrapped := sonar.UnwrapTypeScriptExpression(node)
	return unwrapped.Kind == ast.KindArrayLiteralExpression && len(unwrapped.AsArrayLiteralExpression().Elements.Nodes) == 0
}

func startOf(ctx rule.RuleContext, node *ast.Node) int {
	return utils.TrimNodeTextRange(ctx.SourceFile, node).Pos()
}

func isKnownEmptyDataset(ctx rule.RuleContext, dataset *ast.Node) bool {
	if !sonar.IsIdentifier(dataset) {
		return false
	}

	scope := sonar.GetScope(ctx, dataset)
	variable := sonar.GetVariableFromScope(scope, dataset.Text())
	if variable == nil || variable.Scope.VariableScope != scope.VariableScope {
		return false
	}

	datasetStart := startOf(ctx, dataset)

	var writes []*sonar.Reference
	for _, reference := range variable.References {
		writeStart := startOf(ctx, reference.Identifier)
		if reference.IsWrite() &&
			(writeStart < datasetStart || reference.From.VariableScope != variable.Scope.VariableScope) {
			writes = append(writes, reference)
		}
	}
	if len(writes) != 1 || !isEmptyArray(writes[0].WriteExpr) {
		return false
	}

	return hasNoInterveningReference(ctx, variable, writes[0], dataset)
}

func hasNoInterveningReference(ctx rule.RuleContext, variable *sonar.Variable, write *sonar.Reference, dataset *ast.Node) bool {
	writeStart := startOf(ctx, write.Identifier)
	datasetStart := startOf(ctx, dataset)
	if writeStart >= datasetStart {
		return false
	}

	for _, reference := range variable.References {
		start := startOf(ctx, reference.Identifier)
		if reference != write &&
			reference.Identifier != dataset &&
			(reference.From.VariableScope != variable.Scope.VariableScope ||
				(writeStart < start && start < datasetStart)) {
			return false
		}
	}
	return true
}
