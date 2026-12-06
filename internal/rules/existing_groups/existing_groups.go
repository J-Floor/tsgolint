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
// Go translation of SonarJS rules/S6328/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6328/javascript
//
// DIVERGENCES:
//   - Regular expressions are parsed by the regexpp port in internal/sonar/regex
//     (see its DIVERGENCES), not by the JS engine plus regexpp.
//   - `isRequiredParserServices` is always true under tsgolint, so the TS
//     "reports nothing without types" behaviour has no equivalent.
//   - `Number(reference.value)` uses jsnum.FromString (JS StringToNumber), so
//     `$<Infinity>` counts as a group number, as in TS.

package existing_groups

import (
	"math"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

func buildNonExistingGroupMessage(groups string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "nonExistingGroup",
		Description: sonar.ExpandMessage("Referencing non-existing group{{groups}}.", sonar.MessageData{Key: "groups", Value: groups}),
	}
}

var ExistingGroupsRule = rule.Rule{
	Name: "existing-groups",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			ast.KindCallExpression: func(call *ast.Node) {
				if regex.IsStringReplaceCall(call, ctx) {
					args := call.Arguments()
					pattern, substr := sonar.Unparen(args[0]), sonar.Unparen(args[1])
					parsed := regex.GetParsedRegex(pattern, ctx)
					if parsed != nil {
						groups := extractGroups(parsed)
						references := regex.ExtractReferences(substr)
						var invalidReferences []regex.GroupReference
						for _, ref := range references {
							if !isReferencingExistingGroup(ref, groups) {
								invalidReferences = append(invalidReferences, ref)
							}
						}
						if len(invalidReferences) > 0 {
							raws := make([]string, 0, len(invalidReferences))
							for _, ref := range invalidReferences {
								raws = append(raws, ref.Raw)
							}
							plural := ""
							if len(invalidReferences) > 1 {
								plural = "s"
							}
							groupsText := plural + ": " + strings.Join(raws, ", ")
							sonar.Report(ctx, sonar.ReportDescriptor{
								Node:    substr,
								Message: buildNonExistingGroupMessage(groupsText),
							}, nil)
						}
					}
				}
			},
		}
	},
}

type capturingGroups struct {
	names  map[string]struct{} // membership only
	groups int
}

func (c *capturingGroups) add(name string, hasName bool) {
	if hasName {
		c.names[name] = struct{}{}
	}
	c.groups++
}

func (c *capturingGroups) has(name string) bool {
	_, ok := c.names[name]
	return ok
}

func (c *capturingGroups) count() int {
	return c.groups
}

func extractGroups(parsed *regex.RegExpLiteral) *capturingGroups {
	groups := &capturingGroups{names: map[string]struct{}{}}
	regex.VisitRegExpAST(parsed, regex.RegExpVisitorHandlers{
		OnCapturingGroupEnter: func(group *regex.CapturingGroup) { groups.add(group.Name, group.HasName) },
	})
	return groups
}

func isReferencingExistingGroup(reference regex.GroupReference, groups *capturingGroups) bool {
	index := float64(jsnum.FromString(reference.Value))
	if math.IsNaN(index) {
		name := reference.Value
		return groups.has(name)
	}
	return index >= 1 && index <= float64(groups.count())
}
