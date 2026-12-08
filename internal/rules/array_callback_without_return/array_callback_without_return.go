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
// Go translation of SonarJS rules/S3796/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S3796/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so the
//     isRequiredParserServices guard always passes and the rule always runs.
//   - The selector 'CallExpression[callee.type="MemberExpression"]' is
//     KindCallExpression whose unparenthesised callee is a member access. A callee
//     that ends an optional chain, such as `(a?.map)(f)`, is an ESTree
//     ChainExpression and does not match; `import(...)` is an ESTree
//     ImportExpression and is skipped.
//   - `checker.typeToString(returnType) === 'void'` uses typescript-go's
//     TypeToString; for the intrinsic `void` type both print "void".
//   - The TS rule reports a raw message; the Go report uses the rule-local message
//     id "message".

package array_callback_without_return

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: `Add a "return" statement to this callback.`,
	}
}

var methodsWithCallback = map[string]struct{}{
	"every":         {},
	"filter":        {},
	"find":          {},
	"findLast":      {},
	"findIndex":     {},
	"findLastIndex": {},
	"map":           {},
	"flatMap":       {},
	"reduce":        {},
	"reduceRight":   {},
	"some":          {},
	"sort":          {},
	"toSorted":      {},
}

func hasCallBackWithoutReturn(ctx rule.RuleContext, argument *ast.Node) bool {
	typeChecker := ctx.TypeChecker
	t := typeChecker.GetTypeAtLocation(argument)
	signatures := typeChecker.GetCallSignatures(t)
	if len(signatures) == 0 {
		return false
	}
	for _, sig := range signatures {
		if typeChecker.TypeToString(checker.Checker_getReturnTypeOfSignature(typeChecker, sig)) != "void" {
			return false
		}
	}
	return true
}

var ArrayCallbackWithoutReturnRule = rule.Rule{
	Name: "array-callback-without-return",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}

		report := func(argument *ast.Node, parent *ast.Node) {
			switch argument.Kind {
			case ast.KindFunctionExpression, ast.KindArrowFunction:
				ctx.ReportRange(sonar.GetMainFunctionTokenLocation(ctx.SourceFile, argument, parent), buildMessage())
			default:
				ctx.ReportNode(argument, buildMessage())
			}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				memberExpression := sonar.Callee(node)
				if !sonar.IsMemberExpression(memberExpression) || sonar.HasChainExpressionParent(memberExpression) {
					return
				}
				args := node.Arguments()
				object := sonar.MemberObject(memberExpression)
				propName, ok := extractPropName(memberExpression)
				if !ok || len(args) == 0 {
					return
				}

				_, hasCallback := methodsWithCallback[propName]
				if hasCallback &&
					(sonar.IsArray(ctx, object) || sonar.IsTypedArray(ctx, object)) &&
					hasCallBackWithoutReturn(ctx, sonar.Unparen(args[0])) {
					report(sonar.Unparen(args[0]), node)
				} else if sonar.IsMemberExpressionOf(memberExpression, "Array", "from") &&
					len(args) > 1 &&
					hasCallBackWithoutReturn(ctx, sonar.Unparen(args[1])) {
					report(sonar.Unparen(args[1]), node)
				}
			},
		}
	},
}

// extractPropName returns the property name of `a.b` or `a["b"]`; ok is false
// for TS null.
func extractPropName(memberExpression *ast.Node) (string, bool) {
	if sonar.IsDotNotation(memberExpression) {
		return sonar.MemberProperty(memberExpression).Text(), true
	} else if sonar.IsIndexNotation(memberExpression) {
		return sonar.MemberProperty(memberExpression).Text(), true
	}
	return "", false
}
