// Port of J-OS's convex/no-collect-in-mutation (apps/web/eslint/noCollectInMutation.js).
// A mutation runs in one transaction, and a transaction has read limits. A
// .collect() over a table that keeps growing works until the day it crosses
// them, then aborts the whole mutation every time. Syntactic only: it reports
// .collect() anywhere inside the handler of mutation(...), internalMutation(...)
// or a role builder's forBoard.mutation(...), callbacks included. The nearest
// enclosing Convex builder decides.
package no_collect_in_mutation

import (
	"regexp"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const unboundedMessage = "Never .collect() an unbounded table in a mutation: transactions have read limits. Read through an index with .take(N) and let a cron or cursor converge (convex/AGENTS.md)."

var mutationBuilders = []string{"mutation", "internalMutation"}
var otherBuilders = []string{"query", "internalQuery", "action", "internalAction", "httpAction"}

var roleBuilderPattern = regexp.MustCompile(`^for[A-Z]\w*$`)

var NoCollectInMutationRule = rule.Rule{
	Name: "no-collect-in-mutation",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				callee := unparen(node.AsCallExpression().Expression)
				if callee.Kind != ast.KindPropertyAccessExpression {
					return
				}
				if name, ok := identifierText(callee.AsPropertyAccessExpression().Name()); !ok || name != "collect" {
					return
				}
				if isInMutationHandler(node) {
					ctx.ReportNode(node, rule.RuleMessage{Id: "unbounded", Description: unboundedMessage})
				}
			},
		}
	},
}

func unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// esParent is the parent as ESTree sees it: parentheses are skipped.
func esParent(node *ast.Node) *ast.Node {
	parent := node.Parent
	for parent != nil && parent.Kind == ast.KindParenthesizedExpression {
		parent = parent.Parent
	}
	return parent
}

func identifierText(node *ast.Node) (string, bool) {
	if node == nil || node.Kind != ast.KindIdentifier {
		return "", false
	}
	return node.AsIdentifier().Text, true
}

func isFunctionLike(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

// calleeName is the builder a call invokes: `name(...)`, or `forX.name(...)`
// for the role builders in lib/functions.ts. Anything else is nil-named.
func calleeName(call *ast.Node) (string, bool) {
	if call == nil || call.Kind != ast.KindCallExpression {
		return "", false
	}
	callee := unparen(call.AsCallExpression().Expression)
	if callee.Kind == ast.KindIdentifier {
		return callee.AsIdentifier().Text, true
	}
	if callee.Kind != ast.KindPropertyAccessExpression {
		return "", false
	}
	access := callee.AsPropertyAccessExpression()
	object, ok := identifierText(unparen(access.Expression))
	if !ok || !roleBuilderPattern.MatchString(object) {
		return "", false
	}
	name, ok := identifierText(access.Name())
	if !ok || (name != "mutation" && name != "query") {
		return "", false
	}
	return name, true
}

// firstArgumentIs reports whether call's first argument, parentheses removed, is node.
func firstArgumentIs(call *ast.Node, node *ast.Node) bool {
	if call == nil || call.Kind != ast.KindCallExpression {
		return false
	}
	args := call.AsCallExpression().Arguments
	return args != nil && len(args.Nodes) > 0 && unparen(args.Nodes[0]) == node
}

// handlerOf is the object literal holding the `handler` property a function is
// the value of: a `handler: fn` assignment, or a `handler() {}` method or a
// `get`/`set` accessor of one. Nil for anything else.
func handlerOf(fn *ast.Node) *ast.Node {
	var property *ast.Node
	switch fn.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		property = fn
	default:
		candidate := esParent(fn)
		if candidate == nil || candidate.Kind != ast.KindPropertyAssignment ||
			unparen(candidate.AsPropertyAssignment().Initializer) != fn {
			return nil
		}
		property = candidate
	}
	if name, ok := propertyKeyName(property); !ok || name != "handler" {
		return nil
	}
	if object := property.Parent; object != nil && object.Kind == ast.KindObjectLiteralExpression {
		return object
	}
	return nil
}

// propertyKeyName is the key's name as eslint-plugin-convex reads it: an
// identifier, a string literal, or a computed key that is one of those.
func propertyKeyName(member *ast.Node) (string, bool) {
	name := member.Name()
	if name != nil && name.Kind == ast.KindComputedPropertyName {
		name = name.AsComputedPropertyName().Expression
	}
	if name == nil {
		return "", false
	}
	switch name.Kind {
	case ast.KindIdentifier:
		return name.AsIdentifier().Text, true
	case ast.KindStringLiteral:
		return name.AsStringLiteral().Text, true
	}
	return "", false
}

// builderOf is the Convex builder a function is the handler of, if any.
func builderOf(fn *ast.Node) string {
	if call := esParent(fn); call != nil && call.Kind == ast.KindCallExpression &&
		firstArgumentIs(call, fn) {
		if name, ok := calleeName(call); ok && name == "httpAction" {
			return "httpAction"
		}
	}
	options := handlerOf(fn)
	if options == nil || options.Kind != ast.KindObjectLiteralExpression {
		return ""
	}
	call := esParent(options)
	if call == nil || !firstArgumentIs(call, options) {
		return ""
	}
	name, _ := calleeName(call)
	return name
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// isInMutationHandler: the nearest enclosing function that is a recognised
// Convex builder's handler decides. Callbacks in between are walked past.
func isInMutationHandler(node *ast.Node) bool {
	for current := node.Parent; current != nil; current = current.Parent {
		if !isFunctionLike(current) {
			continue
		}
		builder := builderOf(current)
		if contains(mutationBuilders, builder) {
			return true
		}
		if contains(otherBuilders, builder) {
			return false
		}
	}
	return false
}
