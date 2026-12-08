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
// Go translation of the second test of SonarJS rules/S9078/unit.test.ts
// ('scopes each duplicate group quickfix to its own cases', master @ 7d097df4).
//
// DIVERGENCES:
//   - ESLint's Linter is replaced by the tsgolint linter run on a program built as
//     rule_tester does; the fix of diagnostics[1] only is applied with
//     linter.ApplyRuleFixes. The program uses the shared file.ts / tsconfig.json.

package no_duplicate_parameterized_test_case

import (
	"regexp"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/bundled"
	"github.com/microsoft/typescript-go/shim/tspath"
	"github.com/microsoft/typescript-go/shim/vfs/cachedvfs"
	"github.com/microsoft/typescript-go/shim/vfs/osvfs"
	"github.com/typescript-eslint/tsgolint/internal/diagnostic"
	"github.com/typescript-eslint/tsgolint/internal/linter"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"
	"gotest.tools/v3/assert"
)

func TestScopesEachDuplicateGroupQuickfixToItsOwnCases(t *testing.T) {
	t.Parallel()
	code := `
      import { test } from 'vitest';
      test.each([
        ['Alice', 'admin'],
        ['Bob', 'user'],
        ['Alice', 'admin'],
        ['Bob', 'user'],
        ['Alice', 'admin'],
      ])('handles users', () => {});
    `
	rootDir := fixtures.GetRootDir()
	resolvedFileName := tspath.ResolvePath(rootDir, "file.ts")
	fs := utils.NewOverlayVFS(cachedvfs.From(bundled.WrapFS(osvfs.FS())), map[string]string{resolvedFileName: code})
	host := utils.CreateCompilerHost(rootDir, fs)
	program, internalDiagnostics, err := utils.CreateProgram(true, fs, rootDir, "tsconfig.json", host, false)
	assert.NilError(t, err)
	assert.Equal(t, len(internalDiagnostics), 0)
	sourceFile := program.GetSourceFile("file.ts")
	if sourceFile == nil {
		sourceFile = program.GetSourceFile(resolvedFileName)
	}
	assert.Assert(t, sourceFile != nil)

	var diagnostics []rule.RuleDiagnostic
	err = linter.RunLinterOnProgram(linter.RunLinterOnProgramOptions{
		LogLevel: utils.LogLevelNormal,
		Program:  program,
		Files:    []*ast.SourceFile{sourceFile},
		Workers:  1,
		GetRulesForFile: func(*ast.SourceFile) []linter.ConfiguredRule {
			return []linter.ConfiguredRule{{
				Name: "test",
				Run: func(ctx rule.RuleContext) rule.RuleListeners {
					return NoDuplicateParameterizedTestCaseRule.Run(ctx, nil)
				},
			}}
		},
		OnDiagnostic:         func(d rule.RuleDiagnostic) { diagnostics = append(diagnostics, d) },
		OnInternalDiagnostic: func(diagnostic.Internal) {},
		Fixes:                linter.Fixes{Fix: true, FixSuggestions: true},
		TypeErrors:           linter.TypeErrors{ReportSyntactic: false, ReportSemantic: false},
	})
	assert.NilError(t, err)
	assert.Equal(t, len(diagnostics), 2)

	// messages[1] is the Bob group (the second group reported, row index 3, line 6).
	bobFixOnly, _, fixed := linter.ApplyRuleFixes(code, diagnostics[1:2])
	assert.Assert(t, fixed)
	assert.Assert(t, regexp.MustCompile(`\['Alice', 'admin'\],\n\s+\['Bob', 'user'\],\n\s+\['Alice', 'admin'\]`).MatchString(bobFixOnly), bobFixOnly)
	assert.Assert(t, !regexp.MustCompile(`\['Bob', 'user'\],\n\s+\['Alice', 'admin'\],\n\s+\['Bob', 'user'\]`).MatchString(bobFixOnly), bobFixOnly)
}
