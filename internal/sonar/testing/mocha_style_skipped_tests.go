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
// Go translation of the Jasmine, Jest and Mocha skipped-test detectors of SonarJS
// rules/helpers/testing/mocha-style-test-frameworks.ts (master @ 7d097df4), the
// part that rules/helpers/testing/test-frameworks.ts imports.
//
// Ported symbols: isJasmineSkippedTest, isJestSkippedTest, isMochaSkippedTest
// (unexported: JEST_SKIP_FUNCTIONS, MOCHA_SKIP_FUNCTIONS). The rest of the TS file
// is not part of this file (see mocha_style_test_frameworks.go).
//
// DIVERGENCES:
//   none known

package sonartesting

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var jestSkipFunctions = []string{"test", "it", "describe"}

var mochaSkipFunctions = []string{"it", "describe", "context", "specify"}

// IsJasmineSkippedTest is the Go form of `isJasmineSkippedTest(node)`.
func IsJasmineSkippedTest(node *ast.Node) bool {
	return sonar.IsIdentifier(sonar.Callee(node), "xit", "xdescribe", "xcontext")
}

// IsJestSkippedTest is the Go form of `isJestSkippedTest(node)`.
func IsJestSkippedTest(node *ast.Node) bool {
	return slices.ContainsFunc(jestSkipFunctions, func(name string) bool {
		return sonar.IsMethodInvocation(node, name, "skip", 0)
	}) || sonar.IsIdentifier(sonar.Callee(node), "xtest", "xit", "xdescribe")
}

// IsMochaSkippedTest is the Go form of `isMochaSkippedTest(node)`.
func IsMochaSkippedTest(node *ast.Node) bool {
	return slices.ContainsFunc(mochaSkipFunctions, func(name string) bool {
		return sonar.IsMethodInvocation(node, name, "skip", 0)
	}) || sonar.IsIdentifier(sonar.Callee(node), "xit", "xdescribe", "xcontext", "xspecify")
}
