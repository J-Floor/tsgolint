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
// Go translation of SonarJS rules/S1244/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The "number helpers" describe block (isPowerOfTwo, greatestCommonDivisor,
//     isExactlyRepresentableAsBinaryFraction, isExactlyRepresentableIntegerDivision)
//     tests rules/helpers/numbers.ts, not the rule; it is covered by the tests of
//     internal/sonar (numbers.go) and is not ported here.
//   - SonarJS uses NoTypeCheckingRuleTester; tsgolint always has types. The rule does
//     not use type information, so all cases are unchanged and run on a TypeScript file.
//   - Each TS `errors: N` becomes N entries with message id noExactFloatEquality (the
//     TS test gives no locations).

package no_floating_point_equality

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoFloatingPointEqualityRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoFloatingPointEqualityRule, []rule_tester.ValidTestCase{
		{Code: `count === 3;`},
		{Code: `count !== 10 / 2;`},
		{Code: `x === 3 / 2;`},
		{Code: `x === 5 / 4;`},
		{Code: `x === 7 / 8;`},
		{Code: `codePoint === 0xFEFF;`},
		{Code: `timestamp === 1e15;`},
		{Code: `anchor === 0.5;`},
		{Code: `total === 1000 * 1.2;`},
		{Code: `total === (3 / 2) * 2;`},
		{Code: `imageWidth === CONTAINER_HEIGHT * 0.75;`},
		{Code: `expectedRemainder === total % 0.5;`},
		{Code: `result === expected;`},
		{Code: `value < 4 || value > 5;`},
		{Code: `value <= 4 && value >= 5;`},
		{Code: `Math.abs(total - 0.3) < Number.EPSILON;`},
		{Code: `almostEqual(total, 0.3);`},
		{Code: `
            import { expect } from 'vitest';
            expect(serviceFee(2)).toBeCloseTo(0.3);
          `},
		{Code: `
            import assert from 'node:assert/strict';
            assert.ok(almostEqual(taxAmount(1), 1 / 12));
          `},
		{Code: `
            import { expect } from 'chai';
            expect(0.1 + 0.2).to.be.closeTo(0.3, Number.EPSILON);
          `},
		{Code: `
            function expect(value) {
              return { toBe(expected) {} };
            }
            expect(0.1 + 0.2).toBe(0.3);
          `},
		{Code: `
            const exact = 4 / 2;
            exact === 2;
          `},
		{Code: `
            let mutable = 0.1 + 0.2;
            mutable === expected;
          `},
		{Code: `
            const precision = 10 / 2;
            total === precision;
          `},
		{Code: `
            const safeTotal = 1000 * 1.2;
            total === safeTotal;
          `},
		{Code: `
            switch (count) {
              case 3:
              case 10 / 2:
                publish(count);
            }
          `},
		{Code: `
            import { expect, test } from 'vitest';
            test('computes a total', () => {
              expect(0.1 + 0.2).not.toBeCloseTo(0.4);
            });
          `},
	}, []rule_tester.InvalidTestCase{
		{Code: `if (total === 0.3) { publish(total); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (total === +0.3) { publish(total); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (delta !== -1e-12) { publish(delta); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `const retryStatus = total !== 0.3 ? 'retry' : 'settled';`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `function isUnexpected() { return getRatio() != 10 / 3; }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `const same = 0.1 + 0.2 == expected;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `const same = amount * 0.0825 === expectedTax;`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `function isUnexpected() { return getRatio() != -10 / 3; }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (average <= 1.1 && average >= 1.1) { publish(average); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (average >= 1.1 && average <= 1.1) { publish(average); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (1.1 >= average && 1.1 <= average) { publish(average); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (1.1 <= average && average <= 1.1) { publish(average); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (conversionRate < 10 / 3 || conversionRate > 10 / 3) { retry(); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (conversionRate > 10 / 3 || conversionRate < 10 / 3) { retry(); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `if (10 / 3 < conversionRate || conversionRate < 10 / 3) { retry(); }`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            const averageScore = (0.8 + 0.3) / 2;
            if (averageScore <= 0.55 && averageScore >= 0.55) {
              publish(averageScore);
            }
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            const expectedTotal = 0.1 + 0.2;
            if (actualTotal === expectedTotal) {
              publish(actualTotal);
            }
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            const rawTotal = 0.1 + 0.2;
            const expectedTotal = rawTotal;
            if (actualTotal === expectedTotal) {
              publish(actualTotal);
            }
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import { expect, test } from 'vitest';
            test('computes a total', () => {
              expect(0.1 + 0.2).toBe(0.3);
            });
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import { expect, test } from 'vitest';
            test('computes a total', () => {
              expect(0.1 + 0.2).not.toBe(0.4);
            });
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import assert from 'node:assert/strict';
            assert.strictEqual(taxAmount(1), 1 / 12);
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import assert from 'node:assert/strict';
            assert.notStrictEqual(taxAmount(1), 1 / 12);
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import { expect as chaiExpect } from 'chai';
            chaiExpect(0.1 + 0.2).to.equal(0.3);
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import { assert } from 'chai';
            assert.strictEqual(total, 0.3);
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            import 'cypress';
            cy.wrap(price()).should('equal', 0.3);
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}}},
		{Code: `
            switch (total) {
              case 0.3:
                publish(total);
                break;
              case 1 / 3:
                retry();
                break;
            }
          `, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "noExactFloatEquality"}, {MessageId: "noExactFloatEquality"}}},
	})
}
