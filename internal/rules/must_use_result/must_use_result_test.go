package must_use_result

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

// fixturesDir holds the consumer modules the cases import, and the fixture
// tsconfig the cases are linted against. Each case is linted as case.tsx, which
// the fixture project includes.
func fixturesDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fixtures")
}

var optionsJSON = `{"consumers":{"fixtures/result.ts":["unwrap","unwrapLogged"],"fixtures/actions.ts":["trackResult","settleRosterAction"]},"resolverFile":"fixtures/withTimeout.ts"}`

const helpers = `
import { err, errAsync, ok, type Result, ResultAsync } from "neverthrow";
import type { Refusal } from "./result.ts";

async function asyncResult(): Promise<Result<number, string>> {
  return Promise.resolve(ok(1));
}
function plainResult(value: number): Result<number, string> {
  return value > 0 ? ok(value) : err("negative");
}
function resultAsync(): ResultAsync<number, string> {
  return ResultAsync.fromSafePromise(Promise.resolve(1));
}
function refusal(): Result<number, Refusal> {
  return err({ type: "Forbidden" });
}
void [asyncResult, plainResult, resultAsync, refusal, errAsync];
`

// caseCode prefixes a case body with the shared helpers, as the JS tests do.
func caseCode(body string) string {
	return helpers + "\n" + body
}

func validCase(body string) rule_tester.ValidTestCase {
	return rule_tester.ValidTestCase{
		Code:     caseCode(body),
		FileName: "case.tsx",
		Options:  rule_tester.OptionsFromJSON[MustUseResultOptions](optionsJSON),
	}
}

func invalidCase(body string) rule_tester.InvalidTestCase {
	return rule_tester.InvalidTestCase{
		Code:     caseCode(body),
		FileName: "case.tsx",
		Options:  rule_tester.OptionsFromJSON[MustUseResultOptions](optionsJSON),
		Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "mustUseResult"}},
	}
}

func TestMustUseResult(t *testing.T) {
	t.Parallel()

	valid := []rule_tester.ValidTestCase{
		// Uses of a Result (the probe's clean block).
		validCase(`export async function f(values: number[]) {
        const all = await Promise.all(values.map(async (value) => plainResult(value)));
        return all;
      }`),
		validCase(`export async function f() {
        const first = await asyncResult();
        return first;
      }`),
		validCase(`export async function f() {
        await resultAsync().then((result) => result.isOk());
      }`),
		validCase(`export function f(values: number[]) {
        return values.map((value) => plainResult(value));
      }`),
		// C1: only the real consumers exempt a Result handed to them.
		validCase(`import { unwrap } from "./result.ts";
      export function f(): void {
        unwrap(refusal());
      }`),
		validCase(`import { unwrapLogged } from "./result.ts";
      export function f(): void {
        unwrapLogged(refusal(), "Merge");
      }`),
		validCase(`import { ignore } from "./packages/result/index.ts";
      export function f(): void {
        ignore(plainResult(1));
      }`),
		{
			Code: caseCode(`import { ignore } from "./packages/result/index.ts";
      export function f(): void {
        ignore(plainResult(1));
      }`),
			FileName: "case.tsx",
		},
		validCase(`import { call, createActionError } from "./actions.ts";
      export async function f() {
        const { trackResult } = createActionError();
        await trackResult(call(Promise.resolve(1), "Could not save."));
      }`),
		validCase(`import { call, createActionError } from "./actions.ts";
      export function f() {
        const saveError = createActionError();
        void saveError.trackResult(call(Promise.resolve(1), "Could not save."));
      }`),
		validCase(`import { settleRosterAction } from "./actions.ts";
      export async function f() {
        await settleRosterAction("members", undefined, errAsync({ code: "Forbidden", message: "No." }));
      }`),
		{
			Code:     mustReadFixture("withTimeout.ts"),
			FileName: "withTimeout.ts",
			Options:  rule_tester.OptionsFromJSON[MustUseResultOptions](optionsJSON),
		},
		// C2: the counterparts of the invalid cases below.
		validCase(`function onSave(handler: () => Promise<Result<number, string>>) {
        return handler;
      }
      export function f() {
        onSave(() => asyncResult());
      }`),
		validCase(`function read(result: Result<number, string>): boolean {
        return result.isOk();
      }
      export async function f() {
        await resultAsync().then(read);
      }`),
		validCase(`let latest: Promise<Result<number, string>> | undefined;
      export function f() {
        latest = asyncResult();
        return latest;
      }`),
		// Fix 1: a parenthesised initializer is still the function passed to safeTry.
		validCase(`import { safeTry } from "neverthrow";
      export function f() {
        const body = (function* () {
          const v = yield* plainResult(1);
          return ok(v);
        });
        return safeTry(body);
      }`),
		// Fix 6: tsgo has no ChainExpression, so an optional call is the call itself.
		validCase(`declare const holder: { get(): Result<number, Refusal> } | undefined;
      export class A {
        f = holder?.get();
      }`),
		validCase(`import { unwrap } from "./result.ts";
      declare const holder: { get(): Result<number, Refusal> } | undefined;
      export function f(): void {
        unwrap(holder?.get());
      }`),
		// Fix 2: a `typeof` of the variable is a type-level use, as in the JS rule.
		validCase(`export function f(): void {
        const r = plainResult(1);
        type T = typeof r;
      }`),
		// Fix 4: `using` is block-scoped, so a use in the same block counts.
		validCase(`export function f(flag: boolean): void {
        if (flag) {
          using r = plainResult(1);
          r.isErr();
        }
      }`),
	}

	invalid := []rule_tester.InvalidTestCase{
		// The probe's holes.
		invalidCase("export function f() { void asyncResult(); }"),
		invalidCase("export function f() { asyncResult(); }"),
		invalidCase(`export async function f(values: number[]) {
        await Promise.all(values.map(async (value) => plainResult(value)));
      }`),
		invalidCase(`export function f(values: number[]) {
        void Promise.all(values.map(async () => asyncResult()));
      }`),
		invalidCase("export async function f() { await resultAsync().then(() => null); }"),
		invalidCase("export function f() { setTimeout(() => plainResult(1), 0); }"),
		invalidCase(`export const f = () => <button type="button" onClick={() => asyncResult()} />;`),
		invalidCase(`export const f = () => <button type="button" onClick={() => void asyncResult()} />;`),
		invalidCase(`export const f = () => <button type="button" onClick={() => void plainResult(1)} />;`),
		invalidCase(`export const f = () => (
        <button
          type="button"
          onClick={() => {
            return plainResult(2);
          }}
        />
      );`),
		// C1: a lookalike of a consumer's name does not consume.
		invalidCase(`import { unwrap } from "./lookalikes.ts";
      export function f(): void {
        unwrap(plainResult(1));
      }`),
		invalidCase(`import { ignore } from "./lookalikes.ts";
      export function f(): void {
        ignore(plainResult(1));
      }`),
		invalidCase(`import { trackResult } from "./lookalikes.ts";
      export function f(): void {
        trackResult(plainResult(1));
      }`),
		invalidCase(`export function f() {
        return new Promise<Result<number, string>>((resolve) => {
          resolve(err("late"));
        });
      }`),
		// C2: a callback typed void | Promise<void> discards what it returns.
		invalidCase(`function onCommit(handler: () => void | Promise<void>) {
        return handler;
      }
      export function f() {
        onCommit(() => asyncResult());
      }`),
		// Without options, no function consumes a Result.
		{
			Code: caseCode(`import { unwrap } from "./result.ts";
      export function f(): void {
        unwrap(refusal());
      }`),
			FileName: "case.tsx",
			Errors:   []rule_tester.InvalidTestCaseError{{MessageId: "mustUseResult"}},
		},
		// C2: a named .then handler that takes nothing drops the Result.
		invalidCase(`function ignore(): null {
        return null;
      }
      export async function f() {
        await resultAsync().then(ignore);
      }`),
		// Fix 3: two declarations that only read each other are a cycle, not a use.
		// The cycle ends, and the Result is dropped.
		invalidCase(`export function f(flag: boolean) {
        var a: Result<number, string> = flag ? plainResult(1) : b;
        var b: Result<number, string> = a;
      }`),
		// Fix 4: `await using` is not a plain const, so safeTry does not take it.
		invalidCase(`import { safeTry } from "neverthrow";
      export async function f() {
        await using body = (function* () {
          const v = yield* plainResult(1);
          return ok(v);
        });
        return safeTry(body);
      }`),
	}

	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &MustUseResultRule, valid, invalid)
}

func mustReadFixture(name string) string {
	data, err := os.ReadFile(filepath.Join(fixturesDir(), name))
	if err != nil {
		panic(err)
	}
	return string(data)
}
