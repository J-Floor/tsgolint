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
// Go translation of SonarJS rules/S4782/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4782/javascript
//
// DIVERGENCES:
//   - typescript-estree drops ParenthesizedType. Every type node the TS rule reads
//     (the root annotation, union members, type arguments, the "other" member of a
//     2-member union) is unwrapped with ast.SkipTypeParentheses, and the ESTree
//     parent of a type node skips ParenthesizedType parents. Report and fix ranges
//     are therefore the ranges of the unwrapped nodes, as in ESTree.
//   - getUndefinedRemovalSuggestion removes the `(` / `)` tokens around a
//     2-member union when `getTokenBefore` / `getTokenAfter` are parentheses. The
//     Go code tests that the union's TS parent is a ParenthesizedType and removes
//     that node's first and last character. In the positions this rule reaches (a
//     property's root union and unions nested in it), these are the same tokens.
//   - `getFirstToken(node, t => t.value === '?')` is a typescript-go scanner walk
//     over the property's tokens. The scanner does not rescan template or regex
//     tokens, so a `?` inside a template literal in a decorator or a computed key
//     could be taken for a token where ESLint would not.
//   - The TS rule's messages are raw strings (no messageId); the Go rule gives
//     them rule-local ids: "redundantUndefined" (exactOptionalPropertyTypes),
//     "redundantUndefinedType" ("Consider removing ...") and
//     "undefinedInAnnotation" ("The type annotation ... includes 'undefined'...").
//     The suggestion id is "removeUndefined".
//   - isStrictCompilerOptionEnabled comes from tsgolint's utils (typescript-go's
//     GetStrictOptionValue): an unset `strict` counts as true, as in TypeScript 6+.
//   - Types come from typescript-go (TS 7). Results depend on its checker (e.g.
//     the distinct `missingType` under exactOptionalPropertyTypes).
//   - 'PropertyDefinition' does not match `abstract` or `accessor` class fields
//     (typescript-estree TSAbstractPropertyDefinition / AccessorProperty); the Go
//     listener on KindPropertyDeclaration skips those modifiers explicitly.
//   - tsgolint always provides type information. The SonarJS cases of the
//     NoTypeCheckingRuleTester (the rule returns {}) are kept as skipped cases.

package no_redundant_optional

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildRedundantUndefinedMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "redundantUndefined",
		Description: "Remove this redundant 'undefined' type annotation.",
	}
}

func buildRedundantUndefinedTypeMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "redundantUndefinedType",
		Description: "Consider removing the redundant 'undefined' type.",
	}
}

func buildUndefinedInAnnotationMessage(rootTypeText string) rule.RuleMessage {
	return rule.RuleMessage{
		Id: "undefinedInAnnotation",
		Description: "The type annotation '" + rootTypeText +
			"' includes 'undefined'. Use a type without 'undefined' here, keeping '?'.",
	}
}

func buildRemoveUndefinedSuggestionMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "removeUndefined",
		Description: `Remove "undefined" type annotation`,
	}
}

var NoRedundantOptionalRule = rule.Rule{
	Name: "no-redundant-optional",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		compilerOptions := ctx.Program.Options()
		typeChecker := ctx.TypeChecker
		canResolveTypes := utils.IsStrictCompilerOptionEnabled(compilerOptions, compilerOptions.StrictNullChecks)

		reportExactOptionalRedundantUndefined := func(rootType *ast.Node) {
			var redundantUndefined *ast.Node
			if canResolveTypes {
				redundantUndefined = findRedundantUndefinedTypeNode(rootType, typeChecker)
			}
			if redundantUndefined != nil {
				loc := utils.TrimNodeTextRange(ctx.SourceFile, redundantUndefined)
				sonar.Report(ctx, sonar.ReportDescriptor{
					Message: buildRedundantUndefinedMessage(),
					Loc:     &loc,
					Suggestions: func() []rule.RuleSuggestion {
						return []rule.RuleSuggestion{getUndefinedRemovalSuggestion(ctx.SourceFile, redundantUndefined)}
					},
				}, nil)
			}
		}

		findUndefinedTypeNode := func(rootType *ast.Node) *ast.Node {
			var syntacticNode *ast.Node
			if rootType.Kind == ast.KindUnionType {
				syntacticNode = findSyntacticUndefinedTypeNode(rootType)
			}
			if syntacticNode != nil || !canResolveTypes {
				return syntacticNode
			}
			return findSemanticUndefinedTypeNode(ctx, rootType)
		}

		// Without strictNullChecks, an optional never property still rejects explicit undefined.
		isUnresolvedNeverUnion := func(rootType *ast.Node, typeNode *ast.Node) bool {
			if canResolveTypes {
				return false
			}
			for _, member := range unionConstituents(rootType) {
				if !(member == typeNode || isIntrinsicNeverType(typeChecker.GetTypeAtLocation(member))) {
					return false
				}
			}
			return true
		}

		buildUndefinedAnnotationMessage := func(rootType *ast.Node, typeNode *ast.Node) (rule.RuleMessage, []rule.RuleSuggestion) {
			var suggest []rule.RuleSuggestion
			if parent := esTreeTypeParent(typeNode); parent != nil && parent.Kind == ast.KindUnionType {
				suggest = []rule.RuleSuggestion{getUndefinedRemovalSuggestion(ctx.SourceFile, typeNode)}
			}
			if len(suggest) > 0 {
				return buildRedundantUndefinedTypeMessage(), suggest
			}
			r := utils.TrimNodeTextRange(ctx.SourceFile, rootType)
			return buildUndefinedInAnnotationMessage(ctx.SourceFile.Text()[r.Pos():r.End()]), suggest
		}

		checkProperty := func(node *ast.Node) {
			if node.Kind == ast.KindPropertyDeclaration &&
				ast.HasSyntacticModifier(node, ast.ModifierFlagsAbstract|ast.ModifierFlagsAccessor) {
				// ESTree TSAbstractPropertyDefinition / AccessorProperty /
				// TSAbstractAccessorProperty: not matched by 'PropertyDefinition'.
				return
			}
			optionalToken, hasOptionalToken := getFirstQuestionToken(ctx.SourceFile, node)
			var rootType *ast.Node
			if typeNode := sonar.ESTreeTypeAnnotation(node.Type()); typeNode != nil {
				rootType = ast.SkipTypeParentheses(typeNode)
			}
			postfixToken := node.PostfixToken()
			optional := postfixToken != nil && postfixToken.Kind == ast.KindQuestionToken
			if !optional || !hasOptionalToken || rootType == nil {
				return
			}

			if compilerOptions.ExactOptionalPropertyTypes.IsTrue() {
				reportExactOptionalRedundantUndefined(rootType)
				return
			}

			typeNode := findUndefinedTypeNode(rootType)
			if typeNode == nil || isUnresolvedNeverUnion(rootType, typeNode) {
				return
			}

			message, suggest := buildUndefinedAnnotationMessage(rootType, typeNode)
			descriptor := sonar.ReportDescriptor{
				Message: message,
				Loc:     &optionalToken,
			}
			if len(suggest) > 0 {
				descriptor.Suggestions = func() []rule.RuleSuggestion { return suggest }
			}
			sonar.Report(
				ctx,
				descriptor,
				[]sonar.IssueLocation{sonar.ToSecondaryLocation(ctx.SourceFile, typeNode, "")},
			)
		}

		return rule.RuleListeners{
			// 'PropertyDefinition, TSPropertySignature'
			ast.KindPropertyDeclaration: checkProperty,
			ast.KindPropertySignature:   checkProperty,
		}
	},
}

// getFirstQuestionToken is `context.sourceCode.getFirstToken(node, token => token.value === '?')`.
func getFirstQuestionToken(file *ast.SourceFile, node *ast.Node) (core.TextRange, bool) {
	start := utils.TrimNodeTextRange(file, node).Pos()
	s := scanner.GetScannerForSourceFile(file, start)
	for s.Token() != ast.KindEndOfFile && s.TokenStart() < node.End() {
		if s.Token() == ast.KindQuestionToken {
			return core.NewTextRange(s.TokenStart(), s.TokenEnd()), true
		}
		s.Scan()
	}
	return core.TextRange{}, false
}

// esTreeTypeParent is the ESTree parent of a type node: ParenthesizedType parents
// are skipped (typescript-estree drops them).
func esTreeTypeParent(node *ast.Node) *ast.Node {
	parent := node.Parent
	for parent != nil && parent.Kind == ast.KindParenthesizedType {
		parent = parent.Parent
	}
	return parent
}

// unionTypes is ESTree `TSUnionType.types` (parenthesised members unwrapped).
func unionTypes(union *ast.Node) []*ast.Node {
	nodes := union.AsUnionTypeNode().Types.Nodes
	types := make([]*ast.Node, 0, len(nodes))
	for _, t := range nodes {
		types = append(types, ast.SkipTypeParentheses(t))
	}
	return types
}

// isIntrinsicNeverType is ts-api-utils `isIntrinsicNeverType(type)`.
func isIntrinsicNeverType(t *checker.Type) bool {
	return utils.IsTypeFlagSet(t, checker.TypeFlagsNever)
}

func findRedundantUndefinedTypeNode(rootType *ast.Node, typeChecker *checker.Checker) *ast.Node {
	members := unionConstituents(rootType)
	for _, member := range members {
		if member.Kind == ast.KindUndefinedKeyword &&
			slices.ContainsFunc(members, func(other *ast.Node) bool {
				return other != member && containsUndefined(other, typeChecker)
			}) {
			return member
		}
	}
	return nil
}

func unionConstituents(typeNode *ast.Node) []*ast.Node {
	// Resolve the written constituents, not the property's read type, which
	// includes undefined solely because the property is optional.
	typeNode = ast.SkipTypeParentheses(typeNode)
	if typeNode.Kind != ast.KindUnionType {
		return []*ast.Node{typeNode}
	}
	var result []*ast.Node
	for _, t := range unionTypes(typeNode) {
		result = append(result, unionConstituents(t)...)
	}
	return result
}

func findSemanticUndefinedTypeNode(ctx rule.RuleContext, rootType *ast.Node) *ast.Node {
	typeChecker := ctx.TypeChecker
	t := typeChecker.GetTypeAtLocation(rootType)
	if !t.IsUnion() {
		return nil
	}
	hasUndefined := slices.ContainsFunc(t.Types(), isUndefinedType)
	hasAllUndefined := !slices.ContainsFunc(t.Types(), func(member *checker.Type) bool { return !isUndefinedType(member) })
	if !hasUndefined || hasAllUndefined {
		return nil
	}
	// If the user wrote `... | undefined` anywhere in the annotation along a
	// path that propagates into the top-level resolved union (e.g. inside the
	// type argument of a distributive external generic like Vue's `MaybeRef`),
	// the inline keyword is editable — flag without consulting the classifier.
	if hasInlineUnionPositionUndefined(rootType, typeChecker) {
		return rootType
	}
	// Otherwise `undefined` must come from a declaration: only flag when it's
	// reachable from a user-editable (internal) top-level member. Pure external
	// references like `React.ReactNode` stay suppressed.
	internal := sonar.ClassifyTypesByOrigin(ctx, rootType).Internal
	undefinedReachableFromInternal := slices.ContainsFunc(internal, func(member *ast.Node) bool {
		return containsUndefined(member, typeChecker)
	})
	if undefinedReachableFromInternal {
		return rootType
	}
	return nil
}

// Looks for a `TSUndefinedKeyword` written in union position along a path
// that propagates into the top-level resolved union. We only descend through:
//
//   - `TSUnionType.types` — unions are naturally distributive at every level.
//   - `TSTypeReference.typeArguments.params`, but only when the reference's
//     own resolved type is a union containing `undefined`. This filters out
//     non-distributive wrappers like `Map<K, V | undefined>`, where the inner
//     `| undefined` is buried inside the value type and cannot reach the
//     property's top-level union.
func hasInlineUnionPositionUndefined(root *ast.Node, typeChecker *checker.Checker) bool {
	stack := []*ast.Node{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node.Kind == ast.KindUndefinedKeyword {
			if parent := esTreeTypeParent(node); parent != nil && parent.Kind == ast.KindUnionType {
				return true
			}
		}
		stack = pushPropagatingChildren(node, stack, typeChecker)
	}
	return false
}

func pushPropagatingChildren(node *ast.Node, stack []*ast.Node, typeChecker *checker.Checker) []*ast.Node {
	if node.Kind == ast.KindUnionType {
		return append(stack, unionTypes(node)...)
	}
	if node.Kind == ast.KindTypeReference && propagatesUndefined(node, typeChecker) {
		for _, param := range node.TypeArguments() {
			stack = append(stack, ast.SkipTypeParentheses(param))
		}
	}
	return stack
}

func isUndefinedType(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsUndefined != 0
}

func propagatesUndefined(node *ast.Node, typeChecker *checker.Checker) bool {
	t := typeChecker.GetTypeAtLocation(node)
	return t.IsUnion() && slices.ContainsFunc(t.Types(), isUndefinedType)
}

func containsUndefined(node *ast.Node, typeChecker *checker.Checker) bool {
	t := typeChecker.GetTypeAtLocation(node)
	members := []*checker.Type{t}
	if t.IsUnion() {
		members = t.Types()
	}
	return slices.Contains(members, typeChecker.GetUndefinedType())
}

func findSyntacticUndefinedTypeNode(typeNode *ast.Node) *ast.Node {
	if typeNode.Kind == ast.KindUndefinedKeyword {
		return typeNode
	}
	if typeNode.Kind == ast.KindUnionType {
		for _, t := range unionTypes(typeNode) {
			if found := findSyntacticUndefinedTypeNode(t); found != nil {
				return found
			}
		}
	}
	return nil
}

func getUndefinedRemovalSuggestion(file *ast.SourceFile, undefinedType *ast.Node) rule.RuleSuggestion {
	var fixes []rule.RuleFix
	unionType := esTreeTypeParent(undefinedType)
	types := unionTypes(unionType)
	if len(types) == 2 {
		otherType := types[0]
		if types[0] == undefinedType {
			otherType = types[1]
		}
		otherRange := utils.TrimNodeTextRange(file, otherType)
		otherTypeText := file.Text()[otherRange.Pos():otherRange.End()]
		replaceUnion := rule.RuleFixReplace(file, unionType, otherTypeText)

		// getTokenBefore / getTokenAfter of the union are `(` / `)` exactly when the
		// union is wrapped in a ParenthesizedType (see DIVERGENCES). The fixes are
		// emitted in source order (ESLint merges and sorts them; the tsgolint fixer
		// sorts them too).
		if unionType.Parent != nil && unionType.Parent.Kind == ast.KindParenthesizedType {
			parenRange := utils.TrimNodeTextRange(file, unionType.Parent)
			tokenBefore := core.NewTextRange(parenRange.Pos(), parenRange.Pos()+1)
			tokenAfter := core.NewTextRange(parenRange.End()-1, parenRange.End())
			fixes = append(fixes, rule.RuleFixRemoveRange(tokenBefore), replaceUnion, rule.RuleFixRemoveRange(tokenAfter))
		} else {
			fixes = append(fixes, replaceUnion)
		}
	} else {
		index := slices.Index(types, undefinedType)
		undefinedRange := utils.TrimNodeTextRange(file, undefinedType)
		if index == 0 {
			nextRange := utils.TrimNodeTextRange(file, types[1])
			fixes = append(fixes, rule.RuleFixRemoveRange(core.NewTextRange(undefinedRange.Pos(), nextRange.Pos())))
		} else {
			previousRange := utils.TrimNodeTextRange(file, types[index-1])
			fixes = append(fixes, rule.RuleFixRemoveRange(core.NewTextRange(previousRange.End(), undefinedRange.End())))
		}
	}
	return rule.RuleSuggestion{
		Message:  buildRemoveUndefinedSuggestionMessage(),
		FixesArr: fixes,
	}
}
