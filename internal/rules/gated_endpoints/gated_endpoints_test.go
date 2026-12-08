package gated_endpoints

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

// fixturesDir is the project the cases are linted in. Globs match paths
// relative to the root option, which the tests set to this folder.
func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fixtures")
}

// The fixture folder is the root, so the globs read `domain/**`, not `rules/fixtures/domain/**`.
func options() GatedEndpointsOptions {
	return GatedEndpointsOptions{
		Root:            fixturesDir(),
		BackendFiles:    []string{"domain/**"},
		AllowedBuilders: []string{"allowedOne", "gate"},
		IgnoreCallees:   []string{"schemaHelper"},
	}
}

const backendFile = "domain/case.ts"
const otherFile = "view/case.tsx"

func valid(name, code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: backendFile, Options: options()}
}

func validIn(name, code, fileName string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: fileName, Options: options()}
}

func invalid(code string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: backendFile,
		Options:  options(),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "useAllowedBuilder"}},
	}
}

func TestGatedEndpoints(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &GatedEndpointsRule, []rule_tester.ValidTestCase{
		valid("exports an endpoint from an allowed builder", "export const a = allowedOne.query({});"),
		valid("exports an endpoint from an allowed builder chain", `export const b = gate("view").the("x").mutation({});`),
		valid("exports a value from an ignored callee", "export const c = schemaHelper.union();"),
		valid("exports a value that is not a call", "export const d = 1;"),
		valid("default-exports a value that is not a call", "export default 1;"),
		valid("awaits an endpoint from an allowed builder", "export const n = await allowedOne.query({});"),
		validIn("exports a raw endpoint outside the backend files", "export const e = rawQuery({});", otherFile),
		valid("exports an endpoint from an allowed builder through a non-null assertion", "export const m = gate!.query({});"),
	}, []rule_tester.InvalidTestCase{
		invalid("export const e = rawQuery({});"),
		invalid("export const f: Typed = rawMutation({});"),
		invalid("export const g = unknownThing.query({});"),
		invalid("export const h = rawQuery({}) as any;"),
		invalid("export const i = rawQuery({}) satisfies Q;"),
		invalid("export const j = rawQuery?.({});"),
		invalid("export let k = rawQuery({});"),
		invalid("export default rawQuery({});"),
		invalid("export const n = await rawQuery({});"),
		invalid("export var v = rawQuery({});"),
	})
}
