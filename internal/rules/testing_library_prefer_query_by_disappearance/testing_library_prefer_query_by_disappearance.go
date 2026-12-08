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
// Go translation of SonarJS rules/S9153/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S9153/javascript
//
// DIVERGENCES:
//   - The TS rule reports raw message ids from its own `messages` table; the Go ids
//     are the same (throwingQuery, asyncQuery).
//   - ESTree has no parenthesis nodes and wraps an optional chain in a
//     ChainExpression. A `waitForElementToBeRemoved?.(...)` call, a callback body
//     `screen?.getByRole(...)` and a callee `(screen?.getByRole)(...)` are
//     ChainExpressions in ESTree, so the TS never sees a CallExpression/dot
//     member there; the Go code checks sonar.HasChainExpressionParent at those
//     places.
//   - The autofix replaces the method identifier text (`get...` to `query...`),
//     as the TS fixer does; the fixture's `edit@` markers describe the equivalent
//     minimal edit of the `get` prefix.

package testing_library_prefer_query_by_disappearance

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/testinglibrary"
)

func buildThrowingQueryMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "throwingQuery",
		Description: "Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.",
	}
}

func buildAsyncQueryMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "asyncQuery",
		Description: "A findBy* query returns a promise, not the element required by this disappearance wait.",
	}
}

type queryKind int

const (
	queryKindGet queryKind = iota
	queryKindFind
)

// query is the TS `Query`: kind and the method identifier.
type query struct {
	kind   queryKind
	method *ast.Node
}

var (
	getQueryPattern  = regexp.MustCompile(`^get(All)?By[A-Z]`)
	findQueryPattern = regexp.MustCompile(`^find(All)?By[A-Z]`)
)

var TestingLibraryPreferQueryByDisappearanceRule = rule.Rule{
	Name: "testing-library-prefer-query-by-disappearance",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !testinglibrary.ImportsTestingLibrary(ctx) {
			return rule.RuleListeners{}
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				// `import(...)` is an ESTree ImportExpression.
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				// `wait?.(...)` is a ChainExpression in ESTree.
				if sonar.HasChainExpressionParent(node) ||
					!isTestingLibraryBinding(ctx, node.Expression(), "waitForElementToBeRemoved") {
					return
				}

				arguments := node.Arguments()
				if len(arguments) == 0 || arguments[0].Kind == ast.KindSpreadElement {
					return
				}
				firstArgument := arguments[0]

				directQuery := getQuery(ctx, firstArgument)
				if directQuery != nil {
					if directQuery.kind == queryKindFind {
						report(ctx, directQuery, buildAsyncQueryMessage())
					}
					return
				}

				callbackQuery := getSimpleCallbackQuery(ctx, firstArgument)
				if callbackQuery == nil {
					return
				}

				if callbackQuery.kind == queryKindGet {
					report(ctx, callbackQuery, buildThrowingQueryMessage())
				} else {
					report(ctx, callbackQuery, buildAsyncQueryMessage())
				}
			},
		}
	},
}

func getSimpleCallbackQuery(ctx rule.RuleContext, node *ast.Node) *query {
	node = sonar.Unparen(node)
	if node.Kind != ast.KindArrowFunction && node.Kind != ast.KindFunctionExpression {
		return nil
	}
	flags := ast.GetFunctionFlags(node)
	if flags&ast.FunctionFlagsAsync != 0 || flags&ast.FunctionFlagsGenerator != 0 {
		return nil
	}

	body := node.Body()
	if body.Kind != ast.KindBlock {
		return getQuery(ctx, body)
	}

	statements := body.Statements()
	if len(statements) != 1 {
		return nil
	}

	statement := statements[0]
	if statement.Kind != ast.KindReturnStatement || statement.Expression() == nil {
		return nil
	}

	return getQuery(ctx, statement.Expression())
}

func getQuery(ctx rule.RuleContext, node *ast.Node) *query {
	node = sonar.UnwrapTypeScriptExpression(node)
	if node == nil || node.Kind != ast.KindCallExpression || node.Expression().Kind == ast.KindImportKeyword {
		return nil
	}
	// A call ending an optional chain is a ChainExpression in ESTree.
	if sonar.HasChainExpressionParent(node) {
		return nil
	}
	callee := sonar.Callee(node)
	// `(screen?.getByRole)(...)`: the callee is a ChainExpression in ESTree.
	if !sonar.IsDotNotation(callee) || sonar.HasChainExpressionParent(callee) ||
		!isTestingLibraryBinding(ctx, sonar.MemberObject(callee), "screen") {
		return nil
	}

	method := callee.Name()
	name := method.Text()
	if getQueryPattern.MatchString(name) {
		return &query{kind: queryKindGet, method: method}
	}
	if findQueryPattern.MatchString(name) {
		return &query{kind: queryKindFind, method: method}
	}
	return nil
}

func isTestingLibraryBinding(ctx rule.RuleContext, node *ast.Node, importedName string) bool {
	return testinglibrary.IsDirectTestingLibraryBinding(ctx, node, importedName, testinglibrary.DirectTestingLibraryBindingOptions{
		AllowNamespaceImport: true,
		AllowSubpathImport:   true,
	})
}

func report(ctx rule.RuleContext, q *query, message rule.RuleMessage) {
	if q.kind == queryKindGet {
		ctx.ReportNodeWithFixes(q.method, message, func() []rule.RuleFix {
			return []rule.RuleFix{rule.RuleFixReplace(ctx.SourceFile, q.method, strings.Replace(q.method.Text(), "get", "query", 1))}
		})
		return
	}
	ctx.ReportNode(q.method, message)
}
