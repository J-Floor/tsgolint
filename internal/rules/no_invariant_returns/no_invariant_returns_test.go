// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/S3516/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS tests run without type information (NoTypeCheckingRuleTester); the
//     Go tests run with the typed RuleTester. The rule does not use types.
//   - The TS invalid cases pass `settings: { sonarRuntime: true }` and compare the
//     JSON-encoded message with its secondaryLocations and cost. The Go rule
//     reports the plain message (message id "message") and the secondary locations
//     as labeled ranges, which the rule tester writes to the snapshot; they are
//     kept as comments in the SonarJS encoding (line:column-endLine:endColumn,
//     1-based lines, 0-based columns). The primary locations (line, endLine,
//     column, endColumn, 1-based columns) are asserted. `errors: N` becomes N
//     entries.
//   - Go-only cases (marked "Go-only") pin the places where the flow walker,
//     the thrown-path emulation, the literal-value model or the
//     cycle guard differ from, or go beyond, the TS tests; see the DIVERGENCES of
//     the rule file. A case that the TS rule would judge differently says so.
//   - The explanatory comments of the cases are carried over where the TS has them.

package no_invariant_returns

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoInvariantReturnsRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoInvariantReturnsRule, []rule_tester.ValidTestCase{
		{
			Code: `
        function identifiers1(a: number) {
          const c = "foo";
          if (a == 1) {
              return c;
          }
          c += "aa";
          return c;
        }
        
        function identifiers2(a: number) {
          const c = "foo";
          if (a == 1) {
              return c;
          }
          if (a > 5) {
              c += "aa";
          }
          return c;
        }
        
        function identifiers3(a: number) {
          let c;
          if (a == 1) {
              return c;
          }
          c = 1;
          return c;
        }
        
        function identifiers4(a: number) {
          const c = {};
          if (a == 1) {
              return c;
          }
          c.prop1 = "newValue";
          return c;
        }
        
        function identifiers5(a: number) {
          const c = {};
          if (a == 1) {
              return c;
          }
          c.prop1.prop2 = "newValue";
          return c;
        }
        
        function identifiers6(a: number) {
          const c = {};
          if (a == 1) {
              return c;
          }
          c[1] = "newValue";
          return c;
        }
        
        function identifiers7(a: number) {
          const c = {};
          if (a == 1) {
              return c;
          }
          c['abcde'] = "newValue";
          return c;
        }
        
        function identifiers8(a: number) {
          const c = {};
          if (a == 1) {
              return c;
          }
          c['abcde'].prop1[2].prop2 = "newValue";
          return c;
        }
        
        function identifiers9(a: number) {
          const c = {};
          if (a == 1) {
              return c;
          }
          c.doSomething(); // Ok - we don't know whether state of c was updated or not 
          return c;
        }
        
        function identifiers10(a: number) {
          const c = {};
          if (a == 1) {
            return c;
          }
          doSomething(c); // Ok - we don't know whether state of c was updated or not
          return c;
        }`,
		},
		{
			Code: `
        function oneReturnValue() {
            return 1;
        }
        
        function withImplicitReturn(p: boolean) {
            if (p) {
                return 2;
            } else if (!p) {
                return 2;
            }
        }
        
        function differentValues(p: boolean) {
            if (p) {
                return 10;
            } else {
                return 11;
            }
        }
        
        function withUnaryExpression(p: boolean) {
            if (p) {
                return !1;
            } else {
                return 1;
            }
        }
        
        function allImplicitReturns(p: boolean) {
            if (p) {
                foo();
            } else {
                return;
            }
        
            function foo() { }
        }
        
        function explicitUndefinedDeclaration(p: boolean): number | undefined {
            if (p) {
                return 1;
            }
        }
        
        function empty() {
        
        }
        
        function explicitUndefinedDeclaration1(p: boolean): undefined {
            if (p) {
                return void 0;
            }
        }
        
        function explicitVoidDeclaration1(p: boolean): void | number {
            if (p) {
                return 0;
            }
        }
        
        function explicitVoidDeclaration(p: boolean): void {
            if (p) {
                return void 0;
            }
        
        }
        
        function withThrowAndExplicitReturn(cond: boolean, cond2: boolean) {
            if (cond) {
                throw 42;
            }
            if (cond2) {
                return 42;
            }
            return 42;
        }
        
        function withThrowAndImplicitReturn(cond: boolean) {
            if (cond) {
                throw "";
            }
            console.log("bar");
        }
        
        var arrowWithExpressionBody = p => p ? 1 : 1;

        function sameSymbolicValueSameConstraint(p) { // FN - not using SE
          var num = foo() - bar();
          var num2 = num;
          if (p) {
            return num;
          } else {
            return num2;
          }
        }`,
		},
		{
			// chaining pattern: while-loop mutates obj in-place, invariant return enables chaining
			Code: `
function deepFreezeExample<T>(obj: T): T {
  if (!obj || typeof obj !== 'object') {
    return obj;
  }
  const stack: any[] = [obj];
  while (stack.length > 0) {
    const current = stack.shift();
    Object.freeze(current);
    for (const key of Object.keys(current)) {
      const val = current[key];
      if (val && typeof val === 'object' && !Object.isFrozen(val)) {
        stack.push(val);
      }
    }
  }
  return obj;
}`,
		},
		{
			// chaining pattern: if/else mutates linked-list pointers, invariant return enables chaining
			Code: `
interface MoveRecord<V> {
  value: V;
  previousIndex: number;
  _nextMoved: MoveRecord<V> | null;
}
function addToMovesExample<V>(
  record: MoveRecord<V>,
  movesTail: MoveRecord<V> | null,
  toIndex: number,
): MoveRecord<V> {
  if (record.previousIndex === toIndex) {
    return record;
  }
  if (movesTail === null) {
    movesTail = record;
  } else {
    movesTail._nextMoved = record;
  }
  return record;
}`,
		},
		{
			// signaling pattern: conditional callback invocation, invariant return of non-literal
			Code: `
interface SelectionState { empty: boolean; from: number; }
interface PluginState {
  decorations: string[];
  selection: SelectionState;
  getAnnotationsAt(pos: number): string[] | null;
}
function getDecorationsExample(
  state: PluginState,
  onUpdate: (annotations: string[]) => void,
): string[] {
  const decorations = state.decorations ?? [];
  if (!state.selection.empty) {
    return decorations;
  }
  const annotations = state.getAnnotationsAt(state.selection.from);
  if (annotations) {
    onUpdate(annotations);
  }
  return decorations;
}`,
		},
		{
			// middleware pattern: async function returns non-literal for chaining while a nested
			// conditional performs side effects (e.g. signout, alert) without returning.
			// Two returns of the same non-literal value but with an inner side-effect-only branch.
			Code: `
async function middlewareExample(req, next) {
  const res = await next(req)
  if (res.errors && res.errors.length) {
    if (alreadyHandled(req)) {
      return res
    }
    const result = await fetch('/api/check')
    if (result.status === 401) {
      performSignOut()
    }
  }
  return res
}`,
		},
		{
			// status function: early-exit branch logs before returning, no pure-return branches
			Code: `
function synchronizeData(networkAvailable: boolean, lastSyncId: string): boolean {
  if (!networkAvailable) {
    logWarning('Network unavailable, skipping synchronization for: ' + lastSyncId);
    return true;
  }
  performSync(lastSyncId);
  recordSyncTime(lastSyncId);
  return true;
}
function logWarning(_msg: string): void {}
function performSync(_id: string): void {}
function recordSyncTime(_id: string): void {}`,
		},
		{
			// event handler: every return-containing branch performs an action before returning
			Code: `
function handleKeyboardShortcut(key: string, isCtrl: boolean): boolean {
  if (key === 'Escape') {
    closeActiveDialog();
    return false;
  }
  if (key === 'Enter' && isCtrl) {
    submitActiveForm();
    return false;
  }
  return false;
}
function closeActiveDialog(): void {}
function submitActiveForm(): void {}`,
		},
		{
			// guard pattern: each guard branch logs before returning, no pure-return branches
			Code: `
function processRequest(requestId: string, payload: Record<string, unknown> | null): boolean {
  if (!requestId) {
    logError('processRequest: missing requestId, request dropped.');
    return true;
  }
  if (!payload) {
    logError('processRequest: missing payload for request ' + requestId + ', request dropped.');
    return true;
  }
  storeRequestData(requestId, payload);
  return true;
}
function logError(_msg: string): void {}
function storeRequestData(_id: string, _data: Record<string, unknown>): void {}`,
		},
		// Go-only: first throwable node of a try/finally without catch: the call may throw out
		// of the function, so there is a thrown segment (TS: thrownSegments.length > 0).
		{
			Code: `
function f(a) {
  try {
    if (a) { return 1; }
    foo();
    return 1;
  } finally {
    cleanup();
  }
}`,
		},
		// Go-only: a throw in a catch block (no finally) leaves the function.
		{
			Code: `
function f(a) {
  try { foo(); } catch (e) { throw e; }
  if (a) { return 1; }
  return 1;
}`,
		},
		// Go-only: a throw in a catch block with a finally leaves the function through the finally.
		{
			Code: `
function f(a) {
  try { foo(); } catch (e) { throw e; } finally { cleanup(); }
  if (a) { return 1; }
  return 1;
}`,
		},
		// Go-only: a regular expression literal is a new RegExp object each time.
		{
			Code: `
function f(a) {
  if (a) { return /x/; }
  return /x/;
}`,
		},
		// Go-only: NaN !== NaN.
		{
			Code: `
function f(a) {
  if (a) { return +"x"; }
  return +"x";
}`,
		},
		// Go-only: bigint and number are different values.
		{
			Code: `
function f(a) {
  if (a) { return 1n; }
  return 1;
}`,
		},
		// Go-only: a plain call statement in a branch is a side effect (suppresses the issue).
		{
			Code: `
function f(a, g) {
  const c = h();
  if (a) { return c; }
  if (g) { g(); }
  return c;
}`,
		},
		// Go-only (ESLint 9.39.0 result): `if (true)` is not folded by ESLint (the end stays reachable).
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  if (true) { return 1; }
}`,
		},
		// Go-only (ESLint 9.39.0 result): `if (false) {} else {...}`: not folded.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  if (false) { } else { return 1; }
}`,
		},
		// Go-only (ESLint 9.39.0 result): `if (true) {...} else {...}`: not folded, the else end is reachable.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  if (true) { return 1; } else { foo(); }
}`,
		},
		// Go-only (ESLint 9.39.0 result): not folded: foo() is reachable, so the try can throw out of the function.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  try { if (true) { return 1; } foo(); } finally { }
  return 1;
}`,
		},
		// Go-only (ESLint 9.39.0 result): an IIFE in dead code has a code path of its own whose end is reachable.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  return 0;
  (function () { if (a) { return 1; } else if (b) { return 1; } })();
}`,
		},
		// Go-only (ESLint 9.39.0 result): a computed method key is evaluated in the enclosing flow: foo() can throw out of the try/finally.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  try { class A { [foo()]() { } } return 1; } finally { }
}`,
		},
		// Go-only (ESLint 9.39.0 result): a `finally` that returns still forwards the thrown paths (ESLint adds them unconditionally).
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  try { foo(); } finally { return 1; }
}`,
		},
	}, []rule_tester.InvalidTestCase{
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   4:21-4:23 "Returned value."
			//   6:17-6:19 "Returned value."
			Code: `
        function numbers(a: number) {
          if (a == 1) {
              return 42;
          }
          return 42;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, EndLine: 2, Column: 18, EndColumn: 25},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   4:21-4:26 "Returned value."
			//   6:21-6:26 "Returned value."
			//   8:19-8:24 "Returned value."
			Code: `
        function strings(a: number) {
            if (a == 1) {
              return "foo";
            } else if (a > 10) {
              return "foo";
            }
            return "foo";
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, EndLine: 2},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   1:40-1:45 "Returned value."
			//   1:56-1:61 "Returned value."
			Code: `var arrowNok = (p) => { if (p) { return "foo"; } return "foo"; };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 1, EndLine: 1},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   5:21-5:22 "Returned value."
			//   7:17-7:18 "Returned value."
			Code: `
        function identifiers(a: number) {
          const c = "foo";
          if (a == 1) {
              return c;
          }
          return c;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, EndLine: 2},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   5:19-5:24 "Returned value."
			//   9:17-9:22 "Returned value."
			Code: `
        function identifiers(count) {
          count -= 1;
          if (count <= 0) {
            return count;
          }
        
          const var2 = doSomethingElse();
          return count;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, EndLine: 2},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   4:21-4:23 "Returned value."
			//   7:17-7:19 "Returned value."
			Code: `
        function numbers(a: number) {
          if (a == 1) {
              return 42;
          }
          var arrowNull = (p) => { if (p) { return null; } return ""; };
          return 42;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, EndLine: 2},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   6:51-6:53 "Returned value."
			//   6:64-6:66 "Returned value."
			Code: `
        function numbers(a: number) {
          if (a == 1) {
              return 42;
          }
          var arrowNull = (p) => { if (p) { return ""; } return ""; };
          return "";
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 6, EndLine: 6},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   6:21-6:22 "Returned value."
			//   8:17-8:18 "Returned value."
			Code: `
        function identifiers(a: number) {
          let c;
          c = 1;
          if (a == 1) {
              return c;
          }
          return c;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   8:21-8:23 "Returned value."
			//   10:17-10:19 "Returned value."
			Code: `
        function withThrowAndExplicitReturn(cond: boolean, cond2: boolean) {
          try {
              throw 42;
          } catch(e) {}
          
          if (cond2) {
              return 42;
          }
          return 42;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			// Secondary locations (line:column-endLine:endColumn, 1-based lines, 0-based columns):
			//   6:23-6:24 "Returned value."
			//   8:19-8:20 "Returned value."
			Code: `
        registerFunction(
          function() {
            const c = "foo";
            if (a == 1) {
                return c;
            }
            return c;
          });`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, EndLine: 3},
			},
		},
		{
			Code: `
        var arrowNull = (p) => { if (p) { return null; } return null; };
        var arrowBoolean = (p) => { if (p) { return true; } return true; };
        var arrowEquivalent1 = (p) => { if (p) { return !true; } return false; };
        var arrowEquivalent2 = (p) => { if (p) { return 2; } return +2; };
        var arrowEquivalent3 = (p) => { if (p) { return 2; } return +(+2); };
        var arrowEquivalent4 = (p) => { if (p) { return !1; } return false; };
        var arrowEquivalent5 = (p) => { if (p) { return "boolean"; } return typeof false; };
        var arrowEquivalent6 = (p) => { if (p) { return ~4; } return -5; };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
				{MessageId: "message"},
			},
		},
		{
			// literal return with side-effect conditional: literal guard prevents exemption
			Code: `
function f(a, g) {
  if (a < 0) { return false; }
  if (a > 10) { g(a); }
  return false;
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			// switch where the case with side effect ALSO has a return: not side-effect-only branch,
			// so the exemption does not apply and the issue is correctly raised
			Code: `
function dispatchInTheMiddleOfReducer(state = [], action) {
  switch (action.type) {
    case 'DISPATCH_IN_MIDDLE':
      sideEffect()
      return state
    default:
      return state
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			// pure-return guard prevents suppression even when another branch has side effect + return
			Code: `
function f(a, g) {
  if (a < 0) { return false; }
  if (a > 10) { g(a); return false; }
  return false;
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// Go-only: `while (true)` and `for (;;)`: ESLint sees the end of the
		// function as unreachable (no implicit return), so the issue is raised as in TS.
		{
			Code: `
function f(a, b) {
  while (true) {
    if (a) { return 1; }
    if (b) { return 1; }
  }
}
function g(a, b) {
  for (;;) {
    if (a) { return 1; }
    if (b) { return 1; }
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 2, Column: 10, EndLine: 2, EndColumn: 11},
				{MessageId: "message", Line: 8, Column: 10, EndLine: 8, EndColumn: 11},
			},
		},
		// Go-only: an exception thrown in a try block with a catch is caught: no thrown segment.
		{
			Code: `
function f(a) {
  try { foo(); throw 1; } catch (e) { }
  if (a) { return 1; }
  return 1;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: the inner try/catch catches its throw, and nothing throwable is left in the
		// outer try block (a catch parameter is not an identifier reference).
		{
			Code: `
function f(a) {
  try { try { throw 1; } catch (e) { } } finally { }
  if (a) { return 1; }
  return 1;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: a throw after a return is unreachable and makes no thrown segment.
		{
			Code: `
function f(a) {
  if (a) { return 1; }
  return 1;
  throw 1;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: a class static block has its own function context: the side-effect-only
		// branch inside it does not suppress the issue of the enclosing function.
		{
			Code: `
function f(a) {
  const c = foo();
  class B { static { if (a) { g(); } } }
  if (a) { return c; }
  return c;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: a call ending an optional chain is a ChainExpression in ESTree, not an
		// `ExpressionStatement > CallExpression`: no side effect is recorded.
		{
			Code: `
function f(a, g) {
  const c = h();
  if (a) { return c; }
  if (g) { g?.(); }
  return c;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: bigint literals compare by value.
		{
			Code: `
function f(a) {
  if (a) { return 1n; }
  return 1n;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: the initialiser cycle b = c, c = b recurses forever in TS (RangeError). Go
		// stops at the cycle: no literal value, both returns read the single-write variable b.
		{
			Code: `
function f(a) {
  var b = c;
  var c = b;
  if (a) { return b; }
  return b;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only: method and arrow function report on their main token.
		{
			Code: `
class A {
  m(a) {
    if (a) { return 1; }
    return 1;
  }
}
var g = (a) => { if (a) { return 1; } return 1; };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message", Line: 3, Column: 3, EndLine: 3, EndColumn: 4},
				{MessageId: "message", Line: 8, Column: 13, EndLine: 8, EndColumn: 15},
			},
		},
		// Go-only (ESLint 9.39.0 result): `while (1)`: a Literal test is constant.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  while (1) { if (b) { return 1; } }
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): `while ((true))`: parentheses are skipped.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  while ((true)) { if (b) { return 1; } }
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): `do {} while (1)`.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  do { if (b) { return 1; } } while (1);
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): `do {} while ((true))`.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  do { if (b) { return 1; } } while ((true));
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): `for (;1;)`.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  for (;1;) { if (b) { return 1; } }
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): `for (;"x";)`.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  for (;"x";) { if (b) { return 1; } }
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): foo() is unreachable after the infinite loop, so the try cannot throw out of the function.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  try { while (1) { } foo(); } finally { }
  return 1;
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
		// Go-only (ESLint 9.39.0 result): a call inside a class field initialiser has its own code path: it does not mark the enclosing try as thrown.
		{
			Code: `
function f(a, b) {
  if (a) { return 1; }
  try { class A { x = foo(); static y = bar(); } return 1; } finally { }
}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "message", Line: 2}},
		},
	})
}
