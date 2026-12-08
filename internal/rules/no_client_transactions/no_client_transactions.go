// Port of packages/eslint-plugin-thin-view/rules/noClientTransactions.js.
// A view that fires several writes at once (Promise.all over mutation calls)
// runs a transaction in the client. When one write fails, the others have
// already happened. One batch mutation on the server can check every item
// first, then write them all or none.
package no_client_transactions

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/thin_view_scope"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

var NoClientTransactionsRule = rule.Rule{
	Name: "no-client-transactions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoClientTransactionsOptions](options, "no-client-transactions")
		if err := opts.Validate(); err != nil {
			panic(err.Error())
		}
		scope := thin_view_scope.MustScope(opts.Root)
		if !scope.Matches(ctx.SourceFile.FileName(), opts.ViewFiles) {
			return rule.RuleListeners{}
		}
		writes := map[string]bool{}
		for _, name := range opts.MutationCallees {
			writes[name] = true
		}
		message := rule.RuleMessage{
			Id:          "addBatchMutation",
			Description: "Several writes fired together can half-succeed. Add one batch mutation that validates every item, then writes them all.",
		}
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if isPromiseBatch(node) && startsWrites(firstArgument(node), writes) {
					ctx.ReportNode(node, message)
				}
			},
		}
	},
}

// unparen removes parentheses, which ESTree does not have.
func unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

func firstArgument(call *ast.Node) *ast.Node {
	args := call.AsCallExpression().Arguments
	if args == nil || len(args.Nodes) == 0 {
		return nil
	}
	return args.Nodes[0]
}

// memberName is the name of a non-computed `object.name` access, or "" for anything else.
func memberName(node *ast.Node) string {
	node = unparen(node)
	if node == nil || node.Kind != ast.KindPropertyAccessExpression {
		return ""
	}
	return node.AsPropertyAccessExpression().Name().Text()
}

// calleeName is the name a call invokes: `name(...)` or `object.name(...)`.
func calleeName(callee *ast.Node) string {
	callee = unparen(callee)
	if callee == nil {
		return ""
	}
	if callee.Kind == ast.KindIdentifier {
		return callee.AsIdentifier().Text
	}
	return memberName(callee)
}

// isWriteCall reports whether node calls one of the write names.
func isWriteCall(node *ast.Node, writes map[string]bool) bool {
	if node.Kind != ast.KindCallExpression {
		return false
	}
	name := calleeName(node.AsCallExpression().Expression)
	return name != "" && writes[name]
}

// containsWrite reports whether a write call is node or anywhere under it.
func containsWrite(node *ast.Node, writes map[string]bool) bool {
	if isWriteCall(node, writes) {
		return true
	}
	found := false
	node.ForEachChild(func(child *ast.Node) bool {
		found = containsWrite(child, writes)
		return found
	})
	return found
}

// isPromiseBatch reports whether node is `Promise.all(...)` or `Promise.allSettled(...)`.
func isPromiseBatch(node *ast.Node) bool {
	callee := unparen(node.AsCallExpression().Expression)
	if callee.Kind != ast.KindPropertyAccessExpression {
		return false
	}
	access := callee.AsPropertyAccessExpression()
	object := unparen(access.Expression)
	if object.Kind != ast.KindIdentifier || object.AsIdentifier().Text != "Promise" {
		return false
	}
	name := access.Name().Text()
	return name == "all" || name == "allSettled"
}

// isMapCall reports whether node is `x.map(...)` or `x.flatMap(...)`.
func isMapCall(node *ast.Node) bool {
	if node.Kind != ast.KindCallExpression {
		return false
	}
	name := memberName(node.AsCallExpression().Expression)
	return name == "map" || name == "flatMap"
}

// startsWrites reports whether the batch's argument starts writes: an array
// literal holding a write, or a `.map` whose callback makes one. An optional
// chain (`ids?.map(...)`) is not a map here, as ESTree wraps it in a
// ChainExpression that the JS rule does not look through.
func startsWrites(argument *ast.Node, writes map[string]bool) bool {
	if argument == nil {
		return false
	}
	argument = unparen(argument)
	if argument.Kind == ast.KindArrayLiteralExpression {
		for _, element := range argument.AsArrayLiteralExpression().Elements.Nodes {
			if element.Kind != ast.KindOmittedExpression && containsWrite(element, writes) {
				return true
			}
		}
		return false
	}
	if ast.IsOptionalChain(argument) || !isMapCall(argument) {
		return false
	}
	callback := firstArgument(argument)
	return callback != nil && containsWrite(callback, writes)
}
