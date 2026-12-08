// Port of packages/eslint-plugin-thin-view/rules/gatedEndpoints.js.
// Every endpoint a backend file exports comes from an allowed builder: a
// function that makes the endpoint state who may call it. An export built
// straight from the raw framework builder skips that. The rule matches the
// names written in the source, not the bindings they refer to.
package gated_endpoints

import (
	"fmt"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/thin_view_scope"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

var GatedEndpointsRule = rule.Rule{
	Name: "gated-endpoints",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[GatedEndpointsOptions](options, "gated-endpoints")
		if err := opts.Validate(); err != nil {
			panic(err.Error())
		}
		scope := thin_view_scope.MustScope(opts.Root)
		if !scope.Matches(ctx.SourceFile.FileName(), opts.BackendFiles) {
			return rule.RuleListeners{}
		}
		accepted := map[string]bool{}
		for _, name := range append(append([]string{}, opts.AllowedBuilders...), opts.IgnoreCallees...) {
			accepted[name] = true
		}
		message := rule.RuleMessage{
			Id: "useAllowedBuilder",
			Description: fmt.Sprintf(
				"Export endpoints only from an allowed builder (%s), so every endpoint states who may call it.",
				strings.Join(opts.AllowedBuilders, ", ")),
		}
		check := func(value *ast.Node, report *ast.Node) {
			call := unwrap(value)
			if call == nil || call.Kind != ast.KindCallExpression {
				return
			}
			root, ok := rootName(call.AsCallExpression().Expression)
			if !ok || !accepted[root] {
				ctx.ReportNode(report, message)
			}
		}
		return rule.RuleListeners{
			// `export const|let|var`: each declarator, at the top level only.
			ast.KindVariableStatement: func(node *ast.Node) {
				if node.Parent == nil || node.Parent.Kind != ast.KindSourceFile ||
					!ast.HasSyntacticModifier(node, ast.ModifierFlagsExport) {
					return
				}
				for _, declaration := range node.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
					check(declaration.AsVariableDeclaration().Initializer, declaration)
				}
			},
			// `export default expr`; `export = expr` is not an ES default export.
			ast.KindExportAssignment: func(node *ast.Node) {
				assignment := node.AsExportAssignment()
				if assignment.IsExportEquals {
					return
				}
				check(assignment.Expression, unparen(assignment.Expression))
			},
		}
	},
}

// unparen removes parentheses. ESTree has no parenthesis node, so the rule
// never sees them.
func unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// unwrap is the expression under the wrappers that keep the same call: parens,
// `as`, `satisfies`, `!` and `await`. A `<T>` assertion is not unwrapped, as
// the JS rule does not.
func unwrap(node *ast.Node) *ast.Node {
	current := node
	for current != nil {
		switch current.Kind {
		case ast.KindParenthesizedExpression:
			current = current.AsParenthesizedExpression().Expression
		case ast.KindAsExpression:
			current = current.AsAsExpression().Expression
		case ast.KindSatisfiesExpression:
			current = current.AsSatisfiesExpression().Expression
		case ast.KindNonNullExpression:
			current = current.AsNonNullExpression().Expression
		case ast.KindAwaitExpression:
			current = current.AsAwaitExpression().Expression
		default:
			return current
		}
	}
	return nil
}

// rootName is the identifier a call chain starts from: `a.b().c()` starts from
// `a`. Computed member access counts as a member, as in ESTree.
func rootName(node *ast.Node) (string, bool) {
	current := unwrap(node)
	if current == nil {
		return "", false
	}
	switch current.Kind {
	case ast.KindIdentifier:
		return current.AsIdentifier().Text, true
	case ast.KindCallExpression:
		return rootName(current.AsCallExpression().Expression)
	case ast.KindPropertyAccessExpression:
		return rootName(current.AsPropertyAccessExpression().Expression)
	case ast.KindElementAccessExpression:
		return rootName(current.AsElementAccessExpression().Expression)
	}
	return "", false
}
