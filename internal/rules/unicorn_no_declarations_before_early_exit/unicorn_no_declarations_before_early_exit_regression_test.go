// Hand-written regression cases for no-declarations-before-early-exit. Expectations come from running the typed
// eslint-plugin-unicorn 80.0.0 rule (ESLint with typescript-eslint) on each snippet, not from the Go port.
package unicorn_no_declarations_before_early_exit

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUnicornNoDeclarationsBeforeEarlyExitRegression(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.minimal.json", t, &UnicornNoDeclarationsBeforeEarlyExitRule, []rule_tester.ValidTestCase{
		{Code: "class C {\n  static {\n    const x = 1;\n    if (Math.random()) throw new Error();\n    console.log(x);\n  }\n}\n", FileName: "file.ts"},
		{Code: "const DEBUG = false;\nfunction f(a: boolean) {\n  const x = 1;\n  if (a) { if (DEBUG) return; }\n  return x;\n}\n", FileName: "file.ts"},
		{Code: "function f(a: boolean, n: number) {\n  const x = 1;\n  if (a) { do { if (n) continue; return; } while (n > 0); }\n  return x;\n}\n", FileName: "file.ts"},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { lbl: { if (Math.random()) break lbl; return; } }\n  return x;\n}\n", FileName: "file.ts"},
		{Code: "function f(a: boolean, k: number) {\n  const x = 1;\n  if (a) { switch (k) { case 1: console.log(k); case 2: return 1; } }\n  return x;\n}\n", FileName: "file.ts"},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { try { return g(); } catch { console.log(); } }\n  return x;\n}\n", FileName: "file.ts"},
		{Code: "function f(a: boolean) {\n  return;\n  {\n    const x = 1;\n    if (a) return;\n    console.log(x);\n  }\n}\n", FileName: "file.ts"},
		{Code: "function f(a: boolean, xs: number[]) {\n  const x = 1;\n  if (a) { while (true) { if (xs.length) break; } }\n  return x;\n}\n", FileName: "file.ts"},
	}, []rule_tester.InvalidTestCase{
		{Code: "const DEBUG = true;\nfunction f(a: boolean) {\n  const x = 1;\n  if (a) { if (DEBUG) return; }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 3, Column: 9, EndLine: 3, EndColumn: 10}}, Output: []string{"const DEBUG = true;\nfunction f(a: boolean) {\n  if (a) { if (DEBUG) return; }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: boolean, n: number) {\n  const x = 1;\n  if (a) { do { return; } while (n > 0); }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean, n: number) {\n  if (a) { do { return; } while (n > 0); }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "const x = 1;\nif (Math.random()) throw new Error();\nexport {x};\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 1, Column: 7, EndLine: 1, EndColumn: 8}}, Output: []string{"if (Math.random()) throw new Error();\nconst x = 1;\nexport {x};\n"}},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { for (; true; ) { console.log(); } }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean) {\n  if (a) { for (; true; ) { console.log(); } }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { if (false) { console.log(); } else { return; } }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean) {\n  if (a) { if (false) { console.log(); } else { return; } }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { lbl: { return; } }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean) {\n  if (a) { lbl: { return; } }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: {size(): number}, b: {size: number}) {\n  const x = a.size();\n  if (b.size) return;\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { if (true) return; }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean) {\n  if (a) { if (true) return; }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: boolean, k: number) {\n  const x = 1;\n  if (a) { switch (k) { case 1: console.log(k); case 2: return 1; default: return 2; } }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean, k: number) {\n  if (a) { switch (k) { case 1: console.log(k); case 2: return 1; default: return 2; } }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: boolean) {\n  const x = 1;\n  if (a) { try { return 1; } catch { console.log(); } }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean) {\n  if (a) { try { return 1; } catch { console.log(); } }\n  const x = 1;\n  return x;\n}\n"}},
		{Code: "function f(a: boolean, xs: number[]) {\n  const x = 1;\n  if (a) { while (true) { for (const y of xs) { if (y) break; } } }\n  return x;\n}\n", FileName: "file.ts", Errors: []rule_tester.InvalidTestCaseError{{MessageId: "no-declarations-before-early-exit", Line: 2, Column: 9, EndLine: 2, EndColumn: 10}}, Output: []string{"function f(a: boolean, xs: number[]) {\n  if (a) { while (true) { for (const y of xs) { if (y) break; } } }\n  const x = 1;\n  return x;\n}\n"}},
	})
}
