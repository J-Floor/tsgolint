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
// Go replacement for the per-file caches of SonarJS rules/helpers (module.ts
// CURRENT_FILE_IMPORTS, dependency-manifests/dependencies.ts
// CURRENT_FILE_DEPENDENCIES, and ESLint's own per-file scope manager) at commit
// 7d097df4. The TS caches are keyed by the `sourceCode` object; here they are keyed
// by the program and then by the type checker, which tsgolint gives to exactly one
// worker goroutine at a time, and are invalidated when that checker moves to
// another file.
//
// DIVERGENCES:
//   - Lifetime: one slot per (*compiler.Program, *checker.Checker). A slot is
//     rebuilt as soon as its checker is used for another source file. Both keys are
//     weak pointers, and runtime.AddCleanup drops all slots of a program when the
//     program is garbage-collected. Programs linted at the same time (for example
//     parallel rule tests) therefore never evict each other's slots.
//   - Nothing in a slot may hold a strong pointer to its program or checker, or the
//     program is never collected: the slot does not store the program, and
//     ScopeManager keeps only a weak pointer to the checker.
//   - This assumes (as tsgolint's linter guarantees) that a checker is never used by
//     two goroutines at once.

package sonar

import (
	"runtime"
	"sync"
	"weak"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/compiler"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

type fileCache struct {
	file *ast.SourceFile

	scopeManager *ScopeManager

	importsComputed bool
	imports         map[string]struct{}

	dependencies *DependencySet
}

// programSlots holds the slot of each checker of one program.
type programSlots struct {
	byChecker map[weak.Pointer[checker.Checker]]*fileCache
}

var (
	fileCachesMu sync.Mutex
	fileCaches   = make(map[weak.Pointer[compiler.Program]]*programSlots)
)

func getFileCache(ctx rule.RuleContext) *fileCache {
	programKey := weak.Make(ctx.Program)
	checkerKey := weak.Make(ctx.TypeChecker)

	fileCachesMu.Lock()
	defer fileCachesMu.Unlock()
	slots := fileCaches[programKey]
	if slots == nil {
		slots = &programSlots{byChecker: make(map[weak.Pointer[checker.Checker]]*fileCache)}
		fileCaches[programKey] = slots
		if ctx.Program != nil {
			runtime.AddCleanup(ctx.Program, func(key weak.Pointer[compiler.Program]) {
				fileCachesMu.Lock()
				defer fileCachesMu.Unlock()
				delete(fileCaches, key)
			}, programKey)
		}
	}
	c := slots.byChecker[checkerKey]
	if c != nil && c.file == ctx.SourceFile {
		return c
	}
	c = &fileCache{file: ctx.SourceFile}
	slots.byChecker[checkerKey] = c
	return c
}
