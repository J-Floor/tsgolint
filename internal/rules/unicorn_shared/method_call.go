// Go port of eslint-plugin-unicorn's isMethodCall and isCallExpression checks (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_shared

import (
	"github.com/microsoft/typescript-go/shim/ast"
)

// Tri is an optional boolean check: Any leaves the property unchecked, Yes
// requires it, No forbids it. It mirrors `undefined`, `true` and `false` in
// the ESTree option objects.
type Tri int

const (
	Any Tri = iota
	Yes
	No
)

// MethodCall mirrors the options of ESTree's isMethodCall. Zero values mean
// "not given", except ArgumentsLength and MaximumArguments, where -1 means
// not given.
type MethodCall struct {
	Methods          []string
	ArgumentsLength  int
	MinimumArguments int
	MaximumArguments int
	OptionalCall     Tri
	OptionalMember   Tri
	Computed         Tri
}

// NoMethodCallLimit leaves ArgumentsLength and MaximumArguments unset.
func NoMethodCallLimit() MethodCall {
	return MethodCall{ArgumentsLength: -1, MaximumArguments: -1}
}

func checkTri(actual bool, want Tri) bool {
	switch want {
	case Yes:
		return actual
	case No:
		return !actual
	}
	return true
}

// IsMethodCall is ESTree's isMethodCall: a call whose callee is `object.method`
// (or `object[expr]`, when computed), with the given name, optionality and
// argument constraints. Spread arguments within the counted range fail unless
// allowed, as in ESTree; this port never allows them.
func IsMethodCall(node *ast.Node, o MethodCall) bool {
	if node == nil || node.Kind != ast.KindCallExpression {
		return false
	}
	callee := Unparen(node.Expression())
	if callee == nil {
		return false
	}
	isComputed := callee.Kind == ast.KindElementAccessExpression
	if callee.Kind != ast.KindPropertyAccessExpression && !isComputed {
		return false
	}
	if len(o.Methods) > 0 {
		name := callee.Name()
		if name == nil || name.Kind != ast.KindIdentifier || !contains(o.Methods, name.AsIdentifier().Text) {
			return false
		}
	}
	if !checkTri(isOptional(node), o.OptionalCall) {
		return false
	}
	if !checkTri(isOptional(callee), o.OptionalMember) {
		return false
	}
	if !checkTri(isComputed, o.Computed) {
		return false
	}
	return argumentsMatch(node, o.ArgumentsLength, o.MinimumArguments, o.MaximumArguments)
}

// IsOptional reports `?.` on the node's own token (`a?.()`, `a?.b`, `a?.[b]`).
func IsOptional(node *ast.Node) bool {
	return isOptional(node)
}

func isOptional(node *ast.Node) bool {
	return node.QuestionDotToken() != nil
}

func argumentsMatch(call *ast.Node, argumentsLength int, minimum int, maximum int) bool {
	args := call.Arguments()
	if argumentsLength >= 0 && len(args) != argumentsLength {
		return false
	}
	if minimum != 0 && len(args) < minimum {
		return false
	}
	if maximum >= 0 && len(args) > maximum {
		return false
	}
	// ESTree rejects spread arguments among the counted ones, unless
	// allowSpreadElement is set. Without a count, nothing is checked.
	limit := maximum
	if limit < 0 {
		limit = argumentsLength
	}
	if limit >= 0 {
		for index, arg := range args {
			if index < limit && arg.Kind == ast.KindSpreadElement {
				return false
			}
		}
	}
	return true
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}
