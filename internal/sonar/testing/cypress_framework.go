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
// Go translation of SonarJS rules/helpers/testing/cypress.ts (master @ 7d097df4).
//
// Ported symbols: isAssertion, chainStartsWithCy (unexported: ASSERTION_METHODS,
// resolvesToCy).
// Not ported: isTSAssertion, tsChainStartsWithCy (no caller: only reachable through
// isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Names are prefixed (CypressIsAssertion, CypressChainStartsWithCy) in the flat
//     package namespace; assertions_cypress.go holds assertions-cypress.ts.
//   - ESTree ChainExpression has no node of its own: the `ChainExpression` branches of
//     chainStartsWithCy and resolvesToCy recurse into the expression they wrap, which
//     is what the Go code does when it meets the inner call or member.
//   - `helper.async || helper.generator` is the function flags of the helper node.
//   - resolveSingleWriteExpression and resolveLocalHelper are the local ports in ava.go.

package sonartesting

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var cypressAssertionMethods = []string{"should", "and"}

// CypressIsAssertion is the Go form of `isAssertion(context, node)` of cypress.ts.
// Detects Cypress assertion calls on the global `cy` chain, e.g.
// `cy.get('selector').should('be.visible')`,
// `cy.contains('text').and('have.attr', 'href')`,
// `cy.intercept(...).as(...); cy.wait('@alias').its('foo').should(...)`.
func CypressIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	callee := sonar.Callee(node)
	if !isMemberExpression(callee) || sonar.IsComputedMember(callee) {
		return false
	}
	if !sonar.IsIdentifier(sonar.MemberProperty(callee), cypressAssertionMethods...) {
		return false
	}
	object := sonar.MemberObject(callee)
	return CypressChainStartsWithCy(object) || resolvesToCy(ctx, object, map[*ast.Node]struct{}{})
}

// CypressChainStartsWithCy is the Go form of `chainStartsWithCy(node)` of cypress.ts.
func CypressChainStartsWithCy(node *ast.Node) bool {
	if sonar.IsIdentifier(node, "cy") {
		return true
	}
	if sonar.IsMemberExpression(node) {
		return CypressChainStartsWithCy(sonar.MemberObject(node))
	}
	if isCallNode(node) {
		return CypressChainStartsWithCy(sonar.Callee(node))
	}
	return false
}

// isAsyncOrGenerator is `fn.async || fn.generator` for a function-like node.
func isAsyncOrGenerator(fn *ast.Node) bool {
	return ast.GetFunctionFlags(fn)&(ast.FunctionFlagsAsync|ast.FunctionFlagsGenerator) != 0
}

// resolvesToCy follows stable local aliases and simple factory returns without
// treating selection as assertion.
func resolvesToCy(ctx rule.RuleContext, node *ast.Node, visiting map[*ast.Node]struct{}) bool {
	node = resolveSingleWriteExpression(ctx, node)
	if _, ok := visiting[node]; ok {
		return false
	}
	visiting[node] = struct{}{}
	if sonar.IsIdentifier(node, "cy") {
		variable := sonar.GetVariableFromName(ctx, node.Text(), node)
		return variable == nil || len(variable.Defs) == 0
	}
	if sonar.IsMemberExpression(node) {
		return resolvesToCy(ctx, sonar.MemberObject(node), visiting)
	}
	if !isCallNode(node) {
		return false
	}
	callee := sonar.Callee(node)
	if sonar.IsMemberExpression(callee) {
		return resolvesToCy(ctx, sonar.MemberObject(callee), visiting)
	}
	if !sonar.IsIdentifier(callee) {
		return false
	}
	helper := resolveLocalHelper(ctx, callee)
	if helper == nil || isAsyncOrGenerator(helper) {
		return false
	}
	returned := sonar.GetReturnedExpression(helper)
	return returned != nil && resolvesToCy(ctx, returned, visiting)
}
