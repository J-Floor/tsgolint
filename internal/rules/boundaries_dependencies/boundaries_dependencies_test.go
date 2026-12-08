package boundaries_dependencies

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/boundaries_shared"
)

// fixturesDir is the project root the cases are linted in. Its tsconfig
// includes the virtual files the cases add.
func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fixtures")
}

// joSOptionsJSON is the J-OS boundaries options, the same file the shared tests read.
// The runner passes the project root in the rule option; the tests set it to the fixtures.
func joSOptions(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "boundaries_shared", "testdata", "jos-options.json"))
	if err != nil {
		t.Fatal(err)
	}
	return withRoot(t, string(data))
}

// withRoot adds the fixtures folder as the project root of an options JSON.
func withRoot(t *testing.T, options string) string {
	t.Helper()
	var object map[string]any
	if err := json.Unmarshal([]byte(options), &object); err != nil {
		t.Fatal(err)
	}
	object["root"] = fixturesDir()
	data, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const (
	moduleMessage = "A module may import itself, another module's entity.ts, shared/, lib/ and convex/. Code several modules use belongs in shared/; code that composes modules belongs in shell/."
	shellMessage  = "shell/ may not import the app layer (index, app, routing) or sw/. Move what both need into shared/ or lib/."
	convexMessage = "convex/ must not import src/: the backend cannot depend on the frontend."
	sharedMessage = "shared/ may import only shared/, lib/ and convex/. Code that needs a module belongs in shell/ (it composes modules); code a module needs from another belongs in shared/."
	noLayer       = "This file belongs to no layer. Place it in routing/, shell/, modules/<name>/, shared/, lib/, sw/ or convex/ (see src/AGENTS.md, Layers)."
)

// files are the project files the cases import.
var files = map[string]string{
	"src/modules/foo/view.tsx":         "export const view = 1;",
	"src/modules/bar/entity.ts":        "export const entity = 1;",
	"src/modules/bar/list.tsx":         "export const list = 1;",
	"src/modules/foo/entity.ts":        "export const own = 1;",
	"src/modules/foo/view.module.scss": ".root {}",
	"src/shared/money.ts":              "export const money = 1;",
	"src/shell/Layout.tsx":             "export const Layout = 1;",
	"src/routing/index.tsx":            "export const route = 1;",
	"src/other/x.ts":                   "export const other = 1;",
	"convex/lib.ts":                    "export const lib = 1;",
}

// filesFor is the project files a case imports: every fixture file except the case
// itself, which the tester writes from the case code.
func filesFor(fileName string) map[string]string {
	others := map[string]string{}
	for name, source := range files {
		if name != fileName {
			others[name] = source
		}
	}
	return others
}

func valid(t *testing.T, fileName string, code string) rule_tester.ValidTestCase {
	t.Helper()
	return rule_tester.ValidTestCase{
		Code:     code,
		FileName: fileName,
		Options:  rule_tester.OptionsFromJSON[boundaries_shared.Options](joSOptions(t)),
		Files:    filesFor(fileName),
	}
}

func invalid(t *testing.T, fileName string, code string, message string) rule_tester.InvalidTestCase {
	t.Helper()
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: fileName,
		Options:  rule_tester.OptionsFromJSON[boundaries_shared.Options](joSOptions(t)),
		Files:    filesFor(fileName),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: message}},
	}
}

// invalidAt is invalid with the report range checked: the 1-based start and end of the reported node.
func invalidAt(t *testing.T, fileName string, code string, message string, line int, column int, endColumn int) rule_tester.InvalidTestCase {
	t.Helper()
	testCase := invalid(t, fileName, code, message)
	testCase.Errors[0].Line = line
	testCase.Errors[0].Column = column
	testCase.Errors[0].EndLine = line
	testCase.Errors[0].EndColumn = endColumn
	return testCase
}

// invalidWithOptions is invalid for a rule option of the case's own, with the project root added.
func invalidWithOptions(t *testing.T, options string, fileName string, code string, message string) rule_tester.InvalidTestCase {
	t.Helper()
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: fileName,
		Options:  rule_tester.OptionsFromJSON[boundaries_shared.Options](withRoot(t, options)),
		Files:    filesFor(fileName),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: message}},
	}
}

// invalidInConvexProject lints a file under convex/ with convex/tsconfig.json as the
// program, so the checker's current directory is convex/, not the project root.
func invalidInConvexProject(t *testing.T, fileName string, code string, message string) rule_tester.InvalidTestCase {
	t.Helper()
	testCase := invalid(t, fileName, code, message)
	testCase.TSConfig = "convex/tsconfig.json"
	return testCase
}

const twoModulesOptions = `{
  "elements": [
    { "type": "module", "pattern": "src/modules/*", "capture": ["name"] },
    { "type": "shared", "pattern": "src/shared" }
  ],
  "files": [{ "category": "entity", "pattern": "src/modules/*/entity.ts" }],
  "include": ["src/**/*"],
  "default": "disallow",
  "policies": []
}`

func TestBoundariesDependencies(t *testing.T) {
	t.Parallel()
	validCases := []rule_tester.ValidTestCase{
		valid(t, "src/modules/foo/view.tsx", `import { entity } from "../bar/entity";
void entity;`),
		valid(t, "src/modules/foo/view.tsx", `import { money } from "../../shared/money";
void money;`),
		valid(t, "src/modules/foo/view.tsx", `import { own } from "./entity";
void own;`),
		valid(t, "src/modules/foo/view.tsx", `import styles from "./view.module.scss";
void styles;`),
		valid(t, "src/modules/foo/view.tsx", `import { createSignal } from "solid-js";
void createSignal;`),
		valid(t, "src/shell/Layout.tsx", `import { list } from "../modules/bar/list";
void list;`),
		valid(t, "convex/notes.ts", `import { lib } from "./lib";
void lib;`),
		valid(t, "src/modules/foo/view.tsx", `import { createSignal } from "node:fs";
void createSignal;`),
		valid(t, "src/modules/foo/view.tsx", `import { Dyn } from "fs/promises";
void Dyn;`),
		// A stylesheet with a query that exists after stripping the query keeps the file's own element.
		valid(t, "src/modules/foo/view.tsx", `import styles from "./view.module.scss?raw";
void styles;`),
		// Node has no builtin named "test": a bare import of it is an external package.
		valid(t, "src/shell/Layout.tsx", `import { thing } from "test-utils";
void thing;`),
	}

	invalidCases := []rule_tester.InvalidTestCase{
		invalid(t, "src/modules/foo/view.tsx", `import { list } from "../bar/list";
void list;`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `import { Layout } from "../../shell/Layout";
void Layout;`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `import { route } from "../../routing/index";
void route;`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `import { other } from "../../other/x";
void other;`, noLayer),
		invalid(t, "src/shell/Layout.tsx", `import { route } from "../routing/index";
void route;`, shellMessage),
		invalid(t, "src/shared/money.ts", `import { entity } from "../modules/bar/entity";
void entity;`, sharedMessage),
		invalid(t, "convex/notes.ts", `import { money } from "../src/shared/money";
void money;`, convexMessage),
		invalid(t, "src/modules/foo/view.tsx", `export { list } from "../bar/list";`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `export const loaded = import("../bar/list");`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `import type { list } from "../bar/list";
void list;`, moduleMessage),

		// A convex file under its own tsconfig keeps its convex/ layer.
		invalidInConvexProject(t, "convex/notes.ts", `import { money } from "../src/shared/money";
void money;`, convexMessage),
		invalidInConvexProject(t, "convex/notes.ts", `export { money } from "../src/shared/money";`, convexMessage),

		// A relative specifier that does not resolve is an unknown local file.
		invalid(t, "src/modules/foo/view.tsx", `import { nothing } from "./doesNotExist";
void nothing;`, noLayer),
		invalid(t, "src/modules/foo/view.tsx", `import styles from "./missing.module.scss";
void styles;`, noLayer),
		invalid(t, "src/shell/Layout.tsx", `import styles from "./missing.module.scss?raw";
void styles;`, noLayer),

		// The plugin's dependency nodes beyond import, export and require.
		invalid(t, "src/modules/foo/view.tsx", `type List = typeof import("../bar/list");
void (null as unknown as List);`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `type Entry = import("../bar/list").list;
void (null as unknown as Entry);`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `import list = require("../bar/list");
void list;`, moduleMessage),
		invalidAt(t, "src/modules/foo/view.tsx", `const loaded = import("../bar/list" as string);
void loaded;`, moduleMessage, 1, 23, 46),
		invalid(t, "src/modules/foo/cast.ts", `const loaded = import(<string>"../bar/list");
void loaded;`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `const loaded = import("../bar/list"!);
void loaded;`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `const loaded = import(("../bar/list" satisfies string));
void loaded;`, moduleMessage),
		invalid(t, "src/modules/foo/view.tsx", `const list = require("../bar/list" as string);
void list;`, moduleMessage),
		// Every literal argument of require is a dependency, not only the first.
		invalid(t, "src/modules/foo/view.tsx", `const list = require(name, "../bar/list");
void list;`, moduleMessage),
	}

	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &BoundariesDependenciesRule, validCases, invalidCases)
}

func TestBoundariesDependenciesMessages(t *testing.T) {
	t.Parallel()
	invalidCases := []rule_tester.InvalidTestCase{
		invalidWithOptions(t, twoModulesOptions, "src/modules/foo/view.tsx", `import { list } from "../bar/list";
void list;`,
			`There is no policy allowing dependencies from elements of type "module" and captured values: name="foo" to elements of type "module" and captured values: name="bar"`),
		invalidWithOptions(t, twoModulesOptions, "src/modules/bar/entity.ts", `import { view } from "../foo/view";
void view;`,
			`There is no policy allowing dependencies from file of category "entity" belonging to elements of type "module" and captured values: name="bar" to elements of type "module" and captured values: name="foo"`),
		invalidWithOptions(t, `{
  "elements": [
    { "type": "module", "pattern": "src/modules/*", "capture": ["name"] },
    { "type": "shared", "pattern": "src/shared" }
  ],
  "include": ["src/**/*"],
  "default": "allow",
  "policies": [{ "from": { "element": { "type": "module" } }, "disallow": [{ "to": { "element": { "type": "shared" } } }] }]
}`, "src/modules/foo/view.tsx", `import { money } from "../../shared/money";
void money;`,
			`Dependencies to elements of type "shared" are not allowed in elements of type "module". Denied by policy at index 0`),
		invalidWithOptions(t, `{
  "elements": [
    { "type": "module", "pattern": "src/modules/*", "capture": ["name"] },
    { "type": "shared", "pattern": "src/shared" }
  ],
  "files": [{ "category": "entity", "pattern": "src/modules/*/entity.ts" }],
  "include": ["src/**/*"],
  "default": "allow",
  "policies": [{ "from": { "file": { "categories": "entity" } }, "disallow": [{ "to": { "element": { "type": "shared" } } }] }]
}`, "src/modules/bar/entity.ts", `import { money } from "../../shared/money";
void money;`,
			`Dependencies to elements of type "shared" are not allowed in file of category "entity". Denied by policy at index 0`),
	}
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &BoundariesDependenciesRule, nil, invalidCases)
}
