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
// Go translation of SonarJS rules/S5914/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5914/javascript
//
// DIVERGENCES:
//   - The constant evaluation of constant-evaluation.ts is in constant_evaluation.go;
//     its own DIVERGENCES block lists where JS runtime semantics are re-implemented.
//   - The rule listens on CallExpression and MemberExpression like the TS: in Go that is
//     KindCallExpression (not `import(...)`, which is an ESTree ImportExpression),
//     KindPropertyAccessExpression (not a JSX tag name, an ESTree JSXMemberExpression) and
//     KindElementAccessExpression.
//   - ESTree has no parentheses: the assertion's actual / expected operands are
//     unparenthesised before they are tested for freshness, resolved or reported
//     (so `({}).should.be.ok` is reported on `{}`).
//   - isFreshReferenceExpression: `ObjectExpression` / `ArrayExpression` are the object
//     and array literals that are not destructuring targets, `Literal[regex]` is a
//     regular expression literal.
//   - replaceCalleeMethodName: `callee.type !== 'MemberExpression'` is also true for a
//     callee that is an optional chain ended by parentheses, `(a?.b)(x)` (an ESTree
//     ChainExpression).
//   - Message ids are the TS ones: issue, freshIdentity, freshPredicate and
//     suggestDeepEquality. The `data` of the TS tests is checked through the message
//     texts of the snapshot, as the Go rule tester has no `data` field.

package no_trivial_assertions

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildIssueMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "issue",
		Description: "Replace this assertion; it always succeeds.",
	}
}

// hint targeted at identity comparisons against a freshly-created value: name the deep equality
// matcher for the assertion's own style, since it's almost always what was meant
func buildFreshIdentityMessage(matcher string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "freshIdentity",
		Description: "Use `" + matcher + "` instead; freshly-created values are never identical to other values.",
	}
}

// hint for predicate assertions on a freshly-created value, where the truthiness/nullishness is statically known
func buildFreshPredicateMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "freshPredicate",
		Description: "Replace this assertion; the value is freshly created here, so the result is independent of the code under test.",
	}
}

func buildSuggestDeepEqualityMessage(matcher string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestDeepEquality",
		Description: "Replace with `" + matcher + "`.",
	}
}

// trivialAssertion is `TrivialAssertion`: suggestion is the optional `suggest`
// (a single suggestion; nil when the TS gives `undefined`).
type trivialAssertion struct {
	reportNode *ast.Node
	message    rule.RuleMessage
	suggestion *deepEqualitySuggestion
}

// deepEqualitySuggestion is a `Rule.SuggestionReportDescriptor` with `messageId:
// 'suggestDeepEquality'`: the matcher is its data, the fix replaces `node` by `text`.
type deepEqualitySuggestion struct {
	matcher string
	node    *ast.Node
	text    string
}

var NoTrivialAssertionsRule = rule.Rule{
	Name: "no-trivial-assertions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		checkAssertion := func(node *ast.Node) {
			assertion := sonartesting.ExtractTestAssertion(ctx, node)
			var trivial *trivialAssertion
			if assertion != nil {
				trivial = getTrivialAssertion(ctx, assertion)
			}
			if trivial == nil {
				return
			}
			if trivial.suggestion == nil {
				ctx.ReportNode(trivial.reportNode, trivial.message)
				return
			}
			suggestion := trivial.suggestion
			ctx.ReportNodeWithSuggestions(trivial.reportNode, trivial.message, func() []rule.RuleSuggestion {
				return []rule.RuleSuggestion{{
					Message:  buildSuggestDeepEqualityMessage(suggestion.matcher),
					FixesArr: []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, suggestion.node, suggestion.text)},
				}}
			})
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				checkAssertion(node)
			},
			ast.KindPropertyAccessExpression: func(node *ast.Node) {
				if ast.IsJsxTagName(node) {
					return
				}
				checkAssertion(node)
			},
			ast.KindElementAccessExpression: checkAssertion,
		}
	},
}

// getTrivialAssertion classifies the assertion as trivially true (always guaranteed to
// succeed) and picks the most informative message for the underlying cause. An
// assertion that is guaranteed to always *fail* is not reported here: it's
// self-correcting, since it makes the test suite fail immediately. The one exception
// is an identity comparison against a freshly-created value, which is reported
// regardless of which way it resolves, since it usually signals a toBe/toEqual mixup.
// It returns the node to report and the corresponding message, or nil if the assertion
// isn't trivially true.
func getTrivialAssertion(ctx rule.RuleContext, assertion *sonartesting.Assertion) *trivialAssertion {
	switch assertion.Kind {
	case sonartesting.KindPredicate:
		return resolvePredicateAssertion(ctx, assertion)
	case sonartesting.KindComparison:
		return resolveComparisonAssertion(ctx, assertion)
	default:
		return nil
	}
}

func resolvePredicateAssertion(ctx rule.RuleContext, assertion *sonartesting.Assertion) *trivialAssertion {
	actualNode := sonar.Unparen(assertion.Actual)
	actual, ok := resolveConstantPrimitiveValue(ctx, actualNode, nil)
	if ok && predicateHolds(assertion.Predicate, actual) != assertion.Negated {
		return &trivialAssertion{reportNode: actualNode, message: buildIssueMessage()}
	}
	if isFreshReferenceExpression(actualNode) &&
		freshReferencePredicateHolds(assertion.Predicate) != assertion.Negated {
		return &trivialAssertion{reportNode: actualNode, message: buildFreshPredicateMessage()}
	}
	return nil
}

func resolveComparisonAssertion(ctx rule.RuleContext, assertion *sonartesting.Assertion) *trivialAssertion {
	actualNode := sonar.Unparen(assertion.Actual)
	expectedNode := sonar.Unparen(assertion.Expected)
	if assertion.Comparison == sonartesting.ComparisonStrict {
		// a freshly-created value on either side makes strict equality trivially fail (or
		// trivially succeed when negated), and is flagged either way: it's a common
		// toBe/toEqual mixup. Loose equality is excluded because object-to-primitive coercion
		// can make comparisons like `[] == false` pass.
		if isFreshReferenceExpression(actualNode) {
			return &trivialAssertion{
				reportNode: actualNode,
				message:    buildFreshIdentityMessage(getDeepEqualityMatcher(assertion.Style, assertion.Negated)),
				suggestion: getFreshIdentitySuggestion(ctx, assertion),
			}
		}
		if isFreshReferenceExpression(expectedNode) {
			return &trivialAssertion{
				reportNode: expectedNode,
				message:    buildFreshIdentityMessage(getDeepEqualityMatcher(assertion.Style, assertion.Negated)),
				suggestion: getFreshIdentitySuggestion(ctx, assertion),
			}
		}
	}
	// both sides are constant (syntactically or via a resolved binding): for strict or loose
	// equality the comparison result is statically determined. Deep equality is intentionally
	// skipped via an explicit whitelist to avoid widening this rule when assertion helper
	// comparison kinds evolve.
	if assertion.Comparison == sonartesting.ComparisonStrict || assertion.Comparison == sonartesting.ComparisonLoose {
		actual, actualOk := resolveConstantPrimitiveValue(ctx, actualNode, nil)
		expected, expectedOk := resolveConstantPrimitiveValue(ctx, expectedNode, nil)
		if actualOk && expectedOk {
			var equal bool
			if assertion.Comparison == sonartesting.ComparisonStrict {
				equal = strictEqualityHolds(assertion.Style, actual, expected)
			} else {
				equal = looseEquals(actual, expected)
			}
			if equal != assertion.Negated {
				return &trivialAssertion{reportNode: actualNode, message: buildIssueMessage()}
			}
		}
	}
	return nil
}

// getDeepEqualityMatcher names the deep equality matcher that most likely fixes a
// `freshIdentity` finding, for the assertion's own style and negation, so the
// suggestion reads naturally regardless of which library the offending assertion came
// from.
func getDeepEqualityMatcher(style sonartesting.AssertionStyle, negated bool) string {
	pick := func(notMatcher, matcher string) string {
		if negated {
			return notMatcher
		}
		return matcher
	}
	switch style {
	case sonartesting.StyleJestLike, sonartesting.StyleJasmine, sonartesting.StylePlaywright:
		return pick("not.toEqual", "toEqual")
	case sonartesting.StyleChaiBDD, sonartesting.StyleCypress:
		return pick("not.deep.equal", "deep.equal")
	case sonartesting.StyleChaiAssert:
		return pick("notDeepEqual", "deepEqual")
	case sonartesting.StyleNodeAssert:
		return pick("notDeepStrictEqual", "deepStrictEqual")
	}
	panic("unreachable: unknown assertion style " + string(style))
}

// getFreshIdentitySuggestion builds the suggestion that swaps a `freshIdentity`
// assertion's matcher for its deep equality counterpart, for the assertion's own style
// and negation. It returns nil when the assertion's shape doesn't map cleanly onto a
// single text edit (e.g. an unexpected AST shape).
func getFreshIdentitySuggestion(ctx rule.RuleContext, assertion *sonartesting.Assertion) *deepEqualitySuggestion {
	matcher := getDeepEqualityMatcher(assertion.Style, assertion.Negated)
	pick := func(notName, name string) string {
		if assertion.Negated {
			return notName
		}
		return name
	}
	switch assertion.Style {
	case sonartesting.StyleJestLike, sonartesting.StyleJasmine, sonartesting.StylePlaywright:
		// reportNode is always the matcher property identifier itself (e.g. `toBe` in
		// `expect(x).toBe(y)`), so it's always safe to rename in place
		return replacePropertyIdentifier(assertion.ReportNode, "toEqual", matcher)
	case sonartesting.StyleChaiBDD:
		// `eql` is chai's built-in alias for `.deep.equal`, so no chain restructuring is needed;
		// reportNode is always the matcher property identifier (e.g. `equal` in `.to.equal(y)`).
		// Report the inserted name (`eql`, with `not` left untouched when already present) so the
		// suggestion label matches the applied edit.
		return replacePropertyIdentifier(assertion.ReportNode, "eql", pick("not.eql", "eql"))
	case sonartesting.StyleChaiAssert:
		return replaceCalleeMethodName(assertion.Node, pick("notDeepEqual", "deepEqual"), matcher)
	case sonartesting.StyleNodeAssert:
		return replaceCalleeMethodName(assertion.Node, pick("notDeepStrictEqual", "deepStrictEqual"), matcher)
	case sonartesting.StyleCypress:
		return replaceCypressPredicateString(ctx, assertion, matcher)
	}
	panic("unreachable: unknown assertion style " + string(assertion.Style))
}

func replacePropertyIdentifier(reportNode *ast.Node, newName string, matcher string) *deepEqualitySuggestion {
	if reportNode == nil || reportNode.Kind != ast.KindIdentifier {
		return nil
	}
	return &deepEqualitySuggestion{matcher: matcher, node: reportNode, text: newName}
}

// replaceCalleeMethodName replaces the method name in an `obj.method(...)` call with
// `newName`. Only fires when the call is written as a member access:
// destructured/aliased imports like
// `import { strictEqual as same } from 'node:assert'; same(x, y)` make the callee a bare
// identifier bound to a specific function, so renaming its call site would reference an
// undefined binding instead of fixing the assertion.
func replaceCalleeMethodName(assertionNode *ast.Node, newName string, matcher string) *deepEqualitySuggestion {
	if assertionNode.Kind != ast.KindCallExpression {
		return nil
	}
	callee := sonar.Callee(assertionNode)
	if !sonar.IsMemberExpression(callee) || sonar.HasChainExpressionParent(callee) ||
		sonar.IsComputedMember(callee) || !sonar.IsIdentifier(sonar.MemberProperty(callee)) {
		return nil
	}
	return &deepEqualitySuggestion{matcher: matcher, node: sonar.MemberProperty(callee), text: newName}
}

// replaceCypressPredicateString: Cypress expresses the comparison as a Chai assertion
// string, e.g. `cy.wrap(x).should('equal', y)`, so the fix rewrites the string content
// instead of an identifier.
func replaceCypressPredicateString(ctx rule.RuleContext, assertion *sonartesting.Assertion, matcher string) *deepEqualitySuggestion {
	if assertion.Node.Kind != ast.KindCallExpression {
		return nil
	}
	arguments := assertion.Node.Arguments()
	if len(arguments) == 0 {
		return nil
	}
	predicateArg := sonar.Unparen(arguments[0])
	if predicateArg.Kind != ast.KindStringLiteral {
		return nil
	}
	predicateRange := utils.TrimNodeTextRange(ctx.SourceFile, predicateArg)
	quote := ctx.SourceFile.Text()[predicateRange.Pos() : predicateRange.Pos()+1]
	newValue := "deep.equal"
	if assertion.Negated {
		newValue = "not.deep.equal"
	}
	return &deepEqualitySuggestion{matcher: matcher, node: predicateArg, text: quote + newValue + quote}
}

// isFreshReferenceExpression checks if the given node is an expression that creates a
// new reference on each evaluation, and thus is always different from any other value.
// These expression types (ArrayExpression, ObjectExpression, FunctionExpression,
// ArrowFunctionExpression, ClassExpression, NewExpression) create a new reference on
// each evaluation, so they are always different from any other value.
func isFreshReferenceExpression(node *ast.Node) bool {
	// regex literals create a fresh RegExp object on each evaluation
	if sonar.IsRegexLiteral(node) {
		return true
	}
	switch node.Kind {
	case ast.KindArrayLiteralExpression:
		return sonar.IsArrayExpression(node)
	case ast.KindObjectLiteralExpression:
		return !sonar.IsDestructuringPattern(node)
	case ast.KindFunctionExpression, ast.KindArrowFunction, ast.KindClassExpression, ast.KindNewExpression:
		return true
	}
	return false
}
