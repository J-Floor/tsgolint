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
// Go translation of SonarJS rules/helpers/testing/node-test.ts (master @ 7d097df4).
//
// Ported symbols: getSkippedTests, isAssertion (unexported: getContextSkips,
// NODE_TEST_ROOT, getAssertReceiver,
// isTestContextParameter, isNodeTestCall).
// Not ported: isTSAssertion and its TS-AST helpers (getAssertReceiverTS,
// isTestContextParameterTS, isNodeTestCalleeTS): no caller (only reachable through
// isTypeScriptAssertionEvidence, which no ported rule calls). The Go AST is one
// tree, so isAssertion is what both detectors compute.
//
// DIVERGENCES:
//   - Names are prefixed with NodeTest (flat package namespace; the Go file is not
//     called node_test.go because that suffix makes it a test file). TEST_MODULE
//     and TEST_FUNCTION_NAMES are only used by the TS-AST variant (not ported).
//   - NodeTestGetSkippedTests: a nil slice is TS undefined, a non-nil empty slice is
//     TS `[]`.
//   - `context.sourceCode.scopeManager.getDeclaredVariables(fn)` is
//     declaredVariables below: every variable of the file, in scope creation order,
//     that has a definition whose node is fn.
//   - `identifier.parent?.parent` uses sonar.ESTreeParent (parentheses skipped).
//   - ancestors loop: `context.sourceCode.getAncestors(node)` walks sonar.ESTreeParent;
//     only function nodes matter, and their ESTree parent is the TS parent minus
//     parentheses.
//   - `getValueOfExpression(.., 'ObjectExpression')` uses an ESTree ObjectExpression
//     test (an object literal that is not a destructuring pattern).

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const nodeTestRoot = "test"

// NodeTestGetSkippedTests is the Go form of `getSkippedTests(context, call)` of
// node-test.ts.
func NodeTestGetSkippedTests(ctx rule.RuleContext, call *ast.Node) []SkippedTest {
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, sonar.Callee(call)); !ok || fqn != "test" {
		return nil
	}

	arguments := call.Arguments()
	if len(arguments) == 2 {
		return nodeTestGetContextSkips(ctx, arguments[1])
	}
	if len(arguments) == 3 {
		options := sonar.GetValueOfExpression(ctx, arguments[1], isObjectExpression, false)
		var skipProperty, skipValue *ast.Node
		if options != nil {
			skipProperty, _ = sonar.GetProperty(ctx, options, "skip")
		}
		if skipProperty != nil {
			skipValue = sonar.GetValueOfExpression(ctx, sonar.PropertyValue(skipProperty), sonar.IsLiteral, false)
		}
		if skipProperty != nil && skipValue != nil &&
			(skipValue.Kind == ast.KindTrueKeyword || skipValue.Kind == ast.KindStringLiteral) {
			return []SkippedTest{
				{Node: skipProperty, HasReason: skipValue.Kind == ast.KindStringLiteral && skipValue.Text() != ""},
			}
		}
	}
	return nil
}

// isObjectExpression is ESTree `node.type === 'ObjectExpression'`.
func isObjectExpression(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

// declaredVariables is `scopeManager.getDeclaredVariables(fn)`.
func declaredVariables(ctx rule.RuleContext, fn *ast.Node) []*sonar.Variable {
	var variables []*sonar.Variable
	for _, scope := range sonar.GetScopeManager(ctx).Scopes {
		for _, variable := range scope.Variables {
			if slices.ContainsFunc(variable.Defs, func(definition *sonar.Definition) bool { return definition.Node == fn }) {
				variables = append(variables, variable)
			}
		}
	}
	return variables
}

func nodeTestGetContextSkips(ctx rule.RuleContext, callback *ast.Node) []SkippedTest {
	fn := sonar.ResolveFunction(ctx, callback)
	if fn == nil {
		return nil
	}
	parameter := firstParameterIdentifier(fn)
	if parameter == nil {
		return nil
	}

	variables := declaredVariables(ctx, fn)
	variableIndex := slices.IndexFunc(variables, func(v *sonar.Variable) bool { return v.Name == parameter.Text() })
	if variableIndex < 0 {
		return nil
	}
	variable := variables[variableIndex]

	skips := []SkippedTest{}
	for _, reference := range variable.References {
		identifier := reference.Identifier
		call := sonar.ESTreeParent(sonar.ESTreeParent(identifier))
		if !isCallNode(call) {
			continue
		}
		if !sonar.IsMethodInvocation(call, identifier.Text(), "skip", 0) {
			continue
		}
		var reason *ast.Node
		if arguments := call.Arguments(); len(arguments) > 0 {
			reason = sonar.Unparen(arguments[0])
		}
		skips = append(skips, SkippedTest{
			Node:      sonar.Callee(call),
			HasReason: reason != nil && !(sonar.IsStringLiteral(reason) && reason.Text() == ""),
		})
	}
	return skips
}

// NodeTestIsAssertion is the Go form of `isAssertion(context, node)` of
// node-test.ts: whether `node` is a `<context>.assert.<method>(...)` call whose
// receiver is the context parameter of an enclosing `node:test` callback.
func NodeTestIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	receiver := nodeTestGetAssertReceiver(sonar.Callee(node))
	return receiver != nil && nodeTestIsTestContextParameter(ctx, node, receiver)
}

// nodeTestGetAssertReceiver is `getAssertReceiver(callee)`: the `t` of a
// `t.assert.<method>` callee, or nil if callee is not that shape.
func nodeTestGetAssertReceiver(callee *ast.Node) *ast.Node {
	if !isMemberExpression(callee) || sonar.IsComputedMember(callee) {
		return nil
	}
	assertAccess := sonar.MemberObject(callee)
	if !isMemberExpression(assertAccess) ||
		sonar.IsComputedMember(assertAccess) ||
		!sonar.IsIdentifier(sonar.MemberProperty(assertAccess), "assert") ||
		!sonar.IsIdentifier(sonar.MemberObject(assertAccess)) {
		return nil
	}
	return sonar.MemberObject(assertAccess)
}

// nodeTestIsTestContextParameter is `isTestContextParameter(context, node, receiver)`:
// whether `receiver` resolves to the first parameter of an enclosing `node:test`
// callback, i.e. the runner-supplied `TestContext`, rather than an unrelated local
// that happens to expose an `assert` member.
func nodeTestIsTestContextParameter(ctx rule.RuleContext, node *ast.Node, receiver *ast.Node) bool {
	receiverVariable := sonar.GetVariableFromScope(sonar.GetScope(ctx, receiver), receiver.Text())
	if receiverVariable == nil {
		return false
	}
	for enclosing := sonar.ESTreeParent(node); enclosing != nil; enclosing = sonar.ESTreeParent(enclosing) {
		if !sonar.IsFunctionNode(enclosing) {
			continue
		}
		first := firstParameterIdentifier(enclosing)
		if first == nil || sonar.GetVariableFromScope(sonar.GetScope(ctx, first), first.Text()) != receiverVariable {
			// A nearer function shadowing nothing keeps the search going; one that binds `name` to
			// something else means the receiver is not a test context.
			continue
		}
		parent := sonar.ESTreeParent(enclosing)
		return isCallNode(parent) &&
			slices.ContainsFunc(parent.Arguments(), func(argument *ast.Node) bool { return sonar.Unparen(argument) == enclosing }) &&
			nodeTestIsNodeTestCall(ctx, parent)
	}
	return false
}

func nodeTestIsNodeTestCall(ctx rule.RuleContext, call *ast.Node) bool {
	fqn, ok := sonar.GetFullyQualifiedName(ctx, call)
	if !ok {
		return false
	}
	root, _, _ := strings.Cut(fqn, ".")
	return root == nodeTestRoot
}
