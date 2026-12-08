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
// Go translation of SonarJS rules/S9027/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S9027/javascript
//
// DIVERGENCES:
//   - ESTree has no parenthesis nodes: callee, member objects, the `expect`
//     argument and call arguments are unparenthesised. A parenthesised optional
//     chain (`(a?.b())`) is an ESTree ChainExpression, so it never matches a
//     CallExpression / MemberExpression test (esObject / sonar.IsOptionalChain
//     checks); an unparenthesised actual that ends an optional chain
//     (`screen?.queryByRole('x')`) is a ChainExpression too and yields no query.
//   - `import(...)` is an ESTree ImportExpression, never a CallExpression: it is
//     skipped as an assertion and never counts as a `waitFor` call.
//   - The ESTree `MethodDefinition` inner FunctionExpression has no call parent, so
//     the waitFor ancestor walk only needs ArrowFunction / FunctionExpression kinds.
//   - Message ids are the TS ones (`presence`, `absence`). The fix is a mandatory
//     fix (TS `fix`), applied as the case output.
//   - The numeric array index test uses jsnum.FromString of the normalised literal
//     text (`1.0`, `0x1` are integers, as in JS).

package testing_library_query_assertion

import (
	"math"
	"regexp"
	"slices"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/jsnum"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/testinglibrary"
)

func buildPresenceMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "presence",
		Description: "A presence assertion should use a `getBy*` query so a missing element produces Testing Library diagnostics.",
	}
}

func buildAbsenceMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "absence",
		Description: "An absence assertion should use a `queryBy*` so it can observe a missing element.",
	}
}

var presenceMatchers = map[string]bool{"toBeInTheDocument": true, "toBeTruthy": true, "toBeDefined": true}
var absenceMatchers = map[string]bool{"toBeNull": true, "toBeFalsy": true}

var queryMethodRegexp = regexp.MustCompile(`^(get|query)(All)?By[A-Z]`)

var TestingLibraryQueryAssertionRule = rule.Rule{
	Name: "testing-library-query-assertion",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}

				assertion, ok := getAssertion(node)
				if !ok {
					return
				}

				query := getQueryCall(assertion.actual)
				if query == nil || isInTestingLibraryWaitFor(ctx, node) {
					return
				}

				queryMethod := getQueryMethod(query)
				if queryMethod == nil {
					return
				}
				callee := esObject(query.Expression())
				if callee == nil || !sonar.IsMemberExpression(callee) {
					return
				}
				receiver := sonar.MemberObject(callee)
				if receiver.Kind == ast.KindSuperKeyword || !isDirectTestingLibraryScreen(ctx, receiver) {
					return
				}

				name := queryMethod.Text()
				isGetQuery := strings.HasPrefix(name, "get")
				if assertion.presence == isGetQuery {
					return
				}

				var replacement string
				if isGetQuery {
					replacement = "query" + strings.TrimPrefix(name, "get")
				} else {
					replacement = "get" + strings.TrimPrefix(name, "query")
				}

				message := buildAbsenceMessage()
				if assertion.presence {
					message = buildPresenceMessage()
				}
				ctx.ReportNodeWithFixes(queryMethod, message, func() []rule.RuleFix {
					return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, queryMethod, replacement)}
				})
			},
		}
	},
}

// esObject is the unparenthesised node, or nil when it is a parenthesised optional
// chain (an ESTree ChainExpression, which is neither a CallExpression nor a
// MemberExpression).
func esObject(node *ast.Node) *ast.Node {
	if node == nil {
		return nil
	}
	unparenthesised := sonar.Unparen(node)
	if unparenthesised != node && ast.IsOptionalChain(unparenthesised) {
		return nil
	}
	return unparenthesised
}

type assertion struct {
	actual   *ast.Node
	presence bool
}

func getAssertion(node *ast.Node) (assertion, bool) {
	callee := sonar.Callee(node)
	if callee == nil || !sonar.IsMemberExpression(callee) ||
		sonar.IsComputedMember(callee) ||
		!sonar.IsIdentifier(sonar.MemberProperty(callee)) ||
		len(node.Arguments()) != 0 {
		return assertion{}, false
	}

	matcher := sonar.MemberProperty(callee).Text()
	object := esObject(callee.Expression())
	negated := false
	if object != nil &&
		sonar.IsMemberExpression(object) &&
		!sonar.IsComputedMember(object) &&
		sonar.IsIdentifier(sonar.MemberProperty(object), "not") {
		negated = true
		object = esObject(object.Expression())
	}

	if object == nil || object.Kind != ast.KindCallExpression ||
		object.Expression().Kind == ast.KindImportKeyword ||
		len(object.Arguments()) != 1 ||
		!sonar.IsIdentifier(sonar.Callee(object), "expect") {
		return assertion{}, false
	}

	actual := object.Arguments()[0]
	if actual == nil || actual.Kind == ast.KindSpreadElement {
		return assertion{}, false
	}

	if presenceMatchers[matcher] {
		return assertion{actual: actual, presence: !negated}, true
	}
	if absenceMatchers[matcher] {
		return assertion{actual: actual, presence: negated}, true
	}
	return assertion{}, false
}

func getQueryCall(actual *ast.Node) *ast.Node {
	actual = sonar.UnwrapTypeScriptExpression(actual)
	// An expression ending an optional chain is an ESTree ChainExpression.
	if ast.IsOptionalChain(actual) {
		return nil
	}
	if actual.Kind == ast.KindCallExpression {
		if actual.Expression().Kind == ast.KindImportKeyword {
			return nil
		}
		return actual
	}
	if !sonar.IsMemberExpression(actual) {
		return nil
	}
	object := esObject(actual.Expression())
	if object == nil || object.Kind != ast.KindCallExpression || object.Expression().Kind == ast.KindImportKeyword {
		return nil
	}

	queryMethod := getQueryMethod(object)
	if queryMethod == nil || !strings.Contains(queryMethod.Text(), "AllBy") {
		return nil
	}

	property := sonar.MemberProperty(actual)
	isArrayIndex := sonar.IsComputedMember(actual) &&
		(sonar.IsIdentifier(property) ||
			(property.Kind == ast.KindNumericLiteral && isNonNegativeInteger(property)))
	isLength := !sonar.IsComputedMember(actual) && sonar.IsIdentifier(property, "length")

	if isArrayIndex || isLength {
		return object
	}
	return nil
}

func isNonNegativeInteger(literal *ast.Node) bool {
	value := float64(jsnum.FromString(literal.Text()))
	return !math.IsInf(value, 0) && !math.IsNaN(value) && value == math.Trunc(value) && value >= 0
}

// getQueryMethod returns the property identifier of `query.callee` when it is a
// `getBy*` / `queryBy*` (optionally `All`) dot-notation call.
func getQueryMethod(query *ast.Node) *ast.Node {
	callee := esObject(query.Expression())
	if !sonar.IsDotNotation(callee) || !queryMethodRegexp.MatchString(callee.Name().Text()) {
		return nil
	}
	return callee.Name()
}

func isDirectTestingLibraryScreen(ctx rule.RuleContext, receiver *ast.Node) bool {
	return testinglibrary.IsDirectTestingLibraryBinding(ctx, receiver, "screen", testinglibrary.DirectTestingLibraryBindingOptions{
		AllowNamespaceImport: false,
		AllowSubpathImport:   false,
	})
}

func isInTestingLibraryWaitFor(ctx rule.RuleContext, node *ast.Node) bool {
	current := node
	for {
		parent := sonar.ESTreeParent(current)
		if parent == nil {
			return false
		}
		if (current.Kind == ast.KindArrowFunction || current.Kind == ast.KindFunctionExpression) &&
			parent.Kind == ast.KindCallExpression &&
			parent.Expression().Kind != ast.KindImportKeyword &&
			slices.ContainsFunc(parent.Arguments(), func(argument *ast.Node) bool { return sonar.Unparen(argument) == current }) &&
			isTestingLibraryWaitFor(ctx, parent) {
			return true
		}
		current = parent
	}
}

func isTestingLibraryWaitFor(ctx rule.RuleContext, node *ast.Node) bool {
	fqn, ok := sonar.GetFullyQualifiedName(ctx, sonar.Callee(node))
	if !ok {
		return false
	}
	return slices.ContainsFunc(testinglibrary.TestingLibraryModules, func(module string) bool {
		return fqn == strings.Replace(module, "/", ".", 1)+".waitFor"
	})
}
