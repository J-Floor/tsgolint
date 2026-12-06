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
// Go translation of SonarJS rules/S2234/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - SonarJS runs the first block with DefaultParserRuleTester (espree, no type
//     information), which exercises the rule's non-TS branch. tsgolint always has
//     types, so that block runs here on a JavaScript file (repro.js with
//     tsconfig.checkJs.json) through the type-checked branch. One case that SonarJS
//     lists as valid is therefore an invalid case here, with 2 issues (see below).
//     The other expectations of that block are unchanged under the typed branch.
//   - The shared validLengthNormalizations / invalidLengthNormalizations cases run
//     in both blocks, as in unit.test.ts (JavaScript file, then TypeScript file).
//   - The rule tester checks message ids and primary positions only. Expected
//     messages and secondary locations (sonarRuntime JSON) are kept as comments and
//     are recorded in the snapshot. Secondary columns in those comments are 0-based.

package arguments_order

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Swapping the arguments is deliberate when the enclosing condition compares the two of them:
// the condition is what selects the ordering. These all read as `if (a.length < b.length)` once
// the length snapshots are resolved back to the arguments they were taken from.
func validLengthNormalizations() []rule_tester.ValidTestCase {
	return []rule_tester.ValidTestCase{
		// JS-2537 reproducer: the recursive call puts the longer input first.
		{Code: `
      function normalizeByLength(a, b) {
        const m = a.length;
        const n = b.length;
        if (m < n) {
          return normalizeByLength(b, a);
        }
        return [a, b];
      }`},
		// Both snapshots in a single declaration, declared in the opposite order.
		{Code: `
      function f(a, b) {
        const n = b.length,
          m = a.length;
        if (n > m) return f(b, a);
        return [a, b];
      }`},
		// Descriptive parameter names and a block-bodied guard.
		{Code: `
      function f(first, second) {
        const m = first.length;
        const n = second.length;
        if (m > n) {
          return f(second, first);
        }
        return [first, second];
      }`},
		// Nested declaration, with trivia inside the member access.
		{Code: `
      function outer() {
        function f(a, b) {
          const m = a /* input */.length;
          const n = b.length;
          if (m < n) {
            return f(b, a);
          }
          return [a, b];
        }
        return f;
      }`},
		// The edit-distance idiom: a short-circuit runs before the lengths are taken.
		{Code: `
      function editDistance(a, b) {
        if (a === b) return 0;
        const m = a.length;
        const n = b.length;
        if (m < n) return editDistance(b, a);
        return m;
      }`},
		// Unrelated statements between the snapshots and the guard.
		{Code: `
      function f(a, b) {
        const m = a.length;
        const n = b.length;
        if (m === 0) return n;
        if (m < n) return f(b, a);
        return [a, b];
      }`},
		// Named function expression.
		{Code: `
      const f = function f(a, b) {
        const m = a.length;
        const n = b.length;
        if (m < n) return f(b, a);
        return [a, b];
      };`},
		// Arrow function.
		{Code: `
      const f = (a, b) => {
        const m = a.length;
        const n = b.length;
        if (m < n) return f(b, a);
        return [a, b];
      };`},
		// Async function.
		{Code: `
      async function f(a, b) {
        const m = a.length;
        const n = b.length;
        if (m < n) return f(b, a);
        return [a, b];
      }`},
		// Non-strict comparison.
		{Code: `
      function f(a, b) {
        const m = a.length;
        const n = b.length;
        if (m <= n) return f(b, a);
        return [a, b];
      }`},
		// Negated comparison.
		{Code: `
      function f(a, b) {
        const m = a.length;
        const n = b.length;
        if (!(m >= n)) return f(b, a);
        return [a, b];
      }`},
		// Computed member access.
		{Code: `
      function f(a, b) {
        const m = a['length'];
        const n = b['length'];
        if (m < n) return f(b, a);
        return [a, b];
      }`},
		// Any member carries the same intent, not just `length`.
		{Code: `
      function f(a, b) {
        const m = a.byteLength;
        const n = b.byteLength;
        if (m < n) return f(b, a);
        return [a, b];
      }`},
		// A nested call can use the same outer variables without shadowing them.
		{Code: `
      function target(a, b) {}
      function outer(a, b) {
        const m = a.length, n = b.length;
        function inner() {
          if (m < n) target(b, a);
        }
      }`},
		// The compared identifiers are themselves the swapped arguments, and each is a const snapshot of a member access. The snapshot bases must not displace the arguments.
		{Code: `
      function cmp(x, y) {}
      function f(p, q) {
        const x = p.x;
        const y = q.y;
        if (x < y) cmp(y, x);
      }`},
		// Same shape with descriptive names and a single declaration.
		{Code: `
      function area(width, height) {}
      function f(rect) {
        const width = rect.width,
          height = rect.height;
        if (width < height) area(height, width);
      }`},
		// Implicit globals resolve to no variable, so the comparison falls back to their names.
		{Code: `
      function f(p1, p2) {}
      if (p1 < p2) {
        f(p2, p1);
      }`},
		// The guarded call need not be the recursive one.
		{Code: `
      function pair(a, b) {
        return [a, b];
      }
      function f(a, b) {
        const m = a.length;
        const n = b.length;
        if (m < n) return pair(b, a);
        return pair(a, b);
      }`},
	}
}

// Shapes that keep being reported: the condition does not actually compare the swapped pair.
// The rule tester checks message ids and primary positions only; the expected message and
// secondary location of each case are kept as comments and recorded in the snapshot.
func invalidLengthNormalizations() []rule_tester.InvalidTestCase {
	return []rule_tester.InvalidTestCase{
		// Only const snapshots are resolved, even when let variables have a single write.
		{
			Code: `
      function f(a, b) {
        let m = a.length;
        let n = b.length;
        if (m < n) return f(b, a);
        return [a, b];
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Hoisted var declarations are initialized after the guard.
		{
			Code: `
      function target(a, b) {}
      function f(a, b) {
        if (m < n) target(b, a);
        var m = a.length;
        var n = b.length;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// The snapshots refer to outer parameters, not the shadowing call arguments.
		{
			Code: `
      function target(a, b) {}
      function outer(a, b) {
        const m = a.length, n = b.length;
        function inner(a, b) {
          if (m < n) target(b, a);
        }
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Destructuring does not create a direct snapshot of the member access.
		{
			Code: `
      function f(a, b) {
        const { m } = a.length;
        const { n } = b.length;
        if (m < n) return f(b, a);
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Both snapshots must refer to different arguments in the swapped pair.
		{
			Code: `
      function f(a, b) {
        const m = a.length;
        const n = a.byteLength;
        if (m < n) return f(b, a);
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// The guard compares one argument against an unrelated value.
		{
			Code: `
  const other = 'x';
  function f(a, b) {
    const m = a.length;
    const n = other.length;
    if (m < n) return f(b, a);
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 3, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 6, Column: 25, EndLine: 6, EndColumn: 29},
			},
		},
		// A snapshot written more than once is not a snapshot of the argument.
		{
			Code: `
  function f(a, b) {
    const m = a.length;
    const n = b.length;
    m = 0;
    if (m < n) return f(b, a);
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 6, Column: 25, EndLine: 6, EndColumn: 29},
			},
		},
		// The guard reads a shadowing declaration, not the snapshot.
		{
			Code: `
  function f(a, b) {
    const m = a.length;
    const n = b.length;
    {
      const m = 0;
      if (m < n) return f(b, a);
    }
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 7, Column: 27, EndLine: 7, EndColumn: 31},
			},
		},
		// Only one level of aliasing is followed.
		{
			Code: `
  function f(a, b) {
    const m = a.length;
    const n = b.length;
    const x = m;
    if (x < n) return f(b, a);
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 6, Column: 25, EndLine: 6, EndColumn: 29},
			},
		},
		// The snapshot is not a member access on an argument.
		{
			Code: `
  function f(a, b) {
    const m = null;
    const n = b.length;
    if (m < n) return f(b, a);
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 5, Column: 25, EndLine: 5, EndColumn: 29},
			},
		},
		// Optional member accesses are not resolved.
		{
			Code: `
  function f(a, b) {
    const m = a?.length;
    const n = b?.length;
    if (m < n) return f(b, a);
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 5, Column: 25, EndLine: 5, EndColumn: 29},
			},
		},
		// The condition does not compare the swapped pair.
		{
			Code: `
  function f(a, b) {
    const m = a.length;
    const n = b.length;
    if (m) return f(b, a);
    return [a, b];
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 5, Column: 21, EndLine: 5, EndColumn: 25},
			},
		},
		// No condition guards the swap.
		{
			Code: `
  function f(a, b) {
    const m = a.length;
    const n = b.length;
    return f(b, a);
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 5, Column: 14, EndLine: 5, EndColumn: 18},
			},
		},
		// A guarded swap does not suppress a separate unguarded swap.
		{
			Code: `
  function f(a, b) {
    const m = a.length;
    const n = b.length;
    if (m < n) return f(b, a);
    return f(b, a);
  }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'b' and 'a' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 13-17 (0-based)
				{MessageId: "argumentsOrder", Line: 6, Column: 14, EndLine: 6, EndColumn: 18},
			},
		},
	}
}

// jsValid / jsInvalid turn cases into the JavaScript form of SonarJS's DefaultParserRuleTester
// ({ sourceType: 'script' }), still type-checked (see DIVERGENCES).
func jsValid(cases []rule_tester.ValidTestCase) []rule_tester.ValidTestCase {
	for i := range cases {
		cases[i].FileName = jsFileName
		cases[i].TSConfig = jsTSConfig
	}
	return cases
}

func jsInvalid(cases []rule_tester.InvalidTestCase) []rule_tester.InvalidTestCase {
	for i := range cases {
		cases[i].FileName = jsFileName
		cases[i].TSConfig = jsTSConfig
	}
	return cases
}

const (
	jsFileName = "repro.js"
	jsTSConfig = "./tsconfig.checkJs.json"
)

// Port of the DefaultParserRuleTester block of unit.test.ts.
func TestArgumentsOrderJavaScript(t *testing.T) {
	t.Parallel()
	valid := append(validLengthNormalizations(), []rule_tester.ValidTestCase{
		{Code: `
      function f(p1, p2) {}
      if (p1 < p2) {
        f(p2, p1);
      }
      if (p1.value() < p2.value()) {
        f(p2, p1);
      }
      if (p1.doesSomething(p2)) {
        f(p2, p1);
      }
      `},
		// False positive: MD5 round functions use cyclic parameter rotation, not argument swaps
		{Code: `
        function ff(a, b, c, d, x, s, t) { return b; }
        function gg(a, b, c, d, x, s, t) { return b; }
        function hh(a, b, c, d, x, s, t) { return b; }
        function ii(a, b, c, d, x, s, t) { return b; }
        var a = 0, b = 0, c = 0, d = 0;
        ff(c, d, a, b, 0, 17, 1);
        gg(c, d, a, b, 0, 14, 1);
        hh(c, d, a, b, 0, 16, 1);
        ii(c, d, a, b, 0, 15, 1);
        ff(d, a, b, c, 0, 12, 1);
        ff(b, c, d, a, 0, 22, 1);
        `},
		// False positive: md5-prefixed round functions follow the same cyclic rotation pattern
		{Code: `
        function md5ff(a, b, c, d, x, s, ac) { return a; }
        function md5gg(a, b, c, d, x, s, ac) { return a; }
        function md5hh(a, b, c, d, x, s, ac) { return a; }
        function md5ii(a, b, c, d, x, s, ac) { return a; }
        var a = 0, b = 0, c = 0, d = 0;
        md5ff(c, d, a, b, 0, 17, 1);
        md5gg(d, a, b, c, 0, 9, 1);
        md5hh(b, c, d, a, 0, 4, 1);
        md5ii(c, d, a, b, 0, 15, 1);
        `},
		// False positive: md4-prefixed round functions follow the same cyclic rotation pattern
		{Code: `
        function md4ff(a, b, c, d, x, s, ac) { return a; }
        function md4gg(a, b, c, d, x, s, ac) { return a; }
        var a = 0, b = 0, c = 0, d = 0;
        md4ff(c, d, a, b, 0, 17, 1);
        md4gg(d, a, b, c, 0, 9, 1);
        `},
		// False positive: comparator reversal in arrow function expression body
		{Code: `
        function compare(a, b) { return a - b; }
        const rcompare = (a, b) => compare(b, a);
        `},
		// False positive: comparator reversal in function expression with sole return
		{Code: `
        function compareByName(a, b) { return a.localeCompare(b); }
        ['banana', 'apple'].sort(function(a, b) { return compareByName(b, a); });
        `},
		// False positive: comparator reversal inline in sort callback
		{Code: `
        function sorter(a, b) { return a < b ? -1 : 1; }
        function getSortedDesc(items) { return items.sort((a, b) => sorter(b, a)); }
        `},
		// False positive: parameter swap inside 'rtl' object property is intentional RTL direction handling
		{Code: `
        function doSetRange(win, start, soffset, finish, foffset) {}
        var win = window;
        var setRangeFromRelative = {
          ltr: function (start, soffset, finish, foffset) {
            doSetRange(win, start, soffset, finish, foffset);
          },
          rtl: function (start, soffset, finish, foffset) {
            doSetRange(win, finish, foffset, start, soffset);
          },
        };
        `},
		// False positive: string literal key 'rtl' is handled the same as identifier key 'rtl'
		{Code: `
        function doLayout(left, right) {}
        var left = 0, right = 100;
        var layoutHandlers = {
          'ltr': function () { doLayout(left, right); },
          'rtl': function () { doLayout(right, left); },
        };
        `},
		// False positive: parameter swap inside 'rtl' property represents intentional reversed range
		{Code: `
        function relativeToNative(win, startSitu, finishSitu) {}
        var win = null, startSitu = null, finishSitu = null;
        var rangeHandlers = {
          ltr: function () {
            return relativeToNative(win, startSitu, finishSitu);
          },
          rtl: function () {
            return relativeToNative(win, finishSitu, startSitu);
          },
        };
        `},
		// False positive: parameter swap inside 'reverse' property is intentional reverse-direction movement
		{Code: `
        function moveItems(from, to) {}
        var from = 0, to = 10;
        var directionHandlers = {
          forward: function () {
            moveItems(from, to);
          },
          reverse: function () {
            moveItems(to, from);
          },
        };
        `},
		// False positive: parameter swap inside 'flip' property is intentional direction reversal
		{Code: `
        function render(x, y) {}
        var x = 0, y = 0;
        var handlers = {
          normal: function () { render(x, y); },
          flip: function () { render(y, x); },
        };
        `},
		// False positive: swap in alternate branch paired with normal-order call in consequent (phaser canonical-ordering pattern)
		{Code: `
        function getTrigger(index1, index2) { return { from: index1, to: index2 }; }
        function getSortedTrigger(index1, index2) {
          const event = index1 < index2
            ? getTrigger(index1, index2)
            : getTrigger(index2, index1);
          return event;
        }
        `},
		// False positive: swap in consequent branch paired with normal-order call in alternate (d3-array inline-comparison style)
		{Code: `
        function tickIncrement(start, stop, count) { return Math.ceil((stop - start) / count); }
        function computeTick(start, stop, count) {
          const inc = stop < start
            ? tickIncrement(stop, start, count)
            : tickIncrement(start, stop, count);
          return inc;
        }
        `},
	}...)
	invalid := append(invalidLengthNormalizations(), []rule_tester.InvalidTestCase{
		// SonarJS lists this case as valid: its DefaultParserRuleTester has no type
		// information, so `f2` (declared twice) and the method `a1.method1` cannot be
		// resolved ("FN - since we cannot resolve type in pure JS analysis"). Under
		// tsgolint the checker resolves both signatures, as SonarJS itself does when it
		// analyses JS with a TS program, so both swaps are reported.
		{
			Code: `
        function f1(p1, p2, p3) {}
        function f2(p1, p2, p3) {}
        function f2() {}
        
        function withInitializer(p1="", p2="") {}
        function arrayBindingPattern([], p2) {}
        
        class A {
          method1(p1, p2) {}
        }
        
        function main() {
          f1(p1, p2, p3);
          f1(p1, p2, xxx);
          f1(p1, "p2", "x");
          unknown(p1, p3, p2);
          f2(p1, p3, p2);
          (function(p1, p2) {})(p1, p2);
          var a1 = new A();
          a1.method1(p1, p2);
          a1.method1(p2, p1); // FN - since we cannot resolve type in pure JS analysis
          withInitializer(p1, p2);
          arrayBindingPattern(p2, p1);
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// Go-only expectation (type-checked path): Arguments 'p3' and 'p2'
				{MessageId: "argumentsOrder", Line: 18, EndLine: 18},
				// Go-only expectation (type-checked path): Arguments 'p2' and 'p1'; no secondary (method)
				{MessageId: "argumentsOrder", Line: 22, EndLine: 22},
			},
		},
		{
			Code: `
        function f1(p1, p2, p3) {}
        f1(p2, p1, p3);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'p2' and 'p1' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 20-30 (0-based)
				{MessageId: "argumentsOrder", Line: 3, Column: 12, EndLine: 3, EndColumn: 22},
			},
		},
		{
			Code: `
        (function(p1, p2) {})(p2, p1);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'p2' and 'p1' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 18-24 (0-based)
				{MessageId: "argumentsOrder", Line: 2, Column: 31, EndLine: 2, EndColumn: 37},
			},
		},
		{
			Code: `
        function withInitializer(p1="", p2="") {}
        withInitializer(p2, p1);`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'p2' and 'p1' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 33-45 (0-based)
				{MessageId: "argumentsOrder", Line: 3, EndLine: 3},
			},
		},
		{
			Code: `
      function f(p1, p2) {}
      if (p1 = p2) {
        f(p2, p1);
      }
      if (p1 << p2) {
        f(p2, p1);
      }
      if ([].doesSomething(p2)) {
        f(p2, p1);
      }
      if (p1.doesSomething(p2, p3)) {
        f(p2, p1);
      }
      if (doesSomething(p1, p2)) {
        f(p2, p1);
      }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
				{MessageId: "argumentsOrder"},
				{MessageId: "argumentsOrder"},
				{MessageId: "argumentsOrder"},
				{MessageId: "argumentsOrder"},
			},
		},
		// Non-crypto functions with the same rotation pattern are still flagged
		{
			Code: `
        function other(a, b, c, d, x, s, t) {}
        var a = 1, b = 2, c = 3, d = 4;
        other(c, d, a, b, 0, 0, 0);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Outer wrapper has 3 params — not a 2-param comparator, exception does not apply
		{
			Code: `
        function compare(a, b) { return a - b; }
        const fn = (a, b, c) => compare(b, a);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Block body with extra statement — not sole return, exception does not apply
		{
			Code: `
        function compare(a, b) { return a - b; }
        const fn = (a, b) => { console.log(a, b); return compare(b, a); };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// 'forwardRef' contains 'forward' but word-boundary matching prevents suppression
		{
			Code: `
        function process(a, b) {}
        var a = 1, b = 2;
        var obj = {
          forwardRef: function () { process(b, a); },
        };`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Meaningful parameter names — not single-character placeholders, exception does not apply
		{
			Code: `
        function formatDate(year, month) { return year + '-' + month; }
        const wrongWrapper = (year, month) => formatDate(month, year);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Ternary where the condition is an unrelated boolean — condition must compare the swapped pair
		{
			Code: `
        function formatDate(year, month) {}
        var year = 2024, month = 6, legacy = true;
        const d = legacy ? formatDate(month, year) : formatDate(year, month);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Ternary where the condition is a boolean variable derived from a comparison, not a direct comparison
		{
			Code: `
        function tickIncrement(start, stop, count) { return Math.ceil((stop - start) / count); }
        function computeTick(start, stop, count) {
          const reverse = stop < start;
          const inc = reverse
            ? tickIncrement(stop, start, count)
            : tickIncrement(start, stop, count);
          return inc;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Ternary where the other branch is not a CallExpression — ternary suppression does not apply
		{
			Code: `
        function f(start, stop) {}
        var start = 0, stop = 10, x = null;
        const r = x ? f(stop, start) : null;`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Ternary where the other branch calls a different function — ternary suppression does not apply
		{
			Code: `
        function f(start, stop) {}
        function g(start, stop) {}
        var start = 0, stop = 10, x = null;
        const r = x ? f(stop, start) : g(start, stop);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
			},
		},
		// Ternary where both branches swap arguments — no normal-order branch, ternary suppression does not apply
		{
			Code: `
        function f(start, stop) {}
        var start = 0, stop = 10, x = null;
        const r = x ? f(stop, start) : f(stop, start);`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder"},
				{MessageId: "argumentsOrder"},
			},
		},
	}...)
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ArgumentsOrderRule, jsValid(valid), jsInvalid(invalid))
}

// Port of the RuleTester (TypeScript, type-checked) block of unit.test.ts.
func TestArgumentsOrderTypeScript(t *testing.T) {
	t.Parallel()
	valid := append(validLengthNormalizations(), []rule_tester.ValidTestCase{
		// JS-2537 reproducer, type-annotated.
		{Code: `
        function normalizeByLength(a: string, b: string): string[] {
          const m = a.length;
          const n = b.length;
          if (m < n) {
            return normalizeByLength(b, a);
          }
          return [a, b];
        }`},
		// False positive: MemberExpression callee (obj.ff) extracts the property name for the crypto check
		{Code: `
        class MD5 {
          ff(a: number, b: number, c: number, d: number, x: number, s: number, ac: number) { return a; }
        }
        const md5 = new MD5();
        const a = 0, b = 0, c = 0, d = 0;
        md5.ff(c, d, a, b, 0, 17, 1);
        `},
		{Code: `
        const a = 1, b = 2, c = 3, d = 4, x = "", y = 5;
        
        export function sameType(a: number, b: number, c = 3) {}
        sameType(a, b, c);
        
        sameType(a, b, d);
        
        sameType(d, d, d);
        sameType(a, a, a);
        sameType(42, a, c);
        sameType(a, d, b);
        
        function differentTypes(x: string, y: number, z = 42) {}
        
        function okForDifferentTypes(x: number, y: string) {
          differentTypes(y, x);
        }
        
        unknown(a, b);
        
        class A {
            constructor(x: string, y: number, z = 42) {};
            sameType(a: number, b: number, c = 3) {};
            differentTypes(x: string, y: number, z = 42) {}
        }
        
        class B extends A {
            constructor(x: string, y: number, z = 42) {
                super(x, y, z);
            };
            
            constructor(x: string, y: number, z = 42) {
                super("y", x, z);
            };
        }
        
        new A(a, b, c);
        new A(y, x);
        new A().sameType(a, b, c);
        new A().sameType(a, b, d);
        new A().sameType(d, d, d);
        new A().sameType(a, a, a);
        new A().sameType(42, a, c);
        new A().sameType(a, d, b);
        new A().differentTypes(y, x);`},
		// False positive: comparator reversal in TypeScript
		{Code: `
        function compare(a: number, b: number): number { return a - b; }
        const rcompare = (a: number, b: number) => compare(b, a);
        `},
	}...)
	invalid := append(invalidLengthNormalizations(), []rule_tester.InvalidTestCase{
		{
			Code: `
        function differentTypes(x: string, y: number, z = 42) {}
        function nokForSameType(z: number, y: number) {
          differentTypes("hello", z, y); // Noncompliant
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'z' and 'y' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 2, columns 32-60 (0-based)
				{MessageId: "argumentsOrder", Line: 4, Column: 26, EndLine: 4, EndColumn: 39},
			},
		},
		{
			Code: `
        interface A {
          prop1: number
        }
        function objectType(a1: A, a2: A) {
          ((a1: A, a2: A) => {})
                                (a2, a1); // Noncompliant
        }`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Arguments 'a2' and 'a1' have the same names but not the same order as the function parameters.", secondary "Formal parameters" at line 6, columns 12-24 (0-based)
				{MessageId: "argumentsOrder", Line: 7, Column: 34, EndLine: 7, EndColumn: 40},
			},
		},
		{
			Code: `
        const from = 1, length = 2;
        const standardMethod = "str".substr(length, from); // Noncompliant
        `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder", Line: 3, EndLine: 3},
			},
		},
		{
			Code: `
        export function sameType(a: Number, b: number, c = 3) {}
        const a = 1, c = 3, d = 4;
        const b: Number = 2;
        
        sameType(b, a, d); // Noncompliant
        sameType(b, a, c); // Noncompliant
        sameType(c, 2, a); // Noncompliant
        sameType(b, a); // Noncompliant
        sameType(42, c, b); // Noncompliant
        `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder", Line: 6, EndLine: 6},
				{MessageId: "argumentsOrder", Line: 7, EndLine: 7},
				{MessageId: "argumentsOrder", Line: 8, EndLine: 8},
				{MessageId: "argumentsOrder", Line: 9, EndLine: 9},
				{MessageId: "argumentsOrder", Line: 10, EndLine: 10},
			},
		},
		{
			Code: `
      /**
       * @param a number
       * @param b string
       */
      function withJsDoc(a, b){}
      withJsDoc(b, a); // Noncompliant
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder", Line: 7, EndLine: 7},
			},
		},
		{
			Code: `
        class A {
            constructor(x: string, y: number, z = 42) {};
            sameType(a: number, b: number, c = 3) {};
            differentTypes(x: string, y: number, z = 42) {}
        }
        
          class B extends A {
              constructor(x: string, y: number, z = 42) {
                  super(x, z, y); // Noncompliant
              };
          }
        
        new A(a, z, y); // Noncompliant
        new B("", z, y); // Noncompliant
        new A().sameType(b, a, d); // Noncompliant
        new A().sameType(b, a, c); // Noncompliant
        new A().sameType(c, 2, a); // Noncompliant
        new A().sameType(b, a); // Noncompliant
        new A().sameType(42, c, b) // Noncompliant
        new A().differentTypes("hello", z, y); // Noncompliant
        `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "argumentsOrder", Line: 10, EndLine: 10},
				{MessageId: "argumentsOrder", Line: 14, EndLine: 14},
				{MessageId: "argumentsOrder", Line: 15, EndLine: 15},
				{MessageId: "argumentsOrder", Line: 16, EndLine: 16},
				{MessageId: "argumentsOrder", Line: 17, EndLine: 17},
				{MessageId: "argumentsOrder", Line: 18, EndLine: 18},
				{MessageId: "argumentsOrder", Line: 19, EndLine: 19},
				{MessageId: "argumentsOrder", Line: 20, EndLine: 20},
				{MessageId: "argumentsOrder", Line: 21, EndLine: 21},
			},
		},
	}...)
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ArgumentsOrderRule, valid, invalid)
}
