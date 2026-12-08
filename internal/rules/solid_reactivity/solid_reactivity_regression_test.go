package solid_reactivity

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Regression cases for the port, with expected values from eslint-plugin-solid
// 0.20.1 run in ESLint, without the test harness switch.
func TestSolidReactivityRegressions(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &SolidReactivityRule, []rule_tester.ValidTestCase{
		// An import after the use does not apply to the use.
		{Code: "import { createSignal } from \"./other\";\nexport function A() {\n  const [count] = createSignal(0);\n  const v = count();\n  return <div>{v}</div>;\n}\nimport { createSignal } from \"solid-js\";", FileName: "react.tsx", Tsx: true},
		// Solid version as a number or as a string is the same setting.
		{Code: "import { createSignal } from \"solid-js\";\nexport function A() {\n  const [count] = createSignal(0);\n  return <input value={count} />;\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[SolidReactivityOptions]("{\"solidVersion\":2}")},
		{Code: "import { createSignal } from \"solid-js\";\nexport function A() {\n  const [count] = createSignal(0);\n  return <input value={count} />;\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[SolidReactivityOptions]("{\"solidVersion\":\"2\"}")},
		{Code: "import { createSignal } from \"solid-js\";\nexport function A() {\n  const [count] = createSignal(0);\n  return <input value={count} />;\n}", FileName: "react.tsx", Tsx: true, Options: rule_tester.OptionsFromJSON[SolidReactivityOptions]("{\"solidVersion\":\"2.0\"}")},
	}, []rule_tester.InvalidTestCase{
		// Array destructuring in an assignment, inside a function, must not crash.
		{Code: "import { createSignal } from \"solid-js\";\nexport function Late() {\n  let late: () => number;\n  [late] = createSignal(2);\n  const l = late();\n  return <div>{l}</div>;\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noWrite", Line: 4}, {MessageId: "untrackedReactive", Line: 5}}},
		{Code: "import { createSignal } from \"solid-js\";\nexport function Late() {\n  let late: () => number;\n  [late] = createSignal(2);\n  return <div>{late()}</div>;\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noWrite", Line: 4}}},
		{Code: "import { createStore, createSignal, useTransition, createOptimistic, createOptimisticStore } from \"solid-js\";\nexport function Late() {\n  let late: () => number;\n  let st: any;\n  let tr: any;\n  let op: any;\n  let ops: any;\n  [late] = createSignal(2);\n  [st] = createStore({ a: 1 });\n  [tr] = useTransition();\n  [op] = createOptimistic(0);\n  [ops] = createOptimisticStore({});\n  const l = late();\n  const m = op();\n  return <div>{l}{m}{st.a}{tr}{ops.a}</div>;\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{
			{MessageId: "noWrite", Line: 8}, {MessageId: "noWrite", Line: 9}, {MessageId: "noWrite", Line: 10}, {MessageId: "noWrite", Line: 11}, {MessageId: "noWrite", Line: 12},
			{MessageId: "untrackedReactive", Line: 13}, {MessageId: "untrackedReactive", Line: 14}, {MessageId: "badSignal", Line: 15}}},
		// An import of the name before the use decides it, and a later import is not seen.
		{Code: "import { createSignal } from \"solid-js\";\nexport function A() {\n  const [count] = createSignal(0);\n  const v = count();\n  return <div>{v}</div>;\n}\nimport { createSignal as cs2 } from \"solid-js\";\nexport const B = cs2;", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "untrackedReactive", Line: 4}}},
		{Code: "import { createSignal as a } from \"solid-js\";\nimport { createSignal } from \"solid-js\";\nexport function A() {\n  const [count] = createSignal(0);\n  const v = count();\n  return <div>{v}</div>;\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "untrackedReactive", Line: 5}}},
		{Code: "import { createSignal as a } from \"solid-js\";\nexport function A() {\n  const [count] = a(0);\n  const v = count();\n  return <div>{v}</div>;\n}\nimport { createSignal } from \"solid-js\";", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "untrackedReactive", Line: 4}}},
		// Without a Solid 2.0 setting, an uncalled signal in a DOM attribute is a bad signal.
		{Code: "import { createSignal } from \"solid-js\";\nexport function A() {\n  const [count] = createSignal(0);\n  return <input value={count} />;\n}", FileName: "react.tsx", Tsx: true, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "badSignal", Line: 4}}},
	})
}
