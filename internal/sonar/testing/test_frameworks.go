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
// Go translation of SonarJS rules/helpers/testing/test-frameworks.ts (master @ 7d097df4).
//
// Ported symbols: TEST_FRAMEWORK_STRUCTURE_FUNCTIONS, isTestFrameworkCall,
// FrameworkTestCase, TestDeclaration, getTestDeclarationLookup, SkippedTest.
// Not ported: getSkippedTestLookup (no caller in the ported rules: S2004, S8785 and
// S8968 only use isTestFrameworkCall and TEST_FRAMEWORK_STRUCTURE_FUNCTIONS; and it
// needs `getPackageJsonManifestsSanitizePaths(context).length > 0`, i.e. "a
// package.json exists between the file and the top directory", which
// internal/sonar/dependencies.go does not export). All of its other inputs are
// ported: IsJasmineSkippedTest / IsJestSkippedTest / IsMochaSkippedTest
// (mocha_style_skipped_tests.go), VitestIsSkippedTest, PlaywrightIsSkippedTest,
// NodeTestGetSkippedTests.
//
// DIVERGENCES:
//   - TEST_FRAMEWORK_STRUCTURE_FUNCTIONS is the exported read-only map
//     TestFrameworkStructureFunctions (a Set in TS); never write to it.
//   - TestDeclaration.Modifier is "" where TS has `modifier: undefined`.
//   - getTestDeclarationLookup returns nil where TS returns undefined, and the
//     lookup func returns nil where TS returns undefined. The detector list
//     (currently AVA only) is a read-only package table of functions.
//   - `callee.type === 'MemberExpression'` is the chain-aware isMemberExpression
//     (`(describe?.only)(...)` has a ChainExpression callee in ESTree).
//   - The TS `FrameworkTestCase['framework']` literal union is a plain string.

package sonartesting

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

type testDeclarationDetector struct {
	framework       string
	isEnabled       func(ctx rule.RuleContext) bool
	getDeclaration  func(ctx rule.RuleContext, call *ast.Node) (runs bool, modifier string, ok bool)
	extractTestCase func(ctx rule.RuleContext, call *ast.Node) *TestCase
}

var testDeclarationDetectors = []testDeclarationDetector{
	{
		framework:       "ava",
		isEnabled:       AvaIsEnabled,
		getDeclaration:  AvaGetTestDeclaration,
		extractTestCase: AvaExtractTestCase,
	},
}

// FrameworkTestCase is the Go form of `FrameworkTestCase`: a TestCase and the
// framework that declared it.
type FrameworkTestCase struct {
	TestCase
	Framework string
}

// TestDeclaration is the Go form of the `TestDeclaration` returned by the lookup.
type TestDeclaration struct {
	Runs     bool
	Modifier string
	// GetTestCase resolves the test callback on request; nil stands for TS null.
	GetTestCase func() *FrameworkTestCase
}

// TestDeclarationLookup is the function returned by GetTestDeclarationLookup.
type TestDeclarationLookup func(call *ast.Node) *TestDeclaration

// GetTestDeclarationLookup is the Go form of `getTestDeclarationLookup(context)`:
// finds declarations for registered frameworks (currently AVA). nil when no
// registered framework is enabled.
func GetTestDeclarationLookup(ctx rule.RuleContext) TestDeclarationLookup {
	var detectors []testDeclarationDetector
	for _, detector := range testDeclarationDetectors {
		if detector.isEnabled(ctx) {
			detectors = append(detectors, detector)
		}
	}
	if len(detectors) == 0 {
		return nil
	}
	return func(call *ast.Node) *TestDeclaration {
		for _, detector := range detectors {
			if runs, modifier, ok := detector.getDeclaration(ctx, call); ok {
				detector := detector
				return &TestDeclaration{
					Runs:     runs,
					Modifier: modifier,
					GetTestCase: func() *FrameworkTestCase {
						test := detector.extractTestCase(ctx, call)
						if test == nil {
							return nil
						}
						return &FrameworkTestCase{TestCase: *test, Framework: detector.framework}
					},
				}
			}
		}
		return nil
	}
}

// SkippedTest is the Go form of the `SkippedTest` type.
type SkippedTest struct {
	Node      *ast.Node
	HasReason bool
	// CommentTarget is the call that may be explained by an adjacent comment; nil
	// when absent.
	CommentTarget *ast.Node
}

// TestFrameworkStructureFunctions is the Go form of
// `TEST_FRAMEWORK_STRUCTURE_FUNCTIONS`: test framework structural functions whose
// callbacks define test structure rather than business logic (Mocha, Jest, Vitest,
// Jasmine, Node.js test runner). Treat it as read-only.
var TestFrameworkStructureFunctions = map[string]struct{}{
	// Test suites
	"describe": {},
	"context":  {}, // Mocha alias for describe
	"suite":    {}, // Mocha TDD interface
	// Test cases
	"it":      {},
	"test":    {},
	"specify": {}, // Mocha alias for it
	// Lifecycle hooks
	"before":     {},
	"after":      {},
	"beforeEach": {},
	"afterEach":  {},
	"beforeAll":  {}, // Jest, Vitest
	"afterAll":   {}, // Jest, Vitest
	// Skipped tests (Mocha, Jest, Jasmine)
	"xdescribe": {},
	"xcontext":  {},
	"xit":       {},
	"xtest":     {},
	// Focused tests (Mocha, Jest, Jasmine)
	"fdescribe": {},
	"fcontext":  {},
	"fit":       {},
	"ftest":     {},
}

// IsTestFrameworkCall is the Go form of `isTestFrameworkCall(node)`: whether a
// CallExpression is a test framework structural function. Handles both direct
// calls (describe()) and member expressions (describe.only()).
func IsTestFrameworkCall(node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	callee := sonar.Callee(node)

	// Direct call: describe("test", () => {})
	if callee.Kind == ast.KindIdentifier {
		_, ok := TestFrameworkStructureFunctions[callee.Text()]
		return ok
	}

	// Member expression: describe.only("test", () => {}), test.skip("test", () => {}), etc.
	if isMemberExpression(callee) {
		object := sonar.MemberObject(callee)
		if object.Kind == ast.KindIdentifier {
			_, ok := TestFrameworkStructureFunctions[object.Text()]
			return ok
		}
	}

	return false
}
