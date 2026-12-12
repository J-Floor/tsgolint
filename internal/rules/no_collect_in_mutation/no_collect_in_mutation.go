// Port of J-OS's convex/no-collect-in-mutation (apps/web/eslint/noCollectInMutation.js).
// A mutation runs in one transaction, and a transaction has read limits. A
// .collect() over a table that keeps growing works until the day it crosses
// them, then aborts the whole mutation every time. Syntactic only: it reports
// .collect() anywhere inside the handler of mutation(...), internalMutation(...),
// or a permission builder's can(...).the(...).asMutation(...), or
// gatedInHandler.asMutation(...) / publicEndpoint.asMutation(...), callbacks
// included. The nearest enclosing Convex builder decides.
//
// The builder names come from options (J-OS's functionBuilders.js values are
// the defaults).
package no_collect_in_mutation

import (
	"fmt"
	"sort"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const unboundedMessage = "Never .collect() an unbounded table in a mutation: transactions have read limits. Read through an index with .take(N) and let a cron or cursor converge (convex/AGENTS.md)."

var mutationBuilders = []string{"mutation", "internalMutation"}
var otherBuilders = []string{"query", "internalQuery", "action", "internalAction", "httpAction"}

// NoCollectInMutationOptions mirrors schema.json. Empty fields take J-OS's values.
type NoCollectInMutationOptions struct {
	// PermissionBuilder is the name of the permission builder: can(...).the(...).asMutation.
	PermissionBuilder string `json:"permissionBuilder,omitempty"`
	// KindBuilders are the builders whose chain is a member: gatedInHandler.asMutation.
	KindBuilders []string `json:"kindBuilders,omitempty"`
	// ChainMethods maps each Convex kind ("query", "mutation", "action") to the
	// method that ends a builder chain of that kind.
	ChainMethods map[string]string `json:"chainMethods,omitempty"`
}

// The J-OS values, from apps/web/eslint/functionBuilders.js.
const (
	defaultPermissionBuilder = "can"
)

var (
	defaultKindBuilders = []string{"gatedInHandler", "publicEndpoint"}
	defaultChainMethods = map[string]string{"query": "asQuery", "mutation": "asMutation", "action": "asAction"}
)

// builders is the option set once defaults are applied. kindOf maps a chain
// method back to its Convex kind.
type builders struct {
	permission string
	kinds      []string
	kindOf     map[string]string
}

// chainKinds is the fixed order the chain methods are checked in, so a
// duplicate panics with the same message every run.
var chainKinds = []string{"query", "mutation", "action"}

// builderNames applies the defaults and checks the options. A bad chainMethods
// panics: a silently ignored method would turn the rule off for that kind.
func builderNames(opts NoCollectInMutationOptions) builders {
	b := builders{permission: opts.PermissionBuilder, kinds: opts.KindBuilders}
	if b.permission == "" {
		b.permission = defaultPermissionBuilder
	}
	if b.kinds == nil {
		b.kinds = defaultKindBuilders
	}
	var unknown []string
	for kind := range opts.ChainMethods {
		if !contains(chainKinds, kind) {
			unknown = append(unknown, kind)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		panic(fmt.Sprintf("no-collect-in-mutation: unknown chainMethods kind %q", unknown[0]))
	}
	// Each configured kind overrides its own default; the others keep theirs.
	chain := make(map[string]string, len(chainKinds))
	for _, kind := range chainKinds {
		chain[kind] = defaultChainMethods[kind]
		if method, ok := opts.ChainMethods[kind]; ok {
			if method == "" {
				panic(fmt.Sprintf("no-collect-in-mutation: chainMethods kind %q has an empty method", kind))
			}
			chain[kind] = method
		}
	}
	b.kindOf = make(map[string]string, len(chainKinds))
	for _, kind := range chainKinds {
		method := chain[kind]
		if _, taken := b.kindOf[method]; taken {
			panic(fmt.Sprintf("no-collect-in-mutation: chainMethods maps %q to two kinds", method))
		}
		b.kindOf[method] = kind
	}
	return b
}

var NoCollectInMutationRule = rule.Rule{
	Name: "no-collect-in-mutation",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		b := builderNames(utils.UnmarshalOptions[NoCollectInMutationOptions](options, "no-collect-in-mutation"))
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				callee := unparen(node.AsCallExpression().Expression)
				if callee.Kind != ast.KindPropertyAccessExpression {
					return
				}
				if name, ok := identifierText(callee.AsPropertyAccessExpression().Name()); !ok || name != "collect" {
					return
				}
				if isInMutationHandler(node, b) {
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

// isCanChain reports whether node is `can(...).the(...)`, the chain head of
// the permission builder.
func isCanChain(node *ast.Node, permission string) bool {
	if node.Kind != ast.KindCallExpression {
		return false
	}
	callee := unparen(node.AsCallExpression().Expression)
	if callee.Kind != ast.KindPropertyAccessExpression {
		return false
	}
	access := callee.AsPropertyAccessExpression()
	if name, ok := identifierText(access.Name()); !ok || name != "the" {
		return false
	}
	head := unparen(access.Expression)
	if head.Kind != ast.KindCallExpression {
		return false
	}
	name, ok := identifierText(unparen(head.AsCallExpression().Expression))
	return ok && name == permission
}

// chainBuilderName is the builder a `X.method` callee names: `can(...).the(...).method`,
// `gatedInHandler.method` or `publicEndpoint.method`, where method ends a chain.
func chainBuilderName(callee *ast.Node, b builders) (string, bool) {
	access := callee.AsPropertyAccessExpression()
	method, ok := identifierText(access.Name())
	if !ok {
		return "", false
	}
	kind, ok := b.kindOf[method]
	if !ok {
		return "", false
	}
	object := unparen(access.Expression)
	if name, ok := identifierText(object); ok && contains(b.kinds, name) {
		return kind, true
	}
	if isCanChain(object, b.permission) {
		return kind, true
	}
	return "", false
}

// calleeName is the builder a call invokes: `name(...)`, or the chain builder
// `X.method(...)` named by chainBuilderName. Anything else is nil-named.
func calleeName(call *ast.Node, b builders) (string, bool) {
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
	return chainBuilderName(callee, b)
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
func builderOf(fn *ast.Node, b builders) string {
	if call := esParent(fn); call != nil && call.Kind == ast.KindCallExpression &&
		firstArgumentIs(call, fn) {
		if name, ok := calleeName(call, b); ok && name == "httpAction" {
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
	name, _ := calleeName(call, b)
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
func isInMutationHandler(node *ast.Node, b builders) bool {
	for current := node.Parent; current != nil; current = current.Parent {
		if !isFunctionLike(current) {
			continue
		}
		builder := builderOf(current, b)
		if contains(mutationBuilders, builder) {
			return true
		}
		if contains(otherBuilders, builder) {
			return false
		}
	}
	return false
}
