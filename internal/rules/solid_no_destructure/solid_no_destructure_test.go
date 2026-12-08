// Go port of eslint-plugin-solid's no-destructure (MIT, Copyright (c) 2021 Josh Wilson).
package solid_no_destructure

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Each case is linted as react.tsx, the fixture project's JSX file.
func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: "react.tsx", Tsx: true}
}

// reported is an invalid case that reports without a fix.
func reported(code string, options string) rule_tester.InvalidTestCase {
	return withOptions(rule_tester.InvalidTestCase{
		Code:     code,
		FileName: "react.tsx",
		Tsx:      true,
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "noDestructure"}},
	}, options)
}

// fixed is an invalid case whose fix gives output.
func fixed(code string, output string, options string) rule_tester.InvalidTestCase {
	testCase := reported(code, options)
	testCase.Output = []string{output}
	return testCase
}

func withOptions(testCase rule_tester.InvalidTestCase, options string) rule_tester.InvalidTestCase {
	if options != "" {
		testCase.Options = rule_tester.OptionsFromJSON[SolidNoDestructureOptions](options)
	}
	return testCase
}

const solid2 = `{"solidVersion":2}`

func TestSolidNoDestructure(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &SolidNoDestructureRule, []rule_tester.ValidTestCase{
		valid(`export const R = (...{ length }: number[]) => <div>{length}</div>;`),
		valid(`let Component = props => <div />`),
		valid(`let Component = (props) => <div />`),
		valid(`let Component = (props) => { return <div />; }`),
		valid(`let Component = (props) => (<div />)`),
		valid(`let Component = props => null`),
		valid(`let Component = (props) => <div a={props.a} />`),
		valid(`let Component = (props) => { 
      const [local, rest] = splitProps(props, ['a']);
      return <div a={local.a} b={rest.b} />;
    }`),
		valid(`let Component = props => {
      const { a } = someFunction();
      return <div a={a} />
    }`),
		valid(`let NotAComponent = ({ a }, more, params) => <div a={a} />`),
		valid(`let Component = props => {
      let inner = ({ a, ...rest }) => a;
      let a = inner({ a: 5 });
      return <div a={a} />;
    }`),
		// This one might be surprising, since we're clearly destructuring props!
		// But this will be caught as a reactive expression use outside of
		// a tracked scope, in the "solid/reactivity" rule.
		valid(`
    let Component = props => {
      let { a } = props;
      return <div a={a} />;
    }`),
		valid(`let element = <div />`),
		// Data callbacks destructure items, not props, even when they return JSX
		valid(`let Component = (props) => <ul>{props.items.map(({ id, name }) => <li id={id}>{name}</li>)}</ul>;`),
		valid(`let rows = items.map(({ id }) => <tr id={id} />);`),
		valid(`let Component = (props) => <For each={props.items}>{({ id }) => <li id={id} />}</For>;`),
		// Lowercase-named helpers follow the non-component naming convention
		valid(`let renderItem = ({ id, name }) => <li id={id}>{name}</li>;`),
		valid(`function renderRow({ cells }) { return <tr>{cells}</tr>; }`),
		// PascalCase call arguments (HOC-style wrappers) are still components
		valid(`let Component = (props: Props) => <div />;`),
	}, []rule_tester.InvalidTestCase{
		// reported without an autofix when the fix can't be faithful (#261)
		// nested pattern: the inner bindings have no props.x equivalent
		reported(`export const A = ({ user: { name } }) => <div>{name}</div>;`, ""),
		reported(`export const A = ({ items: [first] }) => <div>{first}</div>;`, ""),
		// an enclosing component's props would be shadowed
		reported(`export const Outer = (props) => {
  const Inner = ({ label }) => <div>{label}: {props.title}</div>;
  return <Inner label="hi" />;
};`, ""),
		// a local props would be declared twice
		reported(`export const C = ({ a }) => {
  const props = { b: 1 };
  return <div>{a}{props.b}</div>;
};`, ""),
		// a nested function's props would capture the rewritten access
		reported(`export const C = ({ a }) => {
  const f = (props) => props.x + a;
  return <div>{f({ x: 1 })}</div>;
};`, ""),
		// a default that reads another destructured prop used to crash ESLint with overlapping fixes
		reported(`export const D = ({ a, b = a }) => <div>{b}</div>;`, ""),
		reported(`export const D = ({ a: x, b = x }) => <div>{b}</div>;`, ""),
		// a destructured prop named props is fine: the binding goes away with the fix
		fixed(`export const P = ({ props }) => <div>{props}</div>;`,
			`export const P = (props) => <div>{props.props}</div>;`, ""),
		fixed(`let Component = ({}) => <div />`, `let Component = (props) => <div />`, ""),
		fixed(`let Component = ({ a }) => <div a={a} />`, `let Component = (props) => <div a={props.a} />`, ""),
		fixed(`let Component = ({ a }) => (<div a={a} />)`, `let Component = (props) => (<div a={props.a} />)`, ""),
		fixed(`let Component = ({ a: A }) => <div a={A} />`, `let Component = (props) => <div a={props.a} />`, ""),
		fixed(`let Component = ({ 'a': A }) => <div a={A} />`, `let Component = (props) => <div a={props['a']} />`, ""),
		fixed(`let Component = ({ ['a' + '']: a }) => <div a={a} />`, `let Component = (props) => <div a={props['a' + '']} />`, ""),
		fixed(`let Component = ({ ['a' + '']: a, b }) => <div a={a} b={b} />`, `let Component = (props) => <div a={props['a' + '']} b={props.b} />`, ""),
		fixed(`let Component = ({ a = 5 }) => <div a={a} />`, `import { mergeProps } from "solid-js";
let Component = (_props) => {
  const props = mergeProps({ a: 5 }, _props);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ a = 5 }) => (<div a={a} />)`, `import { mergeProps } from "solid-js";
let Component = (_props) => {
  const props = mergeProps({ a: 5 }, _props);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ a: A = 5 }) => <div a={A} />`, `import { mergeProps } from "solid-js";
let Component = (_props) => {
  const props = mergeProps({ a: 5 }, _props);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ 'a': A = 5 }) => <div a={A} />`, `import { mergeProps } from "solid-js";
let Component = (_props) => {
  const props = mergeProps({ 'a': 5 }, _props);
  return (<div a={props['a']} />);
}`, ""),
		fixed(`let Component = ({ ['a' + '']: a = 5 }) => <div a={a} />`, `import { mergeProps } from "solid-js";
let Component = (_props) => {
  const props = mergeProps({ ['a' + '']: 5 }, _props);
  return (<div a={props['a' + '']} />);
}`, ""),
		fixed(`let Component = ({ ['a' + '']: a = 5, b = 10, c }) => <div a={a} b={b} c={c} />`, `import { mergeProps } from "solid-js";
let Component = (_props) => {
  const props = mergeProps({ ['a' + '']: 5, b: 10 }, _props);
  return (<div a={props['a' + '']} b={props.b} c={props.c} />);
}`, ""),
		fixed(`let Component = ({ a = 5 }) => { 
        return <div a={a} />; 
      }`, `import { mergeProps } from "solid-js";
let Component = (_props) => { 
          const props = mergeProps({ a: 5 }, _props);
return <div a={props.a} />; 
      }`, ""),
		fixed(`let Component = ({ a = 5 }) => { 
        various();
        statements();
        return <div a={a} />; 
      }`, `import { mergeProps } from "solid-js";
let Component = (_props) => { 
          const props = mergeProps({ a: 5 }, _props);
various();
        statements();
        return <div a={props.a} />; 
      }`, ""),
		fixed(`let Component = ({ ...rest }) => <div a={rest.a} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, []);
  return (<div a={rest.a} />);
}`, ""),
		fixed(`let Component = ({ a, ...rest }) => <div a={a} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ["a"]);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ a, ...rest }) => (<div a={a} />)`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ["a"]);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ a, ...other }) => <div a={a} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, other] = splitProps(_props, ["a"]);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ a, ...rest }) => <div a={a} b={rest.b} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ["a"]);
  return (<div a={props.a} b={rest.b} />);
}`, ""),
		fixed(`let Component = ({ a: A, ...rest }) => <div a={A} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ["a"]);
  return (<div a={props.a} />);
}`, ""),
		fixed(`let Component = ({ 'a': A, ...rest }) => <div a={A} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ['a']);
  return (<div a={props['a']} />);
}`, ""),
		fixed(`let Component = ({ ['a' + '']: A, ...rest }) => <div a={A} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ['a' + '']);
  return (<div a={props['a' + '']} />);
}`, ""),
		fixed(`let Component = ({ ['a' + '']: A, ...rest }) => <div a={A} b={rest.b} />`, `import { splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(_props, ['a' + '']);
  return (<div a={props['a' + '']} b={rest.b} />);
}`, ""),
		fixed(`let Component = ({ a = 5, ...rest }) => { 
        return <div a={a} b={rest.b} />; 
      }`, `import { mergeProps, splitProps } from "solid-js";
let Component = (_props) => { 
          const [props, rest] = splitProps(mergeProps({ a: 5 }, _props), ["a"]);
return <div a={props.a} b={rest.b} />; 
      }`, ""),
		fixed(`let Component = ({ a = 5, ...rest }) => (<div a={a} b={rest.b} />)`, `import { mergeProps, splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(mergeProps({ a: 5 }, _props), ["a"]);
  return (<div a={props.a} b={rest.b} />);
}`, ""),
		fixed(`let Component = ({ ['a' + '']: A = 5, ...rest }) => <div a={A} b={rest.b} />`, `import { mergeProps, splitProps } from "solid-js";
let Component = (_props) => {
  const [props, rest] = splitProps(mergeProps({ ['a' + '']: 5 }, _props), ['a' + '']);
  return (<div a={props['a' + '']} b={rest.b} />);
}`, ""),
		fixed(`let Component = ({ prop1, prop2 }: Props) => <div p1={prop1} p2={prop2} />;`,
			`let Component = (props: Props) => <div p1={props.prop1} p2={props.prop2} />;`, ""),
		// a component passed to a PascalCase wrapper is still a component
		fixed(`let Component = Memoize(({ a }) => <div a={a} />);`,
			`let Component = Memoize((props) => <div a={props.a} />);`, ""),
		// Solid 2.0: merge/omit, imported from "solid-js" (#239)
		fixed(`export const Btn = ({ size = "md", ...rest }) => <button class={size} {...rest} />;`, `import { merge, omit } from "solid-js";
export const Btn = (_props) => {
  const props = merge({ size: "md" }, _props);
  const rest = omit(props, "size");
  return (<button class={props.size} {...rest} />);
};`, solid2),
		fixed(`export const Btn = ({ size = "md" }) => <button class={size} />;`, `import { merge } from "solid-js";
export const Btn = (_props) => {
  const props = merge({ size: "md" }, _props);
  return (<button class={props.size} />);
};`, solid2),
		fixed(`import { createSignal } from "solid-js";
export const Btn = ({ size, ...rest }) => <button class={size} {...rest} />;`, `import { createSignal, omit } from "solid-js";
export const Btn = (props) => {
  const rest = omit(props, "size");
  return (<button class={props.size} {...rest} />);
};`, solid2),
		fixed(`import { omit } from "solid-js";
export const Btn = ({ ...others }) => <button {...others} />;`, `import { omit } from "solid-js";
export const Btn = (props) => {
  const others = omit(props);
  return (<button {...others} />);
};`, solid2),
		fixed(`import "./styles.css";
export const Btn = ({ size = "md" }) => <button class={size} />;`, `import "./styles.css";
import { merge } from "solid-js";
export const Btn = (_props) => {
  const props = merge({ size: "md" }, _props);
  return (<button class={props.size} />);
};`, solid2),
		// Prefix and postfix ++/-- write the binding, so the read-only rewrite leaves it alone.
		fixed(`export const Pre = ({ a }: {a:number}) => <div>{++a}</div>;`,
			`export const Pre = (props: {a:number}) => <div>{++a}</div>;`, ""),
		// `!`, `-` and `+` only read the binding.
		fixed(`export const Neg = ({ show }: {show:boolean}) => <div>{!show && "x"}</div>;`,
			`export const Neg = (props: {show:boolean}) => <div>{!props.show && "x"}</div>;`, ""),
		fixed(`export const Neg2 = ({ a }: {a:number}) => <div>{-a}</div>;`,
			`export const Neg2 = (props: {a:number}) => <div>{-props.a}</div>;`, ""),
		// The report ends at the end of the type annotation.
		{
			Code: `export const T = ({ a }: any) => <div>{a}</div>;`, FileName: "react.tsx", Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noDestructure", Line: 1, Column: 19, EndLine: 1, EndColumn: 29}},
			Output: []string{`export const T = (props: any) => <div>{props.a}</div>;`},
		},
	})
}
