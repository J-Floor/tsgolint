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
// Go translation of SonarJS rules/S4790/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4790/javascript
//
// DIVERGENCES:
//   - Rule-local message id "message" (the TS uses a raw `message`).
//   - ESTree parent / slot tests that are written against `MemberExpression`,
//     `CallExpression` and `VariableDeclarator` use the local nodeParent helper,
//     which returns nil (the ESTree ChainExpression parent) when the node ends an
//     optional chain, so `a?.b` ending a chain never matches a Member/CallExpression
//     parent. isTruncationCall also rejects a callee that ends a chain.
//   - ESTree `Literal` is sonar.IsLiteral; coerceLiteralValue switches on the
//     typescript-go literal kinds: string/true/false/BigInt literals are coerced
//     with Number() (jsnum.FromString, BigInt text without its `n` suffix), null is
//     0, numbers use jsnum.FromString(Text()), a regex literal is unknown. A
//     NoSubstitutionTemplateLiteral is an ESTree TemplateLiteral, so it is unknown.
//   - `toLocaleLowerCase()` is strings.ToLower plus the JS full mapping of U+0130
//     (to "i" followed by U+0307), which Go maps to a plain "i".
//   - The TS `StaticValue` union (number | undefined | UNKNOWN_VALUE) is the
//     staticValue struct.
//   - Parameters other than a plain identifier (default value, rest) are not an
//     ESTree Identifier, so isPromiseThenTruncated rejects them.

package hashing

import (
	"math"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: "Make sure this weak hash algorithm is not used in a sensitive context here.",
	}
}

var cryptoUnsecureHashAlgorithms = map[string]struct{}{
	"md2":           {},
	"md4":           {},
	"md5":           {},
	"md6":           {},
	"haval128":      {},
	"hmacmd5":       {},
	"dsa":           {},
	"ripemd":        {},
	"ripemd128":     {},
	"ripemd160":     {},
	"hmacripemd160": {},
	"sha1":          {},
}

var subtleUnsecureHashAlgorithms = map[string]struct{}{"sha-1": {}}

var truncationMethods = map[string]struct{}{"slice": {}, "substring": {}}

// nodeParent is `getNodeParent(node)`: the ESTree parent. A node that ends an
// optional chain has a ChainExpression parent in ESTree, which no caller matches,
// so nil is returned for it.
func nodeParent(node *ast.Node) *ast.Node {
	if sonar.HasChainExpressionParent(sonar.Unparen(node)) {
		return nil
	}
	return sonar.ESTreeParent(node)
}

func toLocaleLowerCase(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, "İ", "i̇"))
}

var HashingRule = rule.Rule{
	Name: "hashing",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		checkUnsecureAlgorithm := func(method *ast.Node, hash *ast.Node, unsecureAlgorithms map[string]struct{}) {
			hashAlgorithm := sonar.GetUniqueWriteUsageOrNode(ctx, hash, false)
			if sonar.IsStringLiteral(hashAlgorithm) {
				if _, ok := unsecureAlgorithms[toLocaleLowerCase(hashAlgorithm.Text())]; ok {
					ctx.ReportNode(method, buildMessage())
				}
			}
		}

		checkNodejsCrypto := func(fqn string, ok bool, node *ast.Node) {
			// crypto#createHash
			callee, args := sonar.Callee(node), node.Arguments()
			if ok && fqn == "crypto.createHash" && !isDigestTruncated(ctx, node) {
				checkUnsecureAlgorithm(callee, args[0], cryptoUnsecureHashAlgorithms)
			}
		}

		checkSubtleCrypto := func(fqn string, ok bool, node *ast.Node) {
			// crypto.subtle#digest
			callee, args := sonar.Callee(node), node.Arguments()
			if ok && fqn == "crypto.subtle.digest" && !isSubtleDigestTruncated(ctx, node) {
				checkUnsecureAlgorithm(callee, args[0], subtleUnsecureHashAlgorithms)
			}
		}

		return rule.RuleListeners{
			// 'CallExpression[arguments.length > 0]'
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword || len(node.Arguments()) == 0 {
					return
				}
				fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
				checkNodejsCrypto(fqn, ok, node)
				checkSubtleCrypto(fqn, ok, node)
			},
		}
	},
}

// A truncated digest cannot serve password storage, signing, or integrity checks - those all need the
// full output - so the use is non-cryptographic (short identifier, cache key, ETag).
func isDigestTruncated(ctx rule.RuleContext, createHashCall *ast.Node) bool {
	node := createHashCall
	var digestCall *ast.Node

	for {
		parent := nodeParent(node)
		if parent == nil || !sonar.IsMemberExpression(parent) || sonar.MemberObject(parent) != node {
			break
		}
		grandParent := nodeParent(parent)
		if grandParent == nil || grandParent.Kind != ast.KindCallExpression || sonar.Callee(grandParent) != parent {
			break
		}
		methodName := ""
		if property := sonar.MemberProperty(parent); sonar.IsIdentifier(property) {
			methodName = property.Text()
		}
		if digestCall != nil && isTruncationCall(ctx, grandParent) {
			return true
		}
		if methodName == "digest" {
			digestCall = grandParent
		}
		node = grandParent
	}

	return digestCall != nil && isBoundToTruncatedReference(ctx, digestCall)
}

// Only suppress when every read of the bound digest is truncated - otherwise a mixed-use binding
// (one full + one sliced) would silently silence the sensitive use. Write refs are skipped: the
// declarator init is itself a write and reassignments don't consume the value.
func isBoundToTruncatedReference(ctx rule.RuleContext, initNode *ast.Node) bool {
	declarator := nodeParent(initNode)
	if declarator == nil || declarator.Kind != ast.KindVariableDeclaration ||
		sonar.Init(declarator) != initNode ||
		!sonar.IsIdentifier(declarator.Name()) {
		return false
	}
	id := declarator.Name()
	variable := sonar.GetVariableFromName(ctx, id.Text(), id)
	return variable != nil && hasOnlyTruncatedReads(ctx, variable)
}

func hasOnlyTruncatedReads(ctx rule.RuleContext, variable *sonar.Variable) bool {
	reads := []*sonar.Reference{}
	for _, ref := range variable.References {
		if ref.IsRead() {
			reads = append(reads, ref)
		}
	}
	if len(reads) == 0 {
		return false
	}
	for _, ref := range reads {
		if !isIdentifierTruncated(ctx, ref.Identifier) {
			return false
		}
	}
	return true
}

// crypto.subtle.digest(...) returns Promise<ArrayBuffer>. Truncation can happen via .then callback,
// after await on a binding, or immediately on the awaited value.
func isSubtleDigestTruncated(ctx rule.RuleContext, digestCall *ast.Node) bool {
	if isPromiseThenTruncated(ctx, digestCall) {
		return true
	}
	parent := nodeParent(digestCall)
	valueNode := digestCall
	if parent != nil && parent.Kind == ast.KindAwaitExpression {
		valueNode = parent
	}
	return isIdentifierTruncated(ctx, valueNode) || isBoundToTruncatedReference(ctx, valueNode)
}

func isPromiseThenTruncated(ctx rule.RuleContext, digestCall *ast.Node) bool {
	member := nodeParent(digestCall)
	if member == nil || !sonar.IsMemberExpression(member) ||
		sonar.MemberObject(member) != digestCall ||
		!sonar.IsIdentifier(sonar.MemberProperty(member), "then") {
		return false
	}
	thenCall := nodeParent(member)
	if thenCall == nil || thenCall.Kind != ast.KindCallExpression ||
		sonar.Callee(thenCall) != member ||
		len(thenCall.Arguments()) == 0 {
		return false
	}
	callback := sonar.Unparen(thenCall.Arguments()[0])
	if callback.Kind != ast.KindArrowFunction && callback.Kind != ast.KindFunctionExpression {
		return false
	}
	params := callback.Parameters()
	if len(params) == 0 {
		return false
	}
	// ESTree: params[0] must be a plain Identifier (not AssignmentPattern / RestElement / pattern)
	paramDecl := params[0].AsParameterDeclaration()
	if paramDecl.DotDotDotToken != nil || paramDecl.Initializer != nil || !sonar.IsIdentifier(paramDecl.Name()) {
		return false
	}
	param := paramDecl.Name()
	variable := sonar.GetVariableFromName(ctx, param.Text(), param)
	return variable != nil && hasOnlyTruncatedReads(ctx, variable)
}

func isIdentifierTruncated(ctx rule.RuleContext, identifier *ast.Node) bool {
	parent := nodeParent(identifier)
	if parent == nil || !sonar.IsMemberExpression(parent) || sonar.MemberObject(parent) != identifier {
		return false
	}
	grandParent := nodeParent(parent)
	return grandParent != nil &&
		grandParent.Kind == ast.KindCallExpression &&
		sonar.Callee(grandParent) == parent &&
		isTruncationCall(ctx, grandParent)
}

type staticValueKind int

const (
	staticValueUnknown staticValueKind = iota
	staticValueUndefined
	staticValueNumber
)

// StaticValue = number | undefined | UNKNOWN_VALUE
type staticValue struct {
	kind staticValueKind
	num  float64
}

var unknownValue = staticValue{kind: staticValueUnknown}
var undefinedValue = staticValue{kind: staticValueUndefined}

func numberValue(n float64) staticValue {
	return staticValue{kind: staticValueNumber, num: n}
}

type substringKind int

const (
	substringZero substringKind = iota
	substringLength
	substringOther
)

// Treat `slice` / `substring` as truncation unless the argument pattern obviously preserves the
// whole output. This keeps named constants and unresolved bounds in scope while excluding simple
// no-op forms like `.slice()`, `.slice(0, undefined)`, or `.substring('foo')`. Other shortening
// helpers (`substr`, `at`, `charAt`, `subarray`, transform-based extraction, etc.) are
// intentionally left out here to keep this PR scoped to the existing `slice` / `substring` idiom.
func isTruncationCall(ctx rule.RuleContext, call *ast.Node) bool {
	callee := sonar.Callee(call)
	if !sonar.IsMemberExpression(callee) || sonar.HasChainExpressionParent(callee) ||
		!sonar.IsIdentifier(sonar.MemberProperty(callee)) {
		return false
	}
	method := sonar.MemberProperty(callee).Text()
	if _, ok := truncationMethods[method]; !ok {
		return false
	}
	return !isObviouslyFullOutput(ctx, method, call.Arguments())
}

func isObviouslyFullOutput(ctx rule.RuleContext, method string, args []*ast.Node) bool {
	if len(args) == 0 {
		return true
	}
	if method == "slice" {
		return isSliceFullOutput(ctx, args)
	}
	return isSubstringFullOutput(ctx, args)
}

func isSliceFullOutput(ctx rule.RuleContext, args []*ast.Node) bool {
	if !isSliceNoOpStart(resolveStaticValue(ctx, args[0])) {
		return false
	}
	return len(args) == 1 || isSliceFullOutputEnd(resolveStaticValue(ctx, args[1]))
}

func isSubstringFullOutput(ctx rule.RuleContext, args []*ast.Node) bool {
	startKind := getSubstringStartKind(resolveStaticValue(ctx, args[0]))
	if len(args) == 1 {
		return startKind == substringZero
	}
	endKind := getSubstringEndKind(resolveStaticValue(ctx, args[1]))
	return (startKind == substringZero && endKind == substringLength) ||
		(startKind == substringLength && endKind == substringZero)
}

func isSliceNoOpStart(value staticValue) bool {
	return value.kind == staticValueUndefined ||
		(value.kind == staticValueNumber && (value.num == 0 || math.IsNaN(value.num)))
}

func isSliceFullOutputEnd(value staticValue) bool {
	return value.kind == staticValueUndefined ||
		(value.kind == staticValueNumber && math.IsInf(value.num, 1))
}

func getSubstringStartKind(value staticValue) substringKind {
	if value.kind == staticValueUndefined {
		return substringZero
	}
	if value.kind == staticValueNumber {
		if math.IsInf(value.num, 1) {
			return substringLength
		}
		if value.num <= 0 || math.IsNaN(value.num) {
			return substringZero
		}
	}
	return substringOther
}

func getSubstringEndKind(value staticValue) substringKind {
	if value.kind == staticValueUndefined {
		return substringLength
	}
	if value.kind == staticValueNumber {
		if math.IsInf(value.num, 1) {
			return substringLength
		}
		if value.num <= 0 || math.IsNaN(value.num) {
			return substringZero
		}
	}
	return substringOther
}

func resolveStaticValue(ctx rule.RuleContext, node *ast.Node) staticValue {
	if node.Kind == ast.KindSpreadElement {
		return unknownValue
	}
	return getStaticValue(sonar.GetUniqueWriteUsageOrNode(ctx, node, true))
}

func getStaticValue(node *ast.Node) staticValue {
	if sonar.IsLiteral(node) {
		return coerceLiteralValue(node)
	}
	if node.Kind == ast.KindIdentifier {
		return getIdentifierStaticValue(node)
	}
	if node.Kind == ast.KindPrefixUnaryExpression {
		operator := node.AsPrefixUnaryExpression().Operator
		if operator == ast.KindPlusToken || operator == ast.KindMinusToken {
			return getUnaryStaticValue(node)
		}
	}
	return unknownValue
}

func getIdentifierStaticValue(node *ast.Node) staticValue {
	switch node.Text() {
	case "undefined":
		return undefinedValue
	case "Infinity":
		return numberValue(math.Inf(1))
	case "NaN":
		return numberValue(math.NaN())
	default:
		return unknownValue
	}
}

func getUnaryStaticValue(node *ast.Node) staticValue {
	unary := node.AsPrefixUnaryExpression()
	value := getStaticValue(sonar.Unparen(unary.Operand))
	if value.kind == staticValueUnknown {
		return unknownValue
	}
	if value.kind == staticValueUndefined {
		return numberValue(math.NaN())
	}
	if unary.Operator == ast.KindPlusToken {
		return value
	}
	return numberValue(-value.num)
}

func coerceLiteralValue(node *ast.Node) staticValue {
	switch node.Kind {
	case ast.KindNumericLiteral, ast.KindStringLiteral:
		return numberValue(float64(jsnum.FromString(node.Text())))
	case ast.KindBigIntLiteral:
		return numberValue(float64(jsnum.FromString(strings.TrimSuffix(node.Text(), "n"))))
	case ast.KindTrueKeyword:
		return numberValue(1)
	case ast.KindFalseKeyword:
		return numberValue(0)
	case ast.KindNullKeyword:
		return numberValue(0)
	default:
		return unknownValue
	}
}
