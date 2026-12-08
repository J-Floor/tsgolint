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
// Go translation of SonarJS rules/helpers/testing/mocha.ts (master @ 7d097df4).
//
// Ported symbols: TestCase, isTestConstruct, extractTestCase, isTestCase,
// isDescribeCase, isLifecycleHook (LIFECYCLE_HOOK_CONSTRUCTS, TEST_CONSTRUCTS and
// TEST_CASE_CONSTRUCTS are unexported read-only tables).
//
// DIVERGENCES:
//   - IsTestConstruct(node, constructs): the TS default parameter
//     (`constructs = TEST_CONSTRUCTS`) applies to `undefined`, which is a nil slice
//     in Go. An explicit empty, non-nil slice matches nothing, as in TS.
//   - Go has a flat namespace in package sonartesting, so TS names that exist in
//     several framework files are prefixed (see ava.go): `extractTestCase` of
//     mocha.ts keeps the plain name ExtractTestCase.
//   - `node.callee.type === 'MemberExpression'` is the chain-aware isMemberExpression
//     (`(describe?.only)(...)` has a ChainExpression callee in ESTree).
//   - `node.type === 'CallExpression'` is isCallNode (expect_call_chain.go): the
//     node is a listener node or a parent, never a ChainExpression child.
//   - `isIdentifier(node.callee.property, 'only', 'skip')` does not check
//     `computed` in TS, and neither does the Go code (`describe[only]()` matches).
//   - FUNCTION_NODES.includes(callback.type) is sonar.IsFunctionNode on the
//     unparenthesised argument (the only function nodes an argument can be are
//     function expressions and arrow functions).

package sonartesting

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var lifecycleHookConstructs = []string{"before", "after", "beforeAll", "afterAll", "beforeEach", "afterEach"}

var testConstructs = append([]string{"describe", "context", "it", "specify"}, lifecycleHookConstructs...)

var testCaseConstructs = []string{"it", "specify", "test"}

// TestCase is the Go form of the `TestCase` interface: the callee of the test
// declaration and its callback function node.
type TestCase struct {
	Node     *ast.Node
	Callback *ast.Node
}

// IsTestConstruct is the Go form of `isTestConstruct(node, constructs)`. A nil
// constructs slice stands for the TS default (describe, context, it, specify and
// the lifecycle hooks).
func IsTestConstruct(node *ast.Node, constructs []string) bool {
	if constructs == nil {
		constructs = testConstructs
	}
	return slices.ContainsFunc(constructs, func(construct string) bool {
		if !isCallNode(node) {
			return false
		}
		callee := sonar.Callee(node)
		return sonar.IsIdentifier(callee, construct) ||
			(isMemberExpression(callee) &&
				sonar.IsIdentifier(sonar.MemberObject(callee), construct) &&
				sonar.IsIdentifier(sonar.MemberProperty(callee), "only", "skip"))
	})
}

// ExtractTestCase is the Go form of `extractTestCase(node)`; nil stands for TS null.
func ExtractTestCase(node *ast.Node) *TestCase {
	if IsTestCase(node) {
		arguments := node.Arguments()
		if len(arguments) >= 2 {
			callback := sonar.Unparen(arguments[1])
			if sonar.IsFunctionNode(callback) {
				return &TestCase{Node: sonar.Callee(node), Callback: callback}
			}
		}
	}
	return nil
}

// IsTestCase is the Go form of `isTestCase(node)`: the node is an `it`, `specify`
// or `test` call, possibly `.only` or `.skip`.
func IsTestCase(node *ast.Node) bool {
	return IsTestConstruct(node, testCaseConstructs)
}

// IsDescribeCase is the Go form of `isDescribeCase(node)`.
func IsDescribeCase(node *ast.Node) bool {
	return IsTestConstruct(node, []string{"describe", "context"})
}

// IsLifecycleHook is the Go form of `isLifecycleHook(node)`.
func IsLifecycleHook(node *ast.Node) bool {
	return IsTestConstruct(node, lifecycleHookConstructs)
}
