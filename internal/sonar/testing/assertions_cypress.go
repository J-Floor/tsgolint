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
// Go translation of SonarJS rules/helpers/assertions-cypress.ts at commit 7d097df4.
// Ported symbols (unexported): extractCypressChainAssertion,
// parseCypressComparisonString, extractCyWrapSubject, parseCypressPredicateString.
//
// DIVERGENCES:
//   - `parts[idx]` past the end of the array is `undefined` in JS; here it is "",
//     which, like undefined, matches none of the compared names.
//   - The predicate argument must be a StringLiteral (ESTree string Literal); a
//     template literal is not a Literal in ESTree either.

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// partAt is `parts[index]`, "" when out of range (JS: undefined).
func partAt(parts []string, index int) string {
	if index < 0 || index >= len(parts) {
		return ""
	}
	return parts[index]
}

// extractCypressChainAssertion covers Cypress chain assertions like
// `cy.wrap(value).should('be.true')` or `cy.wrap(value).and('be.null')`.
// The predicate is a Chai assertion string (dot-separated, optional `not.` prefix).
func extractCypressChainAssertion(node *ast.Node) *Assertion {
	if !isCallNode(node) || !sonar.IsMethodCall(node) {
		return nil
	}
	callee := sonar.Callee(node)
	property := sonar.MemberProperty(callee)
	if !sonar.IsIdentifier(property, "should", "and") {
		return nil
	}

	var predicateArg *ast.Node
	if arguments := node.Arguments(); len(arguments) > 0 {
		predicateArg = sonar.Unparen(arguments[0])
	}
	if !sonar.IsStringLiteral(predicateArg) {
		return nil
	}
	predicateValue := predicateArg.Text()

	subject := extractCyWrapSubject(sonar.MemberObject(callee))
	if subject == nil {
		return nil
	}

	if comparison, ok := parseCypressComparisonString(predicateValue); ok {
		expected := getArgumentAtIndex(node, 1)
		if expected == nil {
			return nil
		}
		return &Assertion{
			Style:      StyleCypress,
			Kind:       KindComparison,
			Comparison: comparison,
			Actual:     subject,
			Expected:   expected,
			Negated:    slices.Contains(strings.Split(predicateValue, "."), "not"),
			Node:       node,
			ReportNode: property,
		}
	}

	parsed := parseCypressPredicateString(predicateValue)
	if parsed == nil {
		return nil
	}

	return &Assertion{
		Style:      StyleCypress,
		Kind:       KindPredicate,
		Predicate:  parsed.predicate,
		Actual:     subject,
		Negated:    parsed.negated,
		Node:       node,
		ReportNode: subject,
	}
}

// parseCypressComparisonString returns the CypressComparison ('strict' | 'deep'),
// ok=false for TS null.
func parseCypressComparisonString(predicate string) (AssertionComparison, bool) {
	parts := strings.Split(predicate, ".")
	idx := 0
	if partAt(parts, idx) == "not" {
		idx++
	}
	if partAt(parts, idx) == "deep" && partAt(parts, idx+1) == "equal" {
		return ComparisonDeep, true
	}
	if partAt(parts, idx) == "equal" {
		return ComparisonStrict, true
	}
	return "", false
}

func extractCyWrapSubject(node *ast.Node) *ast.Node {
	if isCallExpression(node) && sonar.IsMethodCall(node) {
		callee := sonar.Callee(node)
		if sonar.IsIdentifier(sonar.MemberObject(callee), "cy") && sonar.IsIdentifier(sonar.MemberProperty(callee), "wrap") {
			return getArgumentAtIndex(node, 0)
		}
		return extractCyWrapSubject(sonar.MemberObject(callee))
	}
	if isMemberExpression(node) && !sonar.IsComputedMember(node) {
		return extractCyWrapSubject(sonar.MemberObject(node))
	}
	return nil
}

func parseCypressPredicateString(predicate string) *chaiPredicate {
	parts := strings.Split(predicate, ".")
	idx := 0

	negated := partAt(parts, idx) == "not"
	if negated {
		idx++
	}

	if partAt(parts, idx) == "be" {
		idx++
	}

	result := getChaiPropertyPredicate(partAt(parts, idx))
	if result == nil {
		return nil
	}
	return &chaiPredicate{predicate: result.predicate, negated: negated}
}
