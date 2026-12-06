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
// Go translation of SonarJS rules/S5845/rule.ts at commit 7d097df4.
// https://sonarsource.github.io/rspec/#/rspec/S5845/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint, so the "does not report
//     without type information" behaviour (isRequiredParserServices false) never
//     occurs; the rule always runs.
//   - The `{{actual}}` / `{{expected}}` message values come from typescript-go's
//     TypeToString, whose formatting may differ in details from TypeScript 5's
//     typeToString (sonar CONTRACT.md section 11).
//   - Test globals (`expect`, `cy`, `assert`) are matched by name and imports are
//     resolved through sonar's AST scope model, so no @types/vitest, @types/chai,
//     @types/mocha ... declarations are needed. Library availability through
//     project dependencies reads package.json names only (sonar dependencies.go).
//     Where the checker resolves a global `assert` to a .d.ts (e.g. @types/node in
//     the program), the Node.js assert branch of extractTestAssertion behaves
//     differently from ESLint (see sonar/testing/assertions.go DIVERGENCES).
//   - typescript-go has no ChainExpression: getRootIdentifier walks through
//     parentheses instead (the accessors skip them), and getMonkeyPatchedReceiver
//     treats an outermost optional chain reached as a child as a ChainExpression
//     (sonar.HasChainExpressionParent).
//   - The CallExpression listener skips `import(...)` (an ImportExpression in ESTree).
//   - Variable lookups use sonar's scope model, which records value references only
//     (CONTRACT.md section 4), the same references whose writes ESLint checks here.

package no_incompatible_assertion_types

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
)

const incompatibleStaticTypesMessage = "Review this equality assertion: the compared expressions have incompatible static types (\"{{actual}}\" and \"{{expected}}\")."

func buildIncompatibleStaticTypesMessage(actual string, expected string) rule.RuleMessage {
	return rule.RuleMessage{
		Id: "incompatibleStaticTypes",
		Description: sonar.ExpandMessage(incompatibleStaticTypesMessage,
			sonar.MessageData{Key: "actual", Value: actual},
			sonar.MessageData{Key: "expected", Value: expected},
		),
	}
}

type primitiveCategory string

const (
	categoryString    primitiveCategory = "string"
	categoryNumber    primitiveCategory = "number"
	categoryBoolean   primitiveCategory = "boolean"
	categoryBigInt    primitiveCategory = "bigint"
	categorySymbol    primitiveCategory = "symbol"
	categoryNull      primitiveCategory = "null"
	categoryUndefined primitiveCategory = "undefined"
	categoryObject    primitiveCategory = "object"
	// categoryNone stands for TS null (indeterminate type).
	categoryNone primitiveCategory = ""
)

var NoIncompatibleAssertionTypesRule = rule.Rule{
	Name: "no-incompatible-assertion-types",
	/*
	 * High-level idea:
	 * - only run when the parser provides type information;
	 * - only analyse strict and deep equality assertions;
	 * - reduce both assertion operands to broad primitive families instead of comparing exact
	 *   TypeScript types, because the rule is meant to highlight incompatible static typings on
	 *   equality checks rather than to model all runtime equality behavior;
	 * - stay conservative whenever the type is imprecise (`any`, `unknown`, type parameters, etc.),
	 *   or when a mutable identifier may have been reassigned to a different family.
	 */
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}

		typeChecker := ctx.TypeChecker
		monkeyPatchedReceivers := map[*sonar.Variable]struct{}{}

		// Expressions that are not rooted in a mutable local binding can rely directly on the
		// expression type at the assertion site:
		//   expect(getCount()).toBe('1');
		//   expect(Number(title)).toBe('1');
		//
		// Bare identifiers and member expressions rooted in an identifier need one extra guard.
		// `getTypeAtLocation(value)` can stay narrow even after an imprecise write, so using the
		// current type alone would introduce false positives:
		//   declare function readAny(): any;
		//   let value: number = 1;
		//   value = readAny();
		//   expect(value).toBe('1'); // keep silent: runtime value may be string
		//   let user: { id: number } = { id: 1 };
		//   user = readAny();
		//   expect(user.id).toBe('1'); // keep silent for the same reason
		//
		// We therefore trust the current type only when the root identifier of the expression has only
		// been written with values that are themselves classifiable to primitive families. That still
		// lets TypeScript's flow narrowing do the useful work for precise writes:
		//   let value: number | string;
		//   if (Math.random() > 0.5) value = 'ready'; else value = 1;
		//   if (typeof value === 'string') expect(value).toBe(true); // report
		//
		// This is intentionally coarser than full reaching-definitions. If any write is `any`,
		// `unknown`, a type parameter, indexed access, etc., we bail out conservatively.
		var getMonkeyPatchedReceiver func(node *ast.Node) *sonar.Variable

		hasStablePrimitiveType := func(node *ast.Node, nodeType *checker.Type) bool {
			if monkeyPatchedReceiver := getMonkeyPatchedReceiver(node); monkeyPatchedReceiver != nil {
				return false
			}
			if _, ok := getPrimitiveCategories(nodeType); !ok {
				return false
			}
			rootIdentifier := getRootIdentifier(node)
			if rootIdentifier == nil {
				return true
			}

			variable := sonar.GetVariableFromName(ctx, rootIdentifier.Text(), node)
			if variable == nil {
				return true
			}
			for _, ref := range variable.References {
				if ref.IsWrite() && !isPreciselyTypedWrite(ctx, ref.WriteExpr, typeChecker) {
					return false
				}
			}
			return true
		}

		getMonkeyPatchedReceiver = func(node *ast.Node) *sonar.Variable {
			if !isCallExpression(node) || !isMemberExpression(sonar.Callee(node)) {
				return nil
			}

			rootIdentifier := getRootIdentifier(sonar.MemberObject(sonar.Callee(node)))
			if rootIdentifier == nil {
				return nil
			}

			variable := sonar.GetVariableFromName(ctx, rootIdentifier.Text(), node)
			if variable == nil {
				return nil
			}
			if _, ok := monkeyPatchedReceivers[variable]; ok {
				return variable
			}
			return nil
		}

		collectMonkeyPatchedReceiver := func(node *ast.Node) {
			if !sonar.IsAssignmentExpression(node) {
				return
			}
			binary := node.AsBinaryExpression()
			left := sonar.Unparen(binary.Left)
			if binary.OperatorToken.Kind != ast.KindEqualsToken ||
				!sonar.IsMemberExpression(left) ||
				!isFunctionLikeExpression(sonar.Unparen(binary.Right)) {
				return
			}

			rootIdentifier := getRootIdentifier(sonar.MemberObject(left))
			if rootIdentifier == nil {
				return
			}

			variable := sonar.GetVariableFromName(ctx, rootIdentifier.Text(), node)
			if variable != nil {
				monkeyPatchedReceivers[variable] = struct{}{}
			}
		}

		checkAssertion := func(node *ast.Node) {
			assertion := sonartesting.ExtractTestAssertion(ctx, node)
			if !isRelevantAssertion(assertion) {
				return
			}

			actualType := typeChecker.GetBaseTypeOfLiteralType(sonar.GetTypeFromTreeNode(ctx, assertion.Actual))
			expectedType := typeChecker.GetBaseTypeOfLiteralType(sonar.GetTypeFromTreeNode(ctx, assertion.Expected))
			if !hasStablePrimitiveType(assertion.Actual, actualType) ||
				!hasStablePrimitiveType(assertion.Expected, expectedType) {
				return
			}

			if actual, expected, ok := getIncompatibility(actualType, expectedType, typeChecker); ok {
				sonar.Report(ctx, sonar.ReportDescriptor{
					Node:    assertion.ReportNode,
					Message: buildIncompatibleStaticTypesMessage(actual, expected),
				}, nil)
			}
		}

		return rule.RuleListeners{
			// AssignmentExpression
			ast.KindBinaryExpression: func(node *ast.Node) {
				if sonar.IsAssignmentExpression(node) {
					collectMonkeyPatchedReceiver(node)
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					// ESTree ImportExpression, not a CallExpression
					return
				}
				checkAssertion(node)
			},
		}
	},
}

// Strict and deep equality assertions are in scope. Loose equality depends on coercion, while
// deep equality is relevant here because the rule only reasons about primitive type families.
func isRelevantAssertion(assertion *sonartesting.Assertion) bool {
	return assertion != nil &&
		assertion.Kind == sonartesting.KindComparison &&
		(assertion.Comparison == sonartesting.ComparisonStrict || assertion.Comparison == sonartesting.ComparisonDeep)
}

// The rule reports only when the two operands have no plausible primitive-family overlap.
// If they share a family, or either side falls into a conservative family, we skip reporting.
// ok=false stands for TS null.
func getIncompatibility(actualType *checker.Type, expectedType *checker.Type, typeChecker *checker.Checker) (string, string, bool) {
	actualCategories, actualOk := getPrimitiveCategories(actualType)
	expectedCategories, expectedOk := getPrimitiveCategories(expectedType)

	if !actualOk || !expectedOk {
		return "", "", false
	}

	for _, actualCategory := range actualCategories {
		for _, expectedCategory := range expectedCategories {
			if actualCategory == expectedCategory ||
				isConservativeCategory(actualCategory) ||
				isConservativeCategory(expectedCategory) {
				return "", "", false
			}
		}
	}

	return typeChecker.TypeToString(actualType), typeChecker.TypeToString(expectedType), true
}

// Objects, null, and undefined are kept conservative because structural typing and JS runtime
// behavior make "always incompatible" claims too risky for this rule.
func isConservativeCategory(category primitiveCategory) bool {
	return category == categoryObject || category == categoryNull || category == categoryUndefined
}

// Normalise scalar and union types to a flat list so the rest of the logic can treat both cases
// uniformly.
func getUnionMembers(t *checker.Type) []*checker.Type {
	if t.IsUnion() {
		return t.Types()
	}
	return []*checker.Type{t}
}

// Collapse a TypeScript type into primitive families. If any union member is too imprecise to
// classify, return ok=false (TS null) so callers can stay conservative.
func getPrimitiveCategories(t *checker.Type) ([]primitiveCategory, bool) {
	members := getUnionMembers(t)
	categories := make([]primitiveCategory, 0, len(members))
	for _, member := range members {
		categories = append(categories, getPrimitiveCategory(member))
	}
	for _, category := range categories {
		if !isPrimitiveCategory(category) {
			return nil, false
		}
	}
	return categories, true
}

// Translate the detailed TypeScript type system into the coarse families this rule reasons about.
// Anything outside those obvious buckets is treated as indeterminate.
func getPrimitiveCategory(t *checker.Type) primitiveCategory {
	flags := t.Flags()
	indeterminateFlags := checker.TypeFlagsAny |
		checker.TypeFlagsUnknown |
		checker.TypeFlagsTypeParameter |
		checker.TypeFlagsIndexedAccess
	if flags&indeterminateFlags != 0 {
		return categoryNone
	}
	if flags&checker.TypeFlagsStringLike != 0 {
		return categoryString
	}
	if flags&checker.TypeFlagsNumberLike != 0 {
		return categoryNumber
	}
	if flags&checker.TypeFlagsBooleanLike != 0 {
		return categoryBoolean
	}
	if flags&checker.TypeFlagsBigIntLike != 0 {
		return categoryBigInt
	}
	if flags&checker.TypeFlagsESSymbolLike != 0 {
		return categorySymbol
	}
	if flags&checker.TypeFlagsNull != 0 {
		return categoryNull
	}
	if flags&(checker.TypeFlagsUndefined|checker.TypeFlagsVoid) != 0 {
		return categoryUndefined
	}
	if flags&checker.TypeFlagsObject != 0 {
		return categoryObject
	}
	return categoryNone
}

// Narrow the mapped category list back to `PrimitiveCategory[]` once null has been ruled out.
func isPrimitiveCategory(category primitiveCategory) bool {
	return category != categoryNone
}

// A write is trustworthy when TypeScript can still classify the assigned value into primitive
// families at the write site. If not, the identifier's current type is not reliable enough for
// this rule:
//
//	value = readAny();      // bail out
//	value = values[index];  // bail out when the indexed access is imprecise
//
//	value = 'ready';        // precise
//	value = 1;              // precise
func isPreciselyTypedWrite(ctx rule.RuleContext, writeExpr *ast.Node, typeChecker *checker.Checker) bool {
	if writeExpr == nil {
		return false
	}
	_, ok := getPrimitiveCategories(
		typeChecker.GetBaseTypeOfLiteralType(sonar.GetTypeFromTreeNode(ctx, writeExpr)),
	)
	return ok
}

// getRootIdentifier walks `a.b.c` / `a?.b` down to `a`. ESTree ChainExpressions are
// unwrapped by the accessors, which skip the parentheses typescript-go keeps.
func getRootIdentifier(node *ast.Node) *ast.Node {
	current := sonar.Unparen(node)
	for sonar.IsMemberExpression(current) {
		current = sonar.MemberObject(current)
	}
	if current != nil && current.Kind == ast.KindIdentifier {
		return current
	}
	return nil
}

func isFunctionLikeExpression(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindFunctionExpression || node.Kind == ast.KindArrowFunction)
}

// isCallExpression is ESTree `child.type === 'CallExpression'` for a node reached
// through an ESTree child accessor: `import(...)` (ImportExpression) and an
// outermost optional chain (ChainExpression) are excluded.
func isCallExpression(child *ast.Node) bool {
	return child != nil &&
		child.Kind == ast.KindCallExpression &&
		child.Expression().Kind != ast.KindImportKeyword &&
		!sonar.HasChainExpressionParent(child)
}

// isMemberExpression is ESTree `child.type === 'MemberExpression'` for a node
// reached through an ESTree child accessor (an outermost optional chain is a
// ChainExpression in ESTree).
func isMemberExpression(child *ast.Node) bool {
	return sonar.IsMemberExpression(child) && !sonar.HasChainExpressionParent(child)
}
