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
// Go translation of SonarJS rules/S5976/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5976/javascript
//
// DIVERGENCES:
//   - generate-meta.ts is not ported. The only message keeps the TS messageId
//     replaceWithParameterizedTest and its `{{count}}` text; the rule declares
//     `hasSecondaries`: the secondary locations ("Value to parameterize", "Related
//     test") are labelled ranges on the diagnostic (sonar.Report).
//   - ESTree listeners: `Program` is the initial frame pushed in Run, `Program:exit`
//     is KindEndOfFile. `BlockStatement` is KindBlock, except the body of a class
//     static block (ESTree StaticBlock). `:function` is registered on every function
//     kind; only the ESTree FunctionExpression / ArrowFunctionExpression kinds
//     (isCallbackFunctionNode: KindFunctionExpression, KindArrowFunction, and a
//     method, accessor or constructor with a body, which is also an ESTree
//     FunctionExpression) are pushed. A call to `import(...)` (ESTree
//     ImportExpression) is skipped.
//   - Arguments and callees are read unparenthesised (ESTree has no parentheses).
//   - The TS Set / Map of literal nodes keyed by `range.join(':')` of the first
//     token are a slice (insertion order) plus a map keyed by the token's
//     {Start, End} byte offsets. `sourceCode.getFirstToken(literal)` is
//     equivalence.GetTokens(...)[0], served by one TokenCache per file created in
//     Run; areEquivalent(list, list, ...) is TokenCache.AreEquivalentLists.
//   - literalCategory / `Object.is(left.value, right.value)`: the ESTree Literal
//     kinds are KindStringLiteral, KindNumericLiteral, KindBigIntLiteral,
//     KindTrueKeyword, KindFalseKeyword and KindNullKeyword (a `null` that is the
//     type of a LiteralType is an ESTree TSNullKeyword, not a Literal, and is
//     skipped); a regular expression has no category. Values are the cooked
//     string, the jsnum value of Text() for a number (equal values compare equal,
//     as Object.is does for non-negative literals), and the math/big value of the
//     bigint text (underscores and the `n` suffix removed) for a bigint.
//   - `importsOrDependsOnModule` and `importsModule` are sonar.ImportsOrDependsOnModule
//     and sonar.ImportsModule; the dependency lookup follows the nearest package.json
//     of the linted file (see the test fixtures).
package parameterized_tests

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
)

const messageReplaceWithParameterizedTest = "Replace these {{count}} tests with a single Parameterized one."

var jestModules = []string{"jest", "@jest/globals"}
var playwrightModules = []string{"@playwright/test"}
var vitestModules = []string{"vitest"}
var bunModules = []string{"bun:test"}
var supportedModuleFQNs = []string{"bun:test", "jest", "@jest.globals", "vitest", "@playwright.test"}
var unsupportedTestModules = []string{
	"cypress",
	"jasmine",
	"jasmine-core",
	"jasmine-node",
	"karma-jasmine",
	"mocha",
}

var testFunctionNames = map[string]struct{}{"it": {}, "test": {}}
var commonTestModifiers = map[string]struct{}{"only": {}}
var jestTestModifiers = map[string]struct{}{"concurrent": {}, "failing": {}}
var playwrightTestModifiers = map[string]struct{}{"fail": {}, "slow": {}}
var vitestTestModifiers = map[string]struct{}{"concurrent": {}, "fails": {}, "sequential": {}}

const (
	minSimilarTests = 3
	minStatements   = 2
	maxParameters   = 3
)

type activeFrameworks struct {
	jest       bool
	playwright bool
	vitest     bool
	bun        bool
}

type scopeFrame struct {
	disabled bool
	tests    []*testCandidate
}

type testCall struct {
	callback *ast.Node
	concrete bool
}

type testCandidate struct {
	testCall
	body      []*ast.Node
	titleNode *ast.Node
}

type literalCategory int

const (
	categoryNone literalCategory = iota
	categoryBigint
	categoryBoolean
	categoryNull
	categoryNumber
	categoryString
)

type tokenKey struct{ start, end int }

// analyzer carries the per-Run state.
type analyzer struct {
	ctx                      rule.RuleContext
	tokens                   *equivalence.TokenCache
	activeFrameworks         activeFrameworks
	allowGlobalTestFunctions bool
}

var ParameterizedTestsRule = rule.Rule{
	Name: "parameterized-tests",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		frameworks := activeFrameworks{
			jest:       sonar.ImportsOrDependsOnModule(ctx, jestModules, jestModules),
			playwright: sonar.ImportsOrDependsOnModule(ctx, playwrightModules, playwrightModules),
			vitest:     sonar.ImportsOrDependsOnModule(ctx, vitestModules, vitestModules),
			bun:        sonar.ImportsOrDependsOnModule(ctx, bunModules, bunModules),
		}

		if !frameworks.jest && !frameworks.playwright && !frameworks.vitest && !frameworks.bun {
			return rule.RuleListeners{}
		}

		a := &analyzer{
			ctx:                      ctx,
			tokens:                   equivalence.NewTokenCache(ctx.SourceFile),
			activeFrameworks:         frameworks,
			allowGlobalTestFunctions: !sonar.ImportsModule(ctx, unsupportedTestModules),
		}
		var scopeStack []*scopeFrame
		var functionStack []*ast.Node
		testCallbacks := map[*ast.Node]struct{}{}

		pushFrame := func(disabled bool) {
			scopeStack = append(scopeStack, &scopeFrame{disabled: disabled})
		}
		currentFrame := func() *scopeFrame {
			if len(scopeStack) == 0 {
				return nil
			}
			return scopeStack[len(scopeStack)-1]
		}
		popFrame := func() *scopeFrame {
			frame := currentFrame()
			if frame != nil {
				scopeStack = scopeStack[:len(scopeStack)-1]
			}
			return frame
		}

		// Program
		pushFrame(false)

		functionEnter := func(node *ast.Node) {
			if isCallbackFunctionNode(node) {
				functionStack = append(functionStack, node)
			}
		}
		functionExit := func(node *ast.Node) {
			if isCallbackFunctionNode(node) {
				delete(testCallbacks, node)
				functionStack = functionStack[:len(functionStack)-1]
			}
		}

		return rule.RuleListeners{
			// 'Program:exit'
			ast.KindEndOfFile: func(node *ast.Node) {
				frame := popFrame()
				if frame != nil {
					a.checkSimilarTests(frame.tests)
				}
			},
			// BlockStatement
			ast.KindBlock: func(node *ast.Node) {
				if isStaticBlockBody(node) {
					return
				}
				isTestCallbackBody := false
				if len(functionStack) > 0 {
					currentFunction := functionStack[len(functionStack)-1]
					_, isTestCallback := testCallbacks[currentFunction]
					isTestCallbackBody = isTestCallback && currentFunction.Body() == node
				}
				frame := currentFrame()
				pushFrame((frame != nil && frame.disabled) || isTestCallbackBody)
			},
			rule.ListenerOnExit(ast.KindBlock): func(node *ast.Node) {
				if isStaticBlockBody(node) {
					return
				}
				frame := popFrame()
				if frame != nil && !frame.disabled {
					a.checkSimilarTests(frame.tests)
				}
			},
			// ':function'
			ast.KindFunctionDeclaration: functionEnter,
			ast.KindFunctionExpression:  functionEnter,
			ast.KindArrowFunction:       functionEnter,
			ast.KindMethodDeclaration:   functionEnter,
			ast.KindGetAccessor:         functionEnter,
			ast.KindSetAccessor:         functionEnter,
			ast.KindConstructor:         functionEnter,
			// ':function:exit'
			rule.ListenerOnExit(ast.KindFunctionDeclaration): functionExit,
			rule.ListenerOnExit(ast.KindFunctionExpression):  functionExit,
			rule.ListenerOnExit(ast.KindArrowFunction):       functionExit,
			rule.ListenerOnExit(ast.KindMethodDeclaration):   functionExit,
			rule.ListenerOnExit(ast.KindGetAccessor):         functionExit,
			rule.ListenerOnExit(ast.KindSetAccessor):         functionExit,
			rule.ListenerOnExit(ast.KindConstructor):         functionExit,
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				call := a.getTestCall(node)
				if call == nil {
					return
				}

				testCallbacks[call.callback] = struct{}{}

				candidate := a.toTestCandidate(node, call)
				frame := currentFrame()
				if candidate != nil && frame != nil && !frame.disabled {
					frame.tests = append(frame.tests, candidate)
				}
			},
		}
	},
}

// isStaticBlockBody: the Block of a class static block is an ESTree StaticBlock, not a
// BlockStatement.
func isStaticBlockBody(node *ast.Node) bool {
	return node.Parent != nil && node.Parent.Kind == ast.KindClassStaticBlockDeclaration
}

func (a *analyzer) getTestCall(node *ast.Node) *testCall {
	classification := a.classifyTestCall(node)
	if classification == classificationUndefined {
		return nil
	}

	var callback *ast.Node
	for _, argument := range node.Arguments() {
		argument = sonar.Unparen(argument)
		if isCallbackFunctionNode(argument) {
			callback = argument
			break
		}
	}
	if callback == nil {
		return nil
	}

	return &testCall{callback: callback, concrete: classification == classificationConcrete}
}

type classification int

const (
	classificationUndefined classification = iota
	classificationConcrete
	classificationIgnored
)

func (a *analyzer) classifyTestCall(node *ast.Node) classification {
	calleeParts := sonartesting.GetMochaCalleeParts(sonar.Callee(node))
	if calleeParts == nil {
		return classificationUndefined
	}

	_, modifiers, ok := a.getSupportedTestConstruct(calleeParts.Base, calleeParts.Modifiers)
	if !ok {
		return classificationUndefined
	}

	concrete := true
	for _, modifier := range modifiers {
		if !a.isConcreteModifier(modifier) {
			concrete = false
			break
		}
	}
	if concrete {
		return classificationConcrete
	}

	// modifiers.some(NON_CONCRETE_TEST_MODIFIERS.has) and the fallthrough both return 'ignored'
	return classificationIgnored
}

func (a *analyzer) getSupportedTestConstruct(base *ast.Node, modifiers []string) (string, []string, bool) {
	fqn, fqnOk := sonar.GetFullyQualifiedName(a.ctx, base)
	if importedName, ok := getTestNameFromFullyQualifiedName(fqn, fqnOk); ok {
		return importedName, modifiers, true
	}

	if len(modifiers) > 0 {
		if _, isTestName := testFunctionNames[modifiers[0]]; isTestName && isSupportedModule(fqn, fqnOk) {
			return modifiers[0], modifiers[1:], true
		}
	}

	variable := sonar.GetVariableFromScope(sonar.GetScope(a.ctx, base), base.Text())
	if _, isTestName := testFunctionNames[base.Text()]; a.allowGlobalTestFunctions &&
		(variable == nil || len(variable.Defs) == 0) &&
		isTestName &&
		(a.activeFrameworks.jest || a.activeFrameworks.vitest) {
		return base.Text(), modifiers, true
	}

	return "", nil, false
}

func getTestNameFromFullyQualifiedName(fqn string, ok bool) (string, bool) {
	if !ok {
		return "", false
	}

	for _, moduleName := range supportedModuleFQNs {
		if strings.HasPrefix(fqn, moduleName+".") {
			testName := fqn[len(moduleName)+1:]
			if _, isTestName := testFunctionNames[testName]; isTestName {
				return testName, true
			}
			return "", false
		}
	}
	return "", false
}

func isSupportedModule(fqn string, ok bool) bool {
	if !ok {
		return false
	}
	for _, moduleName := range supportedModuleFQNs {
		if moduleName == fqn {
			return true
		}
	}
	return false
}

func (a *analyzer) isConcreteModifier(modifier string) bool {
	if _, ok := commonTestModifiers[modifier]; ok {
		return true
	}
	if _, ok := jestTestModifiers[modifier]; ok && a.activeFrameworks.jest {
		return true
	}
	if _, ok := playwrightTestModifiers[modifier]; ok && a.activeFrameworks.playwright {
		return true
	}
	if _, ok := vitestTestModifiers[modifier]; ok && a.activeFrameworks.vitest {
		return true
	}
	return false
}

func (a *analyzer) toTestCandidate(node *ast.Node, call *testCall) *testCandidate {
	arguments := node.Arguments()
	if !call.concrete || len(arguments) == 0 {
		return nil
	}
	titleNode := sonar.Unparen(arguments[0])
	if _, ok := sonartesting.GetStaticTitle(titleNode); !ok {
		return nil
	}

	callback := call.callback
	body := callback.Body()
	if body == nil || body.Kind != ast.KindBlock || len(body.Statements()) < minStatements {
		return nil
	}

	return &testCandidate{
		testCall:  *call,
		body:      body.Statements(),
		titleNode: titleNode,
	}
}

func (a *analyzer) checkSimilarTests(tests []*testCandidate) {
	if len(tests) < minSimilarTests {
		return
	}

	handled := map[*testCandidate]struct{}{}
	for index, test := range tests {
		if _, ok := handled[test]; ok {
			continue
		}

		literalCollector := a.newLiteralDifferenceCollector(test.body)
		var equivalentTests []*testCandidate

		for _, otherTest := range tests[index+1:] {
			if _, ok := handled[otherTest]; ok {
				continue
			}

			if literalCollector.matches(otherTest.body) &&
				literalCollector.acceptCurrentWithinLimits(maxParameters) {
				equivalentTests = append(equivalentTests, otherTest)
			}
			literalCollector.clearCurrent()
		}

		a.reportIfIssue(test, literalCollector, equivalentTests, handled)
	}
}

func (a *analyzer) reportIfIssue(test *testCandidate, literalCollector *literalDifferenceCollector, equivalentTests []*testCandidate, handled map[*testCandidate]struct{}) {
	if len(equivalentTests)+1 < minSimilarTests {
		return
	}

	parameterNodes := literalCollector.nodesToParameterize.nodes
	if len(parameterNodes) == 0 {
		return
	}

	handled[test] = struct{}{}
	for _, equivalentTest := range equivalentTests {
		handled[equivalentTest] = struct{}{}
	}

	var secondaryLocations []sonar.IssueLocation
	for _, node := range parameterNodes {
		secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocation(a.ctx.SourceFile, node, "Value to parameterize"))
	}
	for _, equivalentTest := range equivalentTests {
		secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocation(a.ctx.SourceFile, equivalentTest.titleNode, "Related test"))
	}

	sonar.Report(a.ctx, sonar.ReportDescriptor{
		Node: test.titleNode,
		Message: rule.RuleMessage{
			Id: "replaceWithParameterizedTest",
			Description: sonar.ExpandMessage(messageReplaceWithParameterizedTest,
				sonar.MessageData{Key: "count", Value: strconv.Itoa(len(equivalentTests) + 1)}),
		},
	}, secondaryLocations)
}

// nodeSet is a TS Set of nodes: insertion ordered.
type nodeSet struct {
	nodes []*ast.Node
	seen  map[*ast.Node]struct{}
}

func (s *nodeSet) add(node *ast.Node) {
	if s.seen == nil {
		s.seen = map[*ast.Node]struct{}{}
	}
	if _, ok := s.seen[node]; ok {
		return
	}
	s.seen[node] = struct{}{}
	s.nodes = append(s.nodes, node)
}

func (s *nodeSet) clear() {
	s.nodes = nil
	s.seen = nil
}

type literalDifferenceCollector struct {
	a                          *analyzer
	baseBody                   []*ast.Node
	nodesToParameterize        nodeSet
	literalNodesByTokenRange   map[tokenKey]*ast.Node
	currentNodesToParameterize nodeSet
}

func (a *analyzer) newLiteralDifferenceCollector(baseBody []*ast.Node) *literalDifferenceCollector {
	return &literalDifferenceCollector{
		a:                        a,
		baseBody:                 baseBody,
		literalNodesByTokenRange: a.collectLiteralNodes(baseBody),
	}
}

func (c *literalDifferenceCollector) matches(otherBody []*ast.Node) bool {
	otherLiteralNodesByTokenRange := c.a.collectLiteralNodes(otherBody)
	return c.a.tokens.AreEquivalentLists(c.baseBody, otherBody, func(left, right equivalence.Token) bool {
		if left.Value == right.Value {
			return true
		}

		leftLiteral, leftOk := c.literalNodesByTokenRange[tokenRangeKey(left)]
		rightLiteral, rightOk := otherLiteralNodesByTokenRange[tokenRangeKey(right)]
		if !leftOk || !rightOk {
			return false
		}

		leftCategory := getLiteralCategory(leftLiteral)
		if leftCategory == categoryNone || leftCategory != getLiteralCategory(rightLiteral) {
			return false
		}

		if sameLiteralValue(leftLiteral, rightLiteral) {
			return true
		}

		c.currentNodesToParameterize.add(leftLiteral)
		return true
	})
}

func (c *literalDifferenceCollector) acceptCurrentWithinLimits(maxParameters int) bool {
	var union nodeSet
	for _, node := range c.nodesToParameterize.nodes {
		union.add(node)
	}
	for _, node := range c.currentNodesToParameterize.nodes {
		union.add(node)
	}
	parameterCount := len(union.nodes)
	if parameterCount > maxParameters || len(c.baseBody) <= parameterCount {
		return false
	}

	for _, node := range c.currentNodesToParameterize.nodes {
		c.nodesToParameterize.add(node)
	}
	return true
}

func (c *literalDifferenceCollector) clearCurrent() {
	c.currentNodesToParameterize.clear()
}

func (a *analyzer) collectLiteralNodes(nodes []*ast.Node) map[tokenKey]*ast.Node {
	result := map[tokenKey]*ast.Node{}
	for _, node := range nodes {
		a.collectLiteralNode(node, result)
	}
	return result
}

func (a *analyzer) collectLiteralNode(node *ast.Node, result map[tokenKey]*ast.Node) {
	if getLiteralCategory(node) != categoryNone {
		tokens := a.tokens.Tokens(node)
		if len(tokens) > 0 {
			result[tokenRangeKey(tokens[0])] = node
		}
		return
	}

	for _, child := range sonar.ChildrenOf(node) {
		a.collectLiteralNode(child, result)
	}
}

func tokenRangeKey(token equivalence.Token) tokenKey {
	return tokenKey{start: token.Start, end: token.End}
}

// getLiteralCategory is `node.type === 'Literal' && literalCategory(node)`: categoryNone for
// anything that is not an ESTree Literal with a bigint, boolean, null, number or string value.
func getLiteralCategory(node *ast.Node) literalCategory {
	switch node.Kind {
	case ast.KindBigIntLiteral:
		return categoryBigint
	case ast.KindTrueKeyword, ast.KindFalseKeyword:
		return categoryBoolean
	case ast.KindNullKeyword:
		if node.Parent != nil && node.Parent.Kind == ast.KindLiteralType {
			// the `null` type is an ESTree TSNullKeyword
			return categoryNone
		}
		return categoryNull
	case ast.KindNumericLiteral:
		return categoryNumber
	case ast.KindStringLiteral:
		return categoryString
	}
	return categoryNone
}

// sameLiteralValue is `Object.is(left.value, right.value)` for two literals of the same category.
func sameLiteralValue(left, right *ast.Node) bool {
	switch left.Kind {
	case ast.KindStringLiteral:
		return left.Text() == right.Text()
	case ast.KindNumericLiteral:
		return float64(jsnum.FromString(left.Text())) == float64(jsnum.FromString(right.Text()))
	case ast.KindBigIntLiteral:
		return bigIntValue(left.Text()) == bigIntValue(right.Text())
	case ast.KindTrueKeyword, ast.KindFalseKeyword:
		return left.Kind == right.Kind
	}
	// null
	return true
}

func bigIntValue(text string) string {
	text = strings.ReplaceAll(strings.TrimSuffix(text, "n"), "_", "")
	value, ok := new(big.Int).SetString(text, 0)
	if !ok {
		return text
	}
	return value.String()
}

func isCallbackFunctionNode(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return node.Body() != nil
	}
	return false
}
