// Go port of eslint-plugin-solid's prefer-for (MIT License, Copyright (c) 2021 Josh Wilson).
package solid_prefer_for

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Each case is linted as react.tsx, the fixture project's JSX file.
func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: "react.tsx", Tsx: true}
}

func invalid(code string, options string, errors []rule_tester.InvalidTestCaseError, output ...string) rule_tester.InvalidTestCase {
	testCase := rule_tester.InvalidTestCase{Code: code, FileName: "react.tsx", Tsx: true, Errors: errors, Output: output}
	if options != "" {
		testCase.Options = rule_tester.OptionsFromJSON[SolidPreferForOptions](options)
	}
	return testCase
}

func TestSolidPreferFor(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &SolidPreferForRule, []rule_tester.ValidTestCase{
		valid(`let Component = (props) => <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;`),
		valid(`let abc = x.map(y => y + z);`),
		// A parenthesized chain is a ChainExpression callee in ESTree, not a member.
		valid(`let Component = (props) => <ol>{(props.data?.map)(d => <li>{d.text}</li>)}</ol>;`),
		valid(`let Component = (props) => {
      let abc = x.map(y => y + z);
      return <div>Hello, world!</div>;
    }`),
	}, []rule_tester.InvalidTestCase{
		// fixes to add <For />, which can be auto-imported in jsx-no-undef
		invalid(`let Component = (props) => <ol>{props.data.map(d => <li>{d.text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;`),
		invalid(`let Component = (props) => <>{props.data.map(d => <li>{d.text}</li>)}</>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <><For each={props.data}>{d => <li>{d.text}</li>}</For></>;`),
		invalid(`let Component = (props) => <ol>{props.data.map(d => <li key={d.id}>{d.text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <ol><For each={props.data}>{d => <li key={d.id}>{d.text}</li>}</For></ol>;`),
		invalid(`
      function Component(props) {
        return <ol>{props.data.map(d => <li>{d.text}</li>)}</ol>;
      }`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`
      function Component(props) {
        return <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;
      }`),
		invalid(`
      function Component(props) {
        return <ol>{props.data?.map(d => <li>{d.text}</li>)}</ol>;
      }`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`
      function Component(props) {
        return <ol>{<For each={props.data}>{d => <li>{d.text}</li>}</For>}</ol>;
      }`),
		// a computed string key is the same member access
		invalid(`let Component = (props) => <ol>{props.data["map"](d => <li>{d.text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;`),
		// the array is the parenthesized object, unwrapped in the fix
		invalid(`let Component = (props) => <ol>{(props.data).map(d => <li>{d.text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;`),
		invalid(`let Component = (props) => <ol>{(props?.data).map(d => <li>{d.text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <ol><For each={props?.data}>{d => <li>{d.text}</li>}</For></ol>;`),
		// static string keys: a template literal and a constant concatenation
		invalid("let Component = (props) => <ol>{props.data[`map`](d => <li>{d.text}</li>)}</ol>;", "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			"let Component = (props) => <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;"),
		invalid(`let Component = (props) => <ol>{props.data["m" + "ap"](d => <li>{d.text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferFor"}},
			`let Component = (props) => <ol><For each={props.data}>{d => <li>{d.text}</li>}</For></ol>;`),
		// deopts
		invalid(`let Component = (props) => <ol>{props.data.map(() => <li />)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferForOrIndex"}}),
		invalid(`let Component = (props) => <ol>{props.data.map((...args) => <li>{args[0].text}</li>)}</ol>;`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferForOrIndex"}}),
		// Solid 2.0 has no <Index>; point to <For keyed={false}> (#239)
		invalid(`let Component = (props) => <ol>{props.data.map((item, i) => <li>{i}</li>)}</ol>;`,
			`{"solidVersion":2}`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferForOrForUnkeyed"}}),
		// a string version with no fraction is read the same way
		invalid(`let Component = (props) => <ol>{props.data.map((item, i) => <li>{i}</li>)}</ol>;`,
			`{"solidVersion":"2"}`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferForOrForUnkeyed"}}),
		// the version can also be a string, read by its major number
		invalid(`let Component = (props) => <ol>{props.data.map((item, i) => <li>{i}</li>)}</ol>;`,
			`{"solidVersion":"2.0"}`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferForOrForUnkeyed"}}),
	})
}
