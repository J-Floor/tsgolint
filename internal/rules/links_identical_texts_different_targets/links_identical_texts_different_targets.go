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
// Go translation of SonarJS rules/S1101/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1101/javascript
//
// accessible-name.ts and destination.ts are translated in accessible_name.go and
// destination.go of this package.
//
// DIVERGENCES:
//   - The message id is "identicalTextDifferentTarget", as in the TS rule; the `{{line}}`
//     placeholder is expanded with sonar.ExpandMessage.
//   - `links` is a local of Run (the TS keeps it per `create` call as well); the `Program:exit`
//     handler is the KindEndOfFile listener (CONTRACT.md section 3).
//   - `JSXElement` is a JsxElement or a JsxSelfClosingElement; the reported "opening element" is
//     the JsxOpeningElement (`<a ...>`) or the self-closing element itself. The node's ESTree
//     parent chain is walked with sonar.ESTreeParent, so TS-only nodes (JsxAttributes,
//     JsxOpeningElement, VariableStatement, VariableDeclarationList, CaseBlock, ...) appear on it;
//     none of them is a scope boundary or a conditional branch root, so the result is the same.
//   - `functionLike` is not exported by internal/sonar: isScopeBoundary tests the TS function
//     kinds (FunctionDeclaration, FunctionExpression, ArrowFunction, method, accessor,
//     constructor); a method is its own ESTree FunctionExpression. A FunctionExpression or an
//     ArrowFunction that is the callback of a rendered `.map()`/`.flatMap()` is not a boundary.
//   - The `BlockStatement` early-return-guard lookup is skipped for the Block that is the body
//     of a class static block (ESTree StaticBlock has no BlockStatement child).
//   - `getProperty(resolved, prop, context) !== null` is `!(property == nil && found)`: an
//     unresolved spread (TS undefined) counts as a relevant property, as in the TS.
//   - ConditionalMatch.branch ('after-guard' or a node) is the pair (branch, afterGuard).
//   - The test fixtures use the NoTypeCheckingRuleTester in TS; the rule uses no type information.

package links_identical_texts_different_targets

import (
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/jsx"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const identicalTextDifferentTargetMessage = "Use a distinct text or label, or point to the same target for this link and the one on line {{line}}."

// Props whose presence in a spread makes the anchor unresolvable.
var relevantProps = append([]string{"href", "aria-labelledby", "aria-label", "title"}, jsx.HidingAttributes...)

// A conditional ancestor: `root` is the construct, `branch` identifies which branch it's in
// (afterGuard stands for the TS 'after-guard' marker).
type conditionalMatch struct {
	root       *ast.Node
	branch     *ast.Node
	afterGuard bool
}

type linkInfo struct {
	name         string
	href         string
	node         *ast.Node
	scope        *ast.Node
	conditionals []conditionalMatch
}

var LinksIdenticalTextsDifferentTargetsRule = rule.Rule{
	Name: "links-identical-texts-different-targets",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		elementType := jsx.GetElementType(ctx)
		var links []*linkInfo

		onJsxElement := func(element *ast.Node) {
			opening := jsx.OpeningElement(element)
			if strings.ToLower(elementType(opening)) != "a" {
				return
			}

			attributes := jsx.Attributes(opening)
			if !isSpreadSafe(attributes, ctx) {
				return
			}

			if jsx.GetHiddenState(opening, ctx) == jsx.HiddenStateHidden ||
				hasUnsafeSpreadAncestor(element, ctx) {
				return
			}

			hrefAttribute := jsx.GetProp(attributes, "href")
			if hrefAttribute == nil {
				return
			}
			href, ok := getStaticHref(hrefAttribute.Value)
			if !ok || href == "" {
				return
			}

			name, ok := computeAccessibleName(element, attributes, elementType)
			if !ok || name == "" {
				return
			}

			scope, conditionals := resolveScope(element)

			links = append(links, &linkInfo{
				name:         name,
				href:         normalizeDestination(href),
				node:         opening,
				scope:        scope,
				conditionals: conditionals,
			})
		}

		return rule.RuleListeners{
			ast.KindJsxElement:            onJsxElement,
			ast.KindJsxSelfClosingElement: onJsxElement,

			ast.KindEndOfFile: func(node *ast.Node) {
				checkLinks(ctx, links)
			},
		}
	},
}

func checkLinks(ctx rule.RuleContext, links []*linkInfo) {
	// Keyed by scope then accessible name; holds every link seen so far, not just the last one.
	candidatesByScope := map[*ast.Node]map[string][]*linkInfo{}

	for _, link := range links {
		siblingCandidates, ok := candidatesByScope[link.scope]
		if !ok {
			siblingCandidates = map[string][]*linkInfo{}
			candidatesByScope[link.scope] = siblingCandidates
		}

		candidates, hasCandidates := siblingCandidates[link.name]
		var conflict *linkInfo
		if hasCandidates {
			conflict = findConflict(candidates, link)
		}
		if conflict != nil {
			line, _ := sonar.GetLineAndColumn(ctx.SourceFile, utils.TrimNodeTextRange(ctx.SourceFile, conflict.node).Pos())
			sonar.Report(
				ctx,
				sonar.ReportDescriptor{
					Node: link.node,
					Message: rule.RuleMessage{
						Id: "identicalTextDifferentTarget",
						Description: sonar.ExpandMessage(identicalTextDifferentTargetMessage,
							sonar.MessageData{Key: "line", Value: strconv.Itoa(line)}),
					},
				},
				[]sonar.IssueLocation{sonar.ToSecondaryLocation(ctx.SourceFile, conflict.node, "Link with the same text or label.")},
			)
		}
		siblingCandidates[link.name] = append(candidates, link)
	}
}

// The nearest preceding sibling that can render alongside `link` with a different target.
func findConflict(candidates []*linkInfo, link *linkInfo) *linkInfo {
	for i := len(candidates) - 1; i >= 0; i-- {
		candidate := candidates[i]
		if candidate.href != link.href && !areExclusive(link, candidate) {
			return candidate
		}
	}
	return nil
}

// Exclusive if any shared conditional ancestor puts them in different branches.
func areExclusive(a *linkInfo, b *linkInfo) bool {
	for _, x := range a.conditionals {
		for _, y := range b.conditionals {
			if x.root == y.root && (x.branch != y.branch || x.afterGuard != y.afterGuard) {
				return true
			}
		}
	}
	return false
}

func isJsxElementOrFragment(node *ast.Node) bool {
	return jsx.IsJsxElement(node) || node.Kind == ast.KindJsxFragment
}

func resolveScope(anchor *ast.Node) (*ast.Node, []conditionalMatch) {
	node := anchor
	var conditionals []conditionalMatch
	for {
		parent := sonar.ESTreeParent(node)
		if parent == nil {
			return node, conditionals
		}
		if isJsxElementOrFragment(parent) {
			return parent, conditionals
		}
		conditionals = append(conditionals, matchConditional(parent, node)...)
		if isScopeBoundary(parent) {
			return parent, conditionals
		}
		node = parent
	}
}

// `child` is conditional if it's a direct branch of `parent`, or follows one or more guards inside it.
func matchConditional(parent *ast.Node, child *ast.Node) []conditionalMatch {
	branchRoot := jsx.GetConditionalBranchRoot(parent, child)
	if branchRoot != nil {
		// A switch case's branch identity is the case itself, not the individual statement.
		branch := child
		if parent.Kind == ast.KindCaseClause || parent.Kind == ast.KindDefaultClause {
			branch = parent
		}
		return []conditionalMatch{{root: branchRoot, branch: branch}}
	}
	if parent.Kind == ast.KindBlock && (parent.Parent == nil || parent.Parent.Kind != ast.KindClassStaticBlockDeclaration) {
		var matches []conditionalMatch
		for _, guard := range findEarlyReturnGuards(parent, child) {
			matches = append(matches, conditionalMatch{root: guard, afterGuard: true})
		}
		return matches
	}
	return nil
}

func isScopeBoundary(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindSourceFile:
		return true
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		return !jsx.IsArgumentOfRenderingCall(node)
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return true
	}
	return false
}

// Finds every earlier else-less `if` that always exits, not just the closest one.
func findEarlyReturnGuards(block *ast.Node, statement *ast.Node) []*ast.Node {
	body := block.AsBlock().Statements.Nodes
	index := -1
	for i, candidate := range body {
		if candidate == statement {
			index = i
			break
		}
	}
	if index <= 0 {
		return nil
	}
	var guards []*ast.Node
	for i := index - 1; i >= 0; i-- {
		candidate := body[i]
		if isEarlyReturnGuard(candidate) {
			guards = append(guards, candidate)
		}
	}
	return guards
}

func isEarlyReturnGuard(statement *ast.Node) bool {
	return statement.Kind == ast.KindIfStatement && statement.AsIfStatement().ElseStatement == nil &&
		alwaysExits(statement.AsIfStatement().ThenStatement)
}

// Conservative: only recognizes the common return/throw and nested-if-with-both-branches shapes.
func alwaysExits(statement *ast.Node) bool {
	switch statement.Kind {
	case ast.KindReturnStatement, ast.KindThrowStatement:
		return true
	case ast.KindBlock:
		body := statement.AsBlock().Statements.Nodes
		return len(body) > 0 && alwaysExits(body[len(body)-1])
	case ast.KindIfStatement:
		ifStatement := statement.AsIfStatement()
		return ifStatement.ElseStatement != nil &&
			alwaysExits(ifStatement.ThenStatement) &&
			alwaysExits(ifStatement.ElseStatement)
	}
	return false
}

// True when a wrapping JSX element has a spread that could hide the anchor, e.g. `<div {...props}>`.
func hasUnsafeSpreadAncestor(anchor *ast.Node, ctx rule.RuleContext) bool {
	return sonar.FindFirstMatchingAncestor(anchor, func(node *ast.Node) bool {
		return jsx.IsJsxElement(node) && !isSpreadSafe(jsx.Attributes(jsx.OpeningElement(node)), ctx)
	}) != nil
}

func isObjectExpression(node *ast.Node) bool {
	return node.Kind == ast.KindObjectLiteralExpression && !sonar.IsDestructuringPattern(node)
}

// False when a spread attribute could dynamically set href, aria-labelledby, aria-label, title, or a visibility prop (hidden/aria-hidden/style), making the anchor unresolvable.
func isSpreadSafe(attributes []*ast.Node, ctx rule.RuleContext) bool {
	for _, attribute := range attributes {
		if attribute.Kind != ast.KindJsxSpreadAttribute {
			continue
		}
		resolved := sonar.GetValueOfExpression(ctx, attribute.Expression(), isObjectExpression, false)
		if resolved == nil {
			return false
		}
		for _, prop := range relevantProps {
			property, found := sonar.GetProperty(ctx, resolved, prop)
			if property != nil || !found {
				return false
			}
		}
	}
	return true
}
