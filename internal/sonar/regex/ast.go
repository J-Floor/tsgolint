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
// Go translation of SonarJS rules/helpers/regex/ast.ts (master @ 7d097df4).
// Ported symbols: isRegExpConstructor, isStringReplaceCall,
// isStringRegexMethodCall, isRegExpWithGlobalThis (internal).
//
// DIVERGENCES:
//   - ESTree has no parentheses: callee, object and argument nodes are read
//     through the sonar accessors (sonar.Callee, sonar.MemberObject,
//     sonar.MemberProperty) or sonar.Unparen before kind tests and type queries.
//   - A parenthesised optional-chain callee (`(s?.replace)(a, b)`,
//     `new (globalThis?.RegExp)(p)`) is an ESTree ChainExpression, not a
//     MemberExpression; sonar.HasChainExpressionParent excludes it.
//   - `call.callee.property.type === 'Identifier'` on a non-computed member is
//     KindIdentifier; a private name (`a.#replace`) is a PrivateIdentifier and is
//     rejected, as in ESTree.

package regex

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// IsRegExpConstructor is the Go form of `isRegExpConstructor(node)`:
// `RegExp(...)`, `new RegExp(...)` or `new globalThis.RegExp(...)` with at least
// one argument.
func IsRegExpConstructor(node *ast.Node) bool {
	if node == nil {
		return false
	}
	return ((node.Kind == ast.KindCallExpression || node.Kind == ast.KindNewExpression) &&
		sonar.Callee(node).Kind == ast.KindIdentifier &&
		sonar.Callee(node).Text() == "RegExp" &&
		len(node.Arguments()) > 0) ||
		isRegExpWithGlobalThis(node)
}

// IsStringReplaceCall is the Go form of `isStringReplaceCall(call, services)`.
func IsStringReplaceCall(call *ast.Node, ctx rule.RuleContext) bool {
	callee := sonar.Callee(call)
	return sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
		sonar.MemberProperty(callee).Kind == ast.KindIdentifier &&
		!sonar.IsComputedMember(callee) &&
		slices.Contains([]string{"replace", "replaceAll"}, sonar.MemberProperty(callee).Text()) &&
		len(call.Arguments()) > 1 &&
		sonar.IsString(ctx, sonar.MemberObject(callee))
}

// IsStringRegexMethodCall is the Go form of `isStringRegexMethodCall(call, services)`.
func IsStringRegexMethodCall(call *ast.Node, ctx rule.RuleContext) bool {
	callee := sonar.Callee(call)
	return sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
		sonar.MemberProperty(callee).Kind == ast.KindIdentifier &&
		!sonar.IsComputedMember(callee) &&
		slices.Contains([]string{"match", "matchAll", "search"}, sonar.MemberProperty(callee).Text()) &&
		len(call.Arguments()) > 0 &&
		sonar.IsString(ctx, sonar.MemberObject(callee)) &&
		sonar.IsString(ctx, sonar.Unparen(call.Arguments()[0]))
}

func isRegExpWithGlobalThis(node *ast.Node) bool {
	if node.Kind != ast.KindNewExpression {
		return false
	}
	callee := sonar.Callee(node)
	return sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
		sonar.IsIdentifier(sonar.MemberObject(callee), "globalThis") &&
		sonar.IsIdentifier(sonar.MemberProperty(callee), "RegExp") &&
		len(node.Arguments()) > 0
}
