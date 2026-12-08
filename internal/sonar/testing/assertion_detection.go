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
// Go translation of SonarJS rules/helpers/testing/assertion-detection.ts (master @ 7d097df4).
//
// Ported symbols: isGlobalExpectAssertion, isNodeAssertAssertion (unexported:
// GLOBAL_EXPECT_NAMES, NODE_ASSERT_MODULES).
// Not ported: hasSupportedTestFramework, isTypeLevelAssertion, isIncompleteShouldAccess,
// isChaiShouldTSAssertion, isGlobalTSExpectAssertion, isNodeAssertTSAssertion (no
// caller: S8785 only reaches isAssertionEvidence, which uses the two ESTree
// detectors; the TS ones are only reachable through isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Names are prefixed (IsGlobalExpectAssertion, IsNodeAssertAssertion) in the flat
//     package namespace.
//   - `node.type !== 'CallExpression'` is isCallNode (the node is a listener node).
//   - Walking `current.type === 'MemberExpression'` uses isMemberExpression (a
//     parenthesised chain `(a?.b).c` stops at the ChainExpression, as in ESTree).

package sonartesting

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// Known global `expect*(...)` entry points: the universal `expect`, Jasmine's
// `expectAsync`, rxjs marble testing's `expectObservable`/`expectSubscriptions`, and
// vitest's `expectTypeOf`. Matched by exact name (not an `expect`-prefix) so
// unrelated identifiers such as `expectation(...)` or `expected(...)` in production
// code are not treated as assertions. Read-only.
var globalExpectNames = map[string]struct{}{
	"expect":              {},
	"expectAsync":         {},
	"expectObservable":    {},
	"expectSubscriptions": {},
	"expectTypeOf":        {},
}

var assertionDetectionNodeAssertModules = []string{"assert", "assert/strict", "node:assert", "node:assert/strict"}

// IsGlobalExpectAssertion is the Go form of `isGlobalExpectAssertion(context, node)`
// of assertion-detection.ts. Checks if the node matches the pattern
// expectX(...).method() where expectX is one of the known global expect entry points
// or a Playwright `expect(...)` entry point, and method is a chained property access
// with a method call (e.g. .toBe(), .toEqual(), .not.toBe()). node must be a call.
func IsGlobalExpectAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	callee := sonar.Callee(node)
	if !isMemberExpression(callee) {
		return false
	}

	// Walk up the chain of member expressions to find the innermost call expression
	// This handles: expect(...).toBe() as well as expect(...).not.toBe()
	// Also handles: expectObservable(...).toBe(...), expectSubscriptions(...).toBe(...), etc.
	current := sonar.MemberObject(callee)
	for isMemberExpression(current) {
		current = sonar.MemberObject(current)
	}

	if !isCallExpression(current) {
		return false
	}

	innerCall := current
	innerCallee := sonar.Callee(innerCall)
	if sonar.IsIdentifier(innerCallee) {
		if _, ok := globalExpectNames[innerCallee.Text()]; ok {
			return true
		}
	}
	fqn, _ := sonar.GetFullyQualifiedName(ctx, innerCallee)
	return PlaywrightIsExpectFqn(fqn)
}

// IsNodeAssertAssertion is the Go form of `isNodeAssertAssertion(context, node)` of
// assertion-detection.ts: whether node is a call rooted at the node `assert` module,
// `assert(...)` itself or any of its methods.
func IsNodeAssertAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	if !sonar.ImportsModule(ctx, assertionDetectionNodeAssertModules) {
		return false
	}
	fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
	if !ok {
		return false
	}
	root, _, _ := strings.Cut(fqn, ".")
	return root == "assert"
}
