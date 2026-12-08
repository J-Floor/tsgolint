package boundaries_shared

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// testRoot is the project root of the tests. The paths the tests give are relative to it.
const testRoot = "/project"

// josOptions reads the J-OS boundaries options, copied from apps/web/.oxlintrc.json.
func josOptions(t *testing.T) Options {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "testdata", "jos-options.json"))
	if err != nil {
		t.Fatal(err)
	}
	var options Options
	if err := json.Unmarshal(data, &options); err != nil {
		t.Fatal(err)
	}
	options.Root = testRoot
	return options
}

func josMatcher(t *testing.T) *Matcher {
	t.Helper()
	matcher, err := Compile(josOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	return matcher
}

// local describes a project file as a local dependency target.
func local(m *Matcher, rel string) Entity {
	return m.DescribeFile(rel)
}

func TestDescribeFileElementsAndCaptures(t *testing.T) {
	t.Parallel()
	m := josMatcher(t)

	module := m.DescribeFile("src/modules/foo/view.tsx")
	if module.Element.Type != "module" || module.Element.IsUnknown {
		t.Fatalf("module element: got %+v", module.Element)
	}
	if module.Element.Captured["name"] != "foo" {
		t.Fatalf("module capture name: got %q, want foo", module.Element.Captured["name"])
	}
	if module.Element.Path != "src/modules/foo" {
		t.Fatalf("module element path: got %q", module.Element.Path)
	}

	cases := map[string]string{
		"src/shared/money.ts":   "shared",
		"src/lib/format.ts":     "lib",
		"src/shell/Layout.tsx":  "shell",
		"src/routing/index.tsx": "app",
		"src/sw/worker.ts":      "sw",
		"convex/notes.ts":       "convex",
	}
	for rel, want := range cases {
		if got := m.DescribeFile(rel).Element.Type; got != want {
			t.Errorf("%s: element type got %q, want %q", rel, got, want)
		}
	}
}

func TestDescribeFileUnknownAndCategories(t *testing.T) {
	t.Parallel()
	m := josMatcher(t)

	entry := m.DescribeFile("src/index.tsx")
	if !entry.Element.IsUnknown {
		t.Errorf("src/index.tsx should belong to no element")
	}
	if len(entry.File.Categories) != 1 || entry.File.Categories[0] != "appEntry" {
		t.Errorf("src/index.tsx categories: got %v", entry.File.Categories)
	}

	entity := m.DescribeFile("src/modules/foo/entity.ts")
	if len(entity.File.Categories) != 1 || entity.File.Categories[0] != "entity" {
		t.Errorf("entity.ts categories: got %v", entity.File.Categories)
	}
	if m.DescribeFile("src/modules/foo/view.tsx").File.IsUnknown != true {
		t.Errorf("view.tsx should have no file category")
	}
}

func TestIgnoredAndIncluded(t *testing.T) {
	t.Parallel()
	m := josMatcher(t)
	if !m.IsIgnored("src/modules/foo/view.test.tsx") {
		t.Errorf("test files are ignored")
	}
	if !m.IsIgnored("emails/welcome.tsx") {
		t.Errorf("files outside include are ignored")
	}
	if m.IsIgnored("convex/notes.ts") {
		t.Errorf("convex files are included")
	}
}

func TestCapturedNegationAndTemplates(t *testing.T) {
	t.Parallel()
	if !matchValue("!foo", "bar") {
		t.Errorf("!foo should match bar")
	}
	if matchValue("!foo", "foo") {
		t.Errorf("!foo should not match foo")
	}
	if matchValue("foo", "") {
		t.Errorf("an empty captured value never matches")
	}
	if !matchValue("src?", "srcx") {
		t.Errorf("? should match one character")
	}
	if !matchValue("{ts,tsx}", "tsx") {
		t.Errorf("braces should match an alternative")
	}
}

func TestCompileRejectsBadOptions(t *testing.T) {
	t.Parallel()
	if _, err := Compile(Options{Root: testRoot, Default: "maybe"}); err == nil {
		t.Errorf("an unknown default must be rejected")
	}
	if _, err := Compile(Options{Root: testRoot, Elements: []Element{{Type: "x"}}}); err == nil {
		t.Errorf("an element without a pattern must be rejected")
	}
	if _, err := compileGlob("src/{a,{b,c}}"); err == nil {
		t.Errorf("nested braces must be rejected")
	}
}

// check runs the J-OS policies for one import from a file to a target.
func check(t *testing.T, m *Matcher, from string, to string) Verdict {
	t.Helper()
	return m.Check(local(m, from), local(m, to))
}

func TestJOSPolicies(t *testing.T) {
	t.Parallel()
	m := josMatcher(t)

	const moduleMessage = "A module may import itself, another module's entity.ts, shared/, lib/ and convex/. Code several modules use belongs in shared/; code that composes modules belongs in shell/."
	const shellMessage = "shell/ may not import the app layer (index, app, routing) or sw/. Move what both need into shared/ or lib/."
	const convexMessage = "convex/ must not import src/: the backend cannot depend on the frontend."
	const sharedMessage = "shared/ may import only shared/, lib/ and convex/. Code that needs a module belongs in shell/ (it composes modules); code a module needs from another belongs in shared/."
	const noLayerMessage = "This file belongs to no layer. Place it in routing/, shell/, modules/<name>/, shared/, lib/, sw/ or convex/ (see src/AGENTS.md, Layers)."

	cases := []struct {
		name    string
		from    string
		to      string
		allowed bool
		message string
	}{
		{"module to other module internal file is disallowed", "src/modules/foo/view.tsx", "src/modules/bar/list.tsx", false, moduleMessage},
		{"module to other module entity is allowed", "src/modules/foo/view.tsx", "src/modules/bar/entity.ts", true, ""},
		{"module to shared is allowed", "src/modules/foo/view.tsx", "src/shared/money.ts", true, ""},
		{"module to lib is allowed", "src/modules/foo/view.tsx", "src/lib/format.ts", true, ""},
		{"module to convex is allowed", "src/modules/foo/view.tsx", "convex/notes.ts", true, ""},
		{"module to shell is disallowed", "src/modules/foo/view.tsx", "src/shell/Layout.tsx", false, moduleMessage},
		{"module to app routing is disallowed", "src/modules/foo/view.tsx", "src/routing/index.tsx", false, moduleMessage},
		{"module to unknown local file is disallowed", "src/modules/foo/view.tsx", "src/other/x.ts", false, noLayerMessage},
		{"shell may import any module file", "src/shell/Layout.tsx", "src/modules/bar/list.tsx", true, ""},
		{"shell to app routing is disallowed", "src/shell/Layout.tsx", "src/routing/index.tsx", false, shellMessage},
		{"shared to module is disallowed", "src/shared/money.ts", "src/modules/bar/entity.ts", false, sharedMessage},
		{"convex to src is disallowed", "convex/notes.ts", "src/shared/money.ts", false, convexMessage},
		{"convex to convex is internal and not checked", "convex/notes.ts", "convex/lib.ts", true, ""},
	}
	for _, testCase := range cases {
		verdict := check(t, m, testCase.from, testCase.to)
		if testCase.allowed {
			if verdict.Checked && verdict.Message != "" {
				t.Errorf("%s: unexpected violation %q", testCase.name, verdict.Message)
			}
			continue
		}
		if !verdict.Checked || verdict.Allowed {
			t.Errorf("%s: want a violation, got %+v", testCase.name, verdict)
			continue
		}
		if verdict.Message != testCase.message {
			t.Errorf("%s: message got %q, want %q", testCase.name, verdict.Message, testCase.message)
		}
	}
}

func TestSkipsNonLocalIgnoredAndInternal(t *testing.T) {
	t.Parallel()
	m := josMatcher(t)

	external := Entity{Origin: OriginExternal}
	if verdict := m.Check(local(m, "src/modules/foo/view.tsx"), external); verdict.Checked {
		t.Errorf("external targets are not checked")
	}
	if verdict := m.Check(local(m, "src/modules/foo/view.test.tsx"), local(m, "src/shell/Layout.tsx")); verdict.Checked {
		t.Errorf("ignored (test) sources are not checked")
	}
	ignoredTarget := local(m, "src/modules/foo/view.test.tsx")
	if verdict := m.Check(local(m, "src/shell/Layout.tsx"), ignoredTarget); verdict.Checked {
		t.Errorf("ignored targets are not checked")
	}
	if verdict := check(t, m, "src/modules/foo/view.tsx", "src/modules/foo/entity.ts"); verdict.Checked {
		t.Errorf("a module importing its own files is internal and not checked")
	}
	if verdict := check(t, m, "src/modules/foo/view.tsx", "src/other/x.ts"); !verdict.Checked {
		t.Errorf("a local unknown target is checked when checkUnknownLocals is on")
	}
}

func TestCheckUnknownLocalsOff(t *testing.T) {
	t.Parallel()
	options := josOptions(t)
	options.CheckUnknownLocals = false
	m, err := Compile(options)
	if err != nil {
		t.Fatal(err)
	}
	if verdict := check(t, m, "src/modules/foo/view.tsx", "src/other/x.ts"); verdict.Checked {
		t.Errorf("unknown local targets are skipped when checkUnknownLocals is off")
	}
}

func TestPolicyOrderAndDisallowWins(t *testing.T) {
	t.Parallel()
	options := Options{Root: testRoot,
		Elements: []Element{{Type: "module", Pattern: StringList{"src/modules/*"}, Capture: []string{"name"}}},
		Default:  "disallow",
		Policies: []Policy{
			{
				From:    SelectorList{{Element: &ElementSelector{Type: StringList{"module"}}}},
				Allow:   []Entry{{To: Selector{Element: &ElementSelector{Type: StringList{"module"}}}}},
				Message: "first",
			},
			{
				From:     SelectorList{{Element: &ElementSelector{Type: StringList{"module"}}}},
				Disallow: []Entry{{To: Selector{Element: &ElementSelector{Type: StringList{"module"}}}}},
				Message:  "second",
			},
		},
	}
	m, err := Compile(options)
	if err != nil {
		t.Fatal(err)
	}
	verdict := m.Check(local(m, "src/modules/a/x.ts"), local(m, "src/modules/b/y.ts"))
	if verdict.Allowed || verdict.Message != "second" {
		t.Errorf("a later disallow overrides an earlier allow: got %+v", verdict)
	}

	options.Default = "allow"
	options.Policies = options.Policies[:1]
	m, err = Compile(options)
	if err != nil {
		t.Fatal(err)
	}
	if verdict := m.Check(local(m, "src/modules/a/x.ts"), local(m, "src/modules/b/y.ts")); !verdict.Allowed {
		t.Errorf("an allow policy allows: got %+v", verdict)
	}
}

func TestDefaultAndRuleMessage(t *testing.T) {
	t.Parallel()
	options := Options{Root: testRoot,
		Elements: []Element{{Type: "module", Pattern: StringList{"src/modules/*"}, Capture: []string{"name"}}},
		Message:  "rule message",
	}
	m, err := Compile(options)
	if err != nil {
		t.Fatal(err)
	}
	verdict := m.Check(local(m, "src/modules/a/x.ts"), local(m, "src/modules/b/y.ts"))
	if verdict.Allowed || verdict.Message != "rule message" {
		t.Errorf("no policy and default disallow: got %+v", verdict)
	}
}

func TestRootIsRequired(t *testing.T) {
	t.Parallel()
	if _, err := Compile(Options{}); err == nil {
		t.Errorf("a missing root must be rejected")
	}
	if _, err := Compile(Options{Root: "project"}); err == nil {
		t.Errorf("a root that is not absolute must be rejected")
	}
}

func TestRelPathFromRoot(t *testing.T) {
	t.Parallel()
	m := josMatcher(t)
	if got := m.RelPath(testRoot + "/src/modules/foo/view.tsx"); got != "src/modules/foo/view.tsx" {
		t.Errorf("a file under the root: got %q", got)
	}
	if got := m.RelPath("/elsewhere/convex/x.ts"); got != "../elsewhere/convex/x.ts" {
		t.Errorf("a file outside the root: got %q", got)
	}
}

func TestDotNamesNeedADot(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern string
		value   string
		want    bool
	}{
		{"*", ".x", false},
		{".*", ".x", true},
		{"*.ts", ".x.ts", false},
		{"*.ts", "a.ts", true},
		{"src/*", "src/.x", false},
		{"src/**", "src/.x/y", false},
		{"src/**", "src/a/.y", false},
		{"src/**/*", "src/a/b.ts", true},
		{"**/*.ts", "a/.b.ts", false},
		{"?x", ".x", false},
		{"src/.env", "src/.env", true},
		{"src/{.a,b}", "src/.a", true},
	}
	for _, c := range cases {
		compiled, err := compileGlob(c.pattern)
		if err != nil {
			t.Fatal(err)
		}
		if got := compiled.matches(c.value); got != c.want {
			t.Errorf("glob %q on %q: got %v, want %v", c.pattern, c.value, got, c.want)
		}
	}
}

func TestBuiltinsAreNodesList(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"fs", "fs/promises", "node:fs", "node:fs/promises", "node:test", "sys", "events"} {
		if !IsBuiltin(name) {
			t.Errorf("%q is a Node builtin", name)
		}
	}
	for _, name := range []string{"test", "events/x", "node:nope", "undici", "solid-js", "node:events/x"} {
		if IsBuiltin(name) {
			t.Errorf("%q is not a Node builtin", name)
		}
	}
}

func TestOriginForUnresolved(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"solid-js":     OriginExternal,
		"@scope/pkg/x": OriginExternal,
		"fs/promises":  OriginCore,
		"./missing":    OriginLocal,
		"/abs/path":    OriginLocal,
		"~/lib/x":      OriginLocal,
		"#internal/x":  OriginLocal,
	}
	for specifier, want := range cases {
		if got := OriginUnresolved(specifier); got != want {
			t.Errorf("unresolved %q: got %s, want %s", specifier, got, want)
		}
	}
	if ModuleSource("@scope/pkg/x") != "@scope/pkg" || ModuleSource("solid-js/web") != "solid-js" || ModuleSource("node:fs/promises") != "node:fs" {
		t.Errorf("module source of a specifier")
	}
}

func TestOriginFor(t *testing.T) {
	t.Parallel()
	if OriginFor("node:fs", false) != OriginCore || OriginFor("fs/promises", false) != OriginCore {
		t.Errorf("built-in modules are core")
	}
	if OriginFor("solid-js", true) != OriginExternal {
		t.Errorf("node_modules paths are external")
	}
	if OriginFor("./x", false) != OriginLocal {
		t.Errorf("project paths are local")
	}
}
