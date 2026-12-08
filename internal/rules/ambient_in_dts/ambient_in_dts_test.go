package ambient_in_dts

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const globalAugmentation = "export {};\ndeclare global { interface Window { x?: number } }"
const moduleAugmentation = `declare module "solid-js" { namespace JSX { interface Directives { d: unknown } } }`

func TestAmbientInDts(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &AmbientInDtsRule, []rule_tester.ValidTestCase{
		{Code: globalAugmentation, FileName: "src/shared/window.d.ts"},
		{Code: moduleAugmentation, FileName: "src/modules/x/directives.d.ts"},
		{Code: `export namespace Local { export const a = 1; }`, FileName: "src/a.ts"},
	}, []rule_tester.InvalidTestCase{
		{
			Code:     globalAugmentation,
			FileName: "src/shared/window.ts",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "moveToDts"}},
		},
		{
			Code:     moduleAugmentation,
			FileName: "src/modules/x/directives.tsx",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "moveToDts"}},
		},
	})
}
