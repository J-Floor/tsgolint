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
// Go translation of SonarJS rules/S2612/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2612/javascript
//
// DIVERGENCES:
//   - Operands are unparenthesised (ESTree has no ParenthesizedExpression), so a
//     report on `(0o777)` covers `0o777` only. A member expression that ends an
//     optional chain (`fs?.constants.S_IRUSR`) is an ESTree ChainExpression and is
//     not read as a MemberExpression; a callee such as `(fs?.chmod)(x)` is a
//     ChainExpression, so it is not a chmod-like call.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression, and is
//     skipped.
//   - JS number semantics are kept by hand: the TS FS_CONST lookup on a plain object
//     yields `undefined` for an unknown name (reported, as in TS, because
//     `undefined % 8` is NaN and Number.isNaN(undefined) is false) and an
//     Object.prototype member for names such as `toString` (also reported);
//     `a | b` applies ToInt32; Number.parseInt(x, 8) is reimplemented
//     (leading JS whitespace, sign, octal digits only; no digits is NaN).
//   - A numeric literal whose raw text starts with `0` but not `0o` is read with
//     parseInt(raw, 8) like the TS, so legacy `0777` is 511, while `0x1F`, `0b1`,
//     `0O17`, `0.5` and `0e1` give 0 (TS quirk kept). Other numeric literals use
//     jsnum.FromString of the normalised text. A BigInt literal is not a number.
//   - A StringLiteral value is its cooked text; a template literal is not a Literal
//     in ESTree terms (a TemplateLiteral here) and gives null.
//   - Type information is always available, so getFullyQualifiedName works on typed
//     globals (`process`) as well as on `require` aliases; the TS untyped
//     parser resolved only the latter.

package file_permissions

import (
	"math"
	"math/big"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildSafePermissionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "safePermission",
		Description: "Make sure this permission is safe.",
	}
}

var chmodLikeFunction = []string{"chmod", "chmodSync", "fchmod", "fchmodSync", "lchmod", "lchmodSync"}

// fs.constants have these value only when running on linux, we need to hardcode them to be able to test on win
var fsConst = map[string]float64{
	"S_IRWXU": 0o700,
	"S_IRUSR": 0o400,
	"S_IWUSR": 0o200,
	"S_IXUSR": 0o100,
	"S_IRWXG": 0o70,
	"S_IRGRP": 0o40,
	"S_IWGRP": 0o20,
	"S_IXGRP": 0o10,
	"S_IRWXO": 0o7,
	"S_IROTH": 0o4,
	"S_IWOTH": 0o2,
	"S_IXOTH": 0o1,
}

// objectPrototypeNames are the properties a JS plain object inherits: FS_CONST[name]
// is a non-nullish, non-number value for them.
var objectPrototypeNames = map[string]bool{
	"constructor": true, "hasOwnProperty": true, "isPrototypeOf": true,
	"propertyIsEnumerable": true, "toLocaleString": true, "toString": true,
	"valueOf": true, "__proto__": true, "__defineGetter__": true,
	"__defineSetter__": true, "__lookupGetter__": true, "__lookupSetter__": true,
}

// modeKind models the JS value of `number | null` results, including the
// `undefined` / object that a plain-object lookup can produce.
type modeKind int

const (
	modeNull      modeKind = iota // null
	modeUndefined                 // undefined (FS_CONST[unknown])
	modeObject                    // a function / object (FS_CONST['toString'])
	modeNumber                    // a number (possibly NaN)
)

type modeValue struct {
	kind  modeKind
	value float64
}

func nullMode() modeValue { return modeValue{kind: modeNull} }

// truthy is JS truthiness of the value.
func (m modeValue) truthy() bool {
	switch m.kind {
	case modeObject:
		return true
	case modeNumber:
		return m.value != 0 && !math.IsNaN(m.value)
	}
	return false
}

// number is the value as a JS number operand (ToNumber): undefined and objects are NaN.
func (m modeValue) number() float64 {
	if m.kind == modeNumber {
		return m.value
	}
	return math.NaN()
}

var FilePermissionsRule = rule.Rule{
	Name: "file-permissions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		modeFromMemberExpression := func(modeExpr *ast.Node) modeValue {
			object := sonar.MemberObject(modeExpr)
			property := sonar.MemberProperty(modeExpr)
			if sonar.IsMemberExpressionOf(object, "fs", "constants") && sonar.IsIdentifier(property) {
				name := property.Text()
				if v, ok := fsConst[name]; ok {
					return modeValue{kind: modeNumber, value: v}
				}
				if objectPrototypeNames[name] {
					return modeValue{kind: modeObject}
				}
				return modeValue{kind: modeUndefined}
			}
			return nullMode()
		}

		var modeFromExpression func(expr *ast.Node, visited map[*ast.Node]bool) modeValue
		modeFromExpression = func(expr *ast.Node, visited map[*ast.Node]bool) modeValue {
			expr = sonar.Unparen(expr)
			if expr == nil {
				return nullMode()
			}
			if sonar.IsMemberExpression(expr) {
				if sonar.HasChainExpressionParent(expr) {
					return nullMode()
				}
				return modeFromMemberExpression(expr)
			} else if sonar.IsLiteral(expr) {
				return modeFromLiteral(ctx, expr)
			} else if expr.Kind == ast.KindIdentifier {
				usage := sonar.GetUniqueWriteUsage(ctx, expr.Text(), expr)
				if usage != nil && !visited[usage] {
					visited[usage] = true
					return modeFromExpression(usage, visited)
				}
			} else if expr.Kind == ast.KindBinaryExpression {
				binary := expr.AsBinaryExpression()
				if binary.OperatorToken.Kind == ast.KindBarToken {
					leftValue := modeFromExpression(binary.Left, visited)
					rightValue := modeFromExpression(binary.Right, visited)
					if leftValue.truthy() && rightValue.truthy() {
						return modeValue{kind: modeNumber, value: float64(toInt32(leftValue.number()) | toInt32(rightValue.number()))}
					}
				}
			}
			return nullMode()
		}

		checkModeArgument := func(node *ast.Node, moduloTest float64) {
			node = sonar.Unparen(node)
			if node == nil {
				return
			}
			visited := map[*ast.Node]bool{}
			mode := modeFromExpression(node, visited)
			// Number.isNaN is false for undefined and objects; `x % 8 !== n` is true for NaN.
			isNaN := mode.kind == modeNumber && math.IsNaN(mode.value)
			if mode.kind != modeNull && !isNaN && math.Mod(mode.number(), 8) != moduloTest {
				ctx.ReportNode(node, buildSafePermissionMessage())
			}
		}

		argument := func(call *ast.Node, i int) *ast.Node {
			args := call.Arguments()
			if i < len(args) {
				return args[i]
			}
			return nil
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				if isChmodLikeFunction(node) {
					checkModeArgument(argument(node, 0), 0)
					checkModeArgument(argument(node, 1), 0)
				} else if fqn, ok := sonar.GetFullyQualifiedName(ctx, node); ok && fqn == "process.umask" {
					checkModeArgument(argument(node, 0), 7)
				}
			},
		}
	},
}

func isChmodLikeFunction(node *ast.Node) bool {
	callee := sonar.Callee(node)
	if !sonar.IsMemberExpression(callee) || sonar.HasChainExpressionParent(callee) {
		return false
	}
	// to support fs promises we are only checking the name of the function
	return sonar.IsIdentifier(sonar.MemberProperty(callee), chmodLikeFunction...)
}

func modeFromLiteral(ctx rule.RuleContext, modeExpr *ast.Node) modeValue {
	switch modeExpr.Kind {
	case ast.KindStringLiteral:
		return modeValue{kind: modeNumber, value: parseIntOctal(modeExpr.Text())}
	case ast.KindNumericLiteral:
		r := utils.TrimNodeTextRange(ctx.SourceFile, modeExpr)
		raw := ctx.SourceFile.Text()[r.Pos():r.End()]
		// ts parser interprets number starting with 0 as decimal, we need to parse it as octal value
		if strings.HasPrefix(raw, "0") && !strings.HasPrefix(raw, "0o") {
			return modeValue{kind: modeNumber, value: parseIntOctal(raw)}
		}
		return modeValue{kind: modeNumber, value: float64(jsnum.FromString(modeExpr.Text()))}
	}
	return nullMode()
}

// jsWhitespace is the JS WhiteSpace and LineTerminator set trimmed by parseInt.
const jsWhitespace = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

// parseIntOctal is JS `Number.parseInt(s, 8)`.
func parseIntOctal(s string) float64 {
	s = strings.TrimLeft(s, jsWhitespace)
	negative := false
	if strings.HasPrefix(s, "-") {
		negative = true
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '7' {
		end++
	}
	if end == 0 {
		return math.NaN()
	}
	n, _ := new(big.Int).SetString(s[:end], 8)
	f, _ := new(big.Float).SetInt(n).Float64()
	if negative {
		return -f
	}
	return f
}

// toInt32 is the JS ToInt32 abstract operation.
func toInt32(v float64) int32 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	t := math.Mod(math.Trunc(v), 4294967296)
	if t < 0 {
		t += 4294967296
	}
	return int32(uint32(t))
}
