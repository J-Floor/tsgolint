// Go port of eslint-plugin-solid's components-return-once (MIT, Copyright (c) 2021 Josh Wilson).
package solid_components_return_once

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Each case is linted as react.tsx, the fixture project's JSX file.
func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: "react.tsx", Tsx: true}
}

func invalid(code string, id string, output ...string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: "react.tsx",
		Tsx:      true,
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: id}},
		Output:   output,
	}
}

func TestSolidComponentsReturnOnce(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &SolidComponentsReturnOnceRule, []rule_tester.ValidTestCase{
		valid(`function Component() {
      return <div />;
    }`),
		valid(`function someFunc() {
      if (condition) {
        return 5;
      }
      return 10;
    }`),
		valid(`function notAComponent() {
      if (condition) {
        return <div />;
      }
      return <div />;
    }`),
		valid(`callback(() => {
      if (condition) {
        return <div />;
      }
      return <div />;
    });`),
		valid(`function Component() {
      const renderContent = () => {
        if (false) return <></>;
        return <></>;
      }
      return <>{renderContent()}</>;
    }`),
		valid(`function Component() {
      function renderContent() {
        if (false) return <></>;
        return <></>;
      }
      return <>{renderContent()}</>;
    }`),
		valid(`function Component() {
      const renderContent = () => {
        const renderContentInner = () => {
          // ifs in render functions are fine no matter what nesting level this is
          if (false) return;
          return <></>;
        };
        return <>{renderContentInner()}</>;
      };
      return <></>;
    }`),
		valid(`function Component() {
      return <>{hoisted()}</>;
      function hoisted() {
        return 'hoisted';
      }
    }`),
		valid(`function Component() {
      return <></>;
      const hoisted = 'hoisted';
    }`),
		valid(`function Component() {
      return <></>;
      class Hoisted {}
    }`),
		valid(`function Foo(){ const h = { calc(){ if (x) return 1; return 2; } }; return <div>{h.calc()}</div>; }`),
		valid(`function Bar(){ return <div {...{ get x() { return 1 } }} />; }`),
	}, []rule_tester.InvalidTestCase{
		// Early returns
		invalid(`function Component() {
        if (condition) {
          return <div />;
        };
        return <span />;
      }`, "noEarlyReturn"),
		invalid(`const Component = () => {
        if (condition) {
          return <div />;
        }
        return <span />;
      }`, "noEarlyReturn"),
		invalid(`const Component = () => {
        if (condition) {
          return <div />;
        }
        return <span />;
        function hoisted() {}
      }`, "noEarlyReturn"),
		// Balanced ternaries
		invalid(`function Component() {
  return Math.random() > 0.5 ? <div>Big!</div> : <div>Small!</div>;
}`, "noConditionalReturn", `function Component() {
  return <>{Math.random() > 0.5 ? <div>Big!</div> : <div>Small!</div>}</>;
}`),
		invalid(`function Component() {
  return Math.random() > 0.5 ? <div>Big!</div> : "Small!";
}`, "noConditionalReturn", `function Component() {
  return <>{Math.random() > 0.5 ? <div>Big!</div> : "Small!"}</>;
}`),
		// Ternaries with clear fallback
		invalid(`function Component() {
  return Math.random() > 0.5 ? (
    <div>
      Big!
      No, really big!
    </div>
  ) : <div>Small!</div>;
}`, "noConditionalReturn", `function Component() {
  return <Show when={Math.random() > 0.5} fallback={<div>Small!</div>}><div>
      Big!
      No, really big!
    </div></Show>;
}`),
		// Switch/Match
		invalid(`function Component(props) {
  return props.cond1 ? (
    <div>Condition 1</div>
  ) : Boolean(props.cond2) ? (
    <div>Not condition 1, but condition 2</div>
  ) : (
    <div>Neither condition 1 or 2</div>
  );
}`, "noConditionalReturn", `function Component(props) {
  return <Switch fallback={<div>Neither condition 1 or 2</div>}>
<Match when={props.cond1}><div>Condition 1</div></Match>
<Match when={Boolean(props.cond2)}><div>Not condition 1, but condition 2</div></Match>
</Switch>;
}`),
		// Logical
		invalid(`function Component(props) {
  return !!props.cond && <div>Conditional</div>;
}`, "noConditionalReturn", `function Component(props) {
  return <Show when={!!props.cond}><div>Conditional</div></Show>;
}`),
		invalid(`function Component(props) {
  return props.primary || <div>{props.secondaryText}</div>;
}`, "noConditionalReturn"),
		// HOCs
		invalid(`HOC(() => {
        if (condition) {
          return <div />;
        }
        return <div />;
      });`, "noEarlyReturn"),
		{
			Code: "const o = { Render() { if (x) return null; return <div/>; } };", FileName: "react.tsx", Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noEarlyReturn", Line: 1, Column: 31}},
		},
		{
			Code: "class K { render() { if (x) return null; return <div/> } }", FileName: "react.tsx", Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noEarlyReturn", Line: 1, Column: 29}},
		},
		invalid("function Component(cond: boolean) {\n  return cond ? (\n <a />\n ) : <b>\n x</b>;\n}", "noConditionalReturn",
			"function Component(cond: boolean) {\n  return <>{cond ? (\n <a />\n ) : <b>\n x</b>}</>;\n}"),
	})
}
