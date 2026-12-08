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
// Go-only tests (no SonarJS counterpart) of the JS-semantics re-implementation in
// constant_evaluation.go. Each expression below was evaluated with Node.js; the result
// literal in `expect(EXPR).toBe(RESULT)` is the JS value, so the Object.is comparison of
// the resolved constants must hold (reported as "issue"), while `.not.toBe(RESULT)` always
// fails (no report). Expressions that throw in JS (bigint/number mixing, bigint `>>>`,
// unary plus on a bigint, bigint division by zero, negative bigint exponent) must stay
// unresolved.
//
// DIVERGENCES:
//   - Whole file is Go-only; see the DIVERGENCES block of constant_evaluation.go.

package no_trivial_assertions

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
)

func TestNoTrivialAssertionsJSSemantics(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixturesDir(), "tsconfig.json", t, &NoTrivialAssertionsRule, []rule_tester.ValidTestCase{
		{Code: `import { expect } from 'vitest';
expect('a' + 1).not.toBe("a1");`},
		{Code: `import { expect } from 'vitest';
expect(1 + '2').not.toBe("12");`},
		{Code: `import { expect } from 'vitest';
expect(null + 1).not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect(undefined + 1).not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(true + true).not.toBe(2);`},
		{Code: `import { expect } from 'vitest';
expect('5' * '2').not.toBe(10);`},
		{Code: `import { expect } from 'vitest';
expect('5' - 2).not.toBe(3);`},
		{Code: `import { expect } from 'vitest';
expect('x' - 1).not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect('' + null).not.toBe("null");`},
		{Code: `import { expect } from 'vitest';
expect('' + undefined).not.toBe("undefined");`},
		{Code: `import { expect } from 'vitest';
expect(1.5 + '' ).not.toBe("1.5");`},
		{Code: `import { expect } from 'vitest';
expect(0.1 + 0.2).not.toBe(0.30000000000000004);`},
		{Code: `import { expect } from 'vitest';
expect(1e21 + '').not.toBe("1e+21");`},
		{Code: `import { expect } from 'vitest';
expect(-0 + '').not.toBe("0");`},
		{Code: `import { expect } from 'vitest';
expect(1 / 3 + '').not.toBe("0.3333333333333333");`},
		{Code: `import { expect } from 'vitest';
expect(7 % -3).not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect(-7 % 3).not.toBe(-1);`},
		{Code: `import { expect } from 'vitest';
expect(5.5 % 2).not.toBe(1.5);`},
		{Code: `import { expect } from 'vitest';
expect(2 ** -1).not.toBe(0.5);`},
		{Code: `import { expect } from 'vitest';
expect((-8) ** (1/3)).not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(0 ** 0).not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect((-2) ** 2).not.toBe(4);`},
		{Code: `import { expect } from 'vitest';
expect(2 ** 0.5).not.toBe(1.4142135623730951);`},
		{Code: `import { expect } from 'vitest';
expect(1 ** (1/0)).not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(null == undefined).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(null == 0).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(null == false).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(undefined == 0).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect('' == 0).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('0' == false).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('1' == 1).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(' 1 ' == 1).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('0x10' == 16).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('1e3' == 1000).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(true == 1).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(true == '1').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(1n == 1).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(1n == '1').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(1n == true).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(2n == '0x2').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('abc' == 'abc').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(0 == -0).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect((0/0) == (0/0)).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(1n === 1).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(1n === 1n).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('1' != 1).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(null != undefined).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect('b' > 'a').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('a' < 'B').not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect('10' < '9').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(10 < '9').not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect('abc' < 'abd').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('a' <= 'a').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(null >= 0).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(null > 0).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(undefined < 1).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(undefined >= 0).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(1n < 2).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(2 > 1n).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(1n < 1.5).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(1n <= 1).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('1' < 2n).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('x' < 1n).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect((0/0) <= 1).not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(1 < (1/0)).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(1n < (1/0)).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(9007199254740993n > 9007199254740992).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(2n ** 3n).not.toBe(8n);`},
		{Code: `import { expect } from 'vitest';
expect(7n / 2n).not.toBe(3n);`},
		{Code: `import { expect } from 'vitest';
expect(-7n / 2n).not.toBe(-3n);`},
		{Code: `import { expect } from 'vitest';
expect(-7n % 3n).not.toBe(-1n);`},
		{Code: `import { expect } from 'vitest';
expect(1n << 3n).not.toBe(8n);`},
		{Code: `import { expect } from 'vitest';
expect(-8n >> 1n).not.toBe(-4n);`},
		{Code: `import { expect } from 'vitest';
expect(5n & 3n).not.toBe(1n);`},
		{Code: `import { expect } from 'vitest';
expect(-5n & 3n).not.toBe(3n);`},
		{Code: `import { expect } from 'vitest';
expect(5n | 3n).not.toBe(7n);`},
		{Code: `import { expect } from 'vitest';
expect(5n ^ 3n).not.toBe(6n);`},
		{Code: `import { expect } from 'vitest';
expect(1n + 2n).not.toBe(3n);`},
		{Code: `import { expect } from 'vitest';
expect(2n * 3n).not.toBe(6n);`},
		{Code: `import { expect } from 'vitest';
expect(3n - 5n).not.toBe(-2n);`},
		{Code: `import { expect } from 'vitest';
expect(-(1n)).not.toBe(-1n);`},
		{Code: `import { expect } from 'vitest';
expect(typeof 1n).not.toBe("bigint");`},
		{Code: `import { expect } from 'vitest';
expect(typeof null).not.toBe("object");`},
		{Code: `import { expect } from 'vitest';
expect(typeof 'a').not.toBe("string");`},
		{Code: `import { expect } from 'vitest';
expect(typeof void 0).not.toBe("undefined");`},
		{Code: `import { expect } from 'vitest';
expect(1 << 33).not.toBe(2);`},
		{Code: `import { expect } from 'vitest';
expect(-1 >>> 0).not.toBe(4294967295);`},
		{Code: `import { expect } from 'vitest';
expect(-1 >> 31).not.toBe(-1);`},
		{Code: `import { expect } from 'vitest';
expect(2147483648 | 0).not.toBe(-2147483648);`},
		{Code: `import { expect } from 'vitest';
expect(1.9 | 0).not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect(5 & '3').not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect('8' >> 1).not.toBe(4);`},
		{Code: `import { expect } from 'vitest';
expect(null | 5).not.toBe(5);`},
		{Code: `import { expect } from 'vitest';
expect(undefined | 5).not.toBe(5);`},
		{Code: `import { expect } from 'vitest';
expect((0/0) | 1).not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect(1e10 | 0).not.toBe(1410065408);`},
		{Code: `import { expect } from 'vitest';
expect(+'  12  ').not.toBe(12);`},
		{Code: `import { expect } from 'vitest';
expect(+'').not.toBe(0);`},
		{Code: `import { expect } from 'vitest';
expect(+'abc').not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(+null).not.toBe(0);`},
		{Code: `import { expect } from 'vitest';
expect(+undefined).not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(+true).not.toBe(1);`},
		{Code: `import { expect } from 'vitest';
expect(-'3').not.toBe(-3);`},
		{Code: `import { expect } from 'vitest';
expect(-null).not.toBe(-0);`},
		{Code: `import { expect } from 'vitest';
expect(!'').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(!'0').not.toBe(false);`},
		{Code: `import { expect } from 'vitest';
expect(!0n).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(!!'a').not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect(+'0b11').not.toBe(3);`},
		{Code: `import { expect } from 'vitest';
expect(+'1_0').not.toBe((0 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(+'Infinity').not.toBe((1 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(+'-Infinity').not.toBe((-1 / 0));`},
		{Code: `import { expect } from 'vitest';
expect(+'.5').not.toBe(0.5);`},
		{Code: `import { expect } from 'vitest';
expect(+'5.').not.toBe(5);`},
		{Code: `import { expect } from 'vitest';
expect(+'+5').not.toBe(5);`},
		{Code: `import { expect } from 'vitest';
expect(0 || 'a').not.toBe("a");`},
		{Code: `import { expect } from 'vitest';
expect('' ?? 'a').not.toBe("");`},
		{Code: `import { expect } from 'vitest';
expect(null ?? undefined).not.toBe(undefined);`},
		{Code: `import { expect } from 'vitest';
expect(0 && 1).not.toBe(0);`},
		{Code: `import { expect } from 'vitest';
expect(1 && 0).not.toBe(0);`},
		{Code: `import { expect } from 'vitest';
expect(null || null).not.toBe(null);`},
		{Code: `import { expect } from 'vitest';
expect(1n * 2n === 2n).not.toBe(true);`},
		{Code: `import { expect } from 'vitest';
expect('a' + 1n).not.toBe("a1");`},
		{Code: `import { expect } from 'vitest';
expect(1n + '1').not.toBe("11");`},
		{Code: `import { expect } from 'vitest';
expect(1 + null + '1').not.toBe("11");`},
		{Code: `import { expect } from 'vitest';
expect(1n >>> 1n).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n >>> 1n).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n / 0n).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n / 0n).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n % 0n).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n % 0n).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(2n ** -1n).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(2n ** -1n).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(+1n).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(+1n).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n + 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n + 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n - 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n - 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n << 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n << 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n & 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n & 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n | 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n | 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n ^ 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n ^ 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n ** 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n ** 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n * 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n * 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n / 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n / 1).toBeTruthy();`},
		{Code: `import { expect } from 'vitest';
expect(1n % 1).toBeDefined();`},
		{Code: `import { expect } from 'vitest';
expect(1n % 1).toBeTruthy();`},
	}, []rule_tester.InvalidTestCase{
		{Code: `import { expect } from 'vitest';
expect('a' + 1).toBe("a1");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 + '2').toBe("12");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null + 1).toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(undefined + 1).toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(true + true).toBe(2);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('5' * '2').toBe(10);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('5' - 2).toBe(3);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('x' - 1).toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('' + null).toBe("null");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('' + undefined).toBe("undefined");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1.5 + '' ).toBe("1.5");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(0.1 + 0.2).toBe(0.30000000000000004);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1e21 + '').toBe("1e+21");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-0 + '').toBe("0");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 / 3 + '').toBe("0.3333333333333333");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(7 % -3).toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-7 % 3).toBe(-1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(5.5 % 2).toBe(1.5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2 ** -1).toBe(0.5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect((-8) ** (1/3)).toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(0 ** 0).toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect((-2) ** 2).toBe(4);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2 ** 0.5).toBe(1.4142135623730951);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 ** (1/0)).toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null == undefined).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null == 0).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null == false).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(undefined == 0).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('' == 0).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('0' == false).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('1' == 1).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(' 1 ' == 1).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('0x10' == 16).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('1e3' == 1000).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(true == 1).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(true == '1').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n == 1).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n == '1').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n == true).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2n == '0x2').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('abc' == 'abc').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(0 == -0).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect((0/0) == (0/0)).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n === 1).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n === 1n).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('1' != 1).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null != undefined).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('b' > 'a').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('a' < 'B').toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('10' < '9').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(10 < '9').toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('abc' < 'abd').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('a' <= 'a').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null >= 0).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null > 0).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(undefined < 1).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(undefined >= 0).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n < 2).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2 > 1n).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n < 1.5).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n <= 1).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('1' < 2n).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('x' < 1n).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect((0/0) <= 1).toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 < (1/0)).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n < (1/0)).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(9007199254740993n > 9007199254740992).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2n ** 3n).toBe(8n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(7n / 2n).toBe(3n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-7n / 2n).toBe(-3n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-7n % 3n).toBe(-1n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n << 3n).toBe(8n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-8n >> 1n).toBe(-4n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(5n & 3n).toBe(1n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-5n & 3n).toBe(3n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(5n | 3n).toBe(7n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(5n ^ 3n).toBe(6n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n + 2n).toBe(3n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2n * 3n).toBe(6n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(3n - 5n).toBe(-2n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-(1n)).toBe(-1n);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(typeof 1n).toBe("bigint");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(typeof null).toBe("object");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(typeof 'a').toBe("string");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(typeof void 0).toBe("undefined");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 << 33).toBe(2);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-1 >>> 0).toBe(4294967295);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-1 >> 31).toBe(-1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(2147483648 | 0).toBe(-2147483648);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1.9 | 0).toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(5 & '3').toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('8' >> 1).toBe(4);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null | 5).toBe(5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(undefined | 5).toBe(5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect((0/0) | 1).toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1e10 | 0).toBe(1410065408);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'  12  ').toBe(12);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'').toBe(0);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'abc').toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+null).toBe(0);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+undefined).toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+true).toBe(1);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-'3').toBe(-3);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(-null).toBe(-0);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(!'').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(!'0').toBe(false);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(!0n).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(!!'a').toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'0b11').toBe(3);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'1_0').toBe((0 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'Infinity').toBe((1 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'-Infinity').toBe((-1 / 0));`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'.5').toBe(0.5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'5.').toBe(5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(+'+5').toBe(5);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(0 || 'a').toBe("a");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('' ?? 'a').toBe("");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null ?? undefined).toBe(undefined);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(0 && 1).toBe(0);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 && 0).toBe(0);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(null || null).toBe(null);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n * 2n === 2n).toBe(true);`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect('a' + 1n).toBe("a1");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1n + '1').toBe("11");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
		{Code: `import { expect } from 'vitest';
expect(1 + null + '1').toBe("11");`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "issue"}}},
	})
}
