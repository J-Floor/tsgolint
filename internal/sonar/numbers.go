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
// Go translation of SonarJS rules/helpers/numbers.ts (master @ 7d097df4).
// Ported symbols: isExactlyRepresentableAsBinaryFraction,
// isExactlyRepresentableIntegerDivision, greatestCommonDivisor and isPowerOfTwo
// (both internal).
//
// DIVERGENCES:
//   - IsExactlyRepresentableAsBinaryFraction must be given the raw source text of the
//     numeric literal (as ESTree `raw`), not ast.Node.Text(), which is the normalised
//     value (e.g. "255" for `0xFF`, which the TS pattern rejects as non-decimal).
//   - bigint arithmetic uses math/big. For a decimal exponent so negative that the
//     TS `10n ** BigInt(-exponent)` throws a RangeError (or BigInt(-Infinity)
//     throws), Go returns the mathematical result instead: the literal is
//     representable only if its numerator is divisible by 5 at least -exponent
//     times, which is false for such an exponent.
//   - isExactlyRepresentableIntegerDivision takes float64 values like the TS
//     `number` parameters; isSafeInteger is |v| <= 2^53-1 and integral.

package sonar

import (
	"math"
	"math/big"
	"regexp"
)

// decimalLiteralPattern is `/^(\d*)(?:\.(\d*))?(?:e([+-]?\d+))?$/u` (no `i` flag:
// only a lowercase `e` is accepted).
var decimalLiteralPattern = regexp.MustCompile(`^([0-9]*)(?:\.([0-9]*))?(?:e([+-]?[0-9]+))?$`)

// IsExactlyRepresentableAsBinaryFraction is the Go form of
// `isExactlyRepresentableAsBinaryFraction(raw)`: whether the decimal literal raw
// (source text) is exactly representable as a binary floating-point value.
func IsExactlyRepresentableAsBinaryFraction(raw string) bool {
	match := decimalLiteralPattern.FindStringSubmatch(raw)
	if match == nil {
		return false
	}
	integerPart, fractionalPart, exponentPart := match[1], match[2], match[3]
	digits := integerPart + fractionalPart
	if digits == "" {
		return false
	}

	exponent := new(big.Int)
	if exponentPart != "" {
		exponent.SetString(exponentPart, 10)
	}
	exponent.Sub(exponent, big.NewInt(int64(len(fractionalPart))))
	numerator, _ := new(big.Int).SetString(digits, 10)
	if numerator.Sign() == 0 || exponent.Sign() >= 0 {
		return true
	}

	// denominator = 10^k with k = -exponent. The reduced denominator is a power of
	// two iff the numerator is divisible by 5^k, so k > the number of decimal digits
	// of the numerator can never succeed.
	k := new(big.Int).Neg(exponent)
	if !k.IsInt64() || k.Int64() > int64(len(digits))*2+2 {
		return false
	}
	denominator := new(big.Int).Exp(big.NewInt(10), k, nil)
	reducedDenominator := new(big.Int).Div(denominator, greatestCommonDivisor(numerator, denominator))
	return isPowerOfTwo(reducedDenominator)
}

// IsExactlyRepresentableIntegerDivision is the Go form of
// `isExactlyRepresentableIntegerDivision(leftValue, rightValue)`: whether
// leftValue / rightValue, both safe integers, is exactly representable as a binary
// floating-point value.
func IsExactlyRepresentableIntegerDivision(leftValue float64, rightValue float64) bool {
	if !isSafeInteger(leftValue) || !isSafeInteger(rightValue) || rightValue == 0 {
		return false
	}
	numerator := big.NewInt(int64(math.Abs(leftValue)))
	denominator := big.NewInt(int64(math.Abs(rightValue)))
	reducedDenominator := new(big.Int).Div(denominator, greatestCommonDivisor(numerator, denominator))
	return isPowerOfTwo(reducedDenominator)
}

// isSafeInteger is JS `Number.isSafeInteger`.
func isSafeInteger(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value == math.Trunc(value) &&
		math.Abs(value) <= 1<<53-1
}

func greatestCommonDivisor(left *big.Int, right *big.Int) *big.Int {
	a := new(big.Int).Set(left)
	b := new(big.Int).Set(right)
	for b.Sign() != 0 {
		a, b = b, new(big.Int).Rem(a, b)
	}
	return a
}

func isPowerOfTwo(value *big.Int) bool {
	if value.Sign() <= 0 {
		return false
	}
	return new(big.Int).And(value, new(big.Int).Sub(value, big.NewInt(1))).Sign() == 0
}
