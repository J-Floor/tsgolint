package compat

import (
	"fmt"
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// josPolyfills is J-OS's chrome76.data.json polyfill list.
var josPolyfills = []string{
	"Object.hasOwn", "Object.groupBy", "Map.groupBy", "Promise.any", "Promise.try",
	"Promise.withResolvers", "Array.fromAsync", "structuredClone", "Array.at",
	"Array.findLast", "Array.findLastIndex", "Array.toReversed", "Array.toSorted",
	"Array.toSpliced", "Array.with", "String.at", "String.replaceAll",
	"String.isWellFormed", "String.toWellFormed",
}

func quoteAll(items []string) string {
	quoted := make([]string, len(items))
	for i, item := range items {
		quoted[i] = fmt.Sprintf("%q", item)
	}
	return strings.Join(quoted, ",")
}

// options builds the rule options for one Chrome version and polyfill list.
func options(chrome int, polyfills []string) string {
	return fmt.Sprintf(`{"targets":{"chrome":%d},"polyfills":[%s]}`, chrome, quoteAll(polyfills))
}

// josOptions is J-OS's config: Chrome 76 with its polyfills.
var josOptions = options(76, josPolyfills)

// invalidOptions is a case whose options are rejected: one diagnostic at the file start.
func invalidOptions(code string, opts string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: "case.ts",
		Options:  rule_tester.OptionsFromJSON[CompatOptions](opts),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "invalidOptions"}},
	}
}

func valid(code string, opts string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{
		Code:     code,
		FileName: "case.ts",
		Options:  rule_tester.OptionsFromJSON[CompatOptions](opts),
	}
}

func invalid(code string, opts string, reports int) rule_tester.InvalidTestCase {
	errs := make([]rule_tester.InvalidTestCaseError, reports)
	for i := range errs {
		errs[i] = rule_tester.InvalidTestCaseError{MessageId: "notSupported"}
	}
	return rule_tester.InvalidTestCase{
		Code:     code,
		FileName: "case.ts",
		Options:  rule_tester.OptionsFromJSON[CompatOptions](opts),
		Errors:   errs,
	}
}

func TestCompatRule(t *testing.T) {
	t.Parallel()

	valid := []rule_tester.ValidTestCase{
		// J-OS polyfills: the build provides these, so they are not reported.
		valid(`Object.hasOwn({}, "a");`, josOptions),
		valid(`structuredClone({});`, josOptions),
		valid(`[].at(0);`, josOptions),
		valid(`"".replaceAll("a", "b");`, josOptions),
		valid(`async function f() { await Promise.any([]); }`, josOptions),
		// Supported by Chrome 76.
		valid(`Array.from([]);`, josOptions),
		valid(`const re = /(?<=a)b/;`, josOptions),
		valid(`new RegExp("(?<=a)b");`, josOptions),
		valid(`new Intl.NumberFormat();`, josOptions),
		valid(`new URL("https://example.com");`, josOptions),
		// J-OS bans these, so the rule stays silent.
		valid(`globalThis.crypto.randomUUID();`, josOptions),
		valid(`window.crypto.randomUUID();`, josOptions),
		valid(`Intl["Segmenter"];`, josOptions),
		valid(`new (WeakRef as any)({});`, josOptions),
		valid(`document.body.replaceChildren();`, josOptions),
		valid(`AbortSignal.timeout(1);`, josOptions),
		valid(`document.startViewTransition(() => {});`, josOptions),
		valid(`document.createElement("dialog").showModal();`, josOptions),
		valid(`Promise.reject(new Error());`, josOptions),
		// Inside an if statement the rule is silent unless ignoreConditionalChecks is set.
		valid(`if (Math.random()) { new WeakRef({}); }`, josOptions),
		// Local declarations and bindings that shadow the API suppress it.
		valid("class WeakRef {}\nnew WeakRef();", josOptions),
		valid(`export class WeakRef {}`, josOptions),
		valid(`import { WeakRef } from "./case";\nexport const w = new WeakRef({});`, josOptions),
		valid("const obj = { WeakRef: 1 };\nconst { WeakRef: W } = obj;\nnew WeakRef({});\nexport const u = W;", josOptions),
		valid("const IntersectionObserver = \"test\";\nIntersectionObserver.trim();", options(30, nil)),
		// A listed polyfill silences its API, whatever the other options.
		valid(`new WeakRef({});`, options(76, []string{"WeakRef"})),
		// lintAllEsApis is off when the build polyfills all of ES, so ES APIs are skipped.
		valid(`new Intl.Segmenter();`, options(76, []string{"es:all"})),
		// Upstream lookup regressions: JS identifiers are case-sensitive.
		valid(`void new url();`, options(76, nil)),
		valid(`void document.QuerySelector;`, options(76, nil)),
		// Upstream chrome 52/70/52 cases: supported, so silent.
		valid(`navigator.permissions.query({ name: "local-network-access" }).then((s) => { s.addEventListener("change", () => {}); });`, options(52, nil)),
		valid("const abortController = new AbortController();\nabortController.abort();", options(70, nil)),
		valid("const mutationObserver = new MutationObserver(() => {});\nmutationObserver.observe(document.body, { childList: true });", options(52, nil)),
		valid("const intersectionObserver = new IntersectionObserver(() => {});\nintersectionObserver.observe(document.body);", options(70, nil)),
		valid(`import * as serviceWorker from './serviceWorker';\nserviceWorker.register(false);`, options(52, nil)),
		// Declarations the plugin counts: a parameter, a function, a destructured property,
		// a computed key and a class heritage all declare WeakRef, so it is silent.
		valid("function f(WeakRef: any) {}\nnew WeakRef({});", josOptions),
		valid("function WeakRef() {}\nnew WeakRef({});", josOptions),
		valid("const { a: WeakRef } = {} as any;\nnew WeakRef({});", josOptions),
		valid("const { WeakRef } = {} as any;\nnew WeakRef({});", josOptions),
		valid("const { WeakRef = 1 } = {} as any;\nnew WeakRef({});", josOptions),
		valid("const o = { WeakRef() {} };\nnew WeakRef({});", josOptions),
		valid("import WeakRef from \"x\";\nnew WeakRef({});", josOptions),
		valid("declare const WeakRef: any;\nnew WeakRef({});", josOptions),
		valid("function f({ WeakRef }: any) {}\nnew WeakRef({});", josOptions),
		valid("const { WeakRef: x = 1 } = {} as any;\nnew WeakRef({});", josOptions),
		valid("const o = { [WeakRef]: 1 };\nnew WeakRef({});", josOptions),
		valid("const { [WeakRef]: v } = {} as any;\nnew WeakRef({});", josOptions),
		valid("const o = { [WeakRef]() {} };\nnew WeakRef({});", josOptions),
		valid("const { [WeakRef]: v = 1 } = {} as any;\nnew WeakRef({});", josOptions),
		valid("class A extends WeakRef {}\nnew WeakRef({});", josOptions),
		// Target versions are read like parseFloat: "76.0" is the same target as 76.
		valid(`new PaymentRequest(methodData, details, options);`, `{"targets":{"chrome":"100.0"}}`),
	}

	invalid := []rule_tester.InvalidTestCase{
		// J-OS cases.
		invalid(`new WeakRef({});`, josOptions, 1),
		invalid(`WeakRef;`, josOptions, 1),
		invalid(`window.WeakRef;`, josOptions, 1),
		invalid(`globalThis.WeakRef;`, josOptions, 1),
		invalid(`crypto.randomUUID();`, josOptions, 1),
		invalid(`(crypto).randomUUID();`, josOptions, 1),
		invalid(`new Intl.Segmenter();`, josOptions, 1),
		invalid(`new (WeakRef)({});`, josOptions, 1),
		invalid(`export const lazy = () => { return new WeakRef({}); };`, josOptions, 1),
		invalid(`new WeakRef;`, josOptions, 1),
		// Without polyfills, the ES built-in is linted (lintAllEsApis defaults on).
		invalid(`new Intl.Segmenter();`, options(76, nil), 1),
		// Upstream e2e cases, with their own Chrome versions.
		invalid(`new AnimationEvent`, options(40, nil), 1),
		invalid(`new ServiceWorker()`, options(31, nil), 1),
		invalid(`new IntersectionObserver(() => {}, {});`, options(49, nil), 1),
		invalid(`new PaymentRequest(methodData, details, options)`, options(57, nil), 1),
		invalid(`[1,2,3].flatMap(x => [x, x])`, options(68, nil), 1),
		invalid(`Object.fromEntries([])`, options(72, nil), 1),
		invalid(`'text'.replaceAll('x', 's')`, options(84, nil), 1),
		invalid(`navigator.serviceWorker.register("/service_worker.js");`, options(39, nil), 1),
		invalid("const abortController = new AbortController();\nabortController.abort();", options(65, nil), 1),
		invalid("const mutationObserver = new MutationObserver(() => {});\nmutationObserver.observe(document.body, { childList: true });", options(25, nil), 1),
		invalid("const intersectionObserver = new IntersectionObserver(() => {});\nintersectionObserver.observe(document.body);", options(50, nil), 1),
		invalid("navigator.permissions\n  .query({ name: 'local-network-access' })\n  .then((permissionStatus) => {\n    permissionStatus.addEventListener('change', () => {});\n  });", options(41, nil), 1),
		invalid(`void new WeakRef();`, josOptions, 1),
		// Declarations the plugin does not count: a default or rest binding with an initializer,
		// a rest or initialized parameter, a body-less declaration, a catch binding, an array
		// pattern, a class method key, a class property key, a class expression name, a
		// namespace import, a type parameter, an initialized shorthand or a parenthesized heritage.
		invalid("const { a: WeakRef = 1 } = {} as any;\nnew WeakRef({});", josOptions, 1),
		invalid("const { ...WeakRef } = {} as any;\nnew WeakRef({});", josOptions, 1),
		invalid("function f(WeakRef = 1) {}\nnew WeakRef({});", josOptions, 1),
		invalid("function f(...WeakRef: any[]) {}\nnew WeakRef({});", josOptions, 1),
		invalid("declare function WeakRef(): void;\nnew WeakRef({});", josOptions, 1),
		invalid("declare module \"m\" { function WeakRef(): void; }\nnew WeakRef({});", josOptions, 1),
		invalid("try {} catch (WeakRef) {}\nnew WeakRef({});", josOptions, 1),
		invalid("const [WeakRef] = [] as any;\nnew WeakRef({});", josOptions, 1),
		invalid("class A { [WeakRef]() {} }\nnew WeakRef({});", josOptions, 1),
		invalid("class A extends (WeakRef as any) {}\nnew WeakRef({});", josOptions, 1),
		invalid("const x = class WeakRef {};\nnew WeakRef({});", josOptions, 1),
		invalid("import * as WeakRef from \"x\";\nnew WeakRef({});", josOptions, 1),
		invalid("function f(a = WeakRef) {}\nnew WeakRef({});", josOptions, 1),
		invalid("class A { [WeakRef] = 1 }\nnew WeakRef({});", josOptions, 1),
		invalid("function f<WeakRef>() {}\nnew WeakRef({});", josOptions, 1),
		// Chrome 60 regexp literals are reported even inside an if statement.
		invalid(`if (Math.random()) { const d = /(?<=a)b/; }`, options(60, nil), 1),
		invalid(`if (Math.random()) { new RegExp("(?<=a)"); }`, options(60, nil), 1),
		// Bad options report one diagnostic at the file start instead of panicking.
		invalidOptions(`new WeakRef({});`, `{}`),
		invalidOptions(`new WeakRef({});`, `{"targets":{"firefox":80}}`),
		invalidOptions(`new WeakRef({});`, `{"targets":{"chrome":"latest"}}`),
		// Target versions are read like parseFloat, so "57.0" is the same target as 57.
		invalid(`new PaymentRequest(methodData, details, options);`, `{"targets":{"chrome":"57.0"}}`, 1),
		invalid(`new PaymentRequest(methodData, details, options);`, `{"targets":{"chrome":76.0}}`, 1),
	}

	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &CompatRule, valid, invalid)
}
