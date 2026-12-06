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
// Go translation of SonarJS rules/helpers/assertions-chai.ts at commit 7d097df4.
// Ported symbols (unexported): extractChaiAssertion, extractChaiAssertAssertion,
// getChaiAssertComparison, getChaiAssertCall, isGlobalAssertReference,
// getChaiAssertMethodFromFqn, getChaiAssertMethodFromName, getChaiAssertPredicate,
// extractChaiExpectCallAssertion, extractChaiExpectPropertyAssertion,
// extractChaiExpectChain, isChaiExpectCall, extractChaiShouldCallAssertion,
// extractChaiShouldPropertyAssertion, extractChaiShouldChain, extractMemberChain,
// getChaiComparison.
//
// DIVERGENCES:
//   - The `ChaiAssertMethod` union is a plain string; "" stands for TS null.
//   - `const [, , method] = fqn.split('.')` reads index 2 only when it exists
//     (JS: undefined, then defaulted to 'assert').
//   - isGlobalAssertReference relies on sonar's scope model: a global `assert` is
//     either unresolved (nil) or a builtin global without definitions (checker
//     resolves it to a .d.ts declaration, e.g. with @types/node or @types/chai);
//     both give true, as ESLint's globals do. getFullyQualifiedName on such a
//     builtin `assert` may however return "assert.xxx" where ESLint (without that
//     global configured) returns null; see sonar CONTRACT.md section 11.
//   - Chain walks stop at an outermost optional chain reached as a child, where ESTree
//     has a ChainExpression (see expect_call_chain.go).

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// https://www.chaijs.com/api/assert/
// `equal` / `notEqual` use `==` while `strictEqual` / `notStrictEqual` use `===`; both are still
// trivially decidable when one side is a freshly-created reference.
type chaiAssertMethod = string

// extractChaiAssertion is the Go form of `extractChaiAssertion(context, node, allowGlobal)`.
func extractChaiAssertion(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) *Assertion {
	// chai supports three assertion styles:
	// assert-style (`assert.strictEqual(value, value)`)
	// expect-style (`expect(value).toBeTruthy()`)
	// should-style (`value.should.be.truthy`)
	if isCallNode(node) {
		if assertion := extractChaiAssertAssertion(ctx, node, allowGlobal); assertion != nil {
			return assertion
		}
		if assertion := extractChaiExpectCallAssertion(ctx, node, allowGlobal); assertion != nil {
			return assertion
		}
		return extractChaiShouldCallAssertion(node)
	}

	if sonar.IsMemberExpression(node) {
		if assertion := extractChaiExpectPropertyAssertion(ctx, node, allowGlobal); assertion != nil {
			return assertion
		}
		return extractChaiShouldPropertyAssertion(node)
	}

	return nil
}

// extractChaiAssertAssertion covers Chai's assert style assertions like
// `assert.strictEqual(value, value)` or `assert.ok(value)`
func extractChaiAssertAssertion(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) *Assertion {
	assertCall := getChaiAssertCall(ctx, node, allowGlobal)
	if assertCall == nil {
		return nil
	}

	if predicate := getChaiAssertPredicate(assertCall.method); predicate != nil {
		actual := getArgumentAtIndex(node, 0)
		if actual == nil {
			return nil
		}
		return &Assertion{
			Style:      StyleChaiAssert,
			Kind:       KindPredicate,
			Predicate:  predicate.predicate,
			Actual:     actual,
			Negated:    predicate.negated,
			Node:       node,
			ReportNode: actual,
		}
	}

	actual := getArgumentAtIndex(node, 0)
	expected := getArgumentAtIndex(node, 1)
	if actual == nil || expected == nil {
		return nil
	}

	return &Assertion{
		Style:      StyleChaiAssert,
		Kind:       KindComparison,
		Comparison: getChaiAssertComparison(assertCall.method),
		Actual:     actual,
		Expected:   expected,
		Negated:    strings.HasPrefix(assertCall.method, "not"),
		Node:       node,
		ReportNode: assertCall.reportNode,
	}
}

func getChaiAssertComparison(method chaiAssertMethod) AssertionComparison {
	switch method {
	case "equal", "notEqual":
		return ComparisonLoose
	case "deepEqual", "notDeepEqual":
		return ComparisonDeep
	default:
		return ComparisonStrict
	}
}

type chaiAssertCall struct {
	method     chaiAssertMethod
	reportNode *ast.Node
}

func getChaiAssertCall(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) *chaiAssertCall {
	callee := sonar.Callee(node)
	fqn, hasFqn := sonar.GetFullyQualifiedName(ctx, callee)
	if fqnMethod := getChaiAssertMethodFromFqn(fqn, hasFqn); fqnMethod != "" {
		return &chaiAssertCall{method: fqnMethod, reportNode: callee}
	}

	if allowGlobal &&
		sonar.IsIdentifier(callee, "assert") &&
		isGlobalAssertReference(ctx, node) {
		return &chaiAssertCall{method: "assert", reportNode: callee}
	}

	if allowGlobal &&
		sonar.IsMethodCall(node) &&
		sonar.IsIdentifier(sonar.MemberObject(callee), "assert") &&
		isGlobalAssertReference(ctx, node) {
		property := sonar.MemberProperty(callee)
		if method := getChaiAssertMethodFromName(property.Text()); method != "" {
			return &chaiAssertCall{method: method, reportNode: property}
		}
	}

	return nil
}

// Chai global `assert` should not steal calls from a locally-bound `assert`
// such as `import assert from 'node:assert'`.
func isGlobalAssertReference(ctx rule.RuleContext, node *ast.Node) bool {
	variable := sonar.GetVariableFromName(ctx, "assert", node)
	return variable == nil || len(variable.Defs) == 0
}

func getChaiAssertMethodFromFqn(fqn string, hasFqn bool) chaiAssertMethod {
	if !hasFqn || !strings.HasPrefix(fqn, "chai.assert") {
		return ""
	}

	method := "assert"
	if parts := strings.Split(fqn, "."); len(parts) > 2 {
		method = parts[2]
	}
	return getChaiAssertMethodFromName(method)
}

func getChaiAssertMethodFromName(name string) chaiAssertMethod {
	switch name {
	case "assert",
		"ok",
		"isOk",
		"isNotOk",
		"isTrue",
		"isFalse",
		"isNull",
		"isNotNull",
		"isUndefined",
		"isDefined",
		"exists",
		"notExists",
		"equal",
		"notEqual",
		"strictEqual",
		"notStrictEqual",
		"deepEqual",
		"notDeepEqual":
		return name
	default:
		return ""
	}
}

func getChaiAssertPredicate(method chaiAssertMethod) *chaiPredicate {
	switch method {
	case "assert", "ok", "isOk":
		return &chaiPredicate{predicate: PredicateTruthy, negated: false}
	case "isNotOk":
		return &chaiPredicate{predicate: PredicateTruthy, negated: true}
	// chai's `isTrue`/`isFalse` are strict (`=== true`/`=== false`), unlike `isOk`/`isNotOk`,
	// which accept any truthy/falsy value
	case "isTrue":
		return &chaiPredicate{predicate: PredicateTrue, negated: false}
	case "isFalse":
		return &chaiPredicate{predicate: PredicateFalse, negated: false}
	case "isNull":
		return &chaiPredicate{predicate: PredicateNull, negated: false}
	case "isNotNull":
		return &chaiPredicate{predicate: PredicateNull, negated: true}
	case "isUndefined":
		return &chaiPredicate{predicate: PredicateUndefined, negated: false}
	case "isDefined":
		return &chaiPredicate{predicate: PredicateDefined, negated: false}
	// chai's `exists`/`notExists` are stricter than `isDefined`: they require not-null AND
	// not-undefined, unlike `isDefined`, which is only "not undefined"
	case "exists":
		return &chaiPredicate{predicate: PredicateExists, negated: false}
	case "notExists":
		return &chaiPredicate{predicate: PredicateExists, negated: true}
	default:
		return nil
	}
}

// extractChaiExpectCallAssertion covers Chai's expect style assertions like
// `expect(value).toBeTruthy()` or `expect(value).toBeNull()`
func extractChaiExpectCallAssertion(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) *Assertion {
	if !sonar.IsMethodCall(node) {
		return nil
	}

	callee := sonar.Callee(node)
	property := sonar.MemberProperty(callee)
	matcher := property.Text()
	comparison, ok := getChaiComparison(matcher, sonar.MemberObject(callee))
	if !ok {
		return nil
	}

	chain := extractChaiExpectChain(ctx, sonar.MemberObject(callee), allowGlobal)
	if chain == nil {
		return nil
	}

	expected := getArgumentAtIndex(node, 0)
	if expected == nil {
		return nil
	}

	return &Assertion{
		Style:      StyleChaiBDD,
		Kind:       KindComparison,
		Comparison: comparison,
		Actual:     chain.actual,
		Expected:   expected,
		Negated:    chain.negated,
		Node:       node,
		ReportNode: property,
	}
}

func extractChaiExpectPropertyAssertion(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) *Assertion {
	property := sonar.MemberProperty(node)
	if sonar.IsComputedMember(node) || property.Kind != ast.KindIdentifier {
		return nil
	}

	predicate := getChaiPropertyPredicate(property.Text())
	if predicate == nil {
		return nil
	}

	chain := extractChaiExpectChain(ctx, sonar.MemberObject(node), allowGlobal)
	if chain == nil {
		return nil
	}

	return &Assertion{
		Style:      StyleChaiBDD,
		Kind:       KindPredicate,
		Predicate:  predicate.predicate,
		Actual:     chain.actual,
		Negated:    chain.negated != predicate.negated,
		Node:       node,
		ReportNode: chain.actual,
	}
}

type chaiChain struct {
	actual     *ast.Node
	negated    bool
	properties []string
}

func extractChaiExpectChain(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) *chaiChain {
	chain := extractMemberChain(node)
	if chain == nil {
		return nil
	}

	base, properties := chain.base, chain.properties
	// chai supports `expect(target [, message])`
	if !isCallExpression(base) || len(base.Arguments()) < 1 {
		return nil
	}

	if !isChaiExpectCall(ctx, base, allowGlobal) {
		return nil
	}

	actual := getArgumentAtIndex(base, 0)
	if actual == nil {
		return nil
	}

	return &chaiChain{
		actual:     actual,
		negated:    slices.Contains(properties, "not"),
		properties: properties,
	}
}

func isChaiExpectCall(ctx rule.RuleContext, node *ast.Node, allowGlobal bool) bool {
	callee := sonar.Callee(node)
	fqn, ok := sonar.GetFullyQualifiedName(ctx, callee)
	return (ok && fqn == "chai.expect") ||
		(allowGlobal && sonar.IsIdentifier(callee, "expect"))
}

// covers chai's should-style assertions like `value.should.be.truthy` or `value.should.be.null`
func extractChaiShouldCallAssertion(node *ast.Node) *Assertion {
	if !sonar.IsMethodCall(node) {
		return nil
	}

	callee := sonar.Callee(node)
	property := sonar.MemberProperty(callee)
	matcher := property.Text()
	comparison, ok := getChaiComparison(matcher, sonar.MemberObject(callee))
	if !ok {
		return nil
	}

	chain := extractChaiShouldChain(sonar.MemberObject(callee))
	if chain == nil {
		return nil
	}

	expected := getArgumentAtIndex(node, 0)
	if expected == nil {
		return nil
	}

	return &Assertion{
		Style:      StyleChaiBDD,
		Kind:       KindComparison,
		Comparison: comparison,
		Actual:     chain.actual,
		Expected:   expected,
		Negated:    chain.negated,
		Node:       node,
		ReportNode: property,
	}
}

func extractChaiShouldPropertyAssertion(node *ast.Node) *Assertion {
	property := sonar.MemberProperty(node)
	if sonar.IsComputedMember(node) || property.Kind != ast.KindIdentifier {
		return nil
	}

	predicate := getChaiPropertyPredicate(property.Text())
	if predicate == nil {
		return nil
	}

	chain := extractChaiShouldChain(sonar.MemberObject(node))
	if chain == nil {
		return nil
	}

	return &Assertion{
		Style:      StyleChaiBDD,
		Kind:       KindPredicate,
		Predicate:  predicate.predicate,
		Actual:     chain.actual,
		Negated:    chain.negated != predicate.negated,
		Node:       node,
		ReportNode: chain.actual,
	}
}

func extractChaiShouldChain(node *ast.Node) *chaiChain {
	properties := []string{}
	current := node

	for isMemberExpression(current) && !sonar.IsComputedMember(current) {
		property := sonar.MemberProperty(current)
		if property.Kind != ast.KindIdentifier {
			return nil
		}
		if property.Text() == "should" {
			return &chaiChain{
				actual:     sonar.MemberObject(current),
				negated:    slices.Contains(properties, "not"),
				properties: properties,
			}
		}
		properties = append([]string{property.Text()}, properties...)
		current = sonar.MemberObject(current)
	}

	return nil
}

type memberChain struct {
	base       *ast.Node
	properties []string
}

func extractMemberChain(node *ast.Node) *memberChain {
	properties := []string{}
	current := node

	for isMemberExpression(current) && !sonar.IsComputedMember(current) {
		property := sonar.MemberProperty(current)
		if property.Kind != ast.KindIdentifier {
			return nil
		}
		properties = append([]string{property.Text()}, properties...)
		current = sonar.MemberObject(current)
	}

	return &memberChain{base: current, properties: properties}
}

// getChaiComparison returns the ChaiComparison, ok=false for TS null.
func getChaiComparison(matcher string, chainNode *ast.Node) (AssertionComparison, bool) {
	if matcher == "eql" || matcher == "eqls" {
		return ComparisonDeep, true
	}
	if matcher == "equal" || matcher == "equals" || matcher == "eq" {
		chain := extractMemberChain(chainNode)
		if chain != nil && slices.Contains(chain.properties, "deep") {
			return ComparisonDeep, true
		}
		return ComparisonStrict, true
	}
	return "", false
}
