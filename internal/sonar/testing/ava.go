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
// Go translation of SonarJS rules/helpers/testing/ava.ts (master @ 7d097df4).
//
// Ported symbols: isAvaEnabled, getTestDeclaration, extractTestCase, isAssertion,
// getAsyncAssertionNode (unexported: TEST_NAME, TODO_NAME, ASSERTION_METHODS,
// resolveCallback, staticPropertyName, isContextReference, getDestructuredMethod,
// resolveDestructuredMethod, getAssertionMethod). Also the local ports of the
// SonarJS core helpers resolveLocalHelper and resolveSingleWriteExpression
// (helpers/ast.ts, CONTRACT.md section 10: not in internal/sonar).
// Not ported: isTSAssertion (no caller: only reachable through
// isTypeScriptAssertionEvidence, which no ported rule calls).
//
// DIVERGENCES:
//   - Names are prefixed with Ava because package sonartesting is one flat
//     namespace: AvaIsEnabled, AvaGetTestDeclaration, AvaExtractTestCase,
//     AvaIsAssertion, AvaGetAsyncAssertionNode.
//   - AvaGetTestDeclaration returns (runs, modifier, ok): ok=false is TS undefined,
//     modifier "" is `modifier: undefined`.
//   - A destructured binding that has a default value (`{ is = fallback }`) is an
//     AssignmentPattern in ESTree, so its `property.value` is never the binding
//     identifier; the Go code skips such elements and rest elements, as TS does.
//   - A function parameter that is a rest, has a default value or is a binding
//     pattern is not an `Identifier` in ESTree; firstParameterIdentifier mirrors that.
//   - `definition.node === callback` (Parameter definition) compares the TS
//     function-like node, which is the Definition.Node of a Parameter in
//     internal/sonar/scope.go.
//   - resolveLocalHelper requires a body for a FunctionDeclaration (a bodiless
//     declaration is a TSDeclareFunction in ESTree).
//   - resolveSingleWriteExpression: the TS result can be a ChainExpression for an
//     optional chain; the Go result is the chain's outermost call/member, which the
//     callers reject through isMemberExpression (HasChainExpressionParent).

package sonartesting

import (
	"regexp"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const avaModule = "ava"

var (
	avaTestName = regexp.MustCompile(`^ava(?:\.serial)?(?:\.failing)?(?:\.(only|skip))?$`)
	avaTodoName = regexp.MustCompile(`^ava(?:\.serial)?\.todo$`)
)

var avaAssertionMethods = map[string]struct{}{
	"assert":         {},
	"deepEqual":      {},
	"fail":           {},
	"false":          {},
	"falsy":          {},
	"is":             {},
	"like":           {},
	"not":            {},
	"notDeepEqual":   {},
	"notRegex":       {},
	"notThrows":      {},
	"notThrowsAsync": {},
	"pass":           {},
	"plan":           {},
	"regex":          {},
	"snapshot":       {},
	"throws":         {},
	"throwsAsync":    {},
	"true":           {},
	"truthy":         {},
	"try":            {},
}

func isAvaAssertionMethod(method string) bool {
	_, ok := avaAssertionMethods[method]
	return ok
}

// AvaIsEnabled is the Go form of `isAvaEnabled(context)`: `ava` is a dependency
// and the file imports it.
func AvaIsEnabled(ctx rule.RuleContext) bool {
	return sonar.GetDependenciesSanitizePaths(ctx).Has(avaModule) && sonar.ImportsModule(ctx, []string{avaModule})
}

// AvaGetTestDeclaration is the Go form of `getTestDeclaration(context, call)`.
func AvaGetTestDeclaration(ctx rule.RuleContext, call *ast.Node) (runs bool, modifier string, ok bool) {
	if len(call.Arguments()) == 0 {
		return false, "", false
	}
	name, found := sonar.GetFullyQualifiedName(ctx, sonar.Callee(call))
	if !found {
		return false, "", false
	}
	if avaTodoName.MatchString(name) {
		return false, "", true
	}
	if match := avaTestName.FindStringSubmatch(name); match != nil {
		modifier = match[1]
		return modifier != "skip", modifier, true
	}
	return false, "", false
}

// AvaExtractTestCase is the Go form of `extractTestCase(context, call)` of ava.ts;
// nil stands for TS null.
func AvaExtractTestCase(ctx rule.RuleContext, call *ast.Node) *TestCase {
	// A test takes either a callback first or a title followed by a callback.
	arguments := call.Arguments()
	var first, second *ast.Node
	if len(arguments) > 0 {
		first = arguments[0]
	}
	if len(arguments) > 1 {
		second = arguments[1]
	}
	callback := avaResolveCallback(ctx, first)
	if callback == nil {
		callback = avaResolveCallback(ctx, second)
	}
	if callback == nil {
		return nil
	}
	return &TestCase{Node: sonar.Callee(call), Callback: callback}
}

func avaResolveCallback(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	node = sonar.Unparen(node)
	if node != nil && sonar.IsFunctionNode(node) {
		return node
	}
	if sonar.IsIdentifier(node) {
		return resolveLocalHelper(ctx, node)
	}
	return nil
}

// avaStaticPropertyName is `staticPropertyName(property, computed)`; ok=false is
// TS undefined.
func avaStaticPropertyName(property *ast.Node, computed bool) (string, bool) {
	if !computed && sonar.IsIdentifier(property) {
		return property.Text(), true
	}
	if sonar.IsStringLiteral(property) {
		return property.Text(), true
	}
	if computed && sonar.IsStaticTemplateLiteral(property) {
		return sonar.CookTemplateLiteral(property)
	}
	return "", false
}

// firstParameterIdentifier is `callback.params[0]` when it is an ESTree
// `Identifier` (no rest, default value or binding pattern); nil otherwise.
func firstParameterIdentifier(callback *ast.Node) *ast.Node {
	parameters := callback.Parameters()
	if len(parameters) == 0 {
		return nil
	}
	parameter := parameters[0].AsParameterDeclaration()
	if parameter.DotDotDotToken != nil || parameter.Initializer != nil {
		return nil
	}
	if name := parameters[0].Name(); sonar.IsIdentifier(name) {
		return name
	}
	return nil
}

func avaIsContextReference(ctx rule.RuleContext, expression *ast.Node, callback *ast.Node) bool {
	parameter := firstParameterIdentifier(callback)
	reference := resolveSingleWriteExpression(ctx, expression)
	if parameter == nil || !sonar.IsIdentifier(reference) {
		return false
	}
	variable := sonar.GetVariableFromName(ctx, parameter.Text(), parameter)
	if variable == nil {
		return false
	}
	for _, ref := range variable.References {
		if ref.IsWrite() {
			return false
		}
	}
	return sonar.GetVariableFromName(ctx, reference.Text(), reference) == variable
}

// avaGetDestructuredMethod is `getDestructuredMethod(pattern, binding)`; pattern is
// the ESTree pattern (nil for undefined).
func avaGetDestructuredMethod(pattern *ast.Node, binding *ast.Node) (string, bool) {
	if pattern == nil || pattern.Kind != ast.KindObjectBindingPattern {
		return "", false
	}
	for _, element := range pattern.AsBindingPattern().Elements.Nodes {
		bindingElement := element.AsBindingElement()
		if bindingElement.DotDotDotToken != nil || bindingElement.Initializer != nil || element.Name() != binding {
			continue
		}
		key, computed := element.Name(), false
		if propertyName := bindingElement.PropertyName; propertyName != nil {
			if propertyName.Kind == ast.KindComputedPropertyName {
				key, computed = sonar.Unparen(propertyName.Expression()), true
			} else {
				key = propertyName
			}
		}
		return avaStaticPropertyName(key, computed)
	}
	return "", false
}

// parameterPattern is `callback.params[0]` as an ESTree pattern: nil for a rest
// parameter or one with a default value (RestElement / AssignmentPattern).
func parameterPattern(callback *ast.Node) *ast.Node {
	parameters := callback.Parameters()
	if len(parameters) == 0 {
		return nil
	}
	parameter := parameters[0].AsParameterDeclaration()
	if parameter.DotDotDotToken != nil || parameter.Initializer != nil {
		return nil
	}
	return parameters[0].Name()
}

func avaResolveDestructuredMethod(ctx rule.RuleContext, callee *ast.Node, callback *ast.Node) (string, bool) {
	variable := sonar.GetVariableFromName(ctx, callee.Text(), callee)
	if variable == nil || len(variable.Defs) != 1 {
		return "", false
	}
	definition := variable.Defs[0]
	if definition.Type == sonar.DefinitionTypeParameter && definition.Node == callback {
		for _, ref := range variable.References {
			if ref.IsWrite() {
				return "", false
			}
		}
		return avaGetDestructuredMethod(parameterPattern(callback), definition.Name)
	}
	if definition.Type == sonar.DefinitionTypeVariable {
		init := sonar.Init(definition.Node)
		if init != nil && sonar.Unparen(sonar.GetUniqueWriteReference(variable)) == init &&
			avaIsContextReference(ctx, init, callback) {
			return avaGetDestructuredMethod(definition.Node.Name(), definition.Name)
		}
	}
	return "", false
}

func avaGetAssertionMethod(ctx rule.RuleContext, callee *ast.Node, callback *ast.Node) (string, bool) {
	value := resolveSingleWriteExpression(ctx, callee)
	if sonar.IsIdentifier(value) {
		return avaResolveDestructuredMethod(ctx, value, callback)
	}
	if isMemberExpression(value) && avaIsContextReference(ctx, sonar.MemberObject(value), callback) {
		return avaStaticPropertyName(sonar.MemberProperty(value), sonar.IsComputedMember(value))
	}
	return "", false
}

// AvaIsAssertion is the Go form of `isAssertion(context, node, testCase)` of
// ava.ts. testCase nil stands for TS undefined.
func AvaIsAssertion(ctx rule.RuleContext, node *ast.Node, testCase *FrameworkTestCase) bool {
	if testCase == nil || testCase.Framework != "ava" || !isCallNode(node) {
		return false
	}
	callback := testCase.Callback
	callee := resolveSingleWriteExpression(ctx, sonar.Callee(node))
	method, found := avaGetAssertionMethod(ctx, callee, callback)
	if found && isAvaAssertionMethod(method) {
		return true
	}
	if isMemberExpression(callee) {
		if name, ok := avaStaticPropertyName(sonar.MemberProperty(callee), sonar.IsComputedMember(callee)); ok && name == "skip" {
			skipped, skippedFound := avaGetAssertionMethod(ctx, sonar.MemberObject(callee), callback)
			return skippedFound && isAvaAssertionMethod(skipped)
		}
	}
	return false
}

// AvaGetAsyncAssertionNode is the Go form of
// `getAsyncAssertionNode(context, node, callback)`; nil stands for TS null.
func AvaGetAsyncAssertionNode(ctx rule.RuleContext, node *ast.Node, callback *ast.Node) *ast.Node {
	method, found := avaGetAssertionMethod(ctx, sonar.Callee(node), callback)
	if found && (method == "throwsAsync" || method == "notThrowsAsync") {
		return sonar.Callee(node)
	}
	return nil
}

// resolveLocalHelper is the Go form of `resolveLocalHelper(context, identifier)`
// (helpers/ast.ts, not in internal/sonar): resolve a call target only when it names
// one local function definition. Accept a function declaration with no writes to
// its binding. Accept a function expression or arrow with one initializer write.
// Reject imported functions, aliases, and reassigned helpers. nil for TS undefined.
func resolveLocalHelper(ctx rule.RuleContext, identifier *ast.Node) *ast.Node {
	variable := sonar.GetVariableFromName(ctx, identifier.Text(), identifier)
	if variable == nil || len(variable.Defs) != 1 {
		return nil
	}
	definition := variable.Defs[0]
	if definition.Type == sonar.DefinitionTypeFunctionName &&
		definition.Node.Kind == ast.KindFunctionDeclaration && definition.Node.Body() != nil {
		for _, reference := range variable.References {
			if reference.IsWrite() {
				return nil
			}
		}
		return definition.Node
	}
	if definition.Type == sonar.DefinitionTypeVariable {
		initializer := sonar.Init(definition.Node)
		if initializer != nil &&
			(initializer.Kind == ast.KindFunctionExpression || initializer.Kind == ast.KindArrowFunction) &&
			sonar.Unparen(sonar.GetUniqueWriteReference(variable)) == initializer {
			return initializer
		}
	}
	return nil
}

// resolveSingleWriteExpression is the Go form of
// `resolveSingleWriteExpression(context, node)` (helpers/ast.ts, not in
// internal/sonar): unwraps TypeScript expressions and follows single-write variable
// aliases. Parameter defaults and destructured bindings are not values of the whole
// binding, so they remain unresolved. Self-referencing and mutually-referencing
// aliases terminate at an unresolved identifier.
func resolveSingleWriteExpression(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	seen := make(map[*ast.Node]struct{})
	value := sonar.UnwrapTypeScriptExpression(node)
	for sonar.IsIdentifier(value) {
		if _, ok := seen[value]; ok {
			break
		}
		seen[value] = struct{}{}
		variable := sonar.GetVariableFromName(ctx, value.Text(), value)
		if variable == nil || len(variable.Defs) != 1 {
			break
		}
		definition := variable.Defs[0]
		if definition.Type != sonar.DefinitionTypeVariable || !sonar.IsIdentifier(definition.Node.Name()) {
			break
		}
		write := sonar.GetUniqueWriteReference(variable)
		if write == nil {
			break
		}
		value = sonar.UnwrapTypeScriptExpression(write)
	}
	return value
}
