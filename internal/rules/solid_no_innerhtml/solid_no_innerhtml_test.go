// Go port of eslint-plugin-solid's no-innerhtml (MIT, Copyright (c) 2021 Josh Wilson).
package solid_no_innerhtml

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
		testCase.Options = rule_tester.OptionsFromJSON[SolidNoInnerhtmlOptions](options)
	}
	return testCase
}

func TestSolidNoInnerhtml(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &SolidNoInnerhtmlRule, []rule_tester.ValidTestCase{
		valid(`let el = <div prop1 prop2={2}>Hello world!</div>`),
		valid(`let el = <Box prop1 prop2={2}>Hello world!</Box>`),
		valid(`let el = <div prop1 prop2={2} innerHTML="<p>Hello</p><p>world!</p>" />`),
		valid(`let el = <div prop1 prop2={2} innerHTML={"<p>Hello</p>" + "<p>world!</p>"} />`),
		valid(`let el = <div prop1 prop2={2} innerHTML="<p>Hello</p><p>world!</p>"></div>`),
		valid(`let el = <div innerHTML="&lt;p&gt;Hello&lt;/p&gt;" />`),
		valid(`let el = <div innerHTML={"<p>x</p>" as string} />`),
	}, []rule_tester.InvalidTestCase{
		invalid(`let el = <div prop1 prop2={2} innerHTML="<p>Hello</><p>world!</p>" />`,
			`{"allowStatic":false}`, []rule_tester.InvalidTestCaseError{{MessageId: "dangerous"}}),
		invalid(`let el = <div innerHTML={"<p>Hello</p><p>world!</p>"} />`,
			`{"allowStatic":false}`, []rule_tester.InvalidTestCaseError{{MessageId: "dangerous"}}),
		invalid(`let el = <div prop1 prop2={2} innerHTML={"<p>Hello</p>" + "<p>world!</p>"} />`,
			`{"allowStatic":false}`, []rule_tester.InvalidTestCaseError{{MessageId: "dangerous"}}),
		invalid(`let el = <div prop1 prop2={2} innerHTML={Math.random()} />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "dangerous"}}),
		invalid(`let el = <div prop1 prop2={2} innerHTML="Hello world!" />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "notHtml", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
				{MessageId: "useInnerText", Output: `let el = <div prop1 prop2={2} innerText="Hello world!" />`},
			}}}),
		invalid(`
        let el = (
          <div prop1 prop2={2} innerHTML="<p>Hello</p><p>world!</p>">
            <p>Child element content</p>
          </div>
        );
      `, "", []rule_tester.InvalidTestCaseError{{MessageId: "conflict"}}),
		invalid(`
        let el = (
          <div prop1 prop2={2} innerHTML="<p>Hello</p><p>world!</p>">
            <p>Child element content 1</p>
            <p>Child element context 2</p>
          </div>
        );
      `, "", []rule_tester.InvalidTestCaseError{{MessageId: "conflict"}}),
		invalid(`
        let el = (
          <div prop1 prop2={2} innerHTML="<p>Hello</p><p>world!</p>">
            {"Child text content"}
          </div>
        );
      `, "", []rule_tester.InvalidTestCaseError{{MessageId: "conflict"}}),
		invalid(`
        let el = (
          <div prop1 prop2={2} innerHTML="<p>Hello</p><p>world!</p>">
            {identifier}
          </div>
        );
      `, "", []rule_tester.InvalidTestCaseError{{MessageId: "conflict"}}),
		invalid(`let el = <div dangerouslySetInnerHTML={{ __html: "<p>Hello</p><p>world!</p>" }} />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "dangerouslySetInnerHTML"}},
			`let el = <div innerHTML={"<p>Hello</p><p>world!</p>"} />`),
		invalid(`let el = <div dangerouslySetInnerHTML={{ __html: (html) }} />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "dangerouslySetInnerHTML"}},
			`let el = <div innerHTML={html} />`),
		invalid(`let el = <div innerHTML={1 + 2} />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "notHtml", Suggestions: []rule_tester.InvalidTestCaseSuggestion{
				{MessageId: "useInnerText", Output: `let el = <div innerText={1 + 2} />`},
			}}}),
		invalid(`let el = <div dangerouslySetInnerHTML={foo} />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "dangerouslySetInnerHTML"}}),
		invalid(`let el = <div dangerouslySetInnerHTML={{}} />`, "",
			[]rule_tester.InvalidTestCaseError{{MessageId: "dangerouslySetInnerHTML"}}),
	})
}
