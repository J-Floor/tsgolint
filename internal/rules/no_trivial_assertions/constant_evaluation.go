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
// Go translation of SonarJS rules/S5914/constant-evaluation.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - ConstantPrimitive (boolean | string | number | bigint | null | undefined) is the
//     struct constantPrimitive with a kind tag; numbers are jsnum.Number (float64
//     with JS ToString / StringToNumber / Remainder / Exponentiate / ToInt32
//     semantics from typescript-go), bigints are *big.Int.
//   - The TS evaluates the operators with the real JS runtime (inside try/catch, a
//     thrown error means "unresolved"). Go re-implements the abstract operations
//     for primitive operands: ToNumeric, ToString, IsLooselyEqual, IsStrictlyEqual,
//     SameValue, IsLessThan, +, -, *, /, %, **, <<, >>, >>>, &, |, ^. Every case that
//     throws in JS (TypeError mixing bigint and number, unary + or >>> on a bigint,
//     RangeError for a bigint division or remainder by zero or a negative bigint
//     exponent) is "unresolved", as the TS catch does.
//   - Differences from the JS engine that cannot be matched exactly:
//       * Strings are Go UTF-8 strings. Relational comparison of two strings is done
//         on UTF-16 code units (as JS), but a string holding a lone surrogate
//         (written with a \uD800 escape) is not representable and is treated as the
//         replacement character by the typescript-go scanner.
//       * Floating point `**` uses jsnum.Exponentiate (math.Pow with an exact big
//         integer path); like any two engines, the last bit of a non-integer power can
//         differ from V8's. `/`, `%`, `+`, `-`, `*` are IEEE 754 and identical.
//       * Bigint results larger than 2^20 bits (a power or shift that would create
//         them) are treated as unresolved; V8 allows up to 2^30 bits. This is only a
//         guard against pathological source and does not matter for assertions.
//       * Number -> string (for `"a" + 1.5`) uses jsnum.Number.String, the JS
//         Number::toString algorithm.
//   - resolveConstBinding: `def.parent?.type !== 'VariableDeclaration'` is
//     `def.Type == Variable` plus the declaration kind being exactly `const`
//     (`using` / `await using` are not `const`). The node range comparison uses the
//     trimmed source ranges of the identifier and of the declarator.
//   - ESTree has no parentheses, so every node is unparenthesised first. `as`,
//     non-null, `satisfies` and type assertions are not looked through (ESTree has
//     TS* nodes for them, which the TS rule does not handle either). `++x` / `--x` are
//     UpdateExpressions in ESTree and `delete` / `~` are not in the allowlist, so all
//     of them are unresolved.
//   - Literals: a regular expression literal is unresolved (its ESTree value is a
//     RegExp object, not a primitive). A BigInt literal is parsed from its source text
//     (underscores removed, `n` dropped), like typescript-estree does.
//   - A template literal without substitutions with an invalid escape has
//     `cooked === null` in ESTree; it resolves to the empty string (`?? ''`).

package no_trivial_assertions

import (
	"math"
	"math/big"
	"strings"
	"unicode/utf16"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type constantKind int

const (
	constUndefined constantKind = iota
	constNull
	constBoolean
	constString
	constNumber
	constBigInt
)

// constantPrimitive is `ConstantPrimitive`: boolean | string | number | bigint | null | undefined.
type constantPrimitive struct {
	kind constantKind
	b    bool
	s    string
	n    jsnum.Number
	bi   *big.Int
}

func boolValue(b bool) constantPrimitive     { return constantPrimitive{kind: constBoolean, b: b} }
func stringValue(s string) constantPrimitive { return constantPrimitive{kind: constString, s: s} }
func numberValue(n jsnum.Number) constantPrimitive {
	return constantPrimitive{kind: constNumber, n: n}
}
func bigIntValue(bi *big.Int) constantPrimitive { return constantPrimitive{kind: constBigInt, bi: bi} }

// maxBigIntBits is a guard against pathological sources (see DIVERGENCES).
const maxBigIntBits = 1 << 20

// isTruthy is `Boolean(value)`.
func isTruthy(v constantPrimitive) bool {
	switch v.kind {
	case constBoolean:
		return v.b
	case constString:
		return v.s != ""
	case constNumber:
		return v.n != 0 && !v.n.IsNaN()
	case constBigInt:
		return v.bi.Sign() != 0
	default:
		return false
	}
}

// predicateHolds is `predicateHolds`: whether a resolved constant `value` satisfies
// the given assertion `predicate`.
func predicateHolds(predicate sonartesting.AssertionPredicate, value constantPrimitive) bool {
	switch predicate {
	case sonartesting.PredicateTruthy:
		return isTruthy(value)
	case sonartesting.PredicateFalsy:
		return !isTruthy(value)
	case sonartesting.PredicateTrue:
		return value.kind == constBoolean && value.b
	case sonartesting.PredicateFalse:
		return value.kind == constBoolean && !value.b
	case sonartesting.PredicateDefined:
		return value.kind != constUndefined
	case sonartesting.PredicateUndefined:
		return value.kind == constUndefined
	case sonartesting.PredicateNull:
		return value.kind == constNull
	case sonartesting.PredicateExists:
		return value.kind != constNull && value.kind != constUndefined
	}
	panic("unreachable: unknown assertion predicate " + string(predicate))
}

// freshReferencePredicateHolds is `freshReferencePredicateHolds`: same as
// predicateHolds, specialized for freshly-created references: they're always truthy,
// always defined, always "existing", and never null, `=== true`, or `=== false` (a
// fresh reference is an object, never the boolean primitive itself).
func freshReferencePredicateHolds(predicate sonartesting.AssertionPredicate) bool {
	switch predicate {
	case sonartesting.PredicateTruthy, sonartesting.PredicateDefined, sonartesting.PredicateExists:
		return true
	case sonartesting.PredicateFalsy, sonartesting.PredicateTrue, sonartesting.PredicateFalse,
		sonartesting.PredicateUndefined, sonartesting.PredicateNull:
		return false
	}
	panic("unreachable: unknown assertion predicate " + string(predicate))
}

// usesObjectIsForStrictEquality: whether `style`'s strict-equality matcher is
// documented as comparing with the SameValue algorithm (`Object.is`) rather than
// `===`: Jest/Vitest/Bun's `toBe`, Playwright's `toBe`, and Node's
// `assert.strictEqual`/`notStrictEqual` all state this explicitly in their docs. This
// matters for `NaN` (`NaN === NaN` is `false`, but `Object.is(NaN, NaN)` is `true`) and
// signed zero (`-0 === 0` is `true`, but `Object.is(-0, 0)` is `false`). Jasmine's `toBe`
// and chai's `.equal`/`strictEqual` (including Cypress, which delegates to chai) are
// documented as using plain `===`. This is an exhaustive switch so that adding a new
// style forces an explicit choice instead of silently defaulting to `===`.
func usesObjectIsForStrictEquality(style sonartesting.AssertionStyle) bool {
	switch style {
	case sonartesting.StyleJestLike, sonartesting.StylePlaywright, sonartesting.StyleNodeAssert:
		return true
	case sonartesting.StyleJasmine, sonartesting.StyleChaiBDD, sonartesting.StyleChaiAssert,
		sonartesting.StyleCypress:
		return false
	}
	panic("unreachable: unknown assertion style " + string(style))
}

func strictEqualityHolds(style sonartesting.AssertionStyle, actual, expected constantPrimitive) bool {
	if usesObjectIsForStrictEquality(style) {
		return sameValue(actual, expected)
	}
	return strictEquals(actual, expected)
}

// strictEquals is IsStrictlyEqual (`===`).
func strictEquals(a, b constantPrimitive) bool {
	if a.kind != b.kind {
		return false
	}
	switch a.kind {
	case constBoolean:
		return a.b == b.b
	case constString:
		return a.s == b.s
	case constNumber:
		return a.n == b.n // NaN != NaN, 0 == -0
	case constBigInt:
		return a.bi.Cmp(b.bi) == 0
	default: // undefined, null
		return true
	}
}

// sameValue is `Object.is`.
func sameValue(a, b constantPrimitive) bool {
	if a.kind == constNumber && b.kind == constNumber {
		if a.n.IsNaN() && b.n.IsNaN() {
			return true
		}
		return a.n == b.n && math.Signbit(float64(a.n)) == math.Signbit(float64(b.n))
	}
	return strictEquals(a, b)
}

// toNumberFromPrimitive is ToNumber for a non-bigint primitive.
func toNumberFromPrimitive(v constantPrimitive) jsnum.Number {
	switch v.kind {
	case constUndefined:
		return jsnum.NaN()
	case constNull:
		return 0
	case constBoolean:
		if v.b {
			return 1
		}
		return 0
	case constString:
		return jsnum.FromString(v.s)
	default:
		return v.n
	}
}

// stringToBigInt is StringToBigInt; ok is false for "undefined".
func stringToBigInt(s string) (*big.Int, bool) {
	s = strings.TrimFunc(s, utils.IsStrWhiteSpace)
	if s == "" {
		return big.NewInt(0), true
	}
	base := 10
	digits := s
	if len(s) > 2 && s[0] == '0' {
		switch s[1] {
		case 'x', 'X':
			base, digits = 16, s[2:]
		case 'o', 'O':
			base, digits = 8, s[2:]
		case 'b', 'B':
			base, digits = 2, s[2:]
		}
	}
	if base == 10 && (digits[0] == '+' || digits[0] == '-') {
		if len(digits) == 1 {
			return nil, false
		}
		if digits[1] == '+' || digits[1] == '-' {
			return nil, false
		}
	} else if digits[0] == '+' || digits[0] == '-' {
		return nil, false
	}
	result, ok := new(big.Int).SetString(digits, base)
	if !ok || strings.ContainsRune(digits, '_') {
		return nil, false
	}
	return result, true
}

// numeric is the result of ToNumeric.
type numeric struct {
	isBig bool
	n     jsnum.Number
	bi    *big.Int
}

func toNumeric(v constantPrimitive) numeric {
	if v.kind == constBigInt {
		return numeric{isBig: true, bi: v.bi}
	}
	return numeric{n: toNumberFromPrimitive(v)}
}

// toJSString is ToString for a primitive.
func toJSString(v constantPrimitive) string {
	switch v.kind {
	case constUndefined:
		return "undefined"
	case constNull:
		return "null"
	case constBoolean:
		if v.b {
			return "true"
		}
		return "false"
	case constString:
		return v.s
	case constNumber:
		return v.n.String()
	default:
		return v.bi.String()
	}
}

// compareBigNumber compares a bigint with a number mathematically; ok is false for NaN.
func compareBigNumber(bi *big.Int, n jsnum.Number) (int, bool) {
	if n.IsNaN() {
		return 0, false
	}
	f := float64(n)
	if math.IsInf(f, 1) {
		return -1, true
	}
	if math.IsInf(f, -1) {
		return 1, true
	}
	left := new(big.Float).SetInt(bi)
	right := new(big.Float).SetFloat64(f)
	return left.Cmp(right), true
}

func compareUTF16(a, b string) int {
	ua := utf16.Encode([]rune(a))
	ub := utf16.Encode([]rune(b))
	for i := 0; i < len(ua) && i < len(ub); i++ {
		if ua[i] != ub[i] {
			if ua[i] < ub[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(ua) < len(ub):
		return -1
	case len(ua) > len(ub):
		return 1
	}
	return 0
}

// isLessThan is IsLessThan(x, y): (result, defined). defined == false is the
// spec's `undefined` result (NaN, or a string that is not a valid BigInt).
func isLessThan(x, y constantPrimitive) (bool, bool) {
	if x.kind == constString && y.kind == constString {
		return compareUTF16(x.s, y.s) < 0, true
	}
	if x.kind == constBigInt && y.kind == constString {
		ny, ok := stringToBigInt(y.s)
		if !ok {
			return false, false
		}
		return x.bi.Cmp(ny) < 0, true
	}
	if x.kind == constString && y.kind == constBigInt {
		nx, ok := stringToBigInt(x.s)
		if !ok {
			return false, false
		}
		return nx.Cmp(y.bi) < 0, true
	}
	nx, ny := toNumeric(x), toNumeric(y)
	switch {
	case !nx.isBig && !ny.isBig:
		if nx.n.IsNaN() || ny.n.IsNaN() {
			return false, false
		}
		return nx.n < ny.n, true
	case nx.isBig && ny.isBig:
		return nx.bi.Cmp(ny.bi) < 0, true
	case nx.isBig:
		c, ok := compareBigNumber(nx.bi, ny.n)
		return c < 0, ok
	default:
		c, ok := compareBigNumber(ny.bi, nx.n)
		return c > 0, ok
	}
}

// looseEquals is IsLooselyEqual (`==`) for primitives.
func looseEquals(x, y constantPrimitive) bool {
	if x.kind == y.kind {
		return strictEquals(x, y)
	}
	xNullish := x.kind == constNull || x.kind == constUndefined
	yNullish := y.kind == constNull || y.kind == constUndefined
	if xNullish || yNullish {
		return xNullish && yNullish
	}
	switch {
	case x.kind == constNumber && y.kind == constString:
		return x.n == jsnum.FromString(y.s)
	case x.kind == constString && y.kind == constNumber:
		return jsnum.FromString(x.s) == y.n
	case x.kind == constBigInt && y.kind == constString:
		ny, ok := stringToBigInt(y.s)
		return ok && x.bi.Cmp(ny) == 0
	case x.kind == constString && y.kind == constBigInt:
		return looseEquals(y, x)
	case x.kind == constBoolean:
		return looseEquals(numberValue(toNumberFromPrimitive(x)), y)
	case y.kind == constBoolean:
		return looseEquals(x, numberValue(toNumberFromPrimitive(y)))
	case x.kind == constBigInt && y.kind == constNumber:
		c, ok := compareBigNumber(x.bi, y.n)
		return ok && c == 0
	case x.kind == constNumber && y.kind == constBigInt:
		c, ok := compareBigNumber(y.bi, x.n)
		return ok && c == 0
	}
	return false
}

// numericBinary applies a number operation or a bigint operation to the ToNumeric of
// both operands; mixing the two types is a TypeError in JS (unresolved).
func numericBinary(
	l, r constantPrimitive,
	numberOp func(a, b jsnum.Number) jsnum.Number,
	bigOp func(a, b *big.Int) (*big.Int, bool),
) (constantPrimitive, bool) {
	ln, rn := toNumeric(l), toNumeric(r)
	if ln.isBig != rn.isBig {
		return constantPrimitive{}, false
	}
	if ln.isBig {
		if bigOp == nil {
			return constantPrimitive{}, false
		}
		result, ok := bigOp(ln.bi, rn.bi)
		if !ok {
			return constantPrimitive{}, false
		}
		return bigIntValue(result), true
	}
	return numberValue(numberOp(ln.n, rn.n)), true
}

func bigPow(base, exponent *big.Int) (*big.Int, bool) {
	if exponent.Sign() < 0 {
		return nil, false // RangeError
	}
	if base.Sign() == 0 || exponent.Sign() == 0 || base.CmpAbs(big.NewInt(1)) == 0 {
		return new(big.Int).Exp(base, exponent, nil), true
	}
	if !exponent.IsInt64() || int64(base.BitLen()-1)*exponent.Int64() > maxBigIntBits {
		return nil, false
	}
	return new(big.Int).Exp(base, exponent, nil), true
}

func bigShiftLeft(l, r *big.Int) (*big.Int, bool) {
	if r.Sign() < 0 {
		return bigShiftRight(l, new(big.Int).Neg(r))
	}
	if l.Sign() == 0 {
		return big.NewInt(0), true
	}
	if !r.IsInt64() || r.Int64()+int64(l.BitLen()) > maxBigIntBits {
		return nil, false
	}
	return new(big.Int).Lsh(l, uint(r.Int64())), true
}

func bigShiftRight(l, r *big.Int) (*big.Int, bool) {
	if r.Sign() < 0 {
		return bigShiftLeft(l, new(big.Int).Neg(r))
	}
	if !r.IsUint64() || r.Uint64() > uint64(l.BitLen()) {
		if l.Sign() < 0 {
			return big.NewInt(-1), true
		}
		return big.NewInt(0), true
	}
	return new(big.Int).Rsh(l, uint(r.Uint64())), true
}

// evaluateBinary is BINARY_OPERATOR_EVALUATORS[operator](left, right): real JS
// semantics for each supported binary/logical operator, applied to already-resolved
// constant operands. `in` and `instanceof` aren't meaningful for primitive constants
// and are intentionally left unsupported. ok is false when the operator is not
// supported or the JS operation throws.
func evaluateBinary(operator ast.Kind, l, r constantPrimitive) (constantPrimitive, bool) {
	switch operator {
	case ast.KindPlusToken:
		if l.kind == constString || r.kind == constString {
			return stringValue(toJSString(l) + toJSString(r)), true
		}
		return numericBinary(l, r,
			func(a, b jsnum.Number) jsnum.Number { return a + b },
			func(a, b *big.Int) (*big.Int, bool) { return new(big.Int).Add(a, b), true })
	case ast.KindMinusToken:
		return numericBinary(l, r,
			func(a, b jsnum.Number) jsnum.Number { return a - b },
			func(a, b *big.Int) (*big.Int, bool) { return new(big.Int).Sub(a, b), true })
	case ast.KindAsteriskToken:
		return numericBinary(l, r,
			func(a, b jsnum.Number) jsnum.Number { return a * b },
			func(a, b *big.Int) (*big.Int, bool) { return new(big.Int).Mul(a, b), true })
	case ast.KindSlashToken:
		return numericBinary(l, r,
			func(a, b jsnum.Number) jsnum.Number { return a / b },
			func(a, b *big.Int) (*big.Int, bool) {
				if b.Sign() == 0 {
					return nil, false // RangeError
				}
				return new(big.Int).Quo(a, b), true
			})
	case ast.KindPercentToken:
		return numericBinary(l, r,
			func(a, b jsnum.Number) jsnum.Number { return a.Remainder(b) },
			func(a, b *big.Int) (*big.Int, bool) {
				if b.Sign() == 0 {
					return nil, false // RangeError
				}
				return new(big.Int).Rem(a, b), true
			})
	case ast.KindAsteriskAsteriskToken:
		return numericBinary(l, r,
			func(a, b jsnum.Number) jsnum.Number { return a.Exponentiate(b) },
			bigPow)
	case ast.KindEqualsEqualsEqualsToken:
		return boolValue(strictEquals(l, r)), true
	case ast.KindExclamationEqualsEqualsToken:
		return boolValue(!strictEquals(l, r)), true
	case ast.KindEqualsEqualsToken:
		return boolValue(looseEquals(l, r)), true
	case ast.KindExclamationEqualsToken:
		return boolValue(!looseEquals(l, r)), true
	case ast.KindLessThanToken:
		lt, defined := isLessThan(l, r)
		return boolValue(defined && lt), true
	case ast.KindGreaterThanToken:
		lt, defined := isLessThan(r, l)
		return boolValue(defined && lt), true
	case ast.KindLessThanEqualsToken:
		lt, defined := isLessThan(r, l)
		return boolValue(defined && !lt), true
	case ast.KindGreaterThanEqualsToken:
		lt, defined := isLessThan(l, r)
		return boolValue(defined && !lt), true
	case ast.KindLessThanLessThanToken:
		return numericBinary(l, r, jsnum.Number.LeftShift, bigShiftLeft)
	case ast.KindGreaterThanGreaterThanToken:
		return numericBinary(l, r, jsnum.Number.SignedRightShift, bigShiftRight)
	case ast.KindGreaterThanGreaterThanGreaterThanToken:
		return numericBinary(l, r, jsnum.Number.UnsignedRightShift, nil) // bigint: TypeError
	case ast.KindAmpersandToken:
		return numericBinary(l, r, jsnum.Number.BitwiseAND,
			func(a, b *big.Int) (*big.Int, bool) { return new(big.Int).And(a, b), true })
	case ast.KindBarToken:
		return numericBinary(l, r, jsnum.Number.BitwiseOR,
			func(a, b *big.Int) (*big.Int, bool) { return new(big.Int).Or(a, b), true })
	case ast.KindCaretToken:
		return numericBinary(l, r, jsnum.Number.BitwiseXOR,
			func(a, b *big.Int) (*big.Int, bool) { return new(big.Int).Xor(a, b), true })
	case ast.KindAmpersandAmpersandToken:
		if isTruthy(l) {
			return r, true
		}
		return l, true
	case ast.KindBarBarToken:
		if isTruthy(l) {
			return l, true
		}
		return r, true
	case ast.KindQuestionQuestionToken:
		if l.kind != constNull && l.kind != constUndefined {
			return l, true
		}
		return r, true
	}
	return constantPrimitive{}, false
}

// resolveConstantPrimitiveValue resolves `node` to its constant primitive value when
// it's statically known (including through a resolved `const` binding); ok is false
// (TS undefined) when it isn't resolvable. `visited` guards against
// mutually-recursive const references like `const a = b; const b = a;` (TDZ at
// runtime); it may be nil.
func resolveConstantPrimitiveValue(
	ctx rule.RuleContext,
	node *ast.Node,
	visited map[*sonar.Variable]struct{},
) (constantPrimitive, bool) {
	node = sonar.Unparen(node)
	if node == nil {
		return constantPrimitive{}, false
	}
	if node.Kind == ast.KindIdentifier && node.Text() != "undefined" {
		if visited == nil {
			visited = map[*sonar.Variable]struct{}{}
		}
		if resolved := resolveConstBinding(ctx, node, visited); resolved != nil {
			return resolveConstantPrimitiveValue(ctx, resolved, visited)
		}
	}
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword,
		ast.KindRegularExpressionLiteral:
		return resolveLiteral(ctx, node)
	case ast.KindIdentifier:
		return resolveUndefinedIdentifier(ctx, node)
	case ast.KindNoSubstitutionTemplateLiteral:
		cooked, _ := sonar.CookTemplateLiteral(node) // invalid escape: cooked is null, `?? ''`
		return stringValue(cooked), true
	case ast.KindPrefixUnaryExpression, ast.KindTypeOfExpression, ast.KindVoidExpression,
		ast.KindDeleteExpression:
		return resolveUnary(ctx, node, visited)
	case ast.KindBinaryExpression:
		if sonar.IsESTreeBinaryExpression(node) || sonar.IsLogicalExpression(node) {
			return resolveBinary(ctx, node, visited)
		}
	}
	return constantPrimitive{}, false
}

func resolveLiteral(ctx rule.RuleContext, node *ast.Node) (constantPrimitive, bool) {
	switch node.Kind {
	case ast.KindNullKeyword:
		return constantPrimitive{kind: constNull}, true
	case ast.KindTrueKeyword:
		return boolValue(true), true
	case ast.KindFalseKeyword:
		return boolValue(false), true
	case ast.KindStringLiteral:
		return stringValue(node.Text()), true
	case ast.KindNumericLiteral:
		return numberValue(jsnum.FromString(node.Text())), true
	case ast.KindBigIntLiteral:
		raw := utils.TrimNodeTextRange(ctx.SourceFile, node)
		text := ctx.SourceFile.Text()[raw.Pos():raw.End()]
		text = strings.ReplaceAll(strings.TrimSuffix(text, "n"), "_", "")
		if bi, ok := new(big.Int).SetString(text, 0); ok {
			return bigIntValue(bi), true
		}
	}
	// regular expression literal: its value is a RegExp object
	return constantPrimitive{}, false
}

func resolveUndefinedIdentifier(ctx rule.RuleContext, node *ast.Node) (constantPrimitive, bool) {
	if node.Text() != "undefined" {
		return constantPrimitive{}, false
	}
	variable := sonar.GetVariableFromName(ctx, "undefined", node)
	// global `undefined` has no user definitions; a shadowed binding does
	if variable == nil || len(variable.Defs) == 0 {
		return constantPrimitive{kind: constUndefined}, true
	}
	return constantPrimitive{}, false
}

func resolveUnary(
	ctx rule.RuleContext,
	node *ast.Node,
	visited map[*sonar.Variable]struct{},
) (constantPrimitive, bool) {
	var operator string
	var argumentNode *ast.Node
	switch node.Kind {
	case ast.KindVoidExpression:
		// `void X` is always undefined regardless of X
		return constantPrimitive{kind: constUndefined}, true
	case ast.KindTypeOfExpression:
		operator, argumentNode = "typeof", node.Expression()
	case ast.KindPrefixUnaryExpression:
		prefix := node.AsPrefixUnaryExpression()
		switch prefix.Operator {
		case ast.KindExclamationToken:
			operator = "!"
		case ast.KindPlusToken:
			operator = "+"
		case ast.KindMinusToken:
			operator = "-"
		default:
			// `~` is not in the constness-preserving allowlist; `++` / `--` are
			// UpdateExpressions in ESTree
			return constantPrimitive{}, false
		}
		argumentNode = prefix.Operand
	default:
		// `delete`
		return constantPrimitive{}, false
	}
	argument, ok := resolveConstantPrimitiveValue(ctx, argumentNode, visited)
	if !ok {
		return constantPrimitive{}, false
	}
	switch operator {
	case "!":
		return boolValue(!isTruthy(argument)), true
	case "+":
		if argument.kind == constBigInt {
			return constantPrimitive{}, false // TypeError: cannot convert a BigInt value to a number
		}
		return numberValue(toNumberFromPrimitive(argument)), true
	case "-":
		if argument.kind == constBigInt {
			return bigIntValue(new(big.Int).Neg(argument.bi)), true
		}
		return numberValue(jsnum.Number(-float64(toNumberFromPrimitive(argument)))), true
	default: // typeof
		switch argument.kind {
		case constUndefined:
			return stringValue("undefined"), true
		case constNull:
			return stringValue("object"), true
		case constBoolean:
			return stringValue("boolean"), true
		case constString:
			return stringValue("string"), true
		case constNumber:
			return stringValue("number"), true
		default:
			return stringValue("bigint"), true
		}
	}
}

func cloneVisited(visited map[*sonar.Variable]struct{}) map[*sonar.Variable]struct{} {
	if visited == nil {
		return nil
	}
	clone := make(map[*sonar.Variable]struct{}, len(visited))
	for variable := range visited {
		clone[variable] = struct{}{}
	}
	return clone
}

func resolveBinary(
	ctx rule.RuleContext,
	node *ast.Node,
	visited map[*sonar.Variable]struct{},
) (constantPrimitive, bool) {
	binary := node.AsBinaryExpression()
	operator := binary.OperatorToken.Kind
	if !isSupportedOperator(operator) {
		return constantPrimitive{}, false
	}
	// each operand gets its own copy of `visited`: resolving the same identifier from two
	// independent operands (e.g. `a + a`) is not a cycle, only re-entering an identifier that is
	// already being expanded along the *same* resolution chain is. Cloning from the set as it was
	// when entering this call (rather than sharing one mutable instance) keeps the two operands from
	// seeing each other's bindings while still detecting genuine cycles through an outer identifier.
	left, ok := resolveConstantPrimitiveValue(ctx, binary.Left, cloneVisited(visited))
	if !ok {
		return constantPrimitive{}, false
	}
	// short-circuiting operators don't need the right operand when it's never evaluated
	if operator == ast.KindAmpersandAmpersandToken && !isTruthy(left) {
		return left, true
	}
	if operator == ast.KindBarBarToken && isTruthy(left) {
		return left, true
	}
	if operator == ast.KindQuestionQuestionToken && left.kind != constNull && left.kind != constUndefined {
		return left, true
	}
	right, ok := resolveConstantPrimitiveValue(ctx, binary.Right, cloneVisited(visited))
	if !ok {
		return constantPrimitive{}, false
	}
	return evaluateBinary(operator, left, right)
}

// isSupportedOperator is `BINARY_OPERATOR_EVALUATORS[node.operator]` being defined.
func isSupportedOperator(operator ast.Kind) bool {
	switch operator {
	case ast.KindPlusToken, ast.KindMinusToken, ast.KindAsteriskToken, ast.KindSlashToken,
		ast.KindPercentToken, ast.KindAsteriskAsteriskToken,
		ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken,
		ast.KindEqualsEqualsToken, ast.KindExclamationEqualsToken,
		ast.KindLessThanToken, ast.KindLessThanEqualsToken, ast.KindGreaterThanToken,
		ast.KindGreaterThanEqualsToken, ast.KindLessThanLessThanToken,
		ast.KindGreaterThanGreaterThanToken, ast.KindGreaterThanGreaterThanGreaterThanToken,
		ast.KindAmpersandToken, ast.KindBarToken, ast.KindCaretToken,
		ast.KindAmpersandAmpersandToken, ast.KindBarBarToken, ast.KindQuestionQuestionToken:
		return true
	}
	return false
}

// getExecutionContextScope returns the nearest enclosing scope that represents a
// distinct execution context (function, module, global, or class static block),
// walking up from `scope`. Code inside one only runs once the context itself is
// invoked, rather than inline with the surrounding statements.
func getExecutionContextScope(scope *sonar.Scope) *sonar.Scope {
	current := scope
	for current.Upper != nil && !isExecutionContextScopeType(current.Type) {
		current = current.Upper
	}
	return current
}

func isExecutionContextScopeType(scopeType sonar.ScopeType) bool {
	switch scopeType {
	case sonar.ScopeTypeFunction, sonar.ScopeTypeGlobal, sonar.ScopeTypeModule, sonar.ScopeTypeClassStaticBlock:
		return true
	}
	return false
}

// resolveConstBinding returns the initializer of `node` if it refers to a `const`
// binding declared with a plain identifier pattern (no destructuring) and that binding
// has not been visited already, otherwise nil. Restricting to `const` ensures the
// binding's value is statically equal to the initializer at every read. The variable
// is added to `visited` so mutually-recursive references cannot loop forever.
func resolveConstBinding(
	ctx rule.RuleContext,
	node *ast.Node,
	visited map[*sonar.Variable]struct{},
) *ast.Node {
	variable := sonar.GetVariableFromName(ctx, node.Text(), node)
	if variable == nil {
		return nil
	}
	if _, seen := visited[variable]; seen || len(variable.Defs) != 1 {
		return nil
	}
	def := variable.Defs[0]
	if def.Type != sonar.DefinitionTypeVariable || def.Parent == nil || def.Parent.Kind != ast.KindVariableDeclarationList {
		return nil
	}
	if def.Kind != "const" || def.Node.Name().Kind != ast.KindIdentifier {
		return nil
	}
	// a read that textually precedes its `const` declaration is only a guaranteed temporal-dead-zone
	// violation when it runs in the same execution context as the declaration: reads deferred into a
	// nested function (e.g. a test callback) may execute after the declaration has run, so source
	// order alone can't prove a crash there. Restricting the check to the shared execution context
	// avoids false negatives on such deferred reads while still catching genuine TDZ violations.
	readScope := sonar.GetScope(ctx, node)
	sameExecutionContext := getExecutionContextScope(readScope) == getExecutionContextScope(variable.Scope)
	if sameExecutionContext &&
		utils.TrimNodeTextRange(ctx.SourceFile, node).Pos() < utils.TrimNodeTextRange(ctx.SourceFile, def.Node).Pos() {
		return nil
	}
	visited[variable] = struct{}{}
	return sonar.Init(def.Node)
}
