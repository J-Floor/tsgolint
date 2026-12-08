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
// Go translation of SonarJS rules/S8968/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S8968/javascript
//
// DIVERGENCES:
//   - `CallExpression:exit` is the KindCallExpression exit listener. A call to
//     `import(...)` (ESTree ImportExpression) is skipped.
//   - The callee, the last argument and the guard test are read unparenthesised
//     (ESTree has no parenthesis nodes). FUNCTION_NODES.includes(lastArgument.type)
//     becomes "last argument is a FunctionExpression or an ArrowFunction"
//     (a FunctionDeclaration cannot be an argument).
//   - ESTree `Identifier` parameter (getFirstIdentifierParamName,
//     getVitestSkipAccessor): a Parameter whose name is an Identifier, with no
//     `...` and no initializer (those are ESTree RestElement / AssignmentPattern).
//     An `ObjectPattern` property is a BindingElement with no `...`, a
//     non-computed Identifier key (its property name, or its name when shorthand),
//     and an Identifier name with no initializer.
//   - `fixer.replaceText(node, ...)` / `getText(node)` use the trimmed node range
//     (utils.TrimNodeTextRange), which equals the ESTree range.
//   - removeLines: the line start is found by scanning back to the previous
//     line terminator (\n or \r) instead of ESLint's getIndexFromLoc; the
//     trailing newline is `\r?\n` as in TS.
//   - `isRequiredParserServices` is not involved; the helpers run with the
//     program's types as usual.
//   - Message ids are the TS ones (`mocha`, `vitest`, `playwright`, `nodeTest`,
//     `bun`, `suggest*`). A diagnostic without a suggestion (TS `suggest:
//     undefined`) is reported with ReportNode.

package explicit_test_skip

import (
	"regexp"
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

var messages = map[string]string{
	"mocha":      "Call `this.skip()` instead of returning early.",
	"vitest":     "Call the test context's `skip()` instead of returning early.",
	"playwright": "Call `test.skip(condition)` instead of returning early.",
	"nodeTest":   "Call the test context's `skip()` before returning early.",
	"bun":        "Move the condition to `test.skipIf()` instead of returning early.",
}

var suggestionMessages = map[string]string{
	"suggestMochaSkip":      "Replace with `this.skip()`.",
	"suggestVitestSkip":     "Replace with the test context's `skip()`.",
	"suggestPlaywrightSkip": "Replace with `test.skip(condition)`.",
	"suggestNodeTestSkip":   "Call the test context's `skip()` before returning.",
	"suggestBunSkipIf":      "Move the condition to `test.skipIf()`.",
}

func buildMessage(id string) rule.RuleMessage {
	return rule.RuleMessage{Id: id, Description: messages[id]}
}

func buildSuggestionMessage(id string) rule.RuleMessage {
	return rule.RuleMessage{Id: id, Description: suggestionMessages[id]}
}

var (
	playwrightModules = []string{"@playwright/test"}
	nodeTestModules   = []string{"node:test"}
	bunModules        = []string{"bun:test"}
	vitestModules     = []string{"vitest"}
	mochaModules      = []string{"mocha"}
	jestImports       = []string{"jest", "@jest/globals"}
	jestDependencies  = []string{"jest"}
	jasmineModules    = []string{"jasmine", "jasmine-core", "jasmine-node", "karma-jasmine"}
	avaModules        = []string{"ava"}
	qunitModules      = []string{"qunit"}
)

const excluded = "excluded"

// detectFramework: see the long comment in the TS rule. Jest and Jasmine are
// excluded outright (no `this.skip()`-style in-body skip), AVA and QUnit already
// fail a test that completes without an assertion. A file's own explicit import of
// a covered framework is checked before the Jest/Jasmine/AVA/QUnit exclusion, and
// takes precedence over it, because those four are detected via
// importsOrDependsOnModule, which also matches the project's package.json
// dependencies. Absent an explicit import, Mocha is checked last via the
// project's dependencies; if nothing indicates Mocha, the file is excluded.
func detectFramework(ctx rule.RuleContext) string {
	if sonar.ImportsModule(ctx, playwrightModules) {
		return "playwright"
	}
	if sonar.ImportsModule(ctx, nodeTestModules) {
		return "nodeTest"
	}
	if sonar.ImportsModule(ctx, bunModules) {
		return "bun"
	}
	if sonar.ImportsModule(ctx, vitestModules) {
		return "vitest"
	}
	if sonar.ImportsModule(ctx, mochaModules) {
		return "mocha"
	}
	if sonar.ImportsOrDependsOnModule(ctx, jestImports, jestDependencies) {
		return excluded
	}
	if sonar.ImportsOrDependsOnModule(ctx, jasmineModules, jasmineModules) {
		return excluded
	}
	if sonar.ImportsOrDependsOnModule(ctx, avaModules, avaModules) {
		return excluded
	}
	if sonar.ImportsOrDependsOnModule(ctx, qunitModules, qunitModules) {
		return excluded
	}
	// Neither imported directly in this file nor excluded: fall back to the project's
	// dependency manifest for Playwright/Vitest, which sometimes run test files that
	// don't literally import the framework (e.g. via a shared fixture re-export).
	if sonar.ImportsOrDependsOnModule(ctx, playwrightModules, playwrightModules) {
		return "playwright"
	}
	if sonar.ImportsOrDependsOnModule(ctx, vitestModules, vitestModules) {
		return "vitest"
	}
	if sonar.ImportsOrDependsOnModule(ctx, mochaModules, mochaModules) {
		return "mocha"
	}
	return excluded
}

var ExplicitTestSkipRule = rule.Rule{
	Name: "explicit-test-skip",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		framework := detectFramework(ctx)
		if framework == excluded {
			return rule.RuleListeners{}
		}

		return rule.RuleListeners{
			rule.ListenerOnExit(ast.KindCallExpression): func(call *ast.Node) {
				if call.Expression().Kind == ast.KindImportKeyword {
					return
				}
				callback := extractCallback(ctx, call, framework)
				if callback == nil || callback.Body() == nil || callback.Body().Kind != ast.KindBlock {
					return
				}

				statements := callback.Body().Statements()
				if len(statements) < 2 || statements[0].Kind != ast.KindIfStatement {
					return
				}

				guard := statements[0]
				if guard.AsIfStatement().ElseStatement != nil {
					return
				}

				returnStatement := getSoleReturnWithoutValue(guard.AsIfStatement().ThenStatement)
				if returnStatement != nil {
					suggestions := buildSuggestions(ctx, framework, call, callback, guard)
					if len(suggestions) == 0 {
						ctx.ReportNode(returnStatement, buildMessage(framework))
						return
					}
					ctx.ReportNodeWithSuggestions(returnStatement, buildMessage(framework), func() []rule.RuleSuggestion {
						return suggestions
					})
				}
			},
		}
	},
}

// extractCallback returns a recognized it/test call's callback, or nil. The callback
// is always the last argument regardless of how many arguments precede it, to cover
// the 3-argument `test(name, options, fn)` form used by node:test and Playwright.
// Calls already marked `.skip` are ignored: such a test can never be misreported as
// "passed", since it never runs at all.
func extractCallback(ctx rule.RuleContext, call *ast.Node, framework string) *ast.Node {
	if !isRecognizedTestCall(ctx, call, framework) {
		return nil
	}
	callee := sonar.Callee(call)
	if sonar.IsMemberExpression(callee) &&
		!sonar.IsComputedMember(callee) &&
		sonar.IsIdentifier(sonar.MemberProperty(callee), "skip") {
		return nil
	}
	args := call.Arguments()
	if len(args) == 0 {
		return nil
	}
	lastArgument := sonar.Unparen(args[len(args)-1])
	if lastArgument.Kind == ast.KindFunctionExpression || lastArgument.Kind == ast.KindArrowFunction {
		return lastArgument
	}
	return nil
}

// isRecognizedTestCall: Mocha and Vitest share the same `it`/`test` call shape (see
// the TS comment); Playwright has its own `test` export and modifier set; node:test
// and Bun keep the literal-name matching of isTestCase.
func isRecognizedTestCall(ctx rule.RuleContext, call *ast.Node, framework string) bool {
	switch framework {
	case "mocha", "vitest":
		return sonartesting.IsMochaTestConstruct(ctx, call, sonartesting.TestFunctionNames, false)
	case "playwright":
		qualifiers := sonartesting.GetPlaywrightTestQualifiers(ctx, sonar.Callee(call))
		if qualifiers == nil {
			return false
		}
		return !slices.ContainsFunc(qualifiers, func(qualifier string) bool {
			_, ok := sonartesting.PlaywrightTestModifiers[qualifier]
			return !(qualifier == "skip" || ok)
		})
	case "nodeTest", "bun":
		return sonartesting.IsTestCase(call)
	}
	return false
}

// getSoleReturnWithoutValue returns the `return;` statement if statement is exactly
// that, either directly or as the only statement of a block. A `return` with a value
// is excluded, and so is a block with more than one statement.
func getSoleReturnWithoutValue(statement *ast.Node) *ast.Node {
	if statement.Kind == ast.KindReturnStatement {
		if statement.Expression() == nil {
			return statement
		}
		return nil
	}
	if statement.Kind == ast.KindBlock && len(statement.Statements()) == 1 {
		return getSoleReturnWithoutValue(statement.Statements()[0])
	}
	return nil
}

func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

// buildSuggestions builds the `suggest` fixes for the diagnostic, or nil when the
// callback's shape doesn't give the fix a safe place to call the framework's skip
// mechanism from (see the TS comment).
func buildSuggestions(ctx rule.RuleContext, framework string, call, callback, guard *ast.Node) []rule.RuleSuggestion {
	ifStatement := guard.AsIfStatement()
	condition := nodeText(ctx, sonar.Unparen(ifStatement.Expression))
	consequent := ifStatement.ThenStatement
	switch framework {
	case "playwright":
		base, _ := sonartesting.CollectMemberChain(sonar.Callee(call))
		calleeName := nodeText(ctx, base)
		return []rule.RuleSuggestion{{
			Message:  buildSuggestionMessage("suggestPlaywrightSkip"),
			FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, guard, calleeName+".skip("+condition+");")},
		}}
	case "nodeTest":
		contextParamName, ok := getFirstIdentifierParamName(callback)
		if !ok {
			return nil
		}
		return []rule.RuleSuggestion{{
			Message:  buildSuggestionMessage("suggestNodeTestSkip"),
			FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, consequent, "{ "+contextParamName+".skip(); return; }")},
		}}
	case "vitest":
		skipAccessor, ok := getVitestSkipAccessor(callback)
		if !ok {
			return nil
		}
		return []rule.RuleSuggestion{{
			Message:  buildSuggestionMessage("suggestVitestSkip"),
			FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, consequent, "{ "+skipAccessor+"(); }")},
		}}
	case "bun":
		callee := sonar.Callee(call)
		if callee.Kind != ast.KindIdentifier || len(callback.Parameters()) > 0 {
			return nil
		}
		calleeName := callee.Text()
		return []rule.RuleSuggestion{{
			Message: buildSuggestionMessage("suggestBunSkipIf"),
			FixesArr: []rule.RuleFix{
				rule.RuleFixReplace(ctx.SourceFile, callee, calleeName+".skipIf("+condition+")"),
				removeLines(ctx, guard),
			},
		}}
	case "mocha":
		if callback.Kind != ast.KindFunctionExpression {
			return nil
		}
		return []rule.RuleSuggestion{{
			Message:  buildSuggestionMessage("suggestMochaSkip"),
			FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, consequent, "{ this.skip(); }")},
		}}
	}
	return nil
}

var leadingNewline = regexp.MustCompile(`^\r?\n`)

// removeLines removes the whole lines a node occupies, including its leading
// indentation and trailing newline. It only reads correctly for a statement that is
// the sole content of the line(s) it occupies, which is the case for the `if` guard.
func removeLines(ctx rule.RuleContext, node *ast.Node) rule.RuleFix {
	text := ctx.SourceFile.Text()
	nodeRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
	lineStart := nodeRange.Pos()
	for lineStart > 0 && text[lineStart-1] != '\n' && text[lineStart-1] != '\r' {
		lineStart--
	}
	nodeEnd := nodeRange.End()
	end := nodeEnd
	if m := leadingNewline.FindString(text[nodeEnd:]); m != "" {
		end += len(m)
	}
	return rule.RuleFixRemoveRange(core.NewTextRange(lineStart, end))
}

// isPlainIdentifierParameter: ESTree `Identifier` parameter (no `...`, no initializer).
func isPlainIdentifierParameter(param *ast.Node) bool {
	return param.Kind == ast.KindParameter &&
		param.Name().Kind == ast.KindIdentifier &&
		param.AsParameterDeclaration().DotDotDotToken == nil &&
		param.Initializer() == nil
}

// getFirstIdentifierParamName returns the callback's first parameter name, when it's
// a plain identifier (e.g. node:test's `t` in `test('...', t => { ... })`).
func getFirstIdentifierParamName(callback *ast.Node) (string, bool) {
	params := callback.Parameters()
	if len(params) > 0 && isPlainIdentifierParameter(params[0]) {
		return params[0].Name().Text(), true
	}
	return "", false
}

// getVitestSkipAccessor returns an expression that evaluates to Vitest's test-context
// `skip` function, or false when the callback's first parameter doesn't already
// expose one:
//   - `({ skip }) => {}` or `({ skip: renamed }) => {}`: the destructured local binding.
//   - `(ctx) => {}`: `ctx.skip`.
func getVitestSkipAccessor(callback *ast.Node) (string, bool) {
	params := callback.Parameters()
	if len(params) == 0 {
		return "", false
	}
	firstParam := params[0]
	if isPlainIdentifierParameter(firstParam) {
		return firstParam.Name().Text() + ".skip", true
	}
	if firstParam.Kind == ast.KindParameter &&
		firstParam.Name().Kind == ast.KindObjectBindingPattern &&
		firstParam.AsParameterDeclaration().DotDotDotToken == nil &&
		firstParam.Initializer() == nil {
		for _, property := range firstParam.Name().AsBindingPattern().Elements.Nodes {
			if property.Kind != ast.KindBindingElement ||
				property.AsBindingElement().DotDotDotToken != nil ||
				property.Initializer() != nil {
				continue
			}
			key := property.AsBindingElement().PropertyName
			if key == nil {
				key = property.Name()
			}
			if sonar.IsIdentifier(key, "skip") && property.Name().Kind == ast.KindIdentifier {
				return property.Name().Text(), true
			}
		}
	}
	return "", false
}
