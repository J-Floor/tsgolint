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
// Go translation of SonarJS rules/helpers/testing/assertion-frameworks.ts (master @ 7d097df4).
//
// Ported symbols: assertionFrameworks (the catalog; its `isAssertion` detectors and
// the `imports` / `dependencies` of every entry), allAssertionFrameworks,
// AssertionEvidenceProfile, hasAssertionEvidenceSource, isAssertionEvidence
// (unexported: hasAssertionFrameworkSource, getFrameworkEntries, ASSERTION_FRAMEWORK_KEYS).
// Not ported: isTSAssertion / getAsyncAssertionNode of the catalog entries,
// getTestAsyncAssertionNode, isTypeScriptAssertionEvidence, AssertionEvidenceExtension
// (`isTSAssertionFallback`), AssertionExecution(Profile), hasAssertionExecutionSource,
// getAssertionExecution (no caller: S8785, the only consumer, reaches only
// allAssertionFrameworks and isAssertionEvidence; the type-aware detectors need the
// ESTree-to-TS node maps of typescript-eslint). The Angular entry has no ESTree
// detector (its `isAssertion` is `() => false`): only its `imports` entry exists,
// and angular.ts (a type-aware detector only) is not ported.
//
// DIVERGENCES:
//   - The profile type is the set AssertionEvidenceProfile (map[AssertionFramework]struct{})
//     because the only extension of an evidence profile, `isTSAssertionFallback`, is
//     not ported; AllAssertionFrameworks takes no overrides.
//   - TS caches framework entries per profile identity (a WeakMap): Go has no
//     package-level mutable state, so the entries are rebuilt per call, in catalog
//     order (TS: in profile insertion order; only `some` is used, so the order does
//     not change a result).
//   - The `testCase?` argument is a *FrameworkTestCase (nil = undefined); only AVA
//     reads it (as in TS, where AVA needs a registered test's callback).

package sonartesting

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// AssertionFramework is a key of the assertion framework catalog.
type AssertionFramework string

const (
	AssertionFrameworkAva          AssertionFramework = "ava"
	AssertionFrameworkAngular      AssertionFramework = "angular"
	AssertionFrameworkChai         AssertionFramework = "chai"
	AssertionFrameworkSinon        AssertionFramework = "sinon"
	AssertionFrameworkSupertest    AssertionFramework = "supertest"
	AssertionFrameworkNodeAssert   AssertionFramework = "nodeAssert"
	AssertionFrameworkNodeTest     AssertionFramework = "nodeTest"
	AssertionFrameworkUvu          AssertionFramework = "uvu"
	AssertionFrameworkVitest       AssertionFramework = "vitest"
	AssertionFrameworkCypress      AssertionFramework = "cypress"
	AssertionFrameworkGlobalExpect AssertionFramework = "globalExpect"
	AssertionFrameworkAwsCdk       AssertionFramework = "awsCdk"
)

// assertionFrameworkDefinition is one catalog entry. `imports` are module specifiers
// whose presence in the linted file proves the framework is in play; `dependencies`
// are packages that expose their assertion API as globals, so a manifest dependency
// is enough and no import appears in the file.
type assertionFrameworkDefinition struct {
	key          AssertionFramework
	imports      []string
	dependencies []string
	isAssertion  func(ctx rule.RuleContext, node *ast.Node, testCase *FrameworkTestCase) bool
}

// assertionFrameworks is the catalog, in the order of the TS object. Read-only.
var assertionFrameworks = []assertionFrameworkDefinition{
	{
		key: AssertionFrameworkAva,
		// AVA needs both a declared dependency and an imported test binding. The shared
		// test declaration lookup verifies them before providing a callback to the
		// detector.
		isAssertion: AvaIsAssertion,
	},
	{
		key:         AssertionFrameworkAngular,
		imports:     []string{"@angular/common/http/testing"},
		isAssertion: func(rule.RuleContext, *ast.Node, *FrameworkTestCase) bool { return false },
	},
	{
		key:     AssertionFrameworkChai,
		imports: []string{"chai"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return ChaiIsAssertion(ctx, node)
		},
	},
	{
		key:     AssertionFrameworkSinon,
		imports: []string{"sinon"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return SinonIsAssertion(ctx, node)
		},
	},
	{
		key:     AssertionFrameworkSupertest,
		imports: []string{"supertest"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return SupertestIsAssertion(ctx, node)
		},
	},
	{
		key:     AssertionFrameworkNodeAssert,
		imports: []string{"assert", "assert/strict", "node:assert", "node:assert/strict"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return IsNodeAssertAssertion(ctx, node)
		},
	},
	{
		// `node:test`'s own `t.assert.*`. Separate from `nodeAssert`: same underlying
		// methods, but reached through the runner-supplied test context, so neither the
		// import nor the receiver looks like `node:assert`.
		//
		// `imports` is deliberately empty even though `node:test` would qualify. Listing
		// it would make every `node:test` file an assertion-evidence source, which is a
		// gating change: rules would start analysing files they skip today. This entry
		// exists to stop `t.assert.*` being missed in files already under analysis, not
		// to widen which files those are.
		key: AssertionFrameworkNodeTest,
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return NodeTestIsAssertion(ctx, node)
		},
	},
	{
		key:     AssertionFrameworkUvu,
		imports: []string{"uvu/assert"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return UvuIsAssertion(ctx, node)
		},
	},
	{
		key:     AssertionFrameworkVitest,
		imports: []string{"vitest", "vitest/node"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return VitestIsAssertion(ctx, node)
		},
	},
	{
		// Cypress exposes `cy` as a global, so a manifest dependency is the only signal:
		// the spec file never imports the package.
		key:          AssertionFrameworkCypress,
		dependencies: []string{"cypress"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return CypressIsAssertion(ctx, node)
		},
	},
	{
		key:          AssertionFrameworkGlobalExpect,
		imports:      []string{"bun:test", "@playwright/test"},
		dependencies: []string{"jasmine", "jest", "cypress", "@playwright/test"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return isCallNode(node) && IsGlobalExpectAssertion(ctx, node)
		},
	},
	{
		key:     AssertionFrameworkAwsCdk,
		imports: []string{"aws-cdk-lib/assertions"},
		isAssertion: func(ctx rule.RuleContext, node *ast.Node, _ *FrameworkTestCase) bool {
			return AwsCdkIsAssertion(ctx, node)
		},
	},
}

// AssertionEvidenceProfile is a rule's selection of frameworks from the catalog. A
// framework that is not in the profile is invisible to the evidence functions, both
// for `imports`/`dependencies` gating and for detection.
type AssertionEvidenceProfile map[AssertionFramework]struct{}

// AllAssertionFrameworks is the Go form of `allAssertionFrameworks()`: a profile
// covering every framework of the catalog, for rules that react to all of them.
func AllAssertionFrameworks() AssertionEvidenceProfile {
	profile := make(AssertionEvidenceProfile, len(assertionFrameworks))
	for _, framework := range assertionFrameworks {
		profile[framework.key] = struct{}{}
	}
	return profile
}

// HasAssertionEvidenceSource is the Go form of `hasAssertionEvidenceSource(context,
// profile)`: whether the linted file imports, or the project depends on, any framework
// in profile. Rules gate on this to stay silent in files that are not tests.
func HasAssertionEvidenceSource(ctx rule.RuleContext, profile AssertionEvidenceProfile) bool {
	var imports, dependencies []string
	for _, framework := range assertionFrameworkEntries(profile) {
		imports = append(imports, framework.imports...)
		dependencies = append(dependencies, framework.dependencies...)
	}
	return sonar.ImportsOrDependsOnModule(ctx, imports, dependencies)
}

// IsAssertionEvidence is the Go form of `isAssertionEvidence(context, node, profile,
// testCase)`: whether node is an assertion call from any framework in profile.
// Pure-AST: needs no type information. Frameworks outside the profile are invisible,
// so this answers "did the rule see an assertion it cares about?", not "is this an
// assertion?". testCase nil stands for TS undefined.
func IsAssertionEvidence(ctx rule.RuleContext, node *ast.Node, profile AssertionEvidenceProfile, testCase *FrameworkTestCase) bool {
	for _, framework := range assertionFrameworkEntries(profile) {
		if framework.isAssertion(ctx, node, testCase) {
			return true
		}
	}
	return false
}

func assertionFrameworkEntries(profile AssertionEvidenceProfile) []assertionFrameworkDefinition {
	var entries []assertionFrameworkDefinition
	for _, framework := range assertionFrameworks {
		if _, ok := profile[framework.key]; ok {
			entries = append(entries, framework)
		}
	}
	return entries
}
