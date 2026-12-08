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
// Go translation of SonarJS rules/helpers/testing/uvu.ts (master @ 7d097df4).
//
// Ported symbols: isAssertion (unexported: ASSERT_METHOD_NAMES,
// NEGATED_ASSERT_METHOD_NAMES, isFQNAssertion).
// Not ported: isTSAssertion (no caller: only reachable through
// isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Named UvuIsAssertion (flat package namespace).

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// The documented `uvu/assert` API: https://github.com/lukeed/uvu/blob/master/docs/api.assert.md
// `is` and `not` are absent because both are handled on their own in isUvuFQNAssertion:
// they are callable *and* carry sub-assertions (`is.not`, `not.equal`, ...).
var uvuAssertMethodNames = []string{
	"equal",
	"fixture",
	"instance",
	"match",
	"ok",
	"snapshot",
	"throws",
	"type",
	"unreachable",
}

// `not.*` mirrors the positive methods, including `not.ok`, an alias of `not` itself,
// except `unreachable`, which has no negated form.
var uvuNegatedAssertMethodNames = slices.DeleteFunc(slices.Clone(uvuAssertMethodNames), func(name string) bool {
	return name == "unreachable"
})

// UvuIsAssertion is the Go form of `isAssertion(context, node)` of uvu.ts.
func UvuIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
	return ok && isUvuFQNAssertion(fqn)
}

func isUvuFQNAssertion(fqn string) bool {
	normalized := strings.ReplaceAll(fqn, "/", ".")
	const prefix = "uvu.assert."
	if !strings.HasPrefix(normalized, prefix) {
		return false
	}

	parts := strings.Split(normalized[len(prefix):], ".")
	if parts[0] == "default" {
		parts = parts[1:]
	}
	first := partAt(parts, 0)
	if first == "is" {
		return len(parts) == 1 || (len(parts) == 2 && parts[1] == "not")
	}
	if first == "not" {
		return len(parts) == 1 || (len(parts) == 2 && slices.Contains(uvuNegatedAssertMethodNames, parts[1]))
	}
	return len(parts) == 1 && slices.Contains(uvuAssertMethodNames, first)
}
