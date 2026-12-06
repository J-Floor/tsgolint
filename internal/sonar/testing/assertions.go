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
// Go translation of SonarJS rules/helpers/assertions.ts at commit 7d097df4.
// Ported symbols: Assertion (+ AssertionPredicate, AssertionStyle and the
// predicate / comparison variants), extractTestAssertion; unexported:
// JEST_PREDICATES_MAPPING, ASSERTION_LIBRARIES, extractAssertionFromLibraries,
// extractExpectAssertion, getJestComparison, extractExpectChain,
// extractNodeJSAssertion, getNodeJSComparison, getNodeJSAssertCall,
// normalizeNodeJSAssertMethod, isStrictNodeJSAssertFqn,
// getNodeJSAssertMethodFromFqn, getNodeJSAssertMethodFromName (getArgumentAtIndex
// is shared with assertions_chai_common.go: same body).
//
// DIVERGENCES:
//   - The TS discriminated union `PredicateAssertion | ComparisonAssertion` is one
//     struct: Predicate is set only for Kind == KindPredicate, Comparison and
//     Expected only for Kind == KindComparison. nil stands for TS null.
//   - `JEST_PREDICATES_MAPPING[matcher.name]` is a plain object in TS, so matcher
//     names that are Object.prototype keys (`toString`, `constructor`,
//     `hasOwnProperty`, `valueOf`, ...) yield a non-undefined (function) "predicate"
//     there, and `expect(x).toString()` becomes a bogus predicate assertion. The Go
//     map only knows the five listed matchers, so such calls return nil. No
//     comparison assertion is affected (S5845 only uses comparisons).
//   - Library availability relies on sonar.ImportsModule /
//     sonar.ImportsOrDependsOnModule: dependencies come from package.json names only
//     (see sonar/dependencies.go DIVERGENCES).
//   - getNodeJSAssertCall: a bare global `assert` (no import) takes the
//     fully-qualified-name branch when the checker resolves it to a .d.ts
//     declaration (e.g. @types/node is in the program: sonar builtin global), so
//     `assert.deepEqual` gives 'assert.deepEqual' (loose) and the callee is the
//     report node. Without such a declaration, `assert` is unresolved and takes the
//     name branch (deepEqual/notDeepEqual skipped, property as report node). ESLint
//     resolves globals from its environment configuration instead. This branch is
//     only reached when the file imports a Node.js assert module.
//   - Optional chains: where TS tests a child's `type` without unwrapping a
//     ChainExpression, the Go code treats an outermost optional chain reached as a
//     child as a ChainExpression (see expect_call_chain.go).

package sonartesting

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var jestLikeModules = []string{"vitest", "bun:test", "@jest/globals"}

// Jest-like test runners which expose global methods that can be used in assertions
var jestLikeGlobalModules = []string{"jest"}
var jasmineModules = []string{"jasmine"}
var jasmineGlobalModules = []string{"jasmine", "jasmine-core", "jasmine-node", "karma-jasmine"}
var playwrightModules = []string{"@playwright/test"}
var chaiLikeGlobalModules = []string{
	"chai",
	"chai/register-assert",
	"chai/register-expect",
	"chai/register-should",
	"cypress",
}
var nodeAssertModules = []string{"assert", "node:assert", "assert/strict", "node:assert/strict"}

// AssertionPredicate is the Go form of `AssertionPredicate`.
//
// `defined` is "not undefined" (matches Jest's `toBeDefined`); `exists` is the stricter
// "not null and not undefined" (matches chai's `.exist`/`assert.exists`) — they are genuinely
// different predicates, not two names for the same check. Likewise `true`/`false` are strict
// (`=== true`/`=== false`, matching chai's `isTrue`/`isFalse`/`.true`/`.false`), distinct from
// `truthy`/`falsy` (matching e.g. chai's `isOk`/`.ok`, which accept any truthy/falsy value).
type AssertionPredicate string

const (
	PredicateTruthy    AssertionPredicate = "truthy"
	PredicateFalsy     AssertionPredicate = "falsy"
	PredicateTrue      AssertionPredicate = "true"
	PredicateFalse     AssertionPredicate = "false"
	PredicateDefined   AssertionPredicate = "defined"
	PredicateUndefined AssertionPredicate = "undefined"
	PredicateNull      AssertionPredicate = "null"
	PredicateExists    AssertionPredicate = "exists"
)

// AssertionStyle is the Go form of `AssertionStyle`.
type AssertionStyle string

const (
	StyleJestLike   AssertionStyle = "jest-like"
	StyleJasmine    AssertionStyle = "jasmine"
	StyleChaiBDD    AssertionStyle = "chai-bdd"
	StyleChaiAssert AssertionStyle = "chai-assert"
	StyleCypress    AssertionStyle = "cypress"
	StylePlaywright AssertionStyle = "playwright"
	StyleNodeAssert AssertionStyle = "node-assert"
)

// AssertionKind is the `kind` discriminant of `Assertion`.
type AssertionKind string

const (
	KindPredicate  AssertionKind = "predicate"
	KindComparison AssertionKind = "comparison"
)

// AssertionComparison is `ComparisonAssertion['comparison']`.
type AssertionComparison string

const (
	ComparisonStrict AssertionComparison = "strict"
	ComparisonDeep   AssertionComparison = "deep"
	ComparisonLoose  AssertionComparison = "loose"
)

// Assertion is the Go form of `Assertion`: a cross-framework representation of a
// test assertion.
//
// Predicate assertions (Kind == KindPredicate):
// Jest: `expect(value).toBeTruthy()`, `expect(value).toBeNull()`, ...
// Node.js: `assert.ok(value)`, `assert.strictEqual(value, null)`, ...
// chai: `assert.ok(value)`, `assert.isNull(value)`, ...
//
// Comparison assertions (Kind == KindComparison):
// Jest: `expect(value).toBe(value)`
// Node.js: `assert.strictEqual(value, value)`
// chai: `assert.strictEqual(value, value)`, `expect(value).toEqual(value)`, `value.should.equal(value)`, ...
type Assertion struct {
	Style      AssertionStyle
	Node       *ast.Node
	ReportNode *ast.Node
	Negated    bool
	Kind       AssertionKind
	// Predicate is set when Kind == KindPredicate.
	Predicate AssertionPredicate
	// Comparison is set when Kind == KindComparison.
	Comparison AssertionComparison
	Actual     *ast.Node
	// Expected is set when Kind == KindComparison.
	Expected *ast.Node
}

// jestPredicatesMapping maps common Jest matcher names to their corresponding assertion predicates.
// Also covers Jest-compatible assertion libraries like Vitest, Bun's test runner, etc.
// https://jestjs.io/docs/expect
var jestPredicatesMapping = map[string]AssertionPredicate{
	"toBeTruthy":    PredicateTruthy,
	"toBeFalsy":     PredicateFalsy,
	"toBeDefined":   PredicateDefined,
	"toBeUndefined": PredicateUndefined,
	"toBeNull":      PredicateNull,
}

// https://nodejs.org/api/assert.html
// nodeAssertMethod is one of 'assert' | 'ok' | 'looseDeepEqual' | 'looseNotDeepEqual' |
// 'deepEqual' | 'notDeepEqual' | 'strictEqual' | 'notStrictEqual' | 'deepStrictEqual' |
// 'notDeepStrictEqual'; "" stands for TS null.
type nodeAssertMethod = string

type assertionLibrary struct {
	imports      []string
	dependencies []string
	extract      func(ctx rule.RuleContext, node *ast.Node) *Assertion
}

var assertionLibraries = []assertionLibrary{
	{
		imports:      jestLikeModules,
		dependencies: jestLikeGlobalModules,
		extract: func(_ rule.RuleContext, node *ast.Node) *Assertion {
			return extractExpectAssertion(node, StyleJestLike)
		},
	},
	{
		imports:      jasmineModules,
		dependencies: jasmineGlobalModules,
		extract: func(_ rule.RuleContext, node *ast.Node) *Assertion {
			return extractExpectAssertion(node, StyleJasmine)
		},
	},
	{
		imports:      playwrightModules,
		dependencies: playwrightModules,
		extract: func(_ rule.RuleContext, node *ast.Node) *Assertion {
			return extractExpectAssertion(node, StylePlaywright)
		},
	},
	{
		imports:      chaiLikeGlobalModules,
		dependencies: chaiLikeGlobalModules,
		extract: func(ctx rule.RuleContext, node *ast.Node) *Assertion {
			if assertion := extractChaiAssertion(ctx, node, true); assertion != nil {
				return assertion
			}
			return extractCypressChainAssertion(node)
		},
	},
}

// ExtractTestAssertion is the Go form of `extractTestAssertion(context, node)`.
// node is the node an ESLint listener fires on (a CallExpression or a
// MemberExpression); nil stands for TS null.
func ExtractTestAssertion(ctx rule.RuleContext, node *ast.Node) *Assertion {
	// Explicit imports in the current file are more precise than project-wide dependency signals.
	importedAssertion := extractAssertionFromLibraries(ctx, node, func(library assertionLibrary) bool {
		return sonar.ImportsModule(ctx, library.imports)
	})
	if importedAssertion != nil {
		return importedAssertion
	}

	dependencyAssertion := extractAssertionFromLibraries(ctx, node, func(library assertionLibrary) bool {
		return sonar.ImportsOrDependsOnModule(ctx, library.imports, library.dependencies)
	})
	if dependencyAssertion != nil {
		return dependencyAssertion
	}

	// covers Node.js assert
	if isCallNode(node) && sonar.ImportsModule(ctx, nodeAssertModules) {
		return extractNodeJSAssertion(ctx, node)
	}

	return nil
}

func extractAssertionFromLibraries(ctx rule.RuleContext, node *ast.Node, isAvailable func(library assertionLibrary) bool) *Assertion {
	for _, library := range assertionLibraries {
		if !isAvailable(library) {
			continue
		}

		if assertion := library.extract(ctx, node); assertion != nil {
			return assertion
		}
	}

	return nil
}

func extractExpectAssertion(expectCall *ast.Node, style AssertionStyle) *Assertion {
	if !isCallNode(expectCall) {
		return nil
	}
	if !sonar.IsMethodCall(expectCall) {
		return nil
	}

	callee := sonar.Callee(expectCall)
	matcher := sonar.MemberProperty(callee)
	chain := extractExpectChain(sonar.MemberObject(callee))
	if chain == nil {
		return nil
	}

	actual := getArgumentAtIndex(chain.expectCall, 0)
	if actual == nil {
		return nil
	}

	predicate, isPredicate := jestPredicatesMapping[matcher.Text()]
	if isPredicate && len(expectCall.Arguments()) == 0 {
		return &Assertion{
			Style:      style,
			Kind:       KindPredicate,
			Predicate:  predicate,
			Actual:     actual,
			Negated:    chain.negated,
			Node:       expectCall,
			ReportNode: actual,
		}
	}

	comparison, isComparison := getJestComparison(matcher.Text())
	if isComparison && len(expectCall.Arguments()) == 1 {
		expected := getArgumentAtIndex(expectCall, 0)
		if expected == nil {
			return nil
		}
		return &Assertion{
			Style:      style,
			Kind:       KindComparison,
			Comparison: comparison,
			Actual:     actual,
			Expected:   expected,
			Negated:    chain.negated,
			Node:       expectCall,
			ReportNode: matcher,
		}
	}

	return nil
}

func getJestComparison(name string) (AssertionComparison, bool) {
	switch name {
	case "toBe":
		return ComparisonStrict, true
	case "toEqual", "toStrictEqual":
		return ComparisonDeep, true
	default:
		return "", false
	}
}

type expectChain struct {
	expectCall *ast.Node
	negated    bool
}

func extractExpectChain(node *ast.Node) *expectChain {
	current := node
	negated := false

	for isMemberExpression(current) && !sonar.IsComputedMember(current) {
		// covers cases like `expect(value).not.toBeTruthy()` where the presence of `.not` negates the assertion
		// also guards against invalid chains like `expect(value).toBeTruthy.not`
		if negated || !sonar.IsIdentifier(sonar.MemberProperty(current), "not") {
			return nil
		}
		negated = true
		current = sonar.MemberObject(current)
	}

	// guards against invalid expect chains
	// like `expect(value).toBeTruthy` (missing call)
	if !isCallExpression(current) ||
		len(current.Arguments()) != 1 ||
		!sonar.IsIdentifier(sonar.Callee(current), "expect") {
		return nil
	}

	return &expectChain{expectCall: current, negated: negated}
}

func extractNodeJSAssertion(ctx rule.RuleContext, node *ast.Node) *Assertion {
	assertCall := getNodeJSAssertCall(ctx, node)
	if assertCall == nil {
		return nil
	}

	if assertCall.method == "assert" || assertCall.method == "ok" {
		actual := getArgumentAtIndex(node, 0)
		if actual == nil {
			return nil
		}
		return &Assertion{
			Style:      StyleNodeAssert,
			Kind:       KindPredicate,
			Predicate:  PredicateTruthy,
			Actual:     actual,
			Negated:    false,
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
		Style:      StyleNodeAssert,
		Kind:       KindComparison,
		Comparison: getNodeJSComparison(assertCall.method),
		Actual:     actual,
		Expected:   expected,
		Negated:    assertCall.negated,
		Node:       node,
		ReportNode: assertCall.reportNode,
	}
}

func getNodeJSComparison(method nodeAssertMethod) AssertionComparison {
	switch method {
	case "deepStrictEqual", "notDeepStrictEqual", "deepEqual", "notDeepEqual":
		return ComparisonDeep
	case "looseDeepEqual", "looseNotDeepEqual":
		return ComparisonLoose
	default:
		return ComparisonStrict
	}
}

type nodeJSAssertCall struct {
	method     nodeAssertMethod
	negated    bool
	reportNode *ast.Node
}

func getNodeJSAssertCall(ctx rule.RuleContext, node *ast.Node) *nodeJSAssertCall {
	// fully qualified assert method like `assert.strictEqual()`
	callee := sonar.Callee(node)
	fqn, hasFqn := sonar.GetFullyQualifiedName(ctx, callee)
	if fqnMethod := getNodeJSAssertMethodFromFqn(fqn, hasFqn); fqnMethod != "" {
		return &nodeJSAssertCall{
			// `negated` is derived from the raw method name, before normalization renames
			// e.g. `notDeepEqual` to `looseNotDeepEqual` for a non-strict import, which would
			// otherwise no longer start with `not`.
			method:     normalizeNodeJSAssertMethod(fqnMethod, isStrictNodeJSAssertFqn(fqn, hasFqn)),
			negated:    strings.HasPrefix(fqnMethod, "not"),
			reportNode: callee,
		}
	}

	// `assert.xxx()` where `assert`'s origin isn't traceable via its fully qualified name, e.g. a
	// test-framework-provided `assert` parameter (`QUnit.test('...', assert => { assert.ok(x); })`).
	// Whether such an `assert` is the strict or non-strict variant can't be determined here, so
	// `deepEqual`/`notDeepEqual` — whose comparison kind depends on that — are left unresolved
	// rather than guessing non-strict; the unambiguous methods are still recognized.
	if sonar.IsMethodCall(node) && sonar.IsIdentifier(sonar.MemberObject(callee), "assert") {
		property := sonar.MemberProperty(callee)
		method := getNodeJSAssertMethodFromName(property.Text())
		if method == "deepEqual" || method == "notDeepEqual" {
			return nil
		}
		if method != "" {
			return &nodeJSAssertCall{
				method:     normalizeNodeJSAssertMethod(method, false),
				negated:    strings.HasPrefix(method, "not"),
				reportNode: property,
			}
		}
	}

	return nil
}

func normalizeNodeJSAssertMethod(method nodeAssertMethod, isStrictAssert bool) nodeAssertMethod {
	if method == "deepEqual" {
		if isStrictAssert {
			return method
		}
		return "looseDeepEqual"
	}
	if method == "notDeepEqual" {
		if isStrictAssert {
			return method
		}
		return "looseNotDeepEqual"
	}
	return method
}

func isStrictNodeJSAssertFqn(fqn string, hasFqn bool) bool {
	return hasFqn && strings.HasPrefix(fqn, "assert.strict.")
}

func getNodeJSAssertMethodFromFqn(fqn string, hasFqn bool) nodeAssertMethod {
	if !hasFqn {
		return ""
	}
	switch fqn {
	case "assert", "assert.strict":
		return "assert"
	case "assert.ok", "assert.strict.ok":
		return "ok"
	case "assert.deepEqual", "assert.strict.deepEqual":
		return "deepEqual"
	case "assert.notDeepEqual", "assert.strict.notDeepEqual":
		return "notDeepEqual"
	case "assert.strictEqual", "assert.strict.strictEqual":
		return "strictEqual"
	case "assert.notStrictEqual", "assert.strict.notStrictEqual":
		return "notStrictEqual"
	case "assert.deepStrictEqual", "assert.strict.deepStrictEqual":
		return "deepStrictEqual"
	case "assert.notDeepStrictEqual", "assert.strict.notDeepStrictEqual":
		return "notDeepStrictEqual"
	default:
		return ""
	}
}

// getNodeJSAssertMethodFromName covers cases like
// `const { strictEqual } = require('assert'); strictEqual(...)` or
// `import { strictEqual } from 'assert'; strictEqual(...)`
func getNodeJSAssertMethodFromName(name string) nodeAssertMethod {
	switch name {
	case "ok",
		"deepEqual",
		"notDeepEqual",
		"strictEqual",
		"notStrictEqual",
		"deepStrictEqual",
		"notDeepStrictEqual":
		return name
	default:
		return ""
	}
}
