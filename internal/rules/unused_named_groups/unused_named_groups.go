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
// Go translation of SonarJS rules/S5860/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5860/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex
//     (see its DIVERGENCES), not by the JS engine plus regexpp. Secondary
//     locations inside a regex are UTF-16 offsets converted to UTF-8 byte ranges.
//   - The TS rule reports raw `message` strings; the Go messages carry rule-local
//     ids: useGroupNames, useGroupName, nonExistingGroup, unusedNamedGroups.
//   - Listener mapping: 'Literal[regex]:exit' is the exit of
//     KindRegularExpressionLiteral (sonar.IsRegexLiteral); 'MemberExpression:exit'
//     is the exit of KindPropertyAccessExpression (non-computed; JSX tag names are
//     skipped because ESTree has JSXMemberExpression there) and of
//     KindElementAccessExpression (computed); 'Program:exit' is KindEndOfFile.
//   - `sourceCode.getAncestors(memberExpr).pop()` is sonar.ESTreeParent. Where the
//     ESTree parent would be a ChainExpression (no TS node; see
//     sonar.HasChainExpressionParent), no group node is extracted, as in TS where
//     a ChainExpression matches none of the tested shapes.
//   - Destructured keys: ESTree `Property` with an `Identifier` key is a
//     BindingElement / PropertyAssignment / ShorthandPropertyAssignment whose
//     (computed, unparenthesised) key is an Identifier; rest elements are skipped.
//   - `isRequiredParserServices` is always true under tsgolint, so the TS
//     "reports nothing without types" behaviour has no equivalent.
//   - `Number(...)` uses jsnum.FromString (JS StringToNumber) and the value of a
//     numeric literal is jsnum.FromString of its normalised text.
//   - A numeric backreference whose group index is out of range (TS `resolved`
//     would be undefined and the rule would throw) is ignored instead.

package unused_named_groups

import (
	"math"
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

func buildUseGroupNamesMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useGroupNames",
		Description: "Directly use the group names instead of their numbers.",
	}
}

func buildUseGroupNameMessage(name string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "useGroupName",
		Description: "Directly use '" + name + "' instead of its group number.",
	}
}

func buildNonExistingGroupMessage(name string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "nonExistingGroup",
		Description: "There is no group named '" + name + "' in the regular expression.",
	}
}

func buildUnusedNamedGroupsMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "unusedNamedGroups",
		Description: "Use the named groups of this regex or remove the names.",
	}
}

var UnusedNamedGroupsRule = rule.Rule{
	Name: "unused-named-groups",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		intellisense := newRegexIntelliSense(ctx)
		return rule.RuleListeners{
			rule.ListenerOnExit(ast.KindRegularExpressionLiteral): func(literal *ast.Node) {
				if !sonar.IsRegexLiteral(literal) {
					return
				}
				/* /regex/ */
				intellisense.collectKnowledge(literal)
			},
			rule.ListenerOnExit(ast.KindNewExpression): func(newExpr *ast.Node) {
				/* new RegExp(regex) */
				intellisense.collectKnowledge(newExpr)
			},
			rule.ListenerOnExit(ast.KindCallExpression): func(callExpr *ast.Node) {
				/* RegExp(regex), implicit regex e.g. str.match('regex') */
				intellisense.collectKnowledge(callExpr)
				/* str.match(pattern) / pattern.exec(str) */
				intellisense.collectPatternMatcher(callExpr)
				/* str.replace(pattern, substr) */
				checkStringReplaceGroupReferences(callExpr, intellisense)
			},
			rule.ListenerOnExit(ast.KindElementAccessExpression): func(memberExpr *ast.Node) {
				/* matcher[index] */
				checkIndexBasedGroupReference(memberExpr, intellisense)
			},
			rule.ListenerOnExit(ast.KindPropertyAccessExpression): func(memberExpr *ast.Node) {
				if ast.IsJsxTagName(memberExpr) {
					return
				}
				/* matcher.groups.<name> / matcher.indices.groups.<name> */
				checkNonExistingGroupReference(memberExpr, intellisense)
			},
			ast.KindEndOfFile: func(_ *ast.Node) {
				checkUnusedGroups(intellisense)
				checkIndexedGroups(intellisense)
			},
		}
	},
}

// jsNumber is JS `Number(value)` for a string.
func jsNumber(value string) float64 {
	return float64(jsnum.FromString(value))
}

func checkStringReplaceGroupReferences(callExpr *ast.Node, intellisense *regexIntelliSense) {
	if regex.IsStringReplaceCall(callExpr, intellisense.ctx) {
		args := callExpr.Arguments()
		pattern, substr := sonar.Unparen(args[0]), sonar.Unparen(args[1])
		knowledge := intellisense.findRegex(pattern)
		if knowledge != nil {
			references := regex.ExtractReferences(substr)
			indexes := map[float64]struct{}{} // membership only
			names := map[string]struct{}{}    // membership only
			for _, ref := range references {
				if n := jsNumber(ref.Value); math.IsNaN(n) {
					names[ref.Value] = struct{}{}
				} else {
					indexes[n] = struct{}{}
				}
			}
			for _, group := range knowledge.groups {
				if _, ok := names[group.name]; ok {
					group.used = true
				}
				if _, ok := indexes[float64(group.index)]; ok {
					group.used = true
				}
			}
			var indexedGroups []*groupKnowledge
			for _, group := range knowledge.groups {
				if _, ok := indexes[float64(group.index)]; ok {
					indexedGroups = append(indexedGroups, group)
				}
			}
			if len(indexedGroups) > 0 {
				locations := prepareSecondaries(knowledge, indexedGroups, intellisense, "Group")
				sonar.Report(
					intellisense.ctx,
					sonar.ReportDescriptor{
						Message: buildUseGroupNamesMessage(),
						Node:    substr,
					},
					locations,
				)
			}
		}
	}
}

func checkIndexBasedGroupReference(memberExpr *ast.Node, intellisense *regexIntelliSense) {
	matcher, property := sonar.MemberObject(memberExpr), sonar.MemberProperty(memberExpr)
	knowledge := intellisense.resolve(matcher)
	if knowledge != nil {
		maybeIndex := sonar.GetValueOfExpression(intellisense.ctx, property, sonar.IsLiteral, false)
		if maybeIndex != nil && maybeIndex.Kind == ast.KindNumericLiteral {
			index := jsNumber(maybeIndex.Text())
			var group *groupKnowledge
			for _, grp := range knowledge.groups {
				if float64(grp.index) == index {
					group = grp
					break
				}
			}
			if group != nil {
				group.used = true
				locations := prepareSecondaries(knowledge, []*groupKnowledge{group}, intellisense, "Group")
				sonar.Report(
					intellisense.ctx,
					sonar.ReportDescriptor{
						Message: buildUseGroupNameMessage(group.name),
						Node:    property,
					},
					locations,
				)
			}
		}
	}
}

func checkNonExistingGroupReference(memberExpr *ast.Node, intellisense *regexIntelliSense) {
	matcher := sonar.MemberObject(memberExpr)
	knowledge := intellisense.resolve(matcher)
	if knowledge != nil {
		/* matcher.groups.<name> / matcher.indices.groups.<name>  */
		groupNodes := extractGroupNodes(memberExpr)
		for _, groupNode := range groupNodes {
			// Identifier name or string literal value
			groupName := groupNode.Text()
			var group *groupKnowledge
			for _, grp := range knowledge.groups {
				if grp.name == groupName {
					group = grp
					break
				}
			}
			if group != nil {
				group.used = true
			} else {
				locations := prepareSecondaries(knowledge, knowledge.groups, intellisense, "Named group")

				sonar.Report(
					intellisense.ctx,
					sonar.ReportDescriptor{
						Message: buildNonExistingGroupMessage(groupName),
						Node:    groupNode,
					},
					locations,
				)
			}
		}
	}
}

// ancestorParent is the next ESTree ancestor of node (`ancestors.pop()`). isChain
// is true when that ancestor is an ESTree ChainExpression, which has no TS node.
func ancestorParent(node *ast.Node) (parent *ast.Node, isChain bool) {
	if sonar.HasChainExpressionParent(node) {
		return nil, true
	}
	return sonar.ESTreeParent(node), false
}

func extractGroupNodes(memberExpr *ast.Node) []*ast.Node {
	if sonar.IsDotNotation(memberExpr) {
		property := sonar.MemberProperty(memberExpr)
		parent, isChain := ancestorParent(memberExpr)
		for !isChain && parent != nil && parent.Kind == ast.KindNonNullExpression {
			parent, isChain = ancestorParent(parent)
		}
		if isChain {
			// A ChainExpression is neither a member access nor a destructuring.
			return nil
		}
		if parent != nil {
			switch property.Text() {
			case "groups":
				/* matcher.groups.<name> or matcher.groups['name'] */
				return extractNamedOrDestructuredGroupNodes(parent)
			case "indices":
				/* matcher.indices.groups.<name> or matcher.indices.groups['name'] */
				if sonar.IsDotNotation(parent) && sonar.MemberProperty(parent).Text() == "groups" {
					parent, isChain = ancestorParent(parent)
					if !isChain && parent != nil {
						return extractNamedOrDestructuredGroupNodes(parent)
					}
				}
			}
		}
	}
	return nil
}

// destructuredKey is the ESTree `Property.key` of a destructuring element:
// the computed expression for `[k]: v`, unparenthesised. nil for a rest element.
func destructuredKey(element *ast.Node) *ast.Node {
	var key *ast.Node
	switch element.Kind {
	case ast.KindBindingElement:
		if element.AsBindingElement().DotDotDotToken != nil {
			return nil // RestElement
		}
		key = element.PropertyName()
		if key == nil {
			key = element.Name() // shorthand `{ name }`
		}
	case ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment:
		key = element.Name()
	default:
		return nil // SpreadAssignment (RestElement)
	}
	if key != nil && key.Kind == ast.KindComputedPropertyName {
		key = sonar.Unparen(key.Expression())
	}
	return key
}

func extractNamedOrDestructuredGroupNodes(node *ast.Node) []*ast.Node {
	if sonar.IsDotNotation(node) || sonar.IsIndexNotation(node) {
		/* matcher.groups.<name> or matcher.groups['name'] */
		return []*ast.Node{sonar.MemberProperty(node)}
	} else if sonar.IsObjectDestructuring(node) {
		/* { <name1>,..<nameN> } = matcher.groups */
		var destructuredGroups []*ast.Node
		var elements []*ast.Node
		if node.Kind == ast.KindVariableDeclaration {
			elements = node.Name().Elements()
		} else {
			elements = sonar.Unparen(node.AsBinaryExpression().Left).Properties()
		}
		for _, property := range elements {
			if key := destructuredKey(property); key != nil && key.Kind == ast.KindIdentifier {
				destructuredGroups = append(destructuredGroups, key)
			}
		}
		return destructuredGroups
	}
	return nil
}

func checkUnusedGroups(intellisense *regexIntelliSense) {
	for _, knowledge := range intellisense.getKnowledge() {
		if knowledge.matched {
			var unusedGroups []*groupKnowledge
			for _, group := range knowledge.groups {
				if !group.used {
					unusedGroups = append(unusedGroups, group)
				}
			}
			if len(unusedGroups) > 0 {
				locations := prepareSecondaries(knowledge, unusedGroups, intellisense, "Named group")

				sonar.Report(
					intellisense.ctx,
					sonar.ReportDescriptor{
						Message: buildUnusedNamedGroupsMessage(),
						Node:    knowledge.node,
					},
					locations,
				)
			}
		}
	}
}

func prepareSecondaries(knowledge *regexKnowledge, groups []*groupKnowledge, intellisense *regexIntelliSense, label string) []sonar.IssueLocation {
	locations := []sonar.IssueLocation{}
	for _, grp := range groups {
		loc := regex.GetRegexpLocation(knowledge.node, grp.node, intellisense.ctx, [2]int{})
		if loc != nil {
			locations = append(locations, sonar.ToSecondaryLocationRange(*loc, label+" '"+grp.name+"'"))
		}
	}
	return locations
}

func checkIndexedGroups(intellisense *regexIntelliSense) {
	for _, knowledge := range intellisense.getKnowledge() {
		for _, group := range knowledge.groups {
			locations := prepareSecondaries(knowledge, []*groupKnowledge{group}, intellisense, "Group")

			for _, reference := range group.node.References {
				loc := regex.GetRegexpLocation(knowledge.node, reference, intellisense.ctx, [2]int{})
				if loc != nil && !reference.RefIsName {
					sonar.Report(
						intellisense.ctx,
						sonar.ReportDescriptor{
							Message: buildUseGroupNameMessage(group.name),
							Loc:     loc,
						},
						locations,
					)
				}
			}
		}
	}
}

type regexKnowledge struct {
	node    *ast.Node
	regexp  *regex.RegExpLiteral
	groups  []*groupKnowledge
	matched bool
}

type groupKnowledge struct {
	node  *regex.CapturingGroup
	name  string
	used  bool
	index int
}

func isAmbiguousGroup(reference *regex.Backreference) bool {
	return reference.Ambiguous
}

func makeRegexKnowledge(node *ast.Node, regexp *regex.RegExpLiteral) *regexKnowledge {
	var capturingGroups []*regex.CapturingGroup
	var backreferences []*regex.Backreference
	regex.VisitRegExpAST(regexp, regex.RegExpVisitorHandlers{
		OnBackreferenceEnter: func(reference *regex.Backreference) {
			var shouldSaveReference bool
			if isAmbiguousGroup(reference) {
				shouldSaveReference = slices.ContainsFunc(reference.Resolved, func(capturingGroup *regex.CapturingGroup) bool {
					return capturingGroup != nil && capturingGroup.HasName && capturingGroup.Name != ""
				})
			} else {
				resolved := reference.Resolved[0]
				shouldSaveReference = resolved != nil && resolved.HasName
			}
			if shouldSaveReference {
				backreferences = append(backreferences, reference)
			}
		},
		OnCapturingGroupEnter: func(group *regex.CapturingGroup) {
			capturingGroups = append(capturingGroups, group)
		},
	})
	groups := []*groupKnowledge{}
	for index, group := range capturingGroups {
		if group.HasName && group.Name != "" {
			groups = append(groups, makeGroupKnowledge(group, backreferences, index+1))
		}
	}
	return &regexKnowledge{node: node, regexp: regexp, groups: groups, matched: false}
}

func makeGroupKnowledge(node *regex.CapturingGroup, backreferences []*regex.Backreference, index int) *groupKnowledge {
	name := node.Name
	used := slices.ContainsFunc(backreferences, func(backreference *regex.Backreference) bool {
		if backreference.Ambiguous {
			return slices.Contains(backreference.Resolved, node)
		}
		return backreference.Resolved[0] == node
	})
	return &groupKnowledge{node: node, name: name, used: used, index: index}
}

type regexIntelliSense struct {
	ctx       rule.RuleContext
	knowledge []*regexKnowledge
	bindings  map[*sonar.Variable]*regexKnowledge // lookup only
}

func newRegexIntelliSense(ctx rule.RuleContext) *regexIntelliSense {
	return &regexIntelliSense{ctx: ctx, bindings: map[*sonar.Variable]*regexKnowledge{}}
}

func (r *regexIntelliSense) getKnowledge() []*regexKnowledge {
	return r.knowledge
}

func (r *regexIntelliSense) collectKnowledge(node *ast.Node) {
	regexNode := node
	if node.Kind == ast.KindCallExpression && regex.IsStringRegexMethodCall(node, r.ctx) {
		/* implicit regex */
		regexNode = sonar.Unparen(node.Arguments()[0])
	}
	parsed := regex.GetParsedRegex(regexNode, r.ctx)
	if parsed != nil {
		r.knowledge = append(r.knowledge, makeRegexKnowledge(regexNode, parsed))
	}
}

func (r *regexIntelliSense) collectPatternMatcher(callExpr *ast.Node) {
	args := callExpr.Arguments()
	if sonar.IsMethodCall(callExpr) && len(args) > 0 {
		callee := sonar.Callee(callExpr)
		target := sonar.MemberObject(callee)
		matcher := sonar.GetLhsVariable(r.ctx, callExpr)
		if matcher != nil {
			method := sonar.MemberProperty(callee)
			if sonar.IsString(r.ctx, target) && slices.Contains([]string{"match", "matchAll"}, method.Text()) {
				/* str.match(pattern) */
				pattern := sonar.Unparen(args[0])
				r.bind(pattern, matcher)
			} else if method.Text() == "exec" && sonar.IsString(r.ctx, sonar.Unparen(args[0])) {
				/* pattern.exec(str) */
				pattern := target
				r.bind(pattern, matcher)
			}
		}
	}
}

func (r *regexIntelliSense) resolve(matcher *ast.Node) *regexKnowledge {
	variable := r.findVariable(matcher)
	if variable != nil {
		return r.bindings[variable]
	}
	return nil
}

func (r *regexIntelliSense) findRegex(node *ast.Node) *regexKnowledge {
	return r.findRegexRec(node, map[*ast.Node]struct{}{})
}

func (r *regexIntelliSense) findRegexRec(node *ast.Node, visited map[*ast.Node]struct{}) *regexKnowledge {
	if _, seen := visited[node]; !seen {
		visited[node] = struct{}{}
		variable := r.findVariable(node)
		if variable != nil {
			value := sonar.GetUniqueWriteUsage(r.ctx, variable.Name, node)
			if value != nil {
				found := r.findRegexRec(value, visited)
				if found != nil {
					return found
				}
			}
		}
	}
	for _, knowledge := range r.knowledge {
		if knowledge.node == node {
			return knowledge
		}
	}
	return nil
}

func (r *regexIntelliSense) bind(pattern *ast.Node, matcher *sonar.Variable) {
	found := r.findRegex(pattern)
	if found != nil {
		found.matched = true
		r.bindings[matcher] = found
	}
}

func (r *regexIntelliSense) findVariable(node *ast.Node) *sonar.Variable {
	if node.Kind == ast.KindIdentifier {
		return sonar.GetVariableFromName(r.ctx, node.Text(), node)
	}
	return nil
}
