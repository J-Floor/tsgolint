// Go port of eslint-plugin-unicorn's iterator-helpers (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
//
// The Iterator-type check reads the checker type, as upstream does under typed
// ESLint (parserServices). Syntactic checks cover the rest.
package unicorn_shared

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
)

var iteratorMethods = []string{"entries", "keys", "values"}
var iteratorHelperMethods = []string{"drop", "filter", "flatMap", "map", "take"}
var iteratorStaticMethods = []string{"concat", "from", "zip", "zipKeyed"}

// Iterator carries the checker used for scope lookups. A nil checker makes
// every identifier a non-global, undeclared name.
type Iterator struct {
	Checker *checker.Checker
}

// UnwrapExpression is unicorn's unwrapExpression: strips TypeScript expression
// wrappers and parentheses, which ESTree turns into nodes of their own.
func UnwrapExpression(node *ast.Node) *ast.Node {
	for node != nil {
		switch node.Kind {
		case ast.KindAsExpression, ast.KindSatisfiesExpression, ast.KindNonNullExpression,
			ast.KindTypeAssertionExpression, ast.KindExpressionWithTypeArguments, ast.KindParenthesizedExpression:
			node = node.Expression()
			continue
		}
		return node
	}
	return nil
}

func (it Iterator) isGlobalIteratorReference(node *ast.Node) bool {
	node = UnwrapExpression(node)
	if node == nil {
		return false
	}
	if node.Kind == ast.KindIdentifier {
		return node.AsIdentifier().Text == "Iterator" && IsGlobalReference(it.Checker, node)
	}
	if node.Kind != ast.KindPropertyAccessExpression || node.QuestionDotToken() != nil {
		return false
	}
	name := node.Name()
	if name == nil || name.Kind != ast.KindIdentifier || name.AsIdentifier().Text != "Iterator" {
		return false
	}
	object := UnwrapExpression(node.Expression())
	return object != nil && object.Kind == ast.KindIdentifier && object.AsIdentifier().Text == "globalThis" && IsGlobalReference(it.Checker, object)
}

func (it Iterator) isGlobalIteratorMethodCall(node *ast.Node) bool {
	return IsMethodCall(node, MethodCall{Methods: iteratorStaticMethods, ArgumentsLength: -1, MaximumArguments: -1, Computed: No}) &&
		it.isGlobalIteratorReference(Unparen(node.Expression()).Expression())
}

func isIteratorMethodCall(node *ast.Node) bool {
	return IsMethodCall(node, MethodCall{Methods: iteratorMethods, ArgumentsLength: 0, MaximumArguments: -1, Computed: No}) ||
		IsMethodCall(node, MethodCall{Methods: []string{"matchAll"}, ArgumentsLength: -1, MaximumArguments: 1, Computed: No})
}

// IsLazyIteratorHelperCall: `iterator.map(fn)` and the other lazy helpers.
func (it Iterator) IsLazyIteratorHelperCall(node *ast.Node, visited map[*ast.Node]bool) bool {
	if visited == nil {
		visited = map[*ast.Node]bool{}
	}
	return IsMethodCall(node, MethodCall{Methods: iteratorHelperMethods, ArgumentsLength: -1, MinimumArguments: 1, MaximumArguments: -1, Computed: No}) &&
		it.isIteratorExpression(Unparen(node.Expression()).Expression(), visited)
}

// immutableValue follows an identifier to its single, never-reassigned
// declaration: a function declaration (returned) or a const without a type
// annotation (its initializer, which may be nil).
func (it Iterator) immutableValue(node *ast.Node) (*ast.Node, bool) {
	if node.Kind != ast.KindIdentifier || it.Checker == nil {
		return nil, false
	}
	symbol := it.Checker.GetSymbolAtLocation(node)
	if symbol == nil || len(symbol.Declarations) != 1 {
		return nil, false
	}
	declaration := symbol.Declarations[0]
	if declaration.Kind == ast.KindFunctionDeclaration {
		return declaration, true
	}
	if declaration.Kind == ast.KindVariableDeclaration && ast.IsVarConst(declaration) {
		name := declaration.Name()
		if name != nil && name.Kind == ast.KindIdentifier && declaration.Type() == nil {
			return declaration.Initializer(), true
		}
	}
	return nil, false
}

func (it Iterator) isSynchronousGeneratorFunction(node *ast.Node, visited map[*ast.Node]bool) bool {
	for node != nil {
		node = UnwrapExpression(node)
		if visited[node] {
			return false
		}
		visited[node] = true
		if node.Kind == ast.KindFunctionDeclaration || node.Kind == ast.KindFunctionExpression {
			return node.AsFunctionDeclaration().AsteriskToken != nil && !ast.HasSyntacticModifier(node, ast.ModifierFlagsAsync)
		}
		next, ok := it.immutableValue(node)
		if !ok {
			return false
		}
		node = next
	}
	return false
}

// IsIteratorExpression is unicorn's isIteratorExpression, syntactic form.
func (it Iterator) IsIteratorExpression(expression *ast.Node) bool {
	return it.isIteratorExpression(expression, map[*ast.Node]bool{})
}

func (it Iterator) isIteratorExpression(expression *ast.Node, visited map[*ast.Node]bool) bool {
	if visited == nil {
		visited = map[*ast.Node]bool{}
	}
	node := UnwrapExpression(expression)
	if node == nil || visited[node] {
		return false
	}
	visited[node] = true
	immutable, hasImmutable := it.immutableValue(node)
	return it.isGlobalIteratorMethodCall(node) ||
		isIteratorMethodCall(node) ||
		it.IsLazyIteratorHelperCall(node, visited) ||
		(hasImmutable && immutable != nil && it.isIteratorExpression(immutable, visited)) ||
		(node.Kind == ast.KindCallExpression && node.QuestionDotToken() == nil && it.isSynchronousGeneratorFunction(node.Expression(), visited)) ||
		it.isKnownIteratorTypeExpression(expression)
}

var iteratorTypeNames = map[string]bool{
	"ArrayIterator": true, "Generator": true, "IterableIterator": true, "Iterator": true,
	"IteratorObject": true, "MapIterator": true, "RegExpStringIterator": true,
	"SetIterator": true, "StringIterator": true,
}

// isKnownIteratorTypeExpression: the checker type of the expression is an
// iterator type, as upstream's type-based check reads it.
func (it Iterator) isKnownIteratorTypeExpression(expression *ast.Node) bool {
	if it.Checker == nil || expression == nil {
		return false
	}
	return isIteratorType(it.Checker, it.Checker.GetTypeAtLocation(expression))
}

// isIteratorType: a union whose non-nullish members are all iterators, an
// intersection with an iterator member, a type parameter constrained to one,
// a type whose symbol is an iterator type name, or a class or interface with
// an iterator base type.
func isIteratorType(c *checker.Checker, t *checker.Type) bool {
	if t == nil {
		return false
	}
	if t.IsUnion() {
		members := 0
		for _, member := range t.Types() {
			if member.Flags()&(checker.TypeFlagsNull|checker.TypeFlagsUndefined) != 0 {
				continue
			}
			members++
			if !isIteratorType(c, member) {
				return false
			}
		}
		return members > 0
	}
	if t.IsIntersection() {
		for _, member := range t.Types() {
			if isIteratorType(c, member) {
				return true
			}
		}
		return false
	}
	if t.IsTypeParameter() {
		constraint := c.GetBaseConstraintOfType(t)
		return constraint != nil && constraint != t && isIteratorType(c, constraint)
	}
	if symbol := t.Symbol(); symbol != nil && iteratorTypeNames[symbol.Name] {
		return true
	}
	for _, base := range checker.Checker_getBaseTypes(c, t) {
		if isIteratorType(c, base) {
			return true
		}
	}
	return false
}
