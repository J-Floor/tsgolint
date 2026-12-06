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
// Go translation of the part of SonarJS rules/helpers/dependency-manifests/*
// (master @ 7d097df4) that importsOrDependsOnModule needs:
// dependencies.ts getDependenciesSanitizePaths / getDependencies /
// computeDependencies, all-in-parent-dirs.ts getDependencyManifests (package.json
// resolver only), resolvers/package-json.ts buildDependencies, parse.ts
// addDependencies / addDependency, parsed-dependency-files.ts
// parsePackageJsonContent, top-dir.ts getDependencyTopDir.
//
// DIVERGENCES:
//   - Only dependency NAMES are computed (the TS Map also holds versions, used by
//     getReactVersion & co., which are not ported).
//   - Only package.json manifests are read. Deno manifests (deno.json/deno.jsonc),
//     inline `npm:` imports, pnpm-workspace catalogs and `workspaces` globs are
//     ignored. Catalogs only change versions; workspace globs are stored as
//     Minimatch keys in TS and can never satisfy `Map.has(string)`, so they never
//     matched anyway. A directory with only a Deno manifest is not a manifest
//     directory here.
//   - Like the TS code, every package.json from the file's directory up to the top
//     directory is unioned (closest first), not only the closest one.
//   - Top directory: SonarJS's `context.cwd` is the process working directory
//     (os.Getwd); "sonar runtime" mode (cwd only) does not exist here. The
//     repository root is the closest ancestor containing a `.git` file or directory.
//   - Names() order inside one package.json field is alphabetical (encoding/json
//     does not keep object key order); only membership (Has) is used by the TS
//     callers, so behaviour is unaffected.
//   - Field values that are not JSON objects are ignored (TS would enumerate array
//     indices as names); a non-string `name` is ignored.
//   - Files are read through ctx.Program.Host().FS(), so tsgolint's overlay VFS is
//     honoured. Parsed results are cached for the whole process (TS: until
//     clearDependenciesCache()).

package sonar

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/microsoft/typescript-go/shim/tspath"
	"github.com/microsoft/typescript-go/shim/vfs"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const definitelyTyped = "@types/"

// DependencySet is the Go form of the `DependenciesList` returned by
// getDependenciesSanitizePaths, reduced to names. Names keeps insertion order.
type DependencySet struct {
	names []string
	set   map[string]struct{}
}

func newDependencySet() *DependencySet {
	return &DependencySet{set: make(map[string]struct{})}
}

// Has is `dependencies.has(name)`.
func (d *DependencySet) Has(name string) bool {
	_, ok := d.set[name]
	return ok
}

// Names lists the dependency names in insertion order (closest manifest first).
func (d *DependencySet) Names() []string {
	out := make([]string, len(d.names))
	copy(out, d.names)
	return out
}

func (d *DependencySet) add(name string) {
	if _, ok := d.set[name]; ok {
		return
	}
	d.set[name] = struct{}{}
	d.names = append(d.names, name)
}

type dependencyCacheKey struct {
	dir    string
	topDir string
}

var (
	dependenciesMu        sync.Mutex
	dependenciesCache     = make(map[dependencyCacheKey]*DependencySet)
	repositoryRootCache   = make(map[string]string)
	packageJSONNamesCache = make(map[string][]string)
)

// GetDependenciesSanitizePaths is the Go form of
// `getDependenciesSanitizePaths(context)`: the dependency names visible to the
// file being linted. Cached per file (see cache.go) and per directory.
func GetDependenciesSanitizePaths(ctx rule.RuleContext) *DependencySet {
	c := getFileCache(ctx)
	if c.dependencies == nil {
		fs := ctx.Program.Host().FS()
		filePath := tspath.NormalizePath(ctx.SourceFile.FileName())
		topDir := getDependencyTopDir(fs, filePath)
		c.dependencies = getDependencies(fs, tspath.GetDirectoryPath(filePath), topDir)
	}
	return c.dependencies
}

func getDependencyTopDir(fs vfs.FS, filePath string) string {
	cwd := ""
	if wd, err := os.Getwd(); err == nil {
		cwd = tspath.NormalizePath(wd)
	}
	fileDir := tspath.GetDirectoryPath(filePath)
	caseSensitive := fs.UseCaseSensitiveFileNames()
	if repositoryRoot, ok := getRepositoryRoot(fs, fileDir); ok {
		// Keep the existing cwd boundary when linting a nested repository or submodule
		// from a parent workspace; otherwise, include manifests up to the repo root.
		if cwd == "" || !isPathUnderOrEqual(repositoryRoot, cwd, caseSensitive) {
			return repositoryRoot
		}
		return cwd
	}
	// Without a repository marker, keep the working-directory boundary. A file
	// outside cwd cannot be bounded by cwd, so use its own directory.
	if cwd == "" || !isPathUnderOrEqual(fileDir, cwd, caseSensitive) {
		return fileDir
	}
	return cwd
}

func getRepositoryRoot(fs vfs.FS, startDir string) (string, bool) {
	dependenciesMu.Lock()
	if root, ok := repositoryRootCache[startDir]; ok {
		dependenciesMu.Unlock()
		return root, root != ""
	}
	dependenciesMu.Unlock()
	root := ""
	dir := startDir
	for {
		gitPath := tspath.CombinePaths(dir, ".git")
		if fs.FileExists(gitPath) || fs.DirectoryExists(gitPath) {
			root = dir
			break
		}
		if isRootPath(dir) {
			break
		}
		dir = tspath.GetDirectoryPath(dir)
	}
	dependenciesMu.Lock()
	repositoryRootCache[startDir] = root
	dependenciesMu.Unlock()
	return root, root != ""
}

func isRootPath(dir string) bool {
	return tspath.GetDirectoryPath(dir) == dir
}

func isPathUnderOrEqual(path string, ancestor string, caseSensitive bool) bool {
	equal := func(a, b string) bool {
		if caseSensitive {
			return a == b
		}
		return strings.EqualFold(a, b)
	}
	if equal(path, ancestor) {
		return true
	}
	prefix := ancestor
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	return len(path) > len(prefix) && equal(path[:len(prefix)], prefix)
}

// getDependencies is the Go form of `getDependencies(dir, topDir)` +
// `computeDependencies`: package.json manifests from dir up to topDir, closest first.
func getDependencies(fs vfs.FS, dir string, topDir string) *DependencySet {
	key := dependencyCacheKey{dir: dir, topDir: topDir}
	dependenciesMu.Lock()
	if cached, ok := dependenciesCache[key]; ok {
		dependenciesMu.Unlock()
		return cached
	}
	dependenciesMu.Unlock()

	result := newDependencySet()
	caseSensitive := fs.UseCaseSensitiveFileNames()
	currentDir := dir
	for {
		for _, name := range readPackageJSONDependencyNames(fs, tspath.CombinePaths(currentDir, "package.json")) {
			result.add(name)
		}
		if equalPath(currentDir, topDir, caseSensitive) || isRootPath(currentDir) {
			break
		}
		currentDir = tspath.GetDirectoryPath(currentDir)
	}

	dependenciesMu.Lock()
	dependenciesCache[key] = result
	dependenciesMu.Unlock()
	return result
}

func equalPath(a string, b string, caseSensitive bool) bool {
	if caseSensitive {
		return a == b
	}
	return strings.EqualFold(a, b)
}

// readPackageJSONDependencyNames is `buildDependencies(parsePackageJson(file))`
// reduced to names, in field order name, dependencies, devDependencies,
// peerDependencies, optionalDependencies, _moduleAliases (workspaces skipped).
func readPackageJSONDependencyNames(fs vfs.FS, path string) []string {
	dependenciesMu.Lock()
	if names, ok := packageJSONNamesCache[path]; ok {
		dependenciesMu.Unlock()
		return names
	}
	dependenciesMu.Unlock()

	var names []string
	if fs.FileExists(path) {
		if content, ok := fs.ReadFile(path); ok {
			names = buildDependencyNames(content)
		}
	}

	dependenciesMu.Lock()
	packageJSONNamesCache[path] = names
	dependenciesMu.Unlock()
	return names
}

func buildDependencyNames(content string) []string {
	content = strings.TrimPrefix(content, "\uFEFF")
	var packageJSON map[string]any
	if err := json.Unmarshal([]byte(content), &packageJSON); err != nil || packageJSON == nil {
		return nil
	}
	var names []string
	addName := func(name string) {
		names = append(names, strings.TrimPrefix(name, definitelyTyped))
	}
	if name, ok := packageJSON["name"].(string); ok && name != "" {
		addName(name)
	}
	for _, field := range []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies", "_moduleAliases"} {
		dependencies, ok := packageJSON[field].(map[string]any)
		if !ok {
			continue
		}
		// JSON object key order is lost by encoding/json; sort for determinism.
		// Only membership is observable (DependencySet.Has), Names() order within
		// one field is alphabetical.
		keys := make([]string, 0, len(dependencies))
		for key := range dependencies {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		for _, key := range keys {
			if _, isString := dependencies[key].(string); isString {
				addName(key)
			}
		}
	}
	return names
}
