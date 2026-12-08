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
// Go translation of SonarJS rules/S4323/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4323/javascript
//
// DIVERGENCES:
//   - The TS message is a raw string (`message`), so the rule-local message ids
//     are "unionType" and "intersectionType", one per kind of composite type.
//   - TS reports the secondary locations as JSON inside the message (sonarRuntime).
//     Go emits them as labeled ranges, label "Following occurrence.".
//   - The `usage` Map is a local of Run (no package-level state). Its insertion
//     order (Map iteration order) is kept with a slice of keys next to the map.
//   - `getAncestors(node).find(TSTypeAliasDeclaration)` walks the ESTree parents
//     (sonar.ESTreeParent) and checks the TS kind.
//   - Union members are unwrapped with ast.SkipTypeParentheses, as
//     typescript-estree drops ParenthesizedType. A `null` type is a LiteralTypeNode
//     holding a NullKeyword in TS, and TSNullKeyword in ESTree; `undefined` is a
//     keyword type in both.
//   - `localeCompare` is replaced by plain byte order (slices.Sort). The sorted
//     texts only form the grouping key, which is never shown, so grouping is the
//     same except for strings that localeCompare treats as equal while they differ.
//   - The TS rule does not use parser services, so no IsRequiredParserServices
//     check is made.

package use_type_alias

import (
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const typeThreshold = 2
const usageThreshold = 2

func buildMessage(kind string) rule.RuleMessage {
	if kind == "union" {
		return rule.RuleMessage{
			Id:          "unionType",
			Description: "Replace this union type with a type alias.",
		}
	}
	return rule.RuleMessage{
		Id:          "intersectionType",
		Description: "Replace this intersection type with a type alias.",
	}
}

// nodeText is `sourceCode.getText(node)`: the source text over the trimmed range.
func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

// isNullableType is true for a union with a single non-null, non-undefined member.
func isNullableType(node *ast.Node) bool {
	if node.Kind != ast.KindUnionType {
		return false
	}
	count := 0
	for _, t := range node.AsUnionTypeNode().Types.Nodes {
		t = ast.SkipTypeParentheses(t)
		if !isNullType(t) && t.Kind != ast.KindUndefinedKeyword {
			count++
		}
	}
	return count == 1
}

// isNullType is the ESTree TSNullKeyword: a LiteralTypeNode holding `null`.
func isNullType(t *ast.Node) bool {
	return t.Kind == ast.KindLiteralType && t.AsLiteralTypeNode().Literal.Kind == ast.KindNullKeyword
}

var UseTypeAliasRule = rule.Rule{
	Name: "use-type-alias",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		// usage: text key -> composite type nodes, in insertion order.
		usage := map[string][]*ast.Node{}
		var usageKeys []string

		onComposite := func(node *ast.Node) {
			for ancestor := sonar.ESTreeParent(node); ancestor != nil; ancestor = sonar.ESTreeParent(ancestor) {
				if ancestor.Kind == ast.KindTypeAliasDeclaration {
					return
				}
			}

			var types []*ast.Node
			if node.Kind == ast.KindUnionType {
				types = node.AsUnionTypeNode().Types.Nodes
			} else {
				types = node.AsIntersectionTypeNode().Types.Nodes
			}
			if len(types) <= typeThreshold {
				return
			}

			if isNullableType(node) {
				return
			}

			texts := make([]string, 0, len(types))
			for _, typeNode := range types {
				texts = append(texts, nodeText(ctx, ast.SkipTypeParentheses(typeNode)))
			}
			slices.Sort(texts)
			text := strings.Join(texts, "|")
			if occurrences, ok := usage[text]; ok {
				usage[text] = append(occurrences, node)
			} else {
				usage[text] = []*ast.Node{node}
				usageKeys = append(usageKeys, text)
			}
		}

		onProgramExit := func(_ *ast.Node) {
			for _, key := range usageKeys {
				nodes := usage[key]
				if len(nodes) > usageThreshold {
					node, rest := nodes[0], nodes[1:]
					kind := "intersection"
					if node.Kind == ast.KindUnionType {
						kind = "union"
					}
					secondaryLocations := make([]sonar.IssueLocation, 0, len(rest))
					for _, occurrence := range rest {
						secondaryLocations = append(secondaryLocations,
							sonar.ToSecondaryLocation(ctx.SourceFile, occurrence, "Following occurrence."))
					}
					sonar.Report(
						ctx,
						sonar.ReportDescriptor{
							Node:    node,
							Message: buildMessage(kind),
						},
						secondaryLocations,
					)
				}
			}
		}

		return rule.RuleListeners{
			ast.KindUnionType:        onComposite,
			ast.KindIntersectionType: onComposite,
			ast.KindEndOfFile:        onProgramExit,
		}
	},
}
