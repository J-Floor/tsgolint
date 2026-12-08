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
// Go translation of SonarJS rules/S8785/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S8785/javascript
//
// DIVERGENCES:
//   - async-analysis.ts is ported as async_analysis.go in this package; see its
//     DIVERGENCES.
//   - `isRequiredParserServices(parserServices)` is always true (tsgolint always has
//     types): the untyped branches are translated as the typed ones, and the
//     `tsNodeToESTreeNodeMap.get(decl)` lookups become "the declaration is in the
//     file being linted" (a cross-file declaration has no ESTree node) plus
//     isFunctionLike.
//   - The rule declares `hasSecondaries`: secondary locations are labelled ranges
//     on the diagnostic (sonar.Report); the TS `sonarRuntime` message id is not
//     used, the messages keep their own ids (removeAsync, asyncSuiteCallback,
//     asyncHelperCall; suggestion removeAsyncQuickFix).
//   - `ts.getCombinedModifierFlags(decl) & ts.ModifierFlags.Async` is
//     ast.GetCombinedModifierFlags.
//   - `CallExpression` is the enter listener on KindCallExpression; a call to
//     `import(...)` (ESTree ImportExpression) is skipped. Callee, arguments and
//     statement expressions are read unparenthesised, and a call that ends an
//     optional chain is not an ESTree CallExpression where the TS inspects an
//     ExpressionStatement expression or an await argument.
//   - Assertion profile: `allAssertionFrameworks()` is built once per Run
//     instead of at module load.
//   - reportRemoveAsync: the `async` token is the async modifier of an arrow
//     function, function expression or function declaration (its ESTree first
//     token). A method, accessor or constructor starts with another token in
//     ESTree, so nothing is reported for it, as in TS. The token after `async` is
//     found with scanner.SkipTrivia (comments skipped, as getTokenAfter does).
//   - The TS `visitorKeys` argument of childrenOf is dropped (sonar.ChildrenOf).
//   - The test file shows how the cases with a `filename` are mapped.

package synchronous_suite_callback

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/calltodeclaration"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
)

// Frameworks that run a suite's callback synchronously during the discovery phase. Vitest is
// intentionally excluded: it awaits the suite callback, so an async callback is safe there.
// `@jest/globals` is the explicit Jest entry point (`import { describe } from '@jest/globals'`) and
// must be treated like `jest`, mirroring S8780.
var supportedFrameworks = []string{"jest", "@jest/globals", "mocha", "cypress"}

// Suite-defining identifiers whose callback runs during discovery. `xdescribe`/`xcontext` (skip
// variants) are intentionally absent: their tests are excluded from the run, so an async callback
// cannot silently drop them.
var suiteBaseNames = map[string]struct{}{"describe": {}, "context": {}, "suite": {}, "fdescribe": {}}

// Modifiers allowed on a raising suite form: `describe.only`, `describe.each`,
// `describe.only.each`, etc. `skip` is excluded, which leaves `describe.skip`, `context.skip`,
// `suite.skip`, and `describe.skip.each` out of scope.
var raisingModifiers = map[string]struct{}{"only": {}, "each": {}}

// Test- and suite-registering identifiers, used to detect the tests dropped after an `await`.
var testAndSuiteNames = func() map[string]struct{} {
	names := map[string]struct{}{}
	for _, name := range sonartesting.TestFunctionNames {
		names[name] = struct{}{}
	}
	for _, name := range sonartesting.SuiteFunctionNames {
		names[name] = struct{}{}
	}
	return names
}()

type raisingSuiteCallback struct {
	callback    *ast.Node
	byReference bool
}

type asyncSuiteOutcomeKind int

const (
	noTopLevelAwait asyncSuiteOutcomeKind = iota
	awaitedHelperReported
	asyncSuiteReported
)

type asyncSuiteOutcome struct {
	kind      asyncSuiteOutcomeKind
	skipAwait *ast.Node
}

const (
	removeAsyncText        = `Remove the "async" keyword from this test suite callback; a test suite callback must be synchronous.`
	asyncSuiteCallbackText = `Move this async setup into a lifecycle hook or a test callback; any test declared after this "await" is silently dropped.`
	removeAsyncQuickFix    = `Remove the "async" keyword`
	droppedTest            = `This test is declared after the await and is never registered.`
	asyncHelperCallText    = `This async helper silently drops tests; remove its "async" keyword and move async setup into a lifecycle hook or a test callback.`
)

var (
	messageRemoveAsync        = rule.RuleMessage{Id: "removeAsync", Description: removeAsyncText}
	messageAsyncSuiteCallback = rule.RuleMessage{Id: "asyncSuiteCallback", Description: asyncSuiteCallbackText}
	messageRemoveAsyncFix     = rule.RuleMessage{Id: "removeAsyncQuickFix", Description: removeAsyncQuickFix}
	messageAsyncHelperCall    = rule.RuleMessage{Id: "asyncHelperCall", Description: asyncHelperCallText}
)

// analyzer carries the per-Run state.
type analyzer struct {
	ctx rule.RuleContext
	// Every known assertion framework. This rule does not reason about how a framework executes, only
	// about whether a call is a library assertion — an external API that is never the local async
	// helper this rule resolves — so it opts into all of them. See shouldSkipHelperResolution.
	assertionProfile sonartesting.AssertionEvidenceProfile
}

var SynchronousSuiteCallbackRule = rule.Rule{
	Name: "synchronous-suite-callback",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.ImportsOrDependsOnModule(ctx, supportedFrameworks, supportedFrameworks) {
			return rule.RuleListeners{}
		}
		a := &analyzer{ctx: ctx, assertionProfile: sonartesting.AllAssertionFrameworks()}
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				raising := a.getRaisingSuiteCallback(node)
				if raising == nil {
					return
				}
				a.visitRaisingSuiteCallback(raising)
			},
		}
	},
}

func isAsync(node *ast.Node) bool {
	return ast.HasSyntacticModifier(node, ast.ModifierFlagsAsync)
}

func (a *analyzer) visitRaisingSuiteCallback(raising *raisingSuiteCallback) {
	callback := raising.callback
	var outcome *asyncSuiteOutcome
	if isAsync(callback) {
		outcome = a.analyzeAsyncSuiteCallback(callback)
	}

	if outcome != nil && outcome.kind == noTopLevelAwait {
		// Async callback, no top-level await: remove the misleading async keyword.
		a.reportRemoveAsync(callback, !raising.byReference)
	}

	var skipAwait *ast.Node
	if outcome != nil && outcome.kind == awaitedHelperReported {
		skipAwait = outcome.skipAwait
	}
	a.reportUnawaitedAsyncHelperCalls(callback, skipAwait)
}

func (a *analyzer) analyzeAsyncSuiteCallback(callback *ast.Node) *asyncSuiteOutcome {
	topLevelAwait := findFirstTopLevelAwait(a.ctx, callback)
	if topLevelAwait == nil {
		return &asyncSuiteOutcome{kind: noTopLevelAwait}
	}

	if outcome := a.tryReportAwaitedAsyncHelperCall(callback, topLevelAwait); outcome != nil {
		return outcome
	}

	a.reportAsyncSuiteCallback(callback, topLevelAwait)
	return &asyncSuiteOutcome{kind: asyncSuiteReported}
}

func (a *analyzer) tryReportAwaitedAsyncHelperCall(callback *ast.Node, topLevelAwait *ast.Node) *asyncSuiteOutcome {
	awaitedCall := getAwaitedCall(topLevelAwait)
	if awaitedCall == nil {
		return nil
	}

	var nextDescribeAwait *ast.Node
	if body := callback.Body(); body != nil && body.Kind == ast.KindBlock {
		nextDescribeAwait = a.findNextTopLevelAwaitAfter(body, topLevelAwait)
	}
	reported := a.reportAsyncHelperCall(awaitedCall, callback, topLevelAwait, nextDescribeAwait)
	if !reported {
		return nil
	}

	return &asyncSuiteOutcome{kind: awaitedHelperReported, skipAwait: topLevelAwait}
}

func (a *analyzer) reportAsyncSuiteCallback(callback *ast.Node, topLevelAwait *ast.Node) {
	secondaryLocations := []sonar.IssueLocation{}
	for _, test := range findTestsRegisteredAfter(a.ctx, callback, topLevelAwait, testAndSuiteNames, nil) {
		secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocation(a.ctx.SourceFile, test, droppedTest))
	}

	sonar.Report(a.ctx, sonar.ReportDescriptor{
		Message: messageAsyncSuiteCallback,
		Node:    topLevelAwait,
	}, secondaryLocations)
}

// getRaisingSuiteCallback returns the function callback of `node` when `node` is a supported suite
// form that runs its callback during discovery; otherwise nil. Handles direct calls
// (`describe(name, fn)`, `describe.only(name, fn)`) and the curried `.each` form
// (`describe.each(table)(name, fn)`), where the callback lives in the outer call's arguments.
func (a *analyzer) getRaisingSuiteCallback(node *ast.Node) *raisingSuiteCallback {
	parts := sonartesting.GetMochaCalleeParts(sonar.Callee(node))
	if parts == nil {
		return nil
	}
	if _, ok := suiteBaseNames[parts.Base.Text()]; !ok {
		return nil
	}
	for _, modifier := range parts.Modifiers {
		if _, ok := raisingModifiers[modifier]; !ok {
			return nil
		}
	}
	if !a.isSupportedFrameworkConstruct(parts.Base) {
		return nil
	}
	arguments := node.Arguments()
	for _, argument := range arguments {
		argument = sonar.Unparen(argument)
		if isSuiteCallback(argument) {
			return &raisingSuiteCallback{callback: argument, byReference: false}
		}
	}
	for _, argument := range arguments {
		argument = sonar.Unparen(argument)
		if argument.Kind != ast.KindIdentifier {
			continue
		}
		decl := calltodeclaration.FollowReferenceToDeclaration(a.ctx, argument)
		if decl == nil {
			continue
		}
		if !a.isInFile(decl) || !isFunctionLike(decl) {
			continue
		}
		return &raisingSuiteCallback{callback: decl, byReference: true}
	}
	return nil
}

// isInFile stands for `tsNodeToESTreeNodeMap.get(decl)` being defined: only the
// declarations of the linted file have an ESTree node.
func (a *analyzer) isInFile(decl *ast.Node) bool {
	return ast.GetSourceFileOfNode(decl) == a.ctx.SourceFile
}

// isSuiteCallback is the type guard for inline function callbacks (the describe callback is always
// an expression).
func isSuiteCallback(node *ast.Node) bool {
	return node.Kind == ast.KindFunctionExpression || node.Kind == ast.KindArrowFunction
}

// isSupportedFrameworkConstruct: whether the suite identifier comes from a supported framework. An
// imported/required name must resolve to `jest`, `@jest/globals`, `mocha`, or `cypress` (this
// excludes Vitest); a locally-defined name is rejected; an unresolved global is accepted, since the
// file-level dependency gate already confirmed a supported framework is in use.
func (a *analyzer) isSupportedFrameworkConstruct(identifier *ast.Node) bool {
	variable := sonar.GetVariableFromScope(sonar.GetScope(a.ctx, identifier), identifier.Text())
	if variable != nil && len(variable.Defs) > 0 {
		fqn, ok := sonar.GetFullyQualifiedName(a.ctx, identifier)
		if !ok {
			return false
		}
		// `getFullyQualifiedName` splits the module path on `/`, so a scoped entry point like
		// `@jest/globals` yields the prefix `@jest.globals` (not a single first segment). Match the
		// whole module prefix rather than `fqn.split('.')[0]`.
		for _, module := range supportedFrameworks {
			prefix := strings.ReplaceAll(module, "/", ".")
			if fqn == prefix || strings.HasPrefix(fqn, prefix+".") {
				return true
			}
		}
		return false
	}
	return true
}

func (a *analyzer) reportRemoveAsync(callback *ast.Node, withQuickFix bool) {
	// The first ESTree token of an arrow function, function expression or function declaration is
	// its `async` modifier; a method, accessor or constructor starts with another token.
	switch callback.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration:
	default:
		return
	}
	var asyncToken *ast.Node
	if modifiers := callback.Modifiers(); modifiers != nil {
		for _, modifier := range modifiers.Nodes {
			if modifier.Kind == ast.KindAsyncKeyword {
				asyncToken = modifier
				break
			}
		}
	}
	if asyncToken == nil {
		return
	}
	asyncRange := core.NewTextRange(scanner.GetTokenPosOfNode(asyncToken, a.ctx.SourceFile, false), asyncToken.End())
	// This rule declares `hasSecondaries`: the report goes through the `report` helper in TS; the
	// Go report helper is used here for the same shape.
	descriptor := sonar.ReportDescriptor{
		Loc:     &asyncRange,
		Message: messageRemoveAsync,
	}
	if withQuickFix {
		descriptor.Suggestions = func() []rule.RuleSuggestion {
			tokenAfterAsyncStart := scanner.SkipTrivia(a.ctx.SourceFile.Text(), asyncRange.End())
			return []rule.RuleSuggestion{{
				Message:  messageRemoveAsyncFix,
				FixesArr: []rule.RuleFix{rule.RuleFixRemoveRange(core.NewTextRange(asyncRange.Pos(), tokenAfterAsyncStart))},
			}}
		}
	}
	sonar.Report(a.ctx, descriptor, nil)
}

// reportUnawaitedAsyncHelperCalls walks the top-level statements of `callback`'s body (not crossing
// function boundaries) and reports `asyncHelperCall` for each `CallExpression` statement whose
// target is an async function with at least one test registered after a top-level `await` inside
// it.
//
// `skipAwait` is an optional `AwaitExpression` node already handled by the caller (the top-level
// await of the describe callback). Any statement whose expression IS that node is skipped.
//
// Returns true if at least one issue was reported.
func (a *analyzer) reportUnawaitedAsyncHelperCalls(callback *ast.Node, skipAwait *ast.Node) bool {
	body := callback.Body()
	if body == nil {
		return false
	}
	reported := false
	isBlock := body.Kind == ast.KindBlock
	// Block body: seed the stack with direct statement children.
	// Concise-body arrow (`() => expr`): seed with the expression itself so it falls through the
	// while loop below. The expression is identified inside the loop by `current === body`.
	var stack []*ast.Node
	if isBlock {
		stack = append(stack, sonar.ChildrenOf(body)...)
	} else {
		stack = []*ast.Node{body}
	}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if current == nil || sonar.IsFunctionNode(current) {
			continue
		}
		var expr *ast.Node
		if current.Kind == ast.KindExpressionStatement {
			expr = sonar.Unparen(current.Expression())
		} else if !isBlock && current == body {
			expr = sonar.Unparen(body)
		}
		if expr == nil {
			stack = append(stack, sonar.ChildrenOf(current)...)
			continue
		}
		var nextDescribeAwait *ast.Node
		if isBlock {
			nextDescribeAwait = a.findNextTopLevelAwaitAfter(body, expr)
		}
		reported = a.reportAsyncHelperExpression(expr, callback, skipAwait, nextDescribeAwait) || reported
	}
	return reported
}

func (a *analyzer) reportAsyncHelperExpression(expr *ast.Node, callback *ast.Node, skipAwait *ast.Node, nextDescribeAwait *ast.Node) bool {
	// Unawaited call: helper() / () => helper()
	if isESTreeCall(expr) && !a.shouldSkipHelperResolution(expr) {
		return a.reportAsyncHelperCall(expr, callback, nil, nil)
	}
	// Awaited call: await helper() / async () => await helper()
	// Skip if this is the top-level-await already handled by the outer detection branch.
	if expr.Kind == ast.KindAwaitExpression && expr != skipAwait {
		argument := sonar.Unparen(expr.Expression())
		if isESTreeCall(argument) && !a.shouldSkipHelperResolution(argument) {
			return a.reportAsyncHelperCall(argument, callback, expr, nextDescribeAwait)
		}
	}
	return false
}

func (a *analyzer) findNextTopLevelAwaitAfter(body *ast.Node, afterNode *ast.Node) *ast.Node {
	afterEnd := nodeEnd(a.ctx, afterNode)
	for _, stmt := range body.Statements() {
		if stmt.Kind != ast.KindExpressionStatement {
			continue
		}
		expression := sonar.Unparen(stmt.Expression())
		if expression.Kind == ast.KindAwaitExpression && nodeStart(a.ctx, stmt) >= afterEnd {
			return expression
		}
	}
	return nil
}

// shouldSkipHelperResolution: whether `call` is known not to be the local async helper this rule
// looks for, so resolution can stop before walking to a declaration. Two kinds qualify: a
// test/suite registration from a supported framework, and any library assertion — both are
// external APIs.
func (a *analyzer) shouldSkipHelperResolution(call *ast.Node) bool {
	calleeParts := sonartesting.GetMochaCalleeParts(sonar.Callee(call))
	isKnownFrameworkRegistration := false
	if calleeParts != nil {
		_, structural := sonartesting.TestFrameworkStructureFunctions[calleeParts.Base.Text()]
		isKnownFrameworkRegistration = structural && a.isSupportedFrameworkConstruct(calleeParts.Base)
	}
	return isKnownFrameworkRegistration || sonartesting.IsAssertionEvidence(a.ctx, call, a.assertionProfile, nil)
}

// reportAsyncHelperCall checks whether `callNode` targets an async function that drops tests after
// its first top-level `await`. If so, reports `asyncHelperCall` on `callNode` with the dropped tests
// as secondaries.
//
// When `awaitNode` is provided, the call is awaited at `awaitNode` inside the describe callback,
// so tests dropped in the describe body after `awaitNode` are also collected as secondaries.
//
// Returns true if an issue was reported.
func (a *analyzer) reportAsyncHelperCall(callNode *ast.Node, describeCallback *ast.Node, awaitNode *ast.Node, nextDescribeAwait *ast.Node) bool {
	decl := calltodeclaration.FollowCallToDeclaration(a.ctx, callNode)
	if decl == nil {
		return false
	}

	// Only flag async functions.
	if ast.GetCombinedModifierFlags(decl)&ast.ModifierFlagsAsync == 0 {
		return false
	}

	// Skip cross-file declarations (no ESTree nodes available for secondary locations, and we
	// cannot confirm dropped tests without the body).
	if !a.isInFile(decl) || !isFunctionLike(decl) {
		return false
	}

	// Find the first top-level await inside the helper.
	helperAwait := findFirstTopLevelAwait(a.ctx, decl)
	if helperAwait == nil {
		return false
	}

	// Require at least one test dropped after the await inside the helper.
	droppedInHelper := findTestsRegisteredAfter(a.ctx, decl, helperAwait, testAndSuiteNames, nil)
	if len(droppedInHelper) == 0 {
		return false
	}

	// If the call is awaited inside the describe callback, also collect tests dropped in the
	// describe body after the await expression, up to the next top-level await (if any) to avoid
	// overlapping secondaries when multiple sequential awaited helpers are reported.
	var droppedInDescribe []*ast.Node
	if awaitNode != nil {
		droppedInDescribe = findTestsRegisteredAfter(a.ctx, describeCallback, awaitNode, testAndSuiteNames, nextDescribeAwait)
	}

	secondaryLocations := []sonar.IssueLocation{}
	for _, test := range append(append([]*ast.Node{}, droppedInHelper...), droppedInDescribe...) {
		secondaryLocations = append(secondaryLocations, sonar.ToSecondaryLocation(a.ctx.SourceFile, test, droppedTest))
	}

	sonar.Report(a.ctx, sonar.ReportDescriptor{
		Message: messageAsyncHelperCall,
		Node:    callNode,
	}, secondaryLocations)
	return true
}
