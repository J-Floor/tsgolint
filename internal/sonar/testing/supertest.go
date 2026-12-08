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
// Go translation of SonarJS rules/helpers/testing/supertest.ts (master @ 7d097df4).
//
// Ported symbols: isAssertion (unexported: isFQNAssertion, SupertestHelper and its
// methods, isSupertestCall, hasDirectSupertestOrigin, isStableSupertestImport,
// isStableSupertestRequireBinding, isStableSupertestRequire, UNKNOWN,
// PLUGIN_REQUEST).
// Not ported: isTSAssertion, isTypedExpect (no caller: only reachable through
// isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Named SupertestIsAssertion (flat package namespace).
//   - SupertestHelper is the unexported struct supertestHelper; its `visiting` set and
//     the parameter map (keyed by *sonar.Variable) are created per call.
//   - ESTree ChainExpression has no node of its own. A call that ends an optional
//     chain is a ChainExpression child (never a CallExpression) in ESTree, so
//     value() returns UNKNOWN for it (isChainEnd), except for the root node handed
//     in by the listener, which is the CallExpression itself. A callee that is a
//     parenthesised chain `(a?.b)()` is likewise not a MemberExpression.
//   - ImportSpecifier `imported` is the TS PropertyName, or the Name when there is no
//     `as` clause; a string-literal export name uses the literal's text.
//   - `definition.node.id` / `.init` of a Variable definition are the VariableDeclaration
//     name and sonar.Init(definition.Node).
//   - `context.sourceCode.scopeManager?.globalScope?.through` is
//     sonar.GetScopeManager(ctx).GlobalScope.Through.
//   - resolveSingleWriteExpression and resolveLocalHelper are the local ports in ava.go.

package sonartesting

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// SupertestIsAssertion is the Go form of `isAssertion(context, node)` of supertest.ts.
func SupertestIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
	if ok && isSupertestFQNAssertion(fqn) {
		return true
	}
	helper := &supertestHelper{ctx: ctx, visiting: map[*ast.Node]struct{}{}}
	return helper.value(node, nil, true).assertion
}

func isSupertestFQNAssertion(fqn string) bool {
	if fqn == "" {
		return false
	}
	names := strings.Split(fqn, ".")

	// A Supertest chain can include another `.expect(...)` before its final `.expect(...)`.
	return len(names) >= 3 && names[0] == "supertest" && names[len(names)-1] == "expect"
}

type supertestRequestKind string

const (
	supertestKindNone  supertestRequestKind = ""
	supertestKindAgent supertestRequestKind = "agent"
	supertestKindTest  supertestRequestKind = "test"
)

type supertestValue struct {
	kind      supertestRequestKind
	assertion bool
	plugin    bool
}

type supertestParameterValues map[*sonar.Variable]supertestValue

var (
	supertestUnknown       = supertestValue{}
	supertestPluginRequest = supertestValue{plugin: true}
)

// supertestHelper follows request values through simple local helpers. Argument facts
// belong to a call, not to the helper's AST: `check(realRequest)` must not make
// `check(fakeRequest)` an assertion in another test. The fallback is limited to
// single-expression helpers; types handle richer helpers.
type supertestHelper struct {
	ctx      rule.RuleContext
	visiting map[*ast.Node]struct{}
}

// value is `value(node, argumentsByParameter)`. root is true for the node handed in
// by the listener (an ESTree node of its own type), false for a node reached as a
// child.
func (h *supertestHelper) value(node *ast.Node, argumentsByParameter supertestParameterValues, root bool) supertestValue {
	unwrapped := sonar.UnwrapTypeScriptExpression(node)
	root = root && unwrapped == node
	node = unwrapped
	if _, ok := h.visiting[node]; ok {
		return supertestUnknown
	}
	h.visiting[node] = struct{}{}
	defer delete(h.visiting, node)

	if sonar.IsIdentifier(node) {
		return h.identifierValue(node, argumentsByParameter)
	}
	if !isCallNode(node) || sonar.IsOptional(node) || (!root && sonar.HasChainExpressionParent(node)) {
		return supertestUnknown
	}
	return h.callValue(node, argumentsByParameter)
}

func (h *supertestHelper) identifierValue(node *ast.Node, parameters supertestParameterValues) supertestValue {
	variable := sonar.GetVariableFromName(h.ctx, node.Text(), node)
	if variable != nil {
		if parameterValue, ok := parameters[variable]; ok {
			parameterValue.assertion = false
			return parameterValue
		}
	}
	resolved := resolveSingleWriteExpression(h.ctx, node)
	// An assertion in an initializer ran at initialization, not when the variable is read.
	if resolved == node {
		return supertestUnknown
	}
	result := h.value(resolved, parameters, false)
	result.assertion = false
	return result
}

func (h *supertestHelper) callValue(node *ast.Node, parameters supertestParameterValues) supertestValue {
	if isSupertestCall(h.ctx, node) {
		return supertestValue{kind: supertestKindAgent}
	}
	callee := sonar.UnwrapTypeScriptExpression(sonar.Callee(node))
	if isMemberExpression(callee) {
		return h.methodValue(callee, parameters)
	}
	if !sonar.IsIdentifier(callee) {
		return supertestUnknown
	}
	for _, argument := range node.Arguments() {
		if argument.Kind == ast.KindSpreadElement {
			return supertestUnknown
		}
	}
	helper := resolveLocalHelper(h.ctx, callee)
	if helper != nil && !isAsyncOrGenerator(helper) {
		return h.helperValue(helper, node, parameters)
	}
	return supertestUnknown
}

func (h *supertestHelper) methodValue(callee *ast.Node, parameters supertestParameterValues) supertestValue {
	method := sonar.MemberProperty(callee)
	if sonar.IsComputedMember(callee) {
		method = resolveSingleWriteExpression(h.ctx, method)
	}
	name, hasName := "", false
	if !sonar.IsComputedMember(callee) && sonar.IsIdentifier(method) {
		name, hasName = method.Text(), true
	} else if sonar.IsStringLiteral(method) {
		name, hasName = method.Text(), true
	}
	// A plugin can replace expect; an unknown computed method could be use().
	if hasName && name == "use" {
		return supertestPluginRequest
	}
	if sonar.IsOptional(callee) || !hasName {
		return supertestUnknown
	}
	receiver := h.value(sonar.MemberObject(callee), parameters, false)
	if receiver.plugin {
		return receiver
	}
	if receiver.kind == supertestKindNone || (name == "expect" && receiver.kind != supertestKindTest) {
		return supertestUnknown
	}
	return supertestValue{kind: supertestKindTest, assertion: receiver.assertion || name == "expect"}
}

func (h *supertestHelper) helperValue(helper *ast.Node, call *ast.Node, outerParameters supertestParameterValues) supertestValue {
	parameters := h.bindArguments(helper, call, outerParameters)
	if returned := sonar.GetReturnedExpression(helper); returned != nil {
		return h.value(returned, parameters, false)
	}
	// An assertion helper can return void; its result must not become a request value.
	body := helper.Body()
	if body != nil && body.Kind == ast.KindBlock {
		statements := body.AsBlock().Statements.Nodes
		if len(statements) == 1 && statements[0].Kind == ast.KindExpressionStatement {
			return supertestValue{assertion: h.value(statements[0].Expression(), parameters, false).assertion}
		}
	}
	return supertestUnknown
}

func (h *supertestHelper) bindArguments(helper *ast.Node, call *ast.Node, outerParameters supertestParameterValues) supertestParameterValues {
	parameters := supertestParameterValues{}
	for variable, value := range outerParameters {
		parameters[variable] = value
	}
	arguments := call.Arguments()
	for index, parameter := range helper.Parameters() {
		// A rest parameter is a RestElement in ESTree, not an Identifier.
		if parameter.AsParameterDeclaration().DotDotDotToken != nil {
			continue
		}
		binding := parameter.Name()
		if !sonar.IsIdentifier(binding) {
			continue
		}
		variable := sonar.GetVariableFromName(h.ctx, binding.Text(), binding)
		// Parameter reassignment invalidates its connection to the actual argument.
		if variable == nil || hasNonInitWrite(variable) {
			continue
		}
		var input *ast.Node
		if index < len(arguments) {
			input = arguments[index]
		} else if initializer := parameter.Initializer(); initializer != nil {
			input = initializer
		}
		if input != nil {
			parameters[variable] = h.value(input, outerParameters, false)
		} else {
			parameters[variable] = supertestUnknown
		}
	}
	return parameters
}

func hasNonInitWrite(variable *sonar.Variable) bool {
	for _, reference := range variable.References {
		if reference.IsWrite() && !reference.Init {
			return true
		}
	}
	return false
}

func isSupertestCall(ctx rule.RuleContext, returned *ast.Node) bool {
	callee := sonar.UnwrapTypeScriptExpression(sonar.Callee(returned))
	fqn, ok := sonar.GetFullyQualifiedName(ctx, callee)
	if !ok {
		fqn, ok = sonar.GetFullyQualifiedName(ctx, returned)
	}
	if !ok || (fqn != "supertest" && fqn != "supertest.agent") {
		return false
	}
	// Example: const http = () => request(app); http().get('/').expect(200);
	// Example: import { agent } from 'supertest'; const http = () => agent(app);
	return hasDirectSupertestOrigin(ctx, callee, fqn)
}

// hasDirectSupertestOrigin accepts a direct Supertest import or an unchanged
// `require('supertest')` binding.
func hasDirectSupertestOrigin(ctx rule.RuleContext, callee *ast.Node, fqn string) bool {
	if !sonar.IsIdentifier(callee) {
		// Example: const http = () => require('supertest')(app);
		return fqn == "supertest" && isStableSupertestRequire(ctx, callee)
	}
	variable := sonar.GetVariableFromName(ctx, callee.Text(), callee)
	if variable == nil || len(variable.Defs) != 1 {
		return false
	}
	definition := variable.Defs[0]
	if definition.Type == sonar.DefinitionTypeImportBinding {
		return isStableSupertestImport(variable, definition, fqn)
	}
	return isStableSupertestRequireBinding(ctx, variable, definition, fqn)
}

func hasAnyWrite(variable *sonar.Variable) bool {
	for _, reference := range variable.References {
		if reference.IsWrite() {
			return true
		}
	}
	return false
}

func isStableSupertestImport(variable *sonar.Variable, definition *sonar.Definition, fqn string) bool {
	specifier := definition.Node
	if specifier.Kind == ast.KindImportSpecifier {
		imported := specifier.PropertyName()
		if imported == nil {
			imported = specifier.Name()
		}
		name := imported.Text()
		return definition.Parent != nil && definition.Parent.Kind == ast.KindImportDeclaration &&
			definition.Parent.ModuleSpecifier().Text() == "supertest" &&
			(name == "default" || name == "agent") &&
			!hasAnyWrite(variable)
	}
	// Example: import * as request from 'supertest'; const http = () => request(app);
	return fqn == "supertest" &&
		(specifier.Kind == ast.KindImportClause || specifier.Kind == ast.KindNamespaceImport) &&
		!hasAnyWrite(variable)
}

func isStableSupertestRequireBinding(ctx rule.RuleContext, variable *sonar.Variable, definition *sonar.Definition, fqn string) bool {
	if definition.Type != sonar.DefinitionTypeVariable || fqn != "supertest" {
		return false
	}
	id := definition.Node.Name()
	init := sonar.Init(definition.Node)
	// Example: const client = require('supertest'); const http = () => client(app);
	return sonar.IsIdentifier(id) && init != nil &&
		sonar.Unparen(sonar.GetUniqueWriteReference(variable)) == init &&
		isStableSupertestRequire(ctx, init)
}

func isStableSupertestRequire(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallExpression(node) || !sonar.IsRequireModule(node, "supertest") {
		return false
	}
	variable := sonar.GetVariableFromName(ctx, "require", sonar.Callee(node))
	if variable != nil && len(variable.Defs) > 0 {
		return false
	}
	var references []*sonar.Reference
	if variable != nil {
		references = variable.References
	} else if manager := sonar.GetScopeManager(ctx); manager != nil && manager.GlobalScope != nil {
		references = manager.GlobalScope.Through
	} else {
		return false
	}
	for _, reference := range references {
		if reference.Identifier.Text() == "require" && reference.IsWrite() {
			return false
		}
	}
	return true
}
