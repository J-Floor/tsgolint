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
// Go translation of SonarJS rules/helpers/testing/sinon.ts (master @ 7d097df4).
//
// Ported symbols: isAssertion (unexported: isAssertUsage, isFQNAssertion,
// extractFQNforCallExpression).
// Not ported: isTSAssertion (no caller: only reachable through
// isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Named SinonIsAssertion (flat package namespace).

package sonartesting

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// SinonIsAssertion is the Go form of `isAssertion(context, node)` of sinon.ts:
// assert.<expr>(), sinon.assert.<expr>().
func SinonIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
	return ok && isSinonFQNAssertion(fqn)
}

func isSinonFQNAssertion(fqn string) bool {
	if fqn == "" {
		return false
	}
	names := strings.Split(fqn, ".")
	return len(names) == 3 && names[0] == "sinon" && names[1] == "assert"
}
