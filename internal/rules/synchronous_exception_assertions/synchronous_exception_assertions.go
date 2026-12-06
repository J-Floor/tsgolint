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
// Go translation of SonarJS rules/S9072/rule.ts at commit 7d097df4.
// https://sonarsource.github.io/rspec/#/rspec/S9072/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint (getRequiredServices never
//     returns null), so the rule always runs.
//   - typescript-go has no ChainExpression node. Where the TS code walks through a
//     ChainExpression (collectCallChain, getExpectCall, getRootIdentifier) the Go
//     code walks through parentheses (the accessors skip them). Where the TS code
//     tests `type === 'CallExpression' | 'MemberExpression'` or `parent.type` on a
//     node that ESTree would wrap in a ChainExpression (an outermost optional chain
//     reached as a child, or the parent of such a node), the Go code treats it as a
//     ChainExpression (sonar.HasChainExpressionParent: an optional-chain link that
//     its parent does not continue).
//   - `import(...)` is a CallExpression in typescript-go but an ImportExpression in
//     ESTree: the listener and the call checks skip it.
//   - getAncestors-based lookups use sonar.ESTreeParent (parentheses skipped). For
//     getEnclosingAsyncTestCallback the nearest function-like ancestor
//     (sonar.IsFunctionNode) is searched on the TS parent chain; a method /
//     accessor / constructor node stands for its ESTree FunctionExpression, whose
//     ESTree parent (Property / MethodDefinition) is never a CallExpression, as the
//     Go parent (object literal / class) is not either.
//   - getFullyQualifiedName resolves imports and requires through sonar's AST scope
//     model, so test globals need no declarations. A global `expect` / `test` is
//     never resolved to a module FQN, as in TS. See sonar CONTRACT.md section 11 for
//     builtin-global differences.
//   - Suggestion texts use the source text of the unparenthesised node, which is
//     the ESTree node range.

package synchronous_exception_assertions

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
)

const nonCallableMessage = "`{{matcher}}` can only test exceptions thrown by a function it invokes. Wrap the code that may throw in a function."

func buildNonCallableMessage(matcher string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "nonCallable",
		Description: sonar.ExpandMessage(nonCallableMessage, sonar.MessageData{Key: "matcher", Value: matcher}),
	}
}

func buildAsyncCallbackMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "asyncCallback",
		Description: "This exception assertion only catches synchronous throws; use a rejection assertion for the async callback.",
	}
}

func buildWrapInCallbackMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "wrapInCallback",
		Description: "Wrap the asserted operation in a synchronous callback.",
	}
}

func buildUseRejectionAssertionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useRejectionAssertion",
		Description: "Use a rejection assertion for the async callback.",
	}
}

var expectFQNs = []string{"@jest.globals.expect", "vitest.expect", "bun:test.expect"}

// supportedModules keeps the Set insertion order (isRecognizedTestOrHook iterates it).
var supportedModules = []string{"@jest/globals", "vitest", "bun:test"}
var exceptionMatchers = []string{"toThrow", "toThrowError"}
var testConstructs = append(slices.Clone(sonartesting.TestFunctionNames),
	"before",
	"after",
	"beforeEach",
	"afterEach",
	"beforeAll",
	"afterAll",
)
var testModifiers = []string{"only", "concurrent", "failing", "sequential", "skip", "todo"}

type exceptionAssertion struct {
	call    *ast.Node
	root    *ast.Node
	actual  *ast.Node
	not     *ast.Node // nil = null
	matcher string
}

var SynchronousExceptionAssertionsRule = rule.Rule{
	Name: "synchronous-exception-assertions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if !isCallNode(node) {
					return
				}
				assertion := getAssertion(ctx, node)
				if assertion == nil {
					return
				}

				if isExplicitAsyncCallback(assertion.actual) {
					sonar.Report(ctx, sonar.ReportDescriptor{
						Node:        assertion.actual,
						Message:     buildAsyncCallbackMessage(),
						Suggestions: suggestionsOrNil(getAsyncCallbackSuggestion(ctx, assertion)),
					}, nil)
					return
				}

				if !isDefinitelyNonCallable(ctx, assertion.actual) {
					return
				}

				sonar.Report(ctx, sonar.ReportDescriptor{
					Node:        assertion.actual,
					Message:     buildNonCallableMessage(assertion.matcher),
					Suggestions: suggestionsOrNil(getNonCallableSuggestion(ctx, assertion.actual)),
				}, nil)
			},
		}
	},
}

// suggestionsOrNil maps a TS `suggest` value (undefined when nil) to a
// ReportDescriptor.Suggestions function.
func suggestionsOrNil(suggestions []rule.RuleSuggestion) func() []rule.RuleSuggestion {
	if suggestions == nil {
		return nil
	}
	return func() []rule.RuleSuggestion { return suggestions }
}

func getAssertion(ctx rule.RuleContext, node *ast.Node) *exceptionAssertion {
	if !isCallNode(node) {
		return nil
	}
	callee := sonar.Callee(node)
	if !isMemberExpression(callee) ||
		sonar.IsComputedMember(callee) ||
		!sonar.IsIdentifier(sonar.MemberProperty(callee)) ||
		!slices.Contains(exceptionMatchers, sonar.MemberProperty(callee).Text()) {
		return nil
	}

	// ESTree: when node is the outermost link of an optional chain, its parent is
	// the ChainExpression, which is neither a MemberExpression nor a CallExpression.
	if !sonar.HasChainExpressionParent(node) {
		parent := sonar.ESTreeParent(node)
		if (sonar.IsMemberExpression(parent) && sonar.MemberObject(parent) == node) ||
			(isCallNode(parent) && sonar.Callee(parent) == node) {
			return nil
		}
	}

	chain := sonartesting.CollectCallChain(node)
	if !chain.Complete {
		return nil
	}
	root := getExpectCall(ctx, node)
	if root == nil || len(root.Arguments()) == 0 {
		return nil
	}

	rootMemberNames := getMemberNames(sonar.Callee(root))
	// chain.segments.slice(0, -rootMemberNames.length || undefined)
	matcherSegments := chain.Segments
	if len(rootMemberNames) > 0 {
		end := max(len(chain.Segments)-len(rootMemberNames), 0)
		matcherSegments = chain.Segments[:end]
	}
	if len(matcherSegments) != 1 && len(matcherSegments) != 2 {
		return nil
	}

	var not *ast.Node
	if len(matcherSegments) > 1 && matcherSegments[1].Name == "not" {
		not = matcherSegments[1].Node
	}
	if len(matcherSegments) == 2 && not == nil {
		return nil
	}
	if not != nil {
		// notAncestors.at(-1) and notAncestors.at(-2)
		notMember := sonar.ESTreeParent(not)
		var notCall *ast.Node
		if notMember != nil && !sonar.HasChainExpressionParent(notMember) {
			notCall = sonar.ESTreeParent(notMember)
		}
		if sonar.IsMemberExpression(notMember) &&
			isCallNode(notCall) &&
			sonar.Callee(notCall) == notMember {
			return nil
		}
	}

	arguments := root.Arguments()
	if len(arguments) == 0 || arguments[0] == nil || arguments[0].Kind == ast.KindSpreadElement {
		return nil
	}
	actual := sonar.Unparen(arguments[0])

	return &exceptionAssertion{call: node, root: root, actual: actual, not: not, matcher: sonar.MemberProperty(callee).Text()}
}

func isExpectCall(ctx rule.RuleContext, callee *ast.Node) bool {
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, callee); ok && fqn != "" && slices.Contains(expectFQNs, fqn) {
		runtime := isRuntimeBinding(ctx, callee)
		return runtime
	}

	return isRequireExpectCall(callee) || isRequireExpectBinding(ctx, callee)
}

func getExpectCall(ctx rule.RuleContext, call *ast.Node) *ast.Node {
	current := call
	for isCallNode(current) || sonar.IsMemberExpression(current) {
		if current.Kind == ast.KindCallExpression {
			if isExpectCall(ctx, sonar.Callee(current)) {
				return current
			}
			current = sonartesting.UnwrapChainExpression(sonar.Callee(current))
		} else {
			current = sonartesting.UnwrapChainExpression(sonar.MemberObject(current))
		}
	}
	return nil
}

func isRuntimeBinding(ctx rule.RuleContext, node *ast.Node) bool {
	identifier := getRootIdentifier(node)
	if identifier == nil {
		// Inline `require('module').expect(...)` has no binding that can be type-only.
		return true
	}

	variable := sonar.GetVariableFromScope(sonar.GetScope(ctx, identifier), identifier.Text())
	if variable == nil {
		return false
	}
	var importDefinition *sonar.Definition
	for _, def := range variable.Defs {
		if def.Type == sonar.DefinitionTypeImportBinding {
			importDefinition = def
			break
		}
	}
	if importDefinition != nil {
		declaration := importDefinition.Parent
		specifier := importDefinition.Node
		// ESTree `specifier.importKind` only exists on ImportSpecifier (and on the
		// declaration itself, covered by isTypeOnlyImport).
		specifierIsType := specifier != nil && specifier.Kind == ast.KindImportSpecifier && specifier.IsTypeOnly()
		return !sonar.IsTypeOnlyImport(declaration) && !specifierIsType
	}

	for _, def := range variable.Defs {
		if def.Type == sonar.DefinitionTypeVariable {
			return true
		}
	}
	return false
}

func isRequireExpectCall(node *ast.Node) bool {
	return isMemberExpression(node) &&
		!sonar.IsComputedMember(node) &&
		sonar.IsIdentifier(sonar.MemberProperty(node), "expect") &&
		isSupportedRequire(sonar.MemberObject(node))
}

func isRequireExpectBinding(ctx rule.RuleContext, node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindIdentifier {
		return false
	}

	variable := sonar.GetVariableFromScope(sonar.GetScope(ctx, node), node.Text())
	if variable == nil {
		return false
	}
	for _, definition := range variable.Defs {
		if definition.Type != sonar.DefinitionTypeVariable {
			continue
		}

		declarator := definition.Node
		initializer := sonar.Init(declarator)
		if initializer == nil || !isSupportedRequire(initializer) {
			continue
		}

		if isMemberExpression(initializer) &&
			!sonar.IsComputedMember(initializer) &&
			sonar.IsIdentifier(sonar.MemberProperty(initializer), "expect") {
			return true
		}

		if id := declarator.Name(); id != nil && id.Kind == ast.KindObjectBindingPattern {
			return slices.ContainsFunc(id.Elements(), func(property *ast.Node) bool {
				// ESTree `property.type !== 'Property'`: a RestElement
				if property.Kind != ast.KindBindingElement || property.AsBindingElement().DotDotDotToken != nil {
					return false
				}
				key := property.PropertyName()
				if key == nil {
					// shorthand `{ expect }`: key and value are the same identifier
					key = property.Name()
				}
				// `property.computed || property.key.type !== 'Identifier'`
				if key == nil || key.Kind != ast.KindIdentifier {
					return false
				}
				// `property.value.type === 'Identifier'`: a default value makes it an
				// AssignmentPattern in ESTree.
				value := property.Name()
				return key.Text() == "expect" &&
					value != nil &&
					value.Kind == ast.KindIdentifier &&
					property.AsBindingElement().Initializer == nil &&
					value.Text() == node.Text()
			})
		}
	}

	return false
}

func isSupportedRequire(node *ast.Node) bool {
	requireCall := getRequireCall(node)
	if requireCall == nil {
		return false
	}
	arguments := requireCall.Arguments()
	if len(arguments) == 0 {
		return false
	}
	moduleName := sonar.Unparen(arguments[0])
	return sonar.IsStringLiteral(moduleName) && slices.Contains(supportedModules, moduleName.Text())
}

func getRequireCall(node *ast.Node) *ast.Node {
	if isCallExpression(node) &&
		sonar.IsIdentifier(sonar.Callee(node), "require") &&
		len(node.Arguments()) == 1 {
		return node
	}
	if isMemberExpression(node) {
		return getRequireCall(sonar.MemberObject(node))
	}
	return nil
}

// getRootIdentifier walks MemberExpressions (and, implicitly, ChainExpressions /
// parentheses) down to the root Identifier.
func getRootIdentifier(node *ast.Node) *ast.Node {
	current := sonar.Unparen(node)
	for sonar.IsMemberExpression(current) {
		current = sonar.MemberObject(current)
	}
	if current != nil && current.Kind == ast.KindIdentifier {
		return current
	}
	return nil
}

func getMemberNames(node *ast.Node) []string {
	names := []string{}
	current := node
	for isMemberExpression(current) &&
		!sonar.IsComputedMember(current) &&
		sonar.IsIdentifier(sonar.MemberProperty(current)) {
		names = append([]string{sonar.MemberProperty(current).Text()}, names...)
		current = sonar.MemberObject(current)
	}
	return names
}

func isExplicitAsyncCallback(node *ast.Node) bool {
	if node == nil || (node.Kind != ast.KindArrowFunction && node.Kind != ast.KindFunctionExpression) {
		return false
	}
	return ast.HasSyntacticModifier(node, ast.ModifierFlagsAsync) &&
		ast.GetFunctionFlags(node)&ast.FunctionFlagsGenerator == 0
}

func isDefinitelyNonCallable(ctx rule.RuleContext, node *ast.Node) bool {
	t := sonar.GetTypeFromTreeNode(ctx, node)
	if sonar.IsAnyOrUnknownType(t) || isUncertainType(t) {
		return false
	}

	types := []*checker.Type{t}
	if t.IsUnion() {
		types = t.Types()
	}
	for _, constituent := range types {
		if sonar.IsAnyOrUnknownType(constituent) || isUncertainType(constituent) {
			return false
		}
		if len(ctx.TypeChecker.GetCallSignatures(constituent)) != 0 {
			return false
		}
	}
	return true
}

func isUncertainType(t *checker.Type) bool {
	flags := t.Flags()
	return flags&(checker.TypeFlagsAny|
		checker.TypeFlagsUnknown|
		checker.TypeFlagsTypeParameter|
		checker.TypeFlagsIndexedAccess|
		checker.TypeFlagsConditional|
		checker.TypeFlagsSubstitution) != 0
}

func getNonCallableSuggestion(ctx rule.RuleContext, actual *ast.Node) []rule.RuleSuggestion {
	if !isCallExpression(actual) && actual.Kind != ast.KindNewExpression {
		return nil
	}
	if sonar.IsThenableOrThenableUnion(ctx, actual) {
		return nil
	}

	return []rule.RuleSuggestion{
		{
			Message: buildWrapInCallbackMessage(),
			FixesArr: []rule.RuleFix{
				rule.RuleFixReplace(ctx.SourceFile, actual, "() => "+getText(ctx, actual)),
			},
		},
	}
}

func getAsyncCallbackSuggestion(ctx rule.RuleContext, assertion *exceptionAssertion) []rule.RuleSuggestion {
	callback := getEnclosingAsyncTestCallback(ctx, assertion.call)
	if callback == nil || !isStandaloneExpression(assertion.call) {
		return nil
	}

	target := assertion.not
	if target == nil {
		target = sonar.MemberProperty(sonar.Callee(assertion.call))
	}
	return []rule.RuleSuggestion{
		{
			Message: buildUseRejectionAssertionMessage(),
			FixesArr: []rule.RuleFix{
				rule.RuleFixInsertBefore(ctx.SourceFile, assertion.root, "await "),
				rule.RuleFixReplace(ctx.SourceFile, assertion.actual, "("+getText(ctx, assertion.actual)+")()"),
				rule.RuleFixInsertBefore(ctx.SourceFile, target, "rejects."),
			},
		},
	}
}

func getEnclosingAsyncTestCallback(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		if !sonar.IsFunctionNode(ancestor) {
			continue
		}

		parent := sonar.ESTreeParent(ancestor)
		if ancestor.Kind == ast.KindFunctionDeclaration {
			return nil
		}
		callback := ancestor
		if !ast.HasSyntacticModifier(callback, ast.ModifierFlagsAsync) ||
			firstParamIsIdentifier(callback) ||
			!isCallNode(parent) ||
			!slices.ContainsFunc(parent.Arguments(), func(argument *ast.Node) bool { return sonar.Unparen(argument) == callback }) ||
			!isRecognizedTestOrHook(ctx, parent) {
			return nil
		}
		return callback
	}
	return nil
}

// firstParamIsIdentifier is `callback.params[0]?.type === 'Identifier'`: a plain
// parameter (no destructuring, default value or rest).
func firstParamIsIdentifier(fn *ast.Node) bool {
	params := fn.Parameters()
	if len(params) == 0 {
		return false
	}
	param := params[0]
	declaration := param.AsParameterDeclaration()
	name := param.Name()
	return name != nil && name.Kind == ast.KindIdentifier && declaration.Initializer == nil && declaration.DotDotDotToken == nil
}

func isStandaloneExpression(node *ast.Node) bool {
	if sonar.HasChainExpressionParent(node) {
		// ESTree parent is the ChainExpression
		return false
	}
	parent := sonar.ESTreeParent(node)
	return parent != nil && parent.Kind == ast.KindExpressionStatement
}

func isRecognizedTestOrHook(ctx rule.RuleContext, call *ast.Node) bool {
	callee := sonar.Callee(call)
	if fqn, ok := sonar.GetFullyQualifiedName(ctx, callee); ok && fqn != "" {
		for _, moduleName := range supportedModules {
			prefix := strings.ReplaceAll(moduleName, "/", ".") + "."
			if !strings.HasPrefix(fqn, prefix) {
				continue
			}
			parts := strings.Split(fqn[len(prefix):], ".")
			return slices.Contains(testConstructs, parts[0]) &&
				allIn(parts[1:], testModifiers) &&
				isRuntimeBinding(ctx, callee)
		}
	}

	return false
}

func allIn(values []string, allowed []string) bool {
	for _, value := range values {
		if !slices.Contains(allowed, value) {
			return false
		}
	}
	return true
}

func getText(ctx rule.RuleContext, node *ast.Node) string {
	return scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, node, false)
}

// isCallNode is ESTree `node.type === 'CallExpression'` for a node that is not
// reached as a child (listener node, parent): `import(...)` excluded.
func isCallNode(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindCallExpression && node.Expression().Kind != ast.KindImportKeyword
}

// isCallExpression is ESTree `child.type === 'CallExpression'` for a node reached
// through an ESTree child accessor.
func isCallExpression(child *ast.Node) bool {
	return isCallNode(child) && !sonar.HasChainExpressionParent(child)
}

// isMemberExpression is ESTree `child.type === 'MemberExpression'` for a node
// reached through an ESTree child accessor.
func isMemberExpression(child *ast.Node) bool {
	return sonar.IsMemberExpression(child) && !sonar.HasChainExpressionParent(child)
}
