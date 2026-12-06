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
// Go translation of SonarJS rules/S3800/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S3800/javascript
//
// DIVERGENCES:
//   - Types are computed by typescript-go (TS 7). typeToString and
//     typeToTypeNode output can differ from TypeScript 5 in details; prettyPrint
//     and isTypedArray inherit those differences.
//   - signature.getJsDocTags() is replaced by a local walk over the declaration's
//     JSDoc comment locations (ast.GetNextJSDocCommentLocation): for each
//     location, the tags of its last JSDoc comment, as TypeScript's
//     getJSDocCommentsAndTags / filterOwnedJSDocTags keep them. TypeScript's
//     fallback that inherits tags from a base class member when the declaration
//     has none (findBaseOfDeclaration) is NOT ported: an overriding method without
//     JSDoc whose base method has `@returns` is reported here and not in TS.
//   - isASanitationFunction destructures `types` from the signature's return
//     type. If that type is not a union, the TS rule throws a TypeError (this does
//     not happen in practice: hasMultipleReturnTypes already requires a union base
//     type). The Go code returns false.
//   - `:function` listeners are registered on every function-like TS kind and
//     guarded with sonar.IsFunctionNode (bodiless overloads are skipped, as ESLint
//     never visits them as functions). A method's FunctionExpression is the method
//     node (CONTRACT.md).
//   - tsgolint always provides type information. The SonarJS case "not raised
//     without type information" (DefaultParserRuleTester) is kept as a skipped case.

package function_return_type

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

type functionScope struct {
	returnStatements []*ast.Node
}

func (s *functionScope) getReturnStatements() []*ast.Node {
	return slices.Clone(s.returnStatements)
}

func (s *functionScope) addReturnStatement(node *ast.Node) {
	s.returnStatements = append(s.returnStatements, node)
}

func isASanitationFunction(signature *checker.Signature, typeChecker *checker.Checker) bool {
	returnType := typeChecker.GetReturnTypeOfSignature(signature)
	if !returnType.IsUnion() {
		// TS: `types` is undefined and `types.length` throws (see DIVERGENCES).
		return false
	}
	types := returnType.Types()

	return len(types) == 2 && slices.ContainsFunc(types, sonar.IsBooleanTrueType) &&
		slices.ContainsFunc(types, sonar.IsStringType)
}

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "differentReturnTypes",
		Description: "Refactor this function to always return the same type.",
	}
}

var FunctionReturnTypeRule = rule.Rule{
	Name: "function-return-type",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		var scopes []*functionScope

		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}

		typeChecker := ctx.TypeChecker

		onFunctionExit := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) {
				return
			}
			returnStatements := scopes[len(scopes)-1].getReturnStatements()
			scopes = scopes[:len(scopes)-1]
			if slices.ContainsFunc(returnStatements, func(retStmt *ast.Node) bool {
				argument := returnArgument(retStmt)
				return argument != nil && argument.Kind == ast.KindThisKeyword
			}) {
				return
			}
			signature := typeChecker.GetSignatureFromDeclaration(node)
			if signature != nil && hasMultipleReturnTypes(signature, typeChecker, ctx.SourceFile) {
				if isASanitationFunction(signature, typeChecker) {
					return
				}

				// Exclude null-like and any-typed returns; any-typed returns come from external/unknown
				// functions whose signature is unavailable and cannot contribute to type inconsistency.
				var stmts []*ast.Node
				for _, retStmt := range returnStatements {
					t := sonar.GetTypeFromTreeNode(ctx, returnArgument(retStmt))
					if !isNullLike(t) && !sonar.IsAny(t) {
						stmts = append(stmts, retStmt)
					}
				}
				stmtsTypes := make([]*checker.Type, 0, len(stmts))
				for _, retStmt := range stmts {
					stmtsTypes = append(stmtsTypes, sonar.GetTypeFromTreeNode(ctx, returnArgument(retStmt)))
				}
				stmtCategories := make([]string, 0, len(stmtsTypes))
				for _, t := range stmtsTypes {
					stmtCategories = append(stmtCategories, prettyPrint(t, typeChecker))
				}
				if len(distinct(stmtCategories)) <= 1 {
					return
				}
				loc := sonar.GetMainFunctionTokenLocation(ctx.SourceFile, node, sonar.GetParent(ctx, node))
				secondaryLocations := make([]sonar.IssueLocation, 0, len(stmts))
				for i, stmt := range stmts {
					secondaryLocations = append(secondaryLocations,
						sonar.ToSecondaryLocation(ctx.SourceFile, stmt, "Returns "+prettyPrint(stmtsTypes[i], typeChecker)))
				}
				sonar.Report(
					ctx,
					sonar.ReportDescriptor{
						Message: buildMessage(),
						Loc:     &loc,
					},
					secondaryLocations,
				)
			}
		}

		onFunctionEnter := func(node *ast.Node) {
			if !sonar.IsFunctionNode(node) {
				return
			}
			scopes = append(scopes, &functionScope{})
		}

		listeners := rule.RuleListeners{
			ast.KindReturnStatement: func(node *ast.Node) {
				if len(scopes) > 0 && returnArgument(node) != nil {
					sonar.Last(scopes).addReturnStatement(node)
				}
			},
			ast.KindEndOfFile: func(node *ast.Node) {
				// 'Program:exit'
				scopes = nil
			},
		}
		for _, kind := range []ast.Kind{
			ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
			ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor,
		} {
			listeners[kind] = onFunctionEnter
			listeners[rule.ListenerOnExit(kind)] = onFunctionExit
		}
		return listeners
	},
}

// returnArgument is ESTree `ReturnStatement.argument` (parentheses skipped).
func returnArgument(retStmt *ast.Node) *ast.Node {
	return sonar.Unparen(retStmt.Expression())
}

func hasMultipleReturnTypes(signature *checker.Signature, typeChecker *checker.Checker, file *ast.SourceFile) bool {
	returnType := typeChecker.GetBaseTypeOfLiteralType(typeChecker.GetReturnTypeOfSignature(signature))
	return isMixingTypes(returnType, typeChecker) && !hasReturnTypeJSDoc(signature, file)
}

func isMixingTypes(t *checker.Type, typeChecker *checker.Checker) bool {
	if !t.IsUnion() {
		return false
	}
	var printed []string
	for _, tp := range t.Types() {
		if !isNullLike(tp) {
			printed = append(printed, prettyPrint(tp, typeChecker))
		}
	}
	return len(distinct(printed)) > 1
}

// hasReturnTypeJSDoc is `signature.getJsDocTags().some(tag => ['return', 'returns'].includes(tag.name))`.
func hasReturnTypeJSDoc(signature *checker.Signature, file *ast.SourceFile) bool {
	declaration := signature.Declaration()
	if declaration == nil {
		return false
	}
	for _, tag := range declarationJSDocTags(declaration, file) {
		tagName := tag.TagName()
		if tagName != nil && (tagName.Text() == "return" || tagName.Text() == "returns") {
			return true
		}
	}
	return false
}

// declarationJSDocTags collects, along the JSDoc comment locations of declaration
// (the declaration itself, then its variable declaration / statement, property
// assignment, ... hosts), the tags of the last JSDoc comment of each location.
func declarationJSDocTags(declaration *ast.Node, file *ast.SourceFile) []*ast.Node {
	var tags []*ast.Node
	for current := declaration; current != nil; current = ast.GetNextJSDocCommentLocation(current) {
		jsdocs := current.JSDoc(file)
		if len(jsdocs) == 0 {
			continue
		}
		lastJSDoc := jsdocs[len(jsdocs)-1].AsJSDoc()
		if lastJSDoc.Tags != nil {
			tags = append(tags, lastJSDoc.Tags.Nodes...)
		}
	}
	return tags
}

func isObjectLikeType(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsObject != 0
}

// distinct is `arr.filter((val, i, arr) => arr.indexOf(val) === i)`.
func distinct(values []string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !slices.Contains(result, value) {
			result = append(result, value)
		}
	}
	return result
}

func prettyPrint(t *checker.Type, typeChecker *checker.Checker) string {
	if t.Flags()&checker.TypeFlagsUnionOrIntersection != 0 {
		delimiter := " & "
		if t.IsUnion() {
			delimiter = " | "
		}
		printed := make([]string, 0, len(t.Types()))
		for _, tp := range t.Types() {
			printed = append(printed, prettyPrint(tp, typeChecker))
		}
		return strings.Join(distinct(printed), delimiter)
	}
	typeNode := typeChecker.TypeToTypeNode(t, nil, 0, nil)
	if typeNode != nil {
		if ast.IsFunctionTypeNode(typeNode) {
			return "function"
		}
		if ast.IsArrayTypeNode(typeNode) || isTypedArray(t, typeChecker) {
			return "array"
		}
	}
	if isObjectLikeType(t) {
		return "object"
	}
	return typeChecker.TypeToString(typeChecker.GetBaseTypeOfLiteralType(t))
}

func isTypedArray(t *checker.Type, typeChecker *checker.Checker) bool {
	typeAsString := typeChecker.TypeToString(t)
	// Since TS 5.7 typed arrays include the type of the elements in the string, eg. Float32Array<any>
	if strings.HasSuffix(typeAsString, "Array") {
		return true
	}

	if !strings.HasSuffix(typeAsString, ">") {
		return false
	}

	genericStart := strings.LastIndex(typeAsString, "<")
	return genericStart > 0 &&
		strings.HasSuffix(typeAsString[:genericStart], "Array") &&
		!strings.Contains(typeAsString[genericStart+1:len(typeAsString)-1], ">")
}

func isNullLike(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsNull != 0 ||
		t.Flags()&checker.TypeFlagsVoid != 0 ||
		t.Flags()&checker.TypeFlagsUndefined != 0
}
