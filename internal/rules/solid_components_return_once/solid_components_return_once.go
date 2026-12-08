// Go port of eslint-plugin-solid's components-return-once (MIT, Copyright (c) 2021 Josh Wilson).
// Solid components run once, so an early return, or a conditional return, breaks
// reactivity. Each report carries an autofix that moves the condition into JSX
// (<Show />, <Switch />, or a fragment).
package solid_components_return_once

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
)

const (
	noEarlyReturnMessage       = "Solid components run once, so an early return breaks reactivity. Move the condition inside a JSX element, such as a fragment or <Show />."
	noConditionalReturnMessage = "Solid components run once, so a conditional return breaks reactivity. Move the condition inside a JSX element, such as a fragment or <Show />."
)

var (
	lowerCaseName = regexp.MustCompile(`^[a-z]`)
	pascalCase    = regexp.MustCompile(`^[A-Z]`)
)

// functionState is the function being walked, as eslint-plugin-solid tracks it.
type functionState struct {
	isComponent  bool
	lastReturn   *ast.Node
	earlyReturns []*ast.Node
}

// isNothing: a node that renders nothing: null, false, "", or a fragment of those.
func isNothing(node *ast.Node) bool {
	node = solid_shared.Unparen(node)
	if node == nil {
		return true
	}
	switch node.Kind {
	case ast.KindNullKeyword, ast.KindFalseKeyword:
		return true
	case ast.KindStringLiteral:
		return node.Text() == ""
	case ast.KindJsxFragment:
		for _, child := range node.AsJsxFragment().Children.Nodes {
			if !isNothing(child) {
				return false
			}
		}
		return true
	}
	return false
}

// isDeclarationStatement: the statements ESTree names *Declaration, which the
// "last return" search skips (hoisting).
func isDeclarationStatement(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindClassDeclaration, ast.KindVariableStatement,
		ast.KindImportDeclaration, ast.KindImportEqualsDeclaration, ast.KindExportDeclaration,
		ast.KindExportAssignment, ast.KindTypeAliasDeclaration, ast.KindInterfaceDeclaration,
		ast.KindEnumDeclaration, ast.KindModuleDeclaration:
		return true
	}
	return false
}

// isNonComponent: the functions eslint-plugin-solid does not take for components:
// lowercase-named ones, render props, and callbacks passed to a non-PascalCase callee.
func isNonComponent(fn *ast.Node) bool {
	if name, ok := solid_shared.FunctionName(fn); ok && lowerCaseName.MatchString(name) {
		return true
	}
	parent := solid_shared.EsParent(fn)
	if parent == nil {
		return false
	}
	if parent.Kind == ast.KindJsxExpression {
		return true
	}
	if parent.Kind == ast.KindCallExpression && isArgument(parent, fn) {
		callee := solid_shared.Unparen(parent.AsCallExpression().Expression)
		return !(callee.Kind == ast.KindIdentifier && pascalCase.MatchString(callee.AsIdentifier().Text))
	}
	return false
}

// isArgument reports whether node is one of call's arguments, parentheses removed.
func isArgument(call *ast.Node, node *ast.Node) bool {
	args := call.AsCallExpression().Arguments
	if args == nil {
		return false
	}
	for _, arg := range args.Nodes {
		if solid_shared.Unparen(arg) == node {
			return true
		}
	}
	return false
}

var SolidComponentsReturnOnceRule = rule.Rule{
	Name: "solid-components-return-once",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		file := ctx.SourceFile
		var stack []*functionState
		current := func() *functionState { return stack[len(stack)-1] }

		// lineLength is the number of lines a node spans, counted as ESTree's loc does.
		lineLength := func(node *ast.Node) int {
			node = solid_shared.Unparen(node)
			startLine, _ := scanner.GetECMALineAndUTF16CharacterOfPosition(file, solid_shared.Range(file, node).Pos())
			endLine, _ := scanner.GetECMALineAndUTF16CharacterOfPosition(file, node.End())
			return int(endLine) - int(startLine) + 1
		}
		text := func(node *ast.Node) string { return solid_shared.Text(file, solid_shared.Unparen(node)) }
		replace := func(node *ast.Node, replacement string) rule.RuleFix {
			return rule.RuleFixReplaceRange(solid_shared.Range(file, solid_shared.Unparen(node)), replacement)
		}
		// putIntoJSX keeps JSX as it is and wraps any other expression in braces.
		putIntoJSX := func(node *ast.Node) string {
			if solid_shared.IsJsxElement(solid_shared.Unparen(node)) {
				return text(node)
			}
			return "{" + text(node) + "}"
		}
		fallbackAttr := func(fallback *ast.Node) string {
			if isNothing(fallback) {
				return ""
			}
			return " fallback={" + text(fallback) + "}"
		}

		// conditionalFix rewrites a return of `test ? consequent : alternate`.
		conditionalFix := func(argument *ast.Node) rule.RuleFix {
			conditional := solid_shared.Unparen(argument).AsConditionalExpression()
			test, consequent, alternate := conditional.Condition, conditional.WhenTrue, conditional.WhenFalse
			type branch struct{ test, consequent *ast.Node }
			conditions := []branch{{test, consequent}}
			fallback := alternate
			for solid_shared.Unparen(fallback).Kind == ast.KindConditionalExpression {
				next := solid_shared.Unparen(fallback).AsConditionalExpression()
				conditions = append(conditions, branch{next.Condition, next.WhenTrue})
				fallback = next.WhenFalse
			}

			if len(conditions) >= 2 {
				// A nested ternary: <Switch><Match /></Switch>.
				var matches []string
				for _, c := range conditions {
					matches = append(matches, "<Match when={"+text(c.test)+"}>"+putIntoJSX(c.consequent)+"</Match>")
				}
				return replace(argument, "<Switch"+fallbackAttr(fallback)+">\n"+strings.Join(matches, "\n")+"\n</Switch>")
			}
			if isNothing(consequent) {
				// A single ternary whose consequent is nothing: negate the test into a <Show>.
				return replace(argument, "<Show when={!("+text(test)+")}>"+putIntoJSX(alternate)+"</Show>")
			}
			if isNothing(fallback) || float64(lineLength(consequent)) >= float64(lineLength(alternate))*1.5 {
				// The alternate is clearly the fallback.
				return replace(argument, "<Show when={"+text(test)+"}"+fallbackAttr(fallback)+">"+putIntoJSX(consequent)+"</Show>")
			}
			// Equal branches: wrap the whole conditional in a fragment.
			return replace(argument, "<>"+putIntoJSX(argument)+"</>")
		}

		// reportReturn reports the value a component returns last, when it is conditional.
		reportReturn := func(argument *ast.Node) {
			expression := solid_shared.Unparen(argument)
			switch {
			case expression.Kind == ast.KindConditionalExpression:
				ctx.ReportNodeWithFixes(solid_shared.EsParent(expression), rule.RuleMessage{Id: "noConditionalReturn", Description: noConditionalReturnMessage}, func() []rule.RuleFix {
					return []rule.RuleFix{conditionalFix(expression)}
				})
			case expression.Kind == ast.KindBinaryExpression && isLogical(expression.AsBinaryExpression().OperatorToken.Kind):
				binary := expression.AsBinaryExpression()
				if binary.OperatorToken.Kind != ast.KindAmpersandAmpersandToken {
					ctx.ReportNode(expression, rule.RuleMessage{Id: "noConditionalReturn", Description: noConditionalReturnMessage})
					return
				}
				ctx.ReportNodeWithFixes(expression, rule.RuleMessage{Id: "noConditionalReturn", Description: noConditionalReturnMessage}, func() []rule.RuleFix {
					return []rule.RuleFix{replace(expression, "<Show when={"+text(binary.Left)+"}>"+putIntoJSX(binary.Right)+"</Show>")}
				})
			}
		}

		onFunctionEnter := func(fn *ast.Node) {
			state := &functionState{}
			if body := fn.Body(); body != nil && body.Kind == ast.KindBlock {
				// The last statement that is not a declaration (hoisting).
				statements := body.AsBlock().Statements.Nodes
				for i := len(statements) - 1; i >= 0; i-- {
					if isDeclarationStatement(statements[i]) {
						continue
					}
					if statements[i].Kind == ast.KindReturnStatement {
						state.lastReturn = statements[i]
					}
					break
				}
			}
			stack = append(stack, state)
		}

		onFunctionExit := func(fn *ast.Node) {
			state := current()
			if isNonComponent(fn) {
				state.isComponent = false
			}
			if state.isComponent {
				for _, earlyReturn := range state.earlyReturns {
					ctx.ReportNode(earlyReturn, rule.RuleMessage{Id: "noEarlyReturn", Description: noEarlyReturnMessage})
				}
				if state.lastReturn != nil && state.lastReturn.AsReturnStatement().Expression != nil {
					reportReturn(state.lastReturn.AsReturnStatement().Expression)
				}
			}
			stack = stack[:len(stack)-1]
		}

		markComponent := func(node *ast.Node) {
			if len(stack) > 0 {
				current().isComponent = true
			}
		}

		listeners := rule.RuleListeners{
			ast.KindJsxElement:            markComponent,
			ast.KindJsxSelfClosingElement: markComponent,
			ast.KindJsxFragment:           markComponent,
			ast.KindReturnStatement: func(node *ast.Node) {
				if len(stack) > 0 && node != current().lastReturn {
					current().earlyReturns = append(current().earlyReturns, node)
				}
			},
		}
		// ESTree gives methods and accessors a FunctionExpression of their own,
		// so each one gets its own stack frame, as a function does.
		for _, kind := range []ast.Kind{ast.KindArrowFunction, ast.KindFunctionExpression,
			ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindConstructor,
			ast.KindGetAccessor, ast.KindSetAccessor} {
			listeners[kind] = onFunctionEnter
			listeners[rule.ListenerOnExit(kind)] = onFunctionExit
		}
		return listeners
	},
}

// isLogical: the operators ESTree gives LogicalExpression.
func isLogical(kind ast.Kind) bool {
	return kind == ast.KindAmpersandAmpersandToken || kind == ast.KindBarBarToken || kind == ast.KindQuestionQuestionToken
}
