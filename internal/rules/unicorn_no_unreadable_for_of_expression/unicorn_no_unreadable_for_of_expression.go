// Go port of eslint-plugin-unicorn's no-unreadable-for-of-expression (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Disallow unreadable iterable expressions in `for…of` and `for await…of` loop headers.
package unicorn_no_unreadable_for_of_expression

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
)

const messageID = "no-unreadable-for-of-expression"

var arrayIterationMethods = []string{"filter", "map"}

var iteratorHelperMethods = []string{"drop", "filter", "flatMap", "map", "take"}

func isSimpleProperty(node *ast.Node) bool {
	return node.Kind == ast.KindIdentifier || node.Kind == ast.KindPrivateIdentifier
}

// isSimpleMemberExpression: `a.b` without `?.` or computed access, over a simple object.
func isSimpleMemberExpression(node *ast.Node) bool {
	if node.Kind != ast.KindPropertyAccessExpression || node.QuestionDotToken() != nil {
		return false
	}
	name := node.Name()
	if name == nil || !isSimpleProperty(name) {
		return false
	}
	return isSimpleIterableExpression(node.Expression())
}

func isSimpleArgumentExpression(node *ast.Node) bool {
	node = unicorn_shared.UnwrapExpression(node)
	if node == nil {
		return false
	}
	switch {
	case node.Kind == ast.KindIdentifier, node.Kind == ast.KindThisKeyword, node.Kind == ast.KindSuperKeyword:
		return true
	case unicorn_shared.IsLiteral(node), unicorn_shared.IsTemplateLiteral(node):
		return true
	case isSimpleMemberExpression(node):
		return true
	case node.Kind == ast.KindCallExpression && node.QuestionDotToken() == nil && len(node.Arguments()) == 0:
		callee := unicorn_shared.Unparen(node.Expression())
		return callee.Kind == ast.KindIdentifier || isSimpleMemberExpression(callee)
	}
	return false
}

func shouldSkipDuplicateLoopCase(node *ast.Node) bool {
	return unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{
		Methods:          arrayIterationMethods,
		ArgumentsLength:  -1,
		MinimumArguments: 1,
		MaximumArguments: -1,
		OptionalCall:     unicorn_shared.No,
		OptionalMember:   unicorn_shared.No,
		Computed:         unicorn_shared.No,
	})
}

func isSimpleCallExpression(node *ast.Node) bool {
	if node.Kind != ast.KindCallExpression || node.QuestionDotToken() != nil || shouldSkipDuplicateLoopCase(node) {
		return false
	}
	callee := unicorn_shared.Unparen(node.Expression())
	if callee.Kind != ast.KindIdentifier && !isSimpleMemberExpression(callee) {
		return false
	}
	for _, argument := range node.Arguments() {
		argument = unicorn_shared.UnwrapExpression(argument)
		if isSimpleArgumentExpression(argument) {
			continue
		}
		if argument.Kind != ast.KindArrayLiteralExpression {
			return false
		}
		for _, element := range argument.AsArrayLiteralExpression().Elements.Nodes {
			if ast.IsOmittedExpression(element) || !isSimpleArgumentExpression(element) {
				return false
			}
		}
	}
	return true
}

// isSimpleIterableExpression: a value that needs no name in the loop header.
func isSimpleIterableExpression(node *ast.Node) bool {
	node = unicorn_shared.UnwrapExpression(node)
	if node == nil {
		return false
	}
	switch {
	case node.Kind == ast.KindIdentifier, node.Kind == ast.KindThisKeyword, node.Kind == ast.KindSuperKeyword,
		node.Kind == ast.KindArrayLiteralExpression, unicorn_shared.IsLiteral(node):
		return true
	}
	if _, ok := unicorn_shared.StaticStringValue(node); ok {
		return true
	}
	return isSimpleMemberExpression(node) || isSimpleCallExpression(node)
}

// isIteratorExpression: the shared iterator check, which includes the checker type.
func isIteratorExpression(iterator unicorn_shared.Iterator, expression *ast.Node) bool {
	return iterator.IsIteratorExpression(expression)
}

// isLazyIteratorHelperCall: `iterator.map(fn)` and the other lazy helpers, on an iterator by name or type.
func isLazyIteratorHelperCall(iterator unicorn_shared.Iterator, node *ast.Node) bool {
	return unicorn_shared.IsMethodCall(node, unicorn_shared.MethodCall{
		Methods:          iteratorHelperMethods,
		ArgumentsLength:  -1,
		MinimumArguments: 1,
		MaximumArguments: -1,
		OptionalCall:     unicorn_shared.No,
		OptionalMember:   unicorn_shared.No,
		Computed:         unicorn_shared.No,
	}) && isIteratorExpression(iterator, unicorn_shared.Unparen(node.Expression()).Expression())
}

func isDuplicateLoopCase(node *ast.Node, iterator unicorn_shared.Iterator) bool {
	return shouldSkipDuplicateLoopCase(node) &&
		!isIteratorExpression(iterator, unicorn_shared.Unparen(node.Expression()).Expression())
}

var UnicornNoUnreadableForOfExpressionRule = rule.Rule{
	Name: "unicorn-no-unreadable-for-of-expression",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		iterator := unicorn_shared.Iterator{Checker: ctx.TypeChecker}

		return rule.RuleListeners{
			ast.KindForOfStatement: func(node *ast.Node) {
				loop := node.AsForInOrOfStatement()
				right := unicorn_shared.UnwrapExpression(loop.Expression)
				if !isLazyIteratorHelperCall(iterator, right) &&
					(isDuplicateLoopCase(right, iterator) || isSimpleIterableExpression(right)) {
					return
				}

				loopKind := "for…of"
				if loop.AwaitModifier != nil {
					loopKind = "for await…of"
				}
				ctx.ReportNode(unicorn_shared.Unparen(loop.Expression), rule.RuleMessage{
					Id:          messageID,
					Description: "Move the complex iterable expression out of the `" + loopKind + "` loop header.",
				})
			},
		}
	},
}
