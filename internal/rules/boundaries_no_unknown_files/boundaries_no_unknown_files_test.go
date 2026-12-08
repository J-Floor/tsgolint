package boundaries_no_unknown_files

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/boundaries_shared"
)

func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fixtures")
}

func joSOptions(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	data, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "boundaries_shared", "testdata", "jos-options.json"))
	if err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(data, &object); err != nil {
		t.Fatal(err)
	}
	object["root"] = fixturesDir()
	withRoot, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	return string(withRoot)
}

const unknownMessage = "File does not match any file pattern and does not belong to any known element"

func TestBoundariesNoUnknownFiles(t *testing.T) {
	t.Parallel()
	options := rule_tester.OptionsFromJSON[boundaries_shared.Options](joSOptions(t))

	valid := []rule_tester.ValidTestCase{
		{Code: "export const a = 1;", FileName: "src/modules/foo/view.tsx", Options: options},
		{Code: "export const a = 1;", FileName: "src/index.tsx", Options: options},
		{Code: "export const a = 1;", FileName: "src/modules/foo/view.test.tsx", Options: options},
		{Code: "export const a = 1;", FileName: "emails/welcome.tsx", Options: options},
	}
	invalid := []rule_tester.InvalidTestCase{
		{
			Code:     "export const a = 1;",
			FileName: "src/other/x.ts",
			Options:  options,
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: unknownMessage, Line: 1, Column: 1, EndLine: 1, EndColumn: 20}},
		},
	}
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &BoundariesNoUnknownFilesRule, valid, invalid)
}
