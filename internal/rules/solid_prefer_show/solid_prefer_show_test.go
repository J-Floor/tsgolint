// Go port of eslint-plugin-solid's prefer-show (MIT License, Copyright (c) 2021 Josh Wilson).
package solid_prefer_show

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Each case is linted as react.tsx, the fixture project's JSX file.
func valid(code string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{Code: code, FileName: "react.tsx", Tsx: true}
}

func invalid(code string, errors []rule_tester.InvalidTestCaseError, output ...string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{Code: code, FileName: "react.tsx", Tsx: true, Errors: errors, Output: output}
}

func TestSolidPreferShow(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &SolidPreferShowRule, []rule_tester.ValidTestCase{
		valid(`function Component(props) {
      return <Show when={props.cond}>Content</Show>;
    }`),
		valid(`function Component(props) {
      return <Show when={props.cond} fallback="Fallback">Content</Show>;
    }`),
	}, []rule_tester.InvalidTestCase{
		invalid(`
      function Component(props) {
        return <div>{props.cond && <span>Content</span>}</div>;
      }`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferShowAnd"}},
			`
      function Component(props) {
        return <div><Show when={props.cond}><span>Content</span></Show></div>;
      }`),
		invalid(`
      function Component(props) {
        return <>{props.cond && <span>Content</span>}</>;
      }`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferShowAnd"}},
			`
      function Component(props) {
        return <><Show when={props.cond}><span>Content</span></Show></>;
      }`),
		invalid(`
      function Component(props) {
        return (
          <div>
            {props.cond ? (
              <span>Content</span> 
            ) : (
              <span>Fallback</span>
            )}
          </div>
        );
      }`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferShowTernary"}},
			`
      function Component(props) {
        return (
          <div>
            <Show when={props.cond} fallback={<span>Fallback</span>}><span>Content</span></Show>
          </div>
        );
      }`),
		// Check that it also works with control flow function children
		invalid(`
      function Component(props) {
        return (
          <For each={props.someList}>
            {(listItem) => listItem.cond && <span>Content</span>}
          </For>
        );
      }`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferShowAnd"}},
			`
      function Component(props) {
        return (
          <For each={props.someList}>
            {(listItem) => <Show when={listItem.cond}><span>Content</span></Show>}
          </For>
        );
      }`),
		invalid(`
      function Component(props) {
        return (
          <For each={props.someList}>
            {(listItem) => (listItem.cond ? (
              <span>Content</span> 
            ) : (
              <span>Fallback</span>
            ))}
          </For>
        );
      }`,
			[]rule_tester.InvalidTestCaseError{{MessageId: "preferShowTernary"}},
			`
      function Component(props) {
        return (
          <For each={props.someList}>
            {(listItem) => (<Show when={listItem.cond} fallback={<span>Fallback</span>}><span>Content</span></Show>)}
          </For>
        );
      }`),
	})
}
