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
// Go translation of SonarJS rules/helpers/testing/chai.ts (master @ 7d097df4).
//
// Ported symbols: isAssertion (unexported: isAssertUsage, isExpectUsage,
// isShouldUsage, extractFQNforCallExpression).
// Not ported: isImported (no caller), isTSAssertion (no caller: only reachable
// through isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Named ChaiIsAssertion (flat package namespace; assertions_chai.go holds the
//     structural extractor of assertions-chai.ts).
//   - `isShouldUsage` tests a listener node: `node.type === 'MemberExpression'` is
//     sonar.IsMemberExpression. As in TS, `computed` is not checked.

package sonartesting

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// ChaiIsAssertion is the Go form of `isAssertion(context, node)` of chai.ts.
func ChaiIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	return chaiIsAssertUsage(ctx, node) || chaiIsExpectUsage(ctx, node) || chaiIsShouldUsage(node)
}

func chaiIsAssertUsage(ctx rule.RuleContext, node *ast.Node) bool {
	// assert(), assert.<expr>(), chai.assert(), chai.assert.<expr>()
	fqn, ok := chaiFQNforCallExpression(ctx, node)
	if !ok || fqn == "" {
		return false
	}
	names := strings.Split(fqn, ".")
	return names[0] == "chai" && len(names) > 1 && names[1] == "assert"
}

func chaiIsExpectUsage(ctx rule.RuleContext, node *ast.Node) bool {
	// expect(), chai.expect()
	fqn, ok := chaiFQNforCallExpression(ctx, node)
	return ok && fqn == "chai.expect"
}

func chaiIsShouldUsage(node *ast.Node) bool {
	// <expr>.should.<expr>
	return sonar.IsMemberExpression(node) && sonar.IsIdentifier(sonar.MemberProperty(node), "should")
}

func chaiFQNforCallExpression(ctx rule.RuleContext, node *ast.Node) (string, bool) {
	if !isCallNode(node) {
		return "", false
	}
	return sonar.GetFullyQualifiedName(ctx, node)
}
