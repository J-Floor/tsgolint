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
// Go translation of SonarJS rules/helpers/regex/rule-template.ts and
// rules/helpers/regex/alternation.ts (master @ 7d097df4). The Alternation type
// is in ast_full.go.
// Ported symbols: RegexRuleContext, RegexReportDescriptor, createRegExpRule.
//
// Usage, as close to the TS as Go allows (S6035, prefer-character-class):
//
//	var Rule = regex.CreateRegExpRule("prefer-character-class",
//		func(context *regex.RegexRuleContext) regex.RegExpVisitorHandlers {
//			checkAlternation := func(alternation regex.Alternation) {
//				alternatives := alternation.GetAlternatives()
//				if len(alternatives) <= 1 {
//					return
//				}
//				if slices.ContainsFunc(alternatives, ...) { // TS: alternatives.every(...)
//					context.ReportRegExpNode(regex.RegexReportDescriptor{
//						Message:    buildMessage(),
//						RegexpNode: alternation, // Node: context.Node is the default
//					})
//				}
//			}
//			return regex.RegExpVisitorHandlers{
//				OnPatternEnter:        func(n *regex.Pattern) { checkAlternation(n) },
//				OnGroupEnter:          func(n *regex.Group) { checkAlternation(n) },
//				OnCapturingGroupEnter: func(n *regex.CapturingGroup) { checkAlternation(n) },
//				OnAssertionEnter: func(n *regex.Assertion) {
//					if n.Kind == "lookahead" || n.Kind == "lookbehind" {
//						checkAlternation(n)
//					}
//				},
//			}
//		})
//
// DIVERGENCES:
//   - `createRegExpRule(handlers, meta)` returns a Rule.RuleModule; Go returns a
//     rule.Rule and takes its name (the kebab-case rule name) instead of `meta`.
//     The handlers factory is called once per parsed regex, as in TS, so a
//     `let flags` of the factory is per regex. Rule options are available as
//     context.Options (TS `context.options`).
//   - `context` is a *RegexRuleContext that embeds rule.RuleContext (the TS
//     context is `Object.create(context)` with `node` and `reportRegExpNode` added).
//     `context.node` is the field Node; `context.reportRegExpNode(d, secondaries?)`
//     is the method ReportRegExpNode(d, secondaries...).
//   - The descriptor carries the final message (rule.RuleMessage: Id = messageId or
//     a rule-local id, Description = text) in Message instead of `message` /
//     `messageId` / `data`. Its `node` is optional: the zero value stands for
//     `context.node`, which is what every TS caller passes. Fixes / Suggestions
//     replace `fix` / `suggest`.
//   - The `Literal[regex]`, `NewExpression` and `CallExpression` selectors are the
//     enter listeners of KindRegularExpressionLiteral (checked with
//     sonar.IsRegexLiteral), KindNewExpression and KindCallExpression (an
//     `import(...)` call, an ESTree ImportExpression, is skipped). The reported
//     argument node `callExpr.arguments[0]` is unparenthesised (ESTree has no
//     parentheses).
//   - `isRequiredParserServices(...) ? parserServices : null` is
//     sonar.IsRequiredParserServices(ctx), always true under tsgolint.
//   - Locations are UTF-8 byte ranges (GetRegexpLocation); a null location (an
//     empty range) skips the report, as in TS. Secondary locations are labeled
//     ranges (sonar.Report).

package regex

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// RegexRuleContext is the Go form of `RegexRuleContext`: the rule context that
// also includes the ESTree node denoting the regular expression (string) literal.
type RegexRuleContext struct {
	rule.RuleContext
	// Node is `context.node`.
	Node *ast.Node
	// Options are the rule options as tsgolint passes them to Run.
	Options any
}

// RegexReportDescriptor is the Go form of `RegexReportDescriptor`.
type RegexReportDescriptor struct {
	// Message is the final message.
	Message rule.RuleMessage
	// RegexpNode is `regexpNode`: the regexpp node to report.
	RegexpNode Node
	// Node is `node`: the node holding the regex. nil means context.Node.
	Node *ast.Node
	// Offset is `offset` (TS default [0, 0]): UTF-16 shifts of the start and end.
	Offset [2]int
	// Fixes (TS `fix`) or Suggestions (TS `suggest`).
	Fixes       func() []rule.RuleFix
	Suggestions func() []rule.RuleSuggestion
}

// ReportRegExpNode is the Go form of `context.reportRegExpNode(descriptor,
// secondaryLocations?)`.
func (context *RegexRuleContext) ReportRegExpNode(descriptor RegexReportDescriptor, secondaryLocations ...sonar.IssueLocation) {
	node := descriptor.Node
	if node == nil {
		node = context.Node
	}
	loc := GetRegexpLocation(node, descriptor.RegexpNode, context.RuleContext, descriptor.Offset)
	if loc != nil {
		sonar.Report(context.RuleContext, sonar.ReportDescriptor{
			Message:     descriptor.Message,
			Loc:         loc,
			Fixes:       descriptor.Fixes,
			Suggestions: descriptor.Suggestions,
		}, secondaryLocations)
	}
}

// CreateRegExpRule is the Go form of `createRegExpRule(handlers, meta)`: the rule
// template to create regex rules. name is the rule name; handlers is called for
// every regex found.
func CreateRegExpRule(name string, handlers func(context *RegexRuleContext) RegExpVisitorHandlers) rule.Rule {
	return rule.Rule{
		Name: name,
		Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
			checkRegex := func(node *ast.Node, regExpAST *RegExpLiteral) {
				if regExpAST == nil {
					return
				}
				context := &RegexRuleContext{RuleContext: ctx, Node: node, Options: options}
				VisitRegExpAST(regExpAST, handlers(context))
			}

			checkLiteral := func(literal *ast.Node) {
				if !sonar.IsRegexLiteral(literal) {
					return
				}
				checkRegex(literal, GetParsedRegex(literal, ctx))
			}

			checkCallExpression := func(callExpr *ast.Node) {
				if callExpr.Kind == ast.KindCallExpression && callExpr.Expression().Kind == ast.KindImportKeyword {
					return
				}
				parsedRegex := GetParsedRegex(callExpr, ctx)
				args := callExpr.Arguments()
				if parsedRegex == nil && sonar.IsRequiredParserServices(ctx) && IsStringRegexMethodCall(callExpr, ctx) {
					implicitRegex := args[0]
					parsedRegex = GetParsedRegex(implicitRegex, ctx)
				}
				if parsedRegex == nil {
					return // TS: checkRegex(callExpr.arguments[0], null) does nothing
				}
				checkRegex(sonar.Unparen(args[0]), parsedRegex)
			}

			return rule.RuleListeners{
				ast.KindRegularExpressionLiteral: checkLiteral,
				ast.KindNewExpression:            checkCallExpression,
				ast.KindCallExpression:           checkCallExpression,
			}
		},
	}
}
