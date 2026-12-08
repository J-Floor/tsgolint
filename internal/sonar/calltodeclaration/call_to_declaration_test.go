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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/call-to-declaration.test.ts
// (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test builds its own program and ESLint parse; Go runs each case as
//     file.ts through a throw-away tsgolint rule (rule_tester, valid cases) and
//     records the results from the listener.
//   - 'resolves typed helper calls in imported declarations without an ESTree
//     mapping': the TS test finds the `assertHelper()` call in helper.ts through the
//     program. Go reaches helper.ts from `check()` in file.ts (FollowCallToImplementation
//     follows the alias to the arrow function) and then looks for that call inside the
//     arrow's body; the helper file is a virtual file of the case.
//   - The expected `getText()` values are unchanged.
//   - Go-only cases: HasBody / IsFunctionLikeDeclaration, a method declaration, and the
//     shadowing of an identifier reference by an alias.

package calltodeclaration

import (
	"slices"
	"strings"
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// runCase parses code as file.ts (plus the virtual files) and calls visit on each
// node of the given kind, in document order; visit's non-empty results are returned.
func runCase(t *testing.T, code string, files map[string]string, kind ast.Kind, visit func(ctx rule.RuleContext, node *ast.Node) string) []string {
	t.Helper()
	var results []string
	r := rule.Rule{
		Name: "call-to-declaration-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			return rule.RuleListeners{
				kind: func(node *ast.Node) {
					if result := visit(ctx, node); result != "" {
						results = append(results, result)
					}
				},
			}
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &r,
			[]rule_tester.ValidTestCase{{Code: code, Files: files}}, nil)
	})
	return results
}

func text(node *ast.Node) string {
	if node == nil {
		return "<undefined>"
	}
	file := ast.GetSourceFileOfNode(node)
	r := utils.TrimNodeTextRange(file, node)
	return file.Text()[r.Pos():r.End()]
}

// isHelperCall is the `findESTreeNode` predicate of the TS test: a call of `helper`
// or of `.check`.
func isHelperCall(node *ast.Node) bool {
	callee := sonar.Callee(node)
	return sonar.IsIdentifier(callee, "helper") ||
		(sonar.IsMemberExpression(callee) && !sonar.IsComputedMember(callee) && sonar.IsIdentifier(sonar.MemberProperty(callee), "check"))
}

// helperCall returns "declaration|implementation" for the first helper call.
func helperCall(t *testing.T, code string) (declaration string, implementation string) {
	t.Helper()
	seen := false
	results := runCase(t, code, nil, ast.KindCallExpression, func(ctx rule.RuleContext, node *ast.Node) string {
		if seen || !isHelperCall(node) {
			return ""
		}
		seen = true
		return text(FollowCallToDeclaration(ctx, node)) + "|" + text(FollowCallToImplementation(ctx, node))
	})
	if len(results) != 1 {
		t.Fatalf("expected one helper call, got %q", results)
	}
	declaration, implementation, _ = strings.Cut(results[0], "|")
	return declaration, implementation
}

func TestCallToDeclaration(t *testing.T) {
	t.Run("resolves direct function calls to their declaration", func(t *testing.T) {
		declaration, _ := helperCall(t, `
      function helper() {
        return true;
      }

      helper();
    `)
		if !strings.Contains(declaration, "function helper()") {
			t.Errorf("got %q", declaration)
		}
	})

	t.Run("resolves typed function value calls to their implementation", func(t *testing.T) {
		declaration, implementation := helperCall(t, `
      type Helper = () => void;

      const helper: Helper = () => {
        return;
      };

      helper();
    `)
		if declaration != "() => void" {
			t.Errorf("declaration: got %q", declaration)
		}
		if !strings.Contains(implementation, "return;") {
			t.Errorf("implementation: got %q", implementation)
		}
	})

	t.Run("resolves identifier references to function-valued variable declarations", func(t *testing.T) {
		code := `
      type Helper = () => void;

      const helper: Helper = () => {
        return;
      };

      use(helper);
    `
		referenceStart := strings.Index(code, "use(helper)")
		results := runCase(t, code, nil, ast.KindIdentifier, func(ctx rule.RuleContext, node *ast.Node) string {
			if node.Text() != "helper" || utils.TrimNodeTextRange(ctx.SourceFile, node).Pos() <= referenceStart {
				return ""
			}
			return text(FollowReferenceToDeclaration(ctx, node))
		})
		if len(results) != 1 || !strings.Contains(results[0], "return;") {
			t.Errorf("got %q", results)
		}
	})

	t.Run("resolves typed object member calls to their implementation", func(t *testing.T) {
		declaration, implementation := helperCall(t, `
      type Helper = () => void;

      const helpers: { check: Helper } = {
        check: () => {
          return;
        },
      };

      helpers.check();
    `)
		if declaration != "() => void" {
			t.Errorf("declaration: got %q", declaration)
		}
		if !strings.Contains(implementation, "return;") {
			t.Errorf("implementation: got %q", implementation)
		}
	})

	t.Run("does not trust mutable typed function value initializers as implementations", func(t *testing.T) {
		_, implementation := helperCall(t, `
      type Helper = () => void;

      let helper: Helper = () => {
        return;
      };
      helper = () => {};

      helper();
    `)
		if implementation != "() => void" {
			t.Errorf("got %q", implementation)
		}
	})

	t.Run("does not trust reassigned object member implementations", func(t *testing.T) {
		_, implementation := helperCall(t, `
      type Helper = () => void;

      const helpers: { check: Helper } = {
        check: () => {
          return;
        },
      };
      helpers.check = () => {};

      helpers.check();
    `)
		if implementation != "() => void" {
			t.Errorf("got %q", implementation)
		}
	})

	t.Run("resolves typed helper calls in imported declarations without an ESTree mapping", func(t *testing.T) {
		files := map[string]string{"helper.ts": `
        type Helper = () => void;

        const assertHelper: Helper = () => {
          return;
        };

        export const check: Helper = () => {
          assertHelper();
        };
      `}
		results := runCase(t, `
        import { check } from './helper';

        check();
      `, files, ast.KindCallExpression, func(ctx rule.RuleContext, node *ast.Node) string {
			if !sonar.IsIdentifier(sonar.Callee(node), "check") {
				return ""
			}
			arrow := FollowCallToImplementation(ctx, node)
			if arrow == nil || arrow.Kind != ast.KindArrowFunction {
				return "no arrow: " + text(arrow)
			}
			var inner *ast.Node
			var visit func(child *ast.Node) bool
			visit = func(child *ast.Node) bool {
				if inner == nil && child.Kind == ast.KindCallExpression && text(child.Expression()) == "assertHelper" {
					inner = child
				}
				child.ForEachChild(visit)
				return false
			}
			arrow.ForEachChild(visit)
			if inner == nil {
				return "no call"
			}
			return text(FollowTypeScriptCallToImplementation(inner, ctx.TypeChecker))
		})
		if len(results) != 1 || !strings.Contains(results[0], "return;") {
			t.Errorf("got %q", results)
		}
	})
}

func TestCallToDeclarationGoOnly(t *testing.T) {
	t.Run("a method call resolves to the method declaration (Go-only)", func(t *testing.T) {
		declaration, implementation := helperCall(t, `
      class Box {
        check() {
          return 1;
        }
      }
      const box = new Box();
      box.check();
    `)
		for _, got := range []string{declaration, implementation} {
			if !strings.Contains(got, "check()") || !strings.Contains(got, "return 1;") {
				t.Errorf("got %q", got)
			}
		}
	})

	t.Run("an alias is not followed by a reference (Go-only)", func(t *testing.T) {
		code := `
      function setup() { return; }
      const cb = setup;
      use(cb);
    `
		results := runCase(t, code, nil, ast.KindIdentifier, func(ctx rule.RuleContext, node *ast.Node) string {
			if node.Text() != "cb" || node.Parent.Kind != ast.KindCallExpression {
				return ""
			}
			return text(FollowReferenceToDeclaration(ctx, node))
		})
		if !slices.Equal(results, []string{"<undefined>"}) {
			t.Errorf("got %q", results)
		}
	})

	t.Run("a built-in call has no declaration with a body (Go-only)", func(t *testing.T) {
		results := runCase(t, `[1].map(x => x);`, nil, ast.KindCallExpression, func(ctx rule.RuleContext, node *ast.Node) string {
			if HasBody(FollowCallToImplementation(ctx, node)) {
				return "body"
			}
			return "none"
		})
		if !slices.Equal(results, []string{"none"}) {
			t.Errorf("got %q", results)
		}
	})

	t.Run("HasBody and IsFunctionLikeDeclaration (Go-only)", func(t *testing.T) {
		results := runCase(t, `declare function d(): void; function f() {} const g = () => 1; type T = () => void;`, nil, ast.KindFunctionDeclaration,
			func(ctx rule.RuleContext, node *ast.Node) string {
				if HasBody(node) && IsFunctionLikeDeclaration(node) {
					return "body"
				}
				return "bodiless"
			})
		if !slices.Equal(results, []string{"bodiless", "body"}) {
			t.Errorf("got %q", results)
		}
		if HasBody(nil) {
			t.Error("HasBody(nil) must be false")
		}
	})
}
