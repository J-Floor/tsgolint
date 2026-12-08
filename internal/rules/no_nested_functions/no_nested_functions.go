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
// Go translation of SonarJS rules/S2004/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2004/javascript
//
// DIVERGENCES:
//   - `:function` / `:function:exit` are registered on every function-like TS kind
//     and guarded with sonar.IsFunctionNode (bodiless overloads are skipped, as ESLint
//     never visits them as functions). A method, accessor or constructor is its ESTree
//     FunctionExpression (CONTRACT.md), so its ESTree parent is the class or object
//     literal, never a CallExpression.
//   - The options are one object (not a one-element array); see options.go.
//   - The only message has the rule-local id "message".
//   - The nested stack is a local of Run, not shared state.

package no_nested_functions

import (
	"fmt"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// isTestFrameworkCallback checks if a function is a callback argument to a test
// framework function. For example: describe("test", () => { ... }) or
// it("should work", function() { ... })
func isTestFrameworkCallback(node *ast.Node) bool {
	parent := sonar.ESTreeParent(node)
	if parent == nil || parent.Kind != ast.KindCallExpression {
		return false
	}
	return sonartesting.IsTestFrameworkCall(parent)
}

var NoNestedFunctionsRule = rule.Rule{
	Name: "no-nested-functions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoNestedFunctionsOptions](options, "no-nested-functions")
		max := opts.Threshold
		var nestedStack []*ast.Node

		onFunction := func(fn *ast.Node) {
			if !sonar.IsFunctionNode(fn) {
				return
			}

			// Don't count test framework callbacks toward nesting depth
			if isTestFrameworkCallback(fn) {
				return
			}

			nestedStack = append(nestedStack, fn)
			if len(nestedStack) == max+1 {
				secondaries := nestedStack[:len(nestedStack)-1]
				loc := sonar.GetMainFunctionTokenLocation(ctx.SourceFile, fn, sonar.GetParent(ctx, fn))
				secondaryLocations := make([]sonar.IssueLocation, 0, len(secondaries))
				for _, n := range secondaries {
					secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocationRange(
						sonar.GetMainFunctionTokenLocation(ctx.SourceFile, n, sonar.GetParent(ctx, n)),
						"Nesting +1",
					))
				}
				sonar.Report(
					ctx,
					sonar.ReportDescriptor{
						Loc: &loc,
						Message: rule.RuleMessage{
							Id:          "message",
							Description: fmt.Sprintf("Refactor this code to not nest functions more than %d levels deep.", max),
						},
					},
					secondaryLocations,
				)
			}
		}

		onFunctionExit := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) {
				return
			}
			// Only pop if we pushed (i.e., current node is on the stack)
			if len(nestedStack) > 0 && nestedStack[len(nestedStack)-1] == node {
				nestedStack = nestedStack[:len(nestedStack)-1]
			}
		}

		listeners := rule.RuleListeners{}
		for _, kind := range []ast.Kind{
			ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
			ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor,
		} {
			listeners[kind] = onFunction
			listeners[rule.ListenerOnExit(kind)] = onFunctionExit
		}
		return listeners
	},
}
