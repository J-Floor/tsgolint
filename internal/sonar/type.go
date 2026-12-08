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
// Go translation of SonarJS rules/helpers/type.ts (master @ 7d097df4).
// Ported symbols: RuleContext (as rule.RuleContext), isArray, isString, isNumber,
// isTypedArray, isBigIntType, isNumberType, isStringType, isThenable,
// isThenableOrThenableUnion,
// hasThenMethod, isAny, isAnyOrUnknownType, getTypeFromTreeNode, getTypeAsString,
// getSignatureFromCallee, isBooleanLiteralType (internal), isBooleanTrueType,
// isBooleanType, isTypeAlias.
//
// DIVERGENCES:
//   - `services: RequiredParserServices` is `ctx rule.RuleContext`;
//     `esTreeNodeToTSNodeMap.get(node)` is the node itself.
//   - typescript-go represents `true`/`false` as literal types whose value is a Go
//     bool (TypeScript: intrinsic types named "true"/"false"); IsBooleanTrueType
//     reads that value. Same result.
//   - GetTypeAsString uses typescript-go's TypeToString, whose output can differ
//     in details from TypeScript 5's typeToString (e.g. Float32Array<ArrayBuffer>
//     vs Float32Array); rules comparing type strings inherit those differences.
//   - IsTypeAlias takes a TS TypeReference node (ESTree TSTypeReference); `undefined`
//     (no variable) is false. It relies on the scope model of scope.go, where a
//     type alias is a variable with a DefinitionTypeType definition whose Node is the
//     TypeAliasDeclaration. scope.go does not define type parameters (typescript-eslint
//     gives `function f<A>(x: A)` a TypeVariable with a TSTypeParameter definition),
//     so IsTypeAlias walks the ancestors of the reference itself and returns false
//     when one declares a type parameter of the same name (function-like, class,
//     interface, type alias, mapped type). An `infer X` used in the true branch of its
//     conditional type is not detected.
//   - GetSignatureFromCallee must be given a call-like node (CallExpression,
//     NewExpression, TaggedTemplateExpression, Decorator, JSX opening element), as
//     the TS cast to ts.CallLikeExpression assumes; it may return nil.

package sonar

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// IsArray is the Go form of `isArray(node, services)`: the type at node is the
// built-in `Array`.
func IsArray(ctx rule.RuleContext, node *ast.Node) bool {
	t := GetTypeFromTreeNode(ctx, node)
	symbol := t.Symbol()
	return symbol != nil && symbol.Name == "Array"
}

// typedArrayTypes is TYPED_ARRAY_TYPES: the JavaScript typed arrays.
var typedArrayTypes = map[string]struct{}{
	"Int8Array":         {},
	"Uint8Array":        {},
	"Uint8ClampedArray": {},
	"Int16Array":        {},
	"Uint16Array":       {},
	"Int32Array":        {},
	"Uint32Array":       {},
	"Float32Array":      {},
	"Float64Array":      {},
	"BigInt64Array":     {},
	"BigUint64Array":    {},
}

// IsTypedArray is the Go form of `isTypedArray(node, services)`.
func IsTypedArray(ctx rule.RuleContext, node *ast.Node) bool {
	symbol := GetTypeFromTreeNode(ctx, node).Symbol()
	if symbol == nil {
		return false
	}
	_, ok := typedArrayTypes[symbol.Name]
	return ok
}

// IsThenable is the Go form of `isThenable(node, services)`.
func IsThenable(ctx rule.RuleContext, node *ast.Node) bool {
	return HasThenMethod(ctx.TypeChecker.GetTypeAtLocation(node), ctx.TypeChecker)
}

// IsString is the Go form of `isString(node, services)`.
func IsString(ctx rule.RuleContext, node *ast.Node) bool {
	typ := ctx.TypeChecker.GetTypeAtLocation(node)
	return typ.Flags()&checker.TypeFlagsStringLike != 0
}

// IsNumber is the Go form of `isNumber(node, services)`.
func IsNumber(ctx rule.RuleContext, node *ast.Node) bool {
	typ := ctx.TypeChecker.GetTypeAtLocation(node)
	return typ.Flags()&checker.TypeFlagsNumberLike != 0
}

// IsBigIntType is the Go form of `isBigIntType(type)`.
func IsBigIntType(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsBigIntLike != 0
}

// IsNumberType is the Go form of `isNumberType(type)`.
func IsNumberType(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsNumberLike != 0
}

// IsStringType is the Go form of `isStringType(type)`.
func IsStringType(t *checker.Type) bool {
	symbol := t.Symbol()
	return t.Flags()&checker.TypeFlagsStringLike > 0 || (symbol != nil && symbol.Name == "String")
}

// IsThenableOrThenableUnion is the Go form of
// `isThenableOrThenableUnion(node, services)`.
func IsThenableOrThenableUnion(ctx rule.RuleContext, node *ast.Node) bool {
	typeChecker := ctx.TypeChecker
	t := GetTypeFromTreeNode(ctx, node)
	unionTypes := []*checker.Type{t}
	if t.IsUnion() {
		unionTypes = t.Types()
	}
	for _, unionType := range unionTypes {
		if HasThenMethod(unionType, typeChecker) {
			return true
		}
	}
	return false
}

// HasThenMethod is the Go form of `hasThenMethod(type, checker)`.
func HasThenMethod(t *checker.Type, typeChecker *checker.Checker) bool {
	thenProperty := typeChecker.GetPropertyOfType(t, "then")
	if thenProperty == nil {
		return false
	}
	thenType := typeChecker.GetTypeOfSymbol(thenProperty)
	return len(typeChecker.GetCallSignatures(thenType)) > 0
}

// IsAny is the Go form of `isAny(type)`: exactly `any`.
func IsAny(t *checker.Type) bool {
	return t.Flags() == checker.TypeFlagsAny
}

// IsAnyOrUnknownType is the Go form of `isAnyOrUnknownType(type)`.
func IsAnyOrUnknownType(t *checker.Type) bool {
	return t.Flags()&(checker.TypeFlagsAny|checker.TypeFlagsUnknown) != 0
}

// GetTypeFromTreeNode is the Go form of `getTypeFromTreeNode(node, services)`.
func GetTypeFromTreeNode(ctx rule.RuleContext, node *ast.Node) *checker.Type {
	return ctx.TypeChecker.GetTypeAtLocation(node)
}

// GetTypeAsString is the Go form of `getTypeAsString(node, services)`.
func GetTypeAsString(ctx rule.RuleContext, node *ast.Node) string {
	typeChecker := ctx.TypeChecker
	return typeChecker.TypeToString(typeChecker.GetBaseTypeOfLiteralType(GetTypeFromTreeNode(ctx, node)))
}

// GetSignatureFromCallee is the Go form of `getSignatureFromCallee(node, services)`.
func GetSignatureFromCallee(ctx rule.RuleContext, node *ast.Node) *checker.Signature {
	return ctx.TypeChecker.GetResolvedSignature(node)
}

func isBooleanLiteralType(t *checker.Type) bool {
	return t.Flags() == checker.TypeFlagsBooleanLiteral
}

// IsBooleanTrueType is the Go form of `isBooleanTrueType(type)`.
func IsBooleanTrueType(t *checker.Type) bool {
	if !isBooleanLiteralType(t) {
		return false
	}
	value, ok := t.AsLiteralType().Value().(bool)
	return ok && value
}

// IsBooleanType is the Go form of `isBooleanType(type)`.
func IsBooleanType(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsBooleanLike != 0
}

// IsTypeAlias is the Go form of `isTypeAlias(node, context)`: node is a type
// reference `T` (no type arguments, plain identifier) that resolves to a type alias
// declared in the file.
func IsTypeAlias(ctx rule.RuleContext, node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindTypeReference {
		return false
	}
	reference := node.AsTypeReferenceNode()
	if reference.TypeName == nil || reference.TypeName.Kind != ast.KindIdentifier ||
		(reference.TypeArguments != nil && len(reference.TypeArguments.Nodes) > 0) {
		return false
	}
	name := reference.TypeName.Text()
	if isShadowedByTypeParameter(node, name) {
		return false
	}
	scope := GetScope(ctx, node)
	variable := GetVariableFromScope(scope, name)
	if variable == nil {
		return false
	}
	for _, def := range variable.Defs {
		if def.Node != nil && def.Node.Kind == ast.KindTypeAliasDeclaration {
			return true
		}
	}
	return false
}

// isShadowedByTypeParameter reports whether an ancestor of node declares a type
// parameter called name (see the IsTypeAlias DIVERGENCES).
func isShadowedByTypeParameter(node *ast.Node, name string) bool {
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		var parameters []*ast.Node
		switch ancestor.Kind {
		case ast.KindMappedType:
			parameters = []*ast.Node{ancestor.AsMappedTypeNode().TypeParameter}
		case ast.KindClassDeclaration, ast.KindClassExpression, ast.KindInterfaceDeclaration, ast.KindTypeAliasDeclaration:
			parameters = ancestor.TypeParameters()
		default:
			if ancestor.FunctionLikeData() != nil {
				parameters = ancestor.TypeParameters()
			}
		}
		for _, parameter := range parameters {
			if parameter != nil && parameter.Name() != nil && parameter.Name().Text() == name {
				return true
			}
		}
	}
	return false
}
