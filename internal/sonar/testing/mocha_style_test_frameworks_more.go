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
// Go translation of the rest of SonarJS rules/helpers/testing/mocha-style-test-frameworks.ts
// (master @ 7d097df4) that S8968 and S8785 import. The part already ported lives
// in mocha_style_test_frameworks.go (TestFunctionNames) and
// mocha_style_skipped_tests.go.
//
// Ported symbols: SUPPORTED_TEST_FRAMEWORKS, SUITE_FUNCTION_NAMES,
// PLAYWRIGHT_TEST_MODIFIERS, getMochaCalleeParts, collectMemberChain,
// isMochaTestConstruct, getPlaywrightTestQualifiers (unexported:
// MOCHA_STYLE_TEST_FRAMEWORKS, COMMON_MOCHA_TEST_MODIFIERS, JEST_TEST_MODIFIERS,
// VITEST_TEST_MODIFIERS, PLAYWRIGHT_TEST_FQN, isConcreteMochaTestModifier,
// isTestFrameworkActive, isQualifyingMember, getMochaBaseConstructName,
// getMochaConstructAndModifiers, isNodeTestDefaultBinding,
// isNodeTestDefaultBindingDefinition, getMochaConstructNameFromFqn,
// isSupportedRequireBinding, getRequireCall, isRequireCall).
// Also ported (S5976, S8998, S9078): getStaticTitle, hasCallback,
// getParameterizedTestFrameworks, hasSupportedParameterizedCallback,
// isSupportedParameterizedDeclaration (unexported: the PARAMETERIZED_* tables,
// getParameterizedConstructName, getParameterizedFramework,
// isSupportedParameterizedModifier).
// Not ported (no caller in the ported rules): PLAYWRIGHT_DESCRIBE_MODIFIERS,
// PLAYWRIGHT_DESCRIBE_FOCUS_MODIFIER.
//
// DIVERGENCES:
//   - IsMochaTestConstruct takes the TS `{ allowParameterized }` options object as a
//     plain bool.
//   - GetMochaCalleeParts returns nil for TS undefined; GetPlaywrightTestQualifiers
//     returns nil for undefined and a non-nil (possibly empty) slice otherwise;
//     getMochaBaseConstructName / getMochaConstructNameFromFqn return ok=false for
//     undefined.
//   - Definition nodes follow internal/sonar/scope.go: a require binding's
//     `VariableDeclarator` is the TS VariableDeclaration (sonar.Init gives `init`), the
//     ESTree ImportDefaultSpecifier is the ImportClause.
//   - Child `.type` checks (CallExpression / MemberExpression) use the chain-aware
//     isCallExpression / isMemberExpression of expect_call_chain.go.
//   - isRequireCall tests `node.type === 'CallExpression'` on a child (an initializer
//     or a member object), so it uses the chain-aware isCallExpression:
//     `require?.('x')` is a ChainExpression in ESTree.
//   - ParameterizedTestFrameworks is a struct (TS Record<'bun'|'jest'|'vitest', boolean>).
//   - getStaticTitle: the `raw` fallback (invalid escape in a static template) is the
//     source text between the backticks (CRLF is not normalised to LF as in TS).
//   - The TS Sets (MOCHA_STYLE_TEST_FRAMEWORKS and the modifier sets) are read-only
//     package maps/slices; PlaywrightTestModifiers is exported (read-only).

package sonartesting

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// SupportedTestFrameworks is the Go form of `SUPPORTED_TEST_FRAMEWORKS`. Read-only.
var SupportedTestFrameworks = []string{"bun:test", "jest", "mocha", "node:test", "vitest", "@playwright/test"}

var mochaStyleTestFrameworks = []string{"bun:test", "jest", "mocha", "test", "vitest"}

// SuiteFunctionNames is the Go form of `SUITE_FUNCTION_NAMES`. Read-only.
var SuiteFunctionNames = []string{"describe", "context", "suite"}

var commonMochaTestModifiers = []string{"only", "concurrent"}

const (
	jestTestModifier       = "failing"
	vitestTestModifier     = "sequential"
	playwrightTestFqn      = "@playwright.test.test"
	nodeTestModuleName     = "node:test"
	nodeTestDefaultBinding = "test"
)

// PlaywrightTestModifiers is the Go form of `PLAYWRIGHT_TEST_MODIFIERS`. Read-only.
var PlaywrightTestModifiers = map[string]struct{}{"only": {}, "fail": {}}

// MochaCalleeParts is the `{ base, modifiers }` result of getMochaCalleeParts.
type MochaCalleeParts struct {
	Base      *ast.Node
	Modifiers []string
}

// GetMochaCalleeParts is the Go form of `getMochaCalleeParts(node)`; nil stands for
// TS undefined.
func GetMochaCalleeParts(node *ast.Node) *MochaCalleeParts {
	modifiers := []string{}
	current := node
	// Tracks whether the node we just descended from was a call application, so the
	// curried `each` form (`X.each(table)(...)`) can be told apart from the bare
	// factory (`X.each` / `X.each(table)`), which is not itself a test/suite.
	appliedAsCall := false
	for {
		if isCallExpression(current) {
			current = sonar.Callee(current)
			appliedAsCall = true
		} else if isQualifyingMember(current) {
			name := sonar.MemberProperty(current).Text()
			if name == "each" && !appliedAsCall {
				return nil
			}
			modifiers = append([]string{name}, modifiers...)
			current = sonar.MemberObject(current)
			appliedAsCall = false
		} else {
			break
		}
	}
	if current != nil && current.Kind == ast.KindIdentifier {
		return &MochaCalleeParts{Base: current, Modifiers: modifiers}
	}
	return nil
}

// CollectMemberChain is the Go form of `collectMemberChain(node)`.
func CollectMemberChain(node *ast.Node) (base *ast.Node, qualifiers []string) {
	qualifiers = []string{}
	current := node
	for isQualifyingMember(current) {
		qualifiers = append([]string{sonar.MemberProperty(current).Text()}, qualifiers...)
		current = sonar.MemberObject(current)
	}
	return current, qualifiers
}

// isQualifyingMember is the TS type guard: a non-computed MemberExpression whose
// property is an Identifier.
func isQualifyingMember(node *ast.Node) bool {
	return isMemberExpression(node) && !sonar.IsComputedMember(node) && sonar.IsIdentifier(sonar.MemberProperty(node))
}

// IsMochaTestConstruct is the Go form of
// `isMochaTestConstruct(context, node, constructs, { allowParameterized })`.
func IsMochaTestConstruct(ctx rule.RuleContext, node *ast.Node, constructs []string, allowParameterized bool) bool {
	calleeParts := GetMochaCalleeParts(sonar.Callee(node))
	if calleeParts == nil {
		return false
	}
	constructName, ok, modifiers := getMochaConstructAndModifiers(ctx, calleeParts)
	if !ok || !slices.Contains(constructs, constructName) {
		return false
	}
	return !slices.ContainsFunc(modifiers, func(modifier string) bool {
		return !((allowParameterized && modifier == "each") || isConcreteMochaTestModifier(ctx, modifier))
	})
}

func isConcreteMochaTestModifier(ctx rule.RuleContext, modifier string) bool {
	return slices.Contains(commonMochaTestModifiers, modifier) ||
		(modifier == jestTestModifier && isTestFrameworkActive(ctx, "jest")) ||
		(modifier == vitestTestModifier && isTestFrameworkActive(ctx, "vitest"))
}

func isTestFrameworkActive(ctx rule.RuleContext, framework string) bool {
	return sonar.ImportsOrDependsOnModule(ctx, []string{framework}, []string{framework})
}

// GetPlaywrightTestQualifiers is the Go form of `getPlaywrightTestQualifiers(context, node)`;
// nil stands for TS undefined.
func GetPlaywrightTestQualifiers(ctx rule.RuleContext, node *ast.Node) []string {
	base, qualifiers := CollectMemberChain(node)
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, base); ok && fqn == playwrightTestFqn {
		return qualifiers
	}
	return nil
}

// importOrRequireDefinition is the `def.type === 'ImportBinding' ||
// isSupportedRequireBinding(def.node)` find of the TS code.
func importOrRequireDefinition(variable *sonar.Variable) *sonar.Definition {
	if variable == nil {
		return nil
	}
	for _, definition := range variable.Defs {
		if definition.Type == sonar.DefinitionTypeImportBinding || isSupportedRequireBinding(definition.Node) {
			return definition
		}
	}
	return nil
}

func getMochaBaseConstructName(ctx rule.RuleContext, identifier *ast.Node) (string, bool) {
	variable := sonar.GetVariableFromScope(sonar.GetScope(ctx, identifier), identifier.Text())
	if definition := importOrRequireDefinition(variable); definition != nil {
		fqn, hasFqn := sonar.GetFullyQualifiedName(ctx, identifier)
		if name, ok := getMochaConstructNameFromFqn(fqn, hasFqn); ok {
			return name, true
		}
		if hasFqn && fqn == nodeTestDefaultBinding && isNodeTestDefaultBindingDefinition(definition) {
			return "test", true
		}
		return "", false
	}
	if variable == nil || len(variable.Defs) == 0 {
		return identifier.Text(), true
	}
	return "", false
}

func getMochaConstructAndModifiers(ctx rule.RuleContext, calleeParts *MochaCalleeParts) (constructName string, ok bool, modifiers []string) {
	constructName, ok = getMochaBaseConstructName(ctx, calleeParts.Base)
	if ok && constructName == "test" && isNodeTestDefaultBinding(ctx, calleeParts.Base) && len(calleeParts.Modifiers) > 0 {
		nodeTestConstructName := calleeParts.Modifiers[0]
		if slices.Contains(TestFunctionNames, nodeTestConstructName) || slices.Contains(SuiteFunctionNames, nodeTestConstructName) {
			return nodeTestConstructName, true, calleeParts.Modifiers[1:]
		}
	}
	return constructName, ok, calleeParts.Modifiers
}

func isNodeTestDefaultBinding(ctx rule.RuleContext, identifier *ast.Node) bool {
	variable := sonar.GetVariableFromScope(sonar.GetScope(ctx, identifier), identifier.Text())
	definition := importOrRequireDefinition(variable)
	return definition != nil && isNodeTestDefaultBindingDefinition(definition)
}

func isNodeTestDefaultBindingDefinition(definition *sonar.Definition) bool {
	if definition.Type == sonar.DefinitionTypeImportBinding {
		return definition.Node.Kind == ast.KindImportClause && // ImportDefaultSpecifier
			definition.Parent != nil && definition.Parent.Kind == ast.KindImportDeclaration &&
			definition.Parent.AsImportDeclaration().ModuleSpecifier.Kind == ast.KindStringLiteral &&
			definition.Parent.AsImportDeclaration().ModuleSpecifier.Text() == nodeTestModuleName
	}
	if definition.Type != sonar.DefinitionTypeVariable || definition.Node.Kind != ast.KindVariableDeclaration {
		return false
	}
	var moduleName *ast.Node
	if init := sonar.Init(definition.Node); init != nil {
		if requireCall := getRequireCall(init); requireCall != nil && len(requireCall.Arguments()) > 0 {
			moduleName = sonar.Unparen(requireCall.Arguments()[0])
		}
	}
	return sonar.IsIdentifier(definition.Node.Name()) &&
		sonar.IsStringLiteral(moduleName) && moduleName.Text() == nodeTestModuleName
}

func getMochaConstructNameFromFqn(fqn string, ok bool) (string, bool) {
	if !ok {
		return "", false
	}
	parts := strings.Split(fqn, ".")
	if len(parts) != 2 || !slices.Contains(mochaStyleTestFrameworks, parts[0]) {
		return "", false
	}
	return parts[1], true
}

func isSupportedRequireBinding(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindVariableDeclaration {
		return false
	}
	init := sonar.Init(node)
	if init == nil {
		return false
	}
	requireCall := getRequireCall(init)
	if requireCall == nil || len(requireCall.Arguments()) == 0 {
		return false
	}
	moduleName := sonar.Unparen(requireCall.Arguments()[0])
	return sonar.IsStringLiteral(moduleName) && slices.Contains(SupportedTestFrameworks, moduleName.Text())
}

func getRequireCall(node *ast.Node) *ast.Node {
	if isRequireCall(node) {
		return node
	}
	if isMemberExpression(node) {
		return getRequireCall(sonar.MemberObject(node))
	}
	return nil
}

func isRequireCall(node *ast.Node) bool {
	return isCallExpression(node) && sonar.IsIdentifier(sonar.Callee(node), "require")
}

// ---- parameterized tests, hasCallback, getStaticTitle (S5976, S8998, S9078) ----

// ParameterizedTestFramework is the TS `'bun' | 'jest' | 'vitest'` union.
type ParameterizedTestFramework string

const (
	parameterizedBun    ParameterizedTestFramework = "bun"
	parameterizedJest   ParameterizedTestFramework = "jest"
	parameterizedVitest ParameterizedTestFramework = "vitest"
)

var (
	parameterizedTestJestImports      = []string{"jest", "@jest/globals"}
	parameterizedTestJestDependencies = []string{"jest"}
	parameterizedTestVitestModules    = []string{"vitest"}
	parameterizedTestBunModules       = []string{"bun:test"}
)

const (
	parameterizedTestBunFqnPrefix         = "bun:test."
	parameterizedTestJestGlobalsFqnPrefix = "@jest.globals."
)

var (
	parameterizedTestCommonModifiers = []string{"only", "concurrent"}
	parameterizedTestJestModifiers   = []string{"failing"}
	parameterizedTestVitestModifiers = []string{"fails", "sequential"}
	parameterizedTestNames           = []string{"test", "it"}
	parameterizedSuiteNames          = []string{"describe", "suite"}
	parameterizedBunConstructs       = []string{"test", "describe"}
)

// ParameterizedTestFrameworks is the Go form of the
// `Record<ParameterizedTestFramework, boolean>` of getParameterizedTestFrameworks.
type ParameterizedTestFrameworks struct {
	Bun, Jest, Vitest bool
}

// GetParameterizedTestFrameworks is the Go form of `getParameterizedTestFrameworks(context)`.
func GetParameterizedTestFrameworks(ctx rule.RuleContext) ParameterizedTestFrameworks {
	return ParameterizedTestFrameworks{
		Bun:    sonar.ImportsOrDependsOnModule(ctx, parameterizedTestBunModules, parameterizedTestBunModules),
		Jest:   sonar.ImportsOrDependsOnModule(ctx, parameterizedTestJestImports, parameterizedTestJestDependencies),
		Vitest: sonar.ImportsOrDependsOnModule(ctx, parameterizedTestVitestModules, parameterizedTestVitestModules),
	}
}

// HasCallback is the Go form of `hasCallback(node)`: some argument is a function.
func HasCallback(node *ast.Node) bool {
	return slices.ContainsFunc(node.Arguments(), func(argument *ast.Node) bool {
		return sonar.IsFunctionNode(sonar.Unparen(argument))
	})
}

// HasSupportedParameterizedCallback is the Go form of
// `hasSupportedParameterizedCallback(context, node)`.
func HasSupportedParameterizedCallback(ctx rule.RuleContext, node *ast.Node) bool {
	if HasCallback(node) {
		return true
	}
	arguments := node.Arguments()
	if len(arguments) < 2 {
		return false
	}
	callback := sonar.Unparen(arguments[1])
	if !sonar.IsIdentifier(callback) {
		return false
	}
	variable := sonar.GetVariableFromScope(sonar.GetScope(ctx, callback), callback.Text())
	if variable == nil || len(variable.Defs) != 1 {
		return false
	}
	definition := variable.Defs[0]
	if definition.Type == sonar.DefinitionTypeFunctionName {
		return !slices.ContainsFunc(variable.References, func(reference *sonar.Reference) bool { return reference.IsWrite() })
	}
	if definition.Type != sonar.DefinitionTypeVariable {
		return false
	}
	initializer := sonar.Init(definition.Node)
	return initializer != nil && sonar.IsFunctionNode(initializer) &&
		sonar.Unparen(sonar.GetUniqueWriteReference(variable)) == initializer
}

// IsSupportedParameterizedDeclaration is the Go form of
// `isSupportedParameterizedDeclaration(context, node, activeFrameworks)`.
func IsSupportedParameterizedDeclaration(ctx rule.RuleContext, node *ast.Node, activeFrameworks ParameterizedTestFrameworks) bool {
	parts := GetMochaCalleeParts(sonar.Callee(node))
	if parts == nil || len(parts.Modifiers) == 0 || parts.Modifiers[len(parts.Modifiers)-1] != "each" {
		return false
	}

	name, ok := getParameterizedConstructName(ctx, parts.Base)
	if !ok || (!slices.Contains(parameterizedTestNames, name) && !slices.Contains(parameterizedSuiteNames, name)) {
		return false
	}

	framework, ok := getParameterizedFramework(ctx, parts.Base, activeFrameworks)
	if !ok ||
		(name == "suite" && framework != parameterizedVitest) ||
		(framework == parameterizedBun && !slices.Contains(parameterizedBunConstructs, name)) {
		return false
	}

	modifiers := parts.Modifiers[:len(parts.Modifiers)-1]
	return !slices.ContainsFunc(modifiers, func(modifier string) bool {
		return !isSupportedParameterizedModifier(modifier, name, framework)
	})
}

func getParameterizedConstructName(ctx rule.RuleContext, identifier *ast.Node) (string, bool) {
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, identifier); ok {
		for _, prefix := range []string{parameterizedTestBunFqnPrefix, parameterizedTestJestGlobalsFqnPrefix, "jest.", "vitest."} {
			if strings.HasPrefix(fqn, prefix) {
				return fqn[len(prefix):], true
			}
		}
	}
	variable := sonar.GetVariableFromScope(sonar.GetScope(ctx, identifier), identifier.Text())
	if variable == nil || len(variable.Defs) == 0 {
		return identifier.Text(), true
	}
	return "", false
}

func getParameterizedFramework(ctx rule.RuleContext, base *ast.Node, activeFrameworks ParameterizedTestFrameworks) (ParameterizedTestFramework, bool) {
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, base); ok {
		if strings.HasPrefix(fqn, parameterizedTestBunFqnPrefix) {
			return parameterizedBun, true
		}
		if strings.HasPrefix(fqn, "vitest.") {
			return parameterizedVitest, true
		}
		if strings.HasPrefix(fqn, "jest.") || strings.HasPrefix(fqn, parameterizedTestJestGlobalsFqnPrefix) {
			return parameterizedJest, true
		}
	}
	if base.Text() == "suite" {
		if activeFrameworks.Vitest {
			return parameterizedVitest, true
		}
		return "", false
	}

	var active []ParameterizedTestFramework
	if activeFrameworks.Bun {
		active = append(active, parameterizedBun)
	}
	if activeFrameworks.Jest {
		active = append(active, parameterizedJest)
	}
	if activeFrameworks.Vitest {
		active = append(active, parameterizedVitest)
	}
	if len(active) == 1 {
		return active[0], true
	}
	return "", false
}

func isSupportedParameterizedModifier(modifier string, name string, framework ParameterizedTestFramework) bool {
	if slices.Contains(parameterizedTestCommonModifiers, modifier) {
		return framework != parameterizedBun || modifier == "only"
	}
	if !slices.Contains(parameterizedTestNames, name) {
		return framework == parameterizedVitest && modifier == "sequential"
	}
	return (framework == parameterizedJest && slices.Contains(parameterizedTestJestModifiers, modifier)) ||
		(framework == parameterizedVitest && slices.Contains(parameterizedTestVitestModifiers, modifier))
}

// GetStaticTitle is the Go form of `getStaticTitle(node)`; ok=false stands for TS undefined.
func GetStaticTitle(node *ast.Node) (string, bool) {
	if sonar.IsStringLiteral(node) {
		return node.Text(), true
	}
	if sonar.IsStaticTemplateLiteral(node) {
		if cooked, ok := sonar.CookTemplateLiteral(node); ok {
			return cooked, true
		}
		// `value.cooked ?? value.raw`: the raw text between the backticks.
		file := ast.GetSourceFileOfNode(node)
		r := utils.TrimNodeTextRange(file, node)
		raw := file.Text()[r.Pos():r.End()]
		return strings.TrimSuffix(strings.TrimPrefix(raw, "`"), "`"), true
	}
	return "", false
}
