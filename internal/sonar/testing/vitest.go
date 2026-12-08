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
// Go translation of SonarJS rules/helpers/testing/vitest.ts (master @ 7d097df4).
//
// Ported symbols: isSkippedTest, isAssertion, TYPE_LEVEL_ROOTS (unexported:
// SKIP_FUNCTIONS, ASSERTION_ROOTS, NON_ASSERTION_EXPECT_MEMBERS, isFQNAssertion,
// extractFQNforCallExpression).
// Not ported: isTSAssertion and isTSSetupCall (no caller: only reachable through
// isTypeScriptAssertionEvidence, which no ported rule calls; they differ from the
// ESTree twins only in how the fully qualified name is computed).
//
// DIVERGENCES:
//   - Names are prefixed with Vitest (flat package namespace).
//   - TYPE_LEVEL_ROOTS is the exported read-only slice VitestTypeLevelRoots.
//   - `node.type !== 'CallExpression'` is isCallNode (the node is a listener node).

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var vitestSkipFunctions = []string{"it", "test", "describe", "suite"}

// VitestTypeLevelRoots is the Go form of `TYPE_LEVEL_ROOTS`: Vitest's compile-time
// type checks, never executed at runtime, idiomatic at top level in .test-d.ts
// files, so rules about assertion placement must not flag them. Treat it as
// read-only.
var VitestTypeLevelRoots = []string{"vitest.expectTypeOf", "vitest.assertType"}

// The set of valid matchers is open (custom matchers, matchers called on a stored
// result), so we cannot enumerate them. Instead, we match anything under these
// roots and then exclude the few non-assertion members below.
var vitestAssertionRoots = append([]string{"bun:test.expect", "vitest.expect"}, VitestTypeLevelRoots...)

// Static helpers on `expect` that share the `vitest.expect` root but configure or
// declare rather than assert. This set IS closed, so we carve it out by name.
var vitestNonAssertionExpectMembers = []string{
	"extend",
	"addEqualityTesters",
	"addSnapshotSerializer",
	"getState",
	"setState",
	"assertions",
	"hasAssertions",
}

// VitestIsSkippedTest is the Go form of `isSkippedTest(node)` of vitest.ts.
func VitestIsSkippedTest(node *ast.Node) bool {
	return slices.ContainsFunc(vitestSkipFunctions, func(name string) bool {
		return sonar.IsMethodInvocation(node, name, "skip", 0)
	})
}

// VitestIsAssertion is the Go form of `isAssertion(context, node)` of vitest.ts.
func VitestIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
	return ok && isVitestFQNAssertion(fqn)
}

func isVitestFQNAssertion(fqn string) bool {
	if fqn == "" || !slices.ContainsFunc(vitestAssertionRoots, func(root string) bool {
		return fqn == root || strings.HasPrefix(fqn, root+".")
	}) {
		return false
	}
	parts := strings.Split(fqn, ".")
	namespace, member := "", ""
	if len(parts) > 1 {
		namespace = parts[1]
	}
	if len(parts) > 2 {
		member = parts[2]
	}
	return !(namespace == "expect" && slices.Contains(vitestNonAssertionExpectMembers, member))
}
