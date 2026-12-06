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
// Go translation of SonarJS rules/S2201/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2201
//
// DIVERGENCES:
//   - ESTree wraps an optional call (`arr?.map(f);`) in a ChainExpression, so its
//     parent is not an ExpressionStatement and the TS rule never reports it. The Go
//     rule reproduces this with sonar.HasChainExpressionParent. A parenthesised
//     optional callee (`(arr?.map)(f);`) is an ESTree ChainExpression, not a
//     MemberExpression; sonar.HasChainExpressionParent on the callee excludes it.
//   - typeToString / typeToTypeNode come from typescript-go (TS 7). Their output can
//     differ from TypeScript 5 in details; only the strings "number" / "string" and
//     the FunctionType kind are compared, so differences are unlikely.
//   - containsAssignment walks sonar.ChildrenOf (TS-shaped children). A method,
//     accessor or constructor is one TS node that stands for ESTree's
//     MethodDefinition/Property plus its FunctionExpression value: the Go walk visits
//     its name (computed key) and decorators, as ESTree does before the
//     FunctionExpression boundary, and stops at the rest.
//   - An `=` BinaryExpression that is an element default of a destructuring target
//     (`for ([a = 1] of xs)`) is an ESTree AssignmentPattern, not an
//     AssignmentExpression; the Go walk excludes it. Every other `=` / compound /
//     logical assignment is an AssignmentExpression, as in ESTree.

package no_ignored_return

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func set(values ...string) map[string]struct{} {
	m := make(map[string]struct{}, len(values))
	for _, v := range values {
		m[v] = struct{}{}
	}
	return m
}

var methodsWithoutSideEffects = map[string]map[string]struct{}{
	"array": set(
		"concat",
		"includes",
		"join",
		"slice",
		"indexOf",
		"lastIndexOf",
		"entries",
		"filter",
		"findIndex",
		"findLast",
		"findLastIndex",
		"keys",
		"map",
		"values",
		"find",
		"reduce",
		"reduceRight",
		"toString",
		"toLocaleString",
	),
	"date": set(
		"getDate",
		"getDay",
		"getFullYear",
		"getHours",
		"getMilliseconds",
		"getMinutes",
		"getMonth",
		"getSeconds",
		"getTime",
		"getTimezoneOffset",
		"getUTCDate",
		"getUTCDay",
		"getUTCFullYear",
		"getUTCHours",
		"getUTCMilliseconds",
		"getUTCMinutes",
		"getUTCMonth",
		"getUTCSeconds",
		"getYear",
		"toDateString",
		"toISOString",
		"toJSON",
		"toGMTString",
		"toLocaleDateString",
		"toLocaleTimeString",
		"toTimeString",
		"toUTCString",
		"toString",
		"toLocaleString",
	),
	"math": set(
		"abs",
		"E",
		"LN2",
		"LN10",
		"LOG2E",
		"LOG10E",
		"PI",
		"SQRT1_2",
		"SQRT2",
		"abs",
		"acos",
		"acosh",
		"asin",
		"asinh",
		"atan",
		"atanh",
		"atan2",
		"cbrt",
		"ceil",
		"clz32",
		"cos",
		"cosh",
		"exp",
		"expm1",
		"floor",
		"fround",
		"hypot",
		"imul",
		"log",
		"log1p",
		"log10",
		"log2",
		"max",
		"min",
		"pow",
		"random",
		"round",
		"sign",
		"sin",
		"sinh",
		"sqrt",
		"tan",
		"tanh",
		"trunc",
	),
	"number": set("toExponential", "toFixed", "toPrecision", "toLocaleString", "toString"),
	"regexp": set("test", "toString"),
	"string": set(
		"charAt",
		"charCodeAt",
		"codePointAt",
		"concat",
		"includes",
		"endsWith",
		"indexOf",
		"lastIndexOf",
		"localeCompare",
		"match",
		"normalize",
		"padEnd",
		"padStart",
		"repeat",
		"replace",
		"search",
		"slice",
		"split",
		"startsWith",
		"substr",
		"substring",
		"toLocaleLowerCase",
		"toLocaleUpperCase",
		"toLowerCase",
		"toUpperCase",
		"trim",
		"length",
		"toString",
		"valueOf",

		// HTML wrapper methods
		"anchor",
		"big",
		"blink",
		"bold",
		"fixed",
		"fontcolor",
		"fontsize",
		"italics",
		"link",
		"small",
		"strike",
		"sub",
		"sup",
	),
}

func buildUseForEachMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useForEach",
		Description: `Consider using "forEach" instead of "map" as its return value is not being used here.`,
	}
}

func buildReturnValueMustBeUsedMessage(methodName string) rule.RuleMessage {
	return rule.RuleMessage{
		Id: "returnValueMustBeUsed",
		Description: sonar.ExpandMessage(`The return value of "{{methodName}}" must be used.`,
			sonar.MessageData{Key: "methodName", Value: methodName}),
	}
}

var NoIgnoredReturnRule = rule.Rule{
	Name: "no-ignored-return",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				call := node
				callee := sonar.Callee(call)
				// `import(...)` is an ESTree ImportExpression, not a CallExpression.
				if callee.Kind == ast.KindImportKeyword {
					return
				}
				// ESTree: a parenthesised optional chain `(a?.b)(x)` is a ChainExpression callee.
				if sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) {
					// ESTree: an optional call sits below a ChainExpression.
					if sonar.HasChainExpressionParent(node) {
						return
					}
					parent := sonar.ESTreeParent(node)
					if parent != nil && parent.Kind == ast.KindExpressionStatement {
						methodName := scanner.GetSourceTextOfNodeFromSourceFile(ctx.SourceFile, sonar.MemberProperty(callee), false)
						objectType := ctx.TypeChecker.GetTypeAtLocation(sonar.MemberObject(callee))
						if !hasSideEffect(ctx, methodName, objectType) &&
							!isReplaceWithCallback(ctx, methodName, call.Arguments()) &&
							!isFindWithAssignmentCallback(methodName, call.Arguments()) {
							ctx.ReportNode(node, reportMessage(methodName))
						}
					}
				}
			},
		}
	},
}

func isReplaceWithCallback(ctx rule.RuleContext, methodName string, callArguments []*ast.Node) bool {
	if methodName == "replace" && len(callArguments) > 1 {
		t := sonar.GetTypeFromTreeNode(ctx, sonar.Unparen(callArguments[1]))
		// TS: typeToTypeNode(type, undefined, undefined), i.e. NodeBuilderFlags.None.
		typeNode := ctx.TypeChecker.TypeToTypeNode(t, nil, 0, nil)

		return typeNode != nil && typeNode.Kind == ast.KindFunctionType
	}
	return false
}

// Early-exit array methods currently in METHODS_WITHOUT_SIDE_EFFECTS['array']
var earlyExitArrayMethods = set("find", "findIndex", "findLast", "findLastIndex")

// isFindWithAssignmentCallback returns true if the call is an early-exit array
// method whose first argument is an inline function containing an
// AssignmentExpression. Such callbacks intentionally assign to outer variables to
// exploit early-exit behavior, making the return value unused by design.
func isFindWithAssignmentCallback(methodName string, callArguments []*ast.Node) bool {
	if _, ok := earlyExitArrayMethods[methodName]; !ok || len(callArguments) == 0 {
		return false
	}
	callback := sonar.Unparen(callArguments[0])
	if callback.Kind != ast.KindArrowFunction && callback.Kind != ast.KindFunctionExpression {
		return false
	}
	return containsAssignment(callback.Body())
}

// isFunctionBoundary is FUNCTION_BOUNDARIES.has(node.type): FunctionExpression,
// ArrowFunctionExpression, FunctionDeclaration.
func isFunctionBoundary(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindArrowFunction, ast.KindFunctionDeclaration:
		return true
	}
	return false
}

// containsAssignment recursively checks if an AST node contains an
// AssignmentExpression, using childrenOf for complete traversal. Stops at nested
// function boundaries so assignments in inner closures do not suppress the issue.
func containsAssignment(node *ast.Node) bool {
	if isESTreeAssignmentExpression(node) {
		return true
	}
	if isFunctionBoundary(node) {
		return false
	}
	switch node.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		// ESTree MethodDefinition / Property: key and decorators are visited, the
		// FunctionExpression value is a boundary.
		for _, child := range sonar.ChildrenOf(node) {
			if child == node.Name() || child.Kind == ast.KindDecorator {
				if containsAssignment(child) {
					return true
				}
			}
		}
		return false
	}
	for _, child := range sonar.ChildrenOf(node) {
		if containsAssignment(child) {
			return true
		}
	}
	return false
}

// isESTreeAssignmentExpression is `node.type === 'AssignmentExpression'`: an
// assignment BinaryExpression that is not a destructuring default (ESTree
// AssignmentPattern).
func isESTreeAssignmentExpression(node *ast.Node) bool {
	if !sonar.IsAssignmentExpression(node) {
		return false
	}
	parent := node.Parent
	if parent == nil || node.AsBinaryExpression().OperatorToken.Kind != ast.KindEqualsToken {
		return true
	}
	switch parent.Kind {
	case ast.KindArrayLiteralExpression:
		return !sonar.IsDestructuringPattern(parent)
	case ast.KindPropertyAssignment:
		return !(parent.AsPropertyAssignment().Initializer == node && sonar.IsDestructuringPattern(parent.Parent))
	}
	return true
}

func reportMessage(methodName string) rule.RuleMessage {
	if methodName == "map" {
		return buildUseForEachMessage()
	}
	return buildReturnValueMustBeUsedMessage(methodName)
}

func hasSideEffect(ctx rule.RuleContext, methodName string, objectType *checker.Type) bool {
	typeAsString, ok := typeToString(ctx, objectType)
	if ok {
		methods, found := methodsWithoutSideEffects[typeAsString]
		if !found {
			return true
		}
		_, has := methods[methodName]
		return !has
	}
	return true
}

func typeToString(ctx rule.RuleContext, tp *checker.Type) (string, bool) {
	typechecker := ctx.TypeChecker

	baseType := typechecker.GetBaseTypeOfLiteralType(tp)
	typeAsString := typechecker.TypeToString(baseType)
	if typeAsString == "number" || typeAsString == "string" {
		return typeAsString, true
	}

	symbol := tp.Symbol()
	if symbol != nil {
		name := symbol.Name
		switch name {
		case "Array":
			return "array", true
		case "Date":
			return "date", true
		case "Math":
			return "math", true
		case "RegExp":
			return "regexp", true
		}
	}

	return "", false
}
