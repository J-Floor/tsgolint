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
// Test harness shared by the unit tests of package jsx. There is no TS source: the
// SonarJS helper tests drive ESLint's Linter with a throw-away rule or call the helper
// on a parsed element, and this file does the same with a throw-away tsgolint rule
// run through rule_tester.
//
// DIVERGENCES:
//   - Every case is run as a rule_tester "valid" case (the throw-away rule reports
//     nothing), so no snapshot file is written; expectations are checked by the
//     caller on the strings the listener collected.
//   - All cases use a .tsx file (`Tsx: true`); the TS tests parse with
//     @typescript-eslint/parser and ecmaFeatures.jsx.

package jsx

import (
	"strconv"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// collect parses code as a TSX file and calls visit for every node of one of the
// given kinds; the returned strings are what visit returned (when ok), in visit order.
func collect(t *testing.T, code string, kinds []ast.Kind, visit func(ctx rule.RuleContext, node *ast.Node) (string, bool)) []string {
	t.Helper()
	var results []string
	r := rule.Rule{
		Name: "sonar-jsx-helper-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			listeners := rule.RuleListeners{}
			for _, kind := range kinds {
				listeners[kind] = func(node *ast.Node) {
					if result, ok := visit(ctx, node); ok {
						results = append(results, result)
					}
				}
			}
			return listeners
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &r,
			[]rule_tester.ValidTestCase{{Code: code, Tsx: true}}, nil)
	})
	return results
}

var openingKinds = []ast.Kind{ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement}

// statementElements collects visit's result for every JSX element that is the whole
// expression of a statement (so nested elements are not visited), in source order;
// visit gets the JSXOpeningElement.
func statementElements(t *testing.T, code string, visit func(ctx rule.RuleContext, opening *ast.Node) string) []string {
	t.Helper()
	return collect(t, code, openingKinds, func(ctx rule.RuleContext, opening *ast.Node) (string, bool) {
		element := ElementOf(opening)
		if element.Parent == nil || element.Parent.Kind != ast.KindExpressionStatement {
			return "", false
		}
		return visit(ctx, opening), true
	})
}

// nodeText is `sourceCode.getText(node)`.
func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	if node == nil {
		return "<nil>"
	}
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

func assertResults(t *testing.T, got []string, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d results %q, want %d %q", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("result %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

// repr renders a Value in JS-literal-like form for assertions.
func repr(v Value) string {
	switch v.Type {
	case ValueString:
		return strconv.Quote(v.Str)
	case ValueArray:
		parts := make([]string, len(v.Items))
		for i, item := range v.Items {
			parts[i] = repr(item)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case ValueObject:
		if v.Str != "" {
			return "object(" + v.Str + ")"
		}
		return "{" + strings.Join(v.Keys, ",") + "}"
	case ValueFunction:
		return "function"
	}
	return v.String()
}

func repeatLines(lines []string) string {
	return strings.Join(lines, "\n") + "\n"
}
