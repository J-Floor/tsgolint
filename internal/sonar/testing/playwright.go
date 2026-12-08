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
// Go translation of SonarJS rules/helpers/testing/playwright.ts (master @ 7d097df4).
//
// Ported symbols: isDescribe, isSkippedTest, isExpectFqn (EXPECT_FQN_ROOTS and
// describeModifiers are unexported read-only tables), plus the local port of
// hasStringFirstArgument (helpers/ast.ts, CONTRACT.md section 10).
//
// DIVERGENCES:
//   - Names are prefixed with Playwright (flat package namespace).
//   - PlaywrightIsExpectFqn takes a plain string: "" stands for TS null/undefined
//     (no real fully qualified name is empty).
//   - `node.type === 'MemberExpression'` on a child is the chain-aware
//     isMemberExpression of expect_call_chain.go.

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var playwrightDescribeModifiers = []string{"parallel", "serial"}

var playwrightExpectFqnRoots = []string{
	"@playwright.test.test.expect", // test.expect alias
	"@playwright.test.expect",      // import { expect } from '@playwright/test'
}

// PlaywrightIsDescribe is the Go form of `isDescribe(node)`; node may be nil.
func PlaywrightIsDescribe(node *ast.Node) bool {
	if node == nil || !isMemberExpression(node) || sonar.IsComputedMember(node) {
		return false
	}

	object, property := sonar.MemberObject(node), sonar.MemberProperty(node)
	return (sonar.IsIdentifier(object, "test") && sonar.IsIdentifier(property, "describe")) ||
		(sonar.IsIdentifier(property, playwrightDescribeModifiers...) && PlaywrightIsDescribe(object))
}

// PlaywrightIsSkippedTest is the Go form of `isSkippedTest(node)` of playwright.ts.
func PlaywrightIsSkippedTest(node *ast.Node) bool {
	if !hasStringFirstArgument(node) {
		return false
	}
	// Definition-style calls start with a title. Suites can include modifiers like `parallel`.
	callee := sonar.Callee(node)
	return sonar.IsMethodInvocation(node, "test", "skip", 0) ||
		(isMemberExpression(callee) &&
			!sonar.IsComputedMember(callee) &&
			sonar.IsIdentifier(sonar.MemberProperty(callee), "skip") &&
			PlaywrightIsDescribe(sonar.MemberObject(callee)))
}

// PlaywrightIsExpectFqn is the Go form of `isExpectFqn(fqn)`.
//
// Prefix match covers static helpers like `.soft`, `.poll`, and `.configure`.
// `.replaceAll('/', '.')` normalizes the scoped-package slash that
// getFullyQualifiedNameTS preserves (e.g. '@playwright/test') while ESTree FQNs use dots.
func PlaywrightIsExpectFqn(fqn string) bool {
	if fqn == "" {
		return false
	}
	normalized := strings.ReplaceAll(fqn, "/", ".")
	return slices.ContainsFunc(playwrightExpectFqnRoots, func(root string) bool {
		return normalized == root || strings.HasPrefix(normalized, root+".")
	})
}

// hasStringFirstArgument is the Go form of `hasStringFirstArgument(node)`
// (helpers/ast.ts, not in internal/sonar): the call's first argument is a string
// literal or a template literal.
func hasStringFirstArgument(node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	arguments := node.Arguments()
	if len(arguments) == 0 {
		return false
	}
	first := sonar.Unparen(arguments[0])
	return sonar.IsStringLiteral(first) || sonar.IsTemplateLiteral(first)
}
