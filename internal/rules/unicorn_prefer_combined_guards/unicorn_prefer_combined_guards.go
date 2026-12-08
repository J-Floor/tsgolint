// Go port of eslint-plugin-unicorn's prefer-combined-guards (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Prefer combining consecutive guards with identical exit statements.
//
// Parity target: eslint-plugin-unicorn 80.0.0 under ESLint with type information
// (typescript-eslint parserServices). Bodies combine only when every reference
// in them has the same type in both guards, as the upstream typed path checks.
package unicorn_prefer_combined_guards

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const messageID = "prefer-combined-guards"

// UnicornPreferCombinedGuardsOptions mirrors schema.json.
type UnicornPreferCombinedGuardsOptions struct {
	CheckCompoundConditions   bool `json:"checkCompoundConditions,omitempty"`
	CheckMultiStatementBodies bool `json:"checkMultiStatementBodies,omitempty"`
}

// guardStatements returns the statements of an if without else whose last
// statement exits, or nil.
func guardStatements(node *ast.Node, c *checker.Checker, checkMulti bool) []*ast.Node {
	if node == nil || node.Kind != ast.KindIfStatement || node.AsIfStatement().ElseStatement != nil {
		return nil
	}
	consequent := node.AsIfStatement().ThenStatement
	statements := []*ast.Node{consequent}
	if consequent.Kind == ast.KindBlock {
		statements = consequent.AsBlock().Statements.Nodes
	}
	if len(statements) == 0 || (len(statements) > 1 && !checkMulti) {
		return nil
	}
	exit := statements[len(statements)-1]
	switch exit.Kind {
	case ast.KindReturnStatement, ast.KindThrowStatement, ast.KindBreakStatement, ast.KindContinueStatement:
		return statements
	case ast.KindExpressionStatement:
		if unicorn_shared.IsProcessExitCall(exit.AsExpressionStatement().Expression, c) {
			return statements
		}
	}
	return nil
}

// exitValue is the node ESTree reads as `expression ?? argument ?? label`.
func exitValue(exit *ast.Node) *ast.Node {
	switch exit.Kind {
	case ast.KindReturnStatement:
		return exit.AsReturnStatement().Expression
	case ast.KindThrowStatement:
		return exit.AsThrowStatement().Expression
	case ast.KindBreakStatement, ast.KindContinueStatement:
		return exit.Label()
	case ast.KindExpressionStatement:
		return exit.AsExpressionStatement().Expression
	}
	return nil
}

func exitText(file *ast.SourceFile, exit *ast.Node) string {
	value := exitValue(exit)
	if value == nil {
		return ""
	}
	return unicorn_shared.TrimmedText(file, unicorn_shared.Unparen(value))
}

// isDeclarationName: node is the name a declaration, binding, property key or
// import/export specifier introduces, so it does not read a value.
func isDeclarationName(parent *ast.Node, node *ast.Node) bool {
	switch parent.Kind {
	case ast.KindBreakStatement, ast.KindContinueStatement, ast.KindLabeledStatement:
		return parent.Label() == node
	case ast.KindImportSpecifier, ast.KindExportSpecifier, ast.KindBindingElement:
		return parent.Name() == node || parent.PropertyName() == node
	case ast.KindPropertyAccessExpression, ast.KindPropertyAssignment, ast.KindJsxAttribute,
		ast.KindPropertyDeclaration, ast.KindMethodDeclaration, ast.KindPropertySignature,
		ast.KindMethodSignature, ast.KindImportClause, ast.KindNamespaceImport,
		ast.KindTypeAliasDeclaration, ast.KindTypeParameter, ast.KindEnumMember,
		ast.KindParameter, ast.KindFunctionDeclaration, ast.KindFunctionExpression,
		ast.KindClassDeclaration, ast.KindClassExpression, ast.KindVariableDeclaration:
		return parent.Name() == node
	}
	return false
}

// isReferenceIdentifier mirrors unicorn's isReferenceIdentifier over TypeScript nodes.
func isReferenceIdentifier(node *ast.Node) bool {
	return node.Kind == ast.KindIdentifier && node.Parent != nil && !isDeclarationName(node.Parent, node)
}

// isJSXTagIdentifier: a name inside a JSX tag (ESTree JSXIdentifier), but not an attribute name.
func isJSXTagIdentifier(node *ast.Node) bool {
	child := node
	for parent := node.Parent; parent != nil; child, parent = parent, parent.Parent {
		switch parent.Kind {
		case ast.KindPropertyAccessExpression:
			continue
		case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement, ast.KindJsxClosingElement:
			return parent.TagName() == child
		}
		return false
	}
	return false
}

// isTypeComparedNode: a node whose type must match in both guards (unicorn's referenceTypes plus identifiers).
func isTypeComparedNode(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression, ast.KindThisKeyword:
		return true
	case ast.KindIdentifier:
		return isReferenceIdentifier(node) || isJSXTagIdentifier(node)
	}
	return false
}

// childNodes lists child nodes in source order, skipping parentheses, which ESTree does not have.
func childNodes(node *ast.Node) []*ast.Node {
	var children []*ast.Node
	node.ForEachChild(func(child *ast.Node) bool {
		children = append(children, unicorn_shared.Unparen(child))
		return false
	})
	return children
}

// hasSameReferenceTypes walks both trees in step: each reference or member access
// must have the same checker type at the same position in the two guards.
func hasSameReferenceTypes(c *checker.Checker, previous *ast.Node, node *ast.Node) bool {
	previous = unicorn_shared.Unparen(previous)
	node = unicorn_shared.Unparen(node)
	if isTypeComparedNode(node) && c.GetTypeAtLocation(previous) != c.GetTypeAtLocation(node) {
		return false
	}
	previousChildren := childNodes(previous)
	children := childNodes(node)
	if len(previousChildren) != len(children) {
		return false
	}
	for index, child := range children {
		if !hasSameReferenceTypes(c, previousChildren[index], child) {
			return false
		}
	}
	return true
}

// isNarrowingPreserved: statements, including the exit, may depend on each
// guard's narrowing. The combined body sees the union of both narrowed types,
// so they combine only when every reference has the same type in both bodies.
func isNarrowingPreserved(c *checker.Checker, previousStatements []*ast.Node, statements []*ast.Node) bool {
	for index, statement := range statements {
		if !hasSameReferenceTypes(c, previousStatements[index], statement) {
			return false
		}
	}
	return true
}

func isTaggedTemplate(node *ast.Node) bool {
	return node.Kind == ast.KindTaggedTemplateExpression
}

// exitIsUnsafe: an exit whose arguments contain a tagged template is never combined.
func exitIsUnsafe(exit *ast.Node) bool {
	var expressions []*ast.Node
	if exit.Kind == ast.KindExpressionStatement {
		expressions = exit.AsExpressionStatement().Expression.Arguments()
	} else if value := exitValue(exit); value != nil {
		expressions = []*ast.Node{value}
	}
	for _, expression := range expressions {
		if unicorn_shared.ContainsNode(expression, isTaggedTemplate) {
			return true
		}
	}
	return false
}

func canCombineBodies(file *ast.SourceFile, previous []*ast.Node, statements []*ast.Node) bool {
	if len(previous) != len(statements) {
		return false
	}
	for index, statement := range statements[:len(statements)-1] {
		if unicorn_shared.TrimmedText(file, statement) != unicorn_shared.TrimmedText(file, previous[index]) ||
			unicorn_shared.ContainsNode(statement, isTaggedTemplate) {
			return false
		}
	}
	return true
}

// isSimpleCondition: a condition that can be joined with `||` without parentheses changing its meaning.
func isSimpleCondition(node *ast.Node, allowLogicalOr bool) bool {
	node = unicorn_shared.UnwrapExpression(node)
	switch node.Kind {
	case ast.KindBinaryExpression:
		operator := node.AsBinaryExpression().OperatorToken.Kind
		switch {
		case operator == ast.KindBarBarToken:
			return allowLogicalOr && isSimpleCondition(node.AsBinaryExpression().Left, true) && isSimpleCondition(node.AsBinaryExpression().Right, true)
		case operator == ast.KindAmpersandAmpersandToken, operator == ast.KindQuestionQuestionToken,
			ast.IsAssignmentOperator(operator), operator == ast.KindCommaToken:
			return false
		}
		return true
	case ast.KindPrefixUnaryExpression:
		operator := node.AsPrefixUnaryExpression().Operator
		if operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken {
			return true
		}
		return isSimpleCondition(node.AsPrefixUnaryExpression().Operand, false)
	case ast.KindTypeOfExpression:
		return isSimpleCondition(node.AsTypeOfExpression().Expression, false)
	case ast.KindVoidExpression:
		return isSimpleCondition(node.AsVoidExpression().Expression, false)
	case ast.KindDeleteExpression:
		return isSimpleCondition(node.AsDeleteExpression().Expression, false)
	case ast.KindAwaitExpression:
		return isSimpleCondition(node.AsAwaitExpression().Expression, false)
	case ast.KindConditionalExpression, ast.KindArrowFunction, ast.KindYieldExpression:
		return false
	}
	return true
}

// shouldAddParentheses: the child of `||` binds looser or tighter than `||`.
func shouldAddParentheses(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindBinaryExpression:
		return node.AsBinaryExpression().OperatorToken.Kind != ast.KindBarBarToken
	case ast.KindAwaitExpression, ast.KindConditionalExpression, ast.KindArrowFunction,
		ast.KindYieldExpression:
		return true
	}
	return false
}

func isTypeScriptWrapper(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindAsExpression, ast.KindSatisfiesExpression, ast.KindNonNullExpression,
		ast.KindTypeAssertionExpression, ast.KindExpressionWithTypeArguments:
		return true
	}
	return false
}

// conditionText is the test as a child of `||`, with the parentheses it needs.
func conditionText(file *ast.SourceFile, test *ast.Node) string {
	inner := unicorn_shared.Unparen(test)
	parenthesized := inner != test
	if isTypeScriptWrapper(inner) && !parenthesized {
		return "(" + unicorn_shared.TrimmedText(file, inner) + ")"
	}
	text := unicorn_shared.TrimmedText(file, test)
	if !parenthesized && shouldAddParentheses(inner) {
		return "(" + text + ")"
	}
	return text
}

// previousSibling is the statement before node in its statement list.
func previousSibling(node *ast.Node) *ast.Node {
	parent := node.Parent
	var list []*ast.Node
	switch parent.Kind {
	case ast.KindSourceFile:
		list = parent.AsSourceFile().Statements.Nodes
	case ast.KindBlock:
		list = parent.AsBlock().Statements.Nodes
	case ast.KindModuleBlock:
		list = parent.AsModuleBlock().Statements.Nodes
	case ast.KindCaseClause, ast.KindDefaultClause:
		list = parent.Statements()
	}
	for index, statement := range list {
		if statement == node && index > 0 {
			return list[index-1]
		}
	}
	return nil
}

var UnicornPreferCombinedGuardsRule = rule.Rule{
	Name: "unicorn-prefer-combined-guards",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[UnicornPreferCombinedGuardsOptions](options, "unicorn-prefer-combined-guards")
		file := ctx.SourceFile

		return rule.RuleListeners{
			ast.KindIfStatement: func(node *ast.Node) {
				statements := guardStatements(node, ctx.TypeChecker, opts.CheckMultiStatementBodies)
				if statements == nil {
					return
				}
				previous := previousSibling(node)
				previousStatements := guardStatements(previous, ctx.TypeChecker, opts.CheckMultiStatementBodies)
				if previousStatements == nil {
					return
				}
				exit := statements[len(statements)-1]
				previousExit := previousStatements[len(previousStatements)-1]
				if previousExit.Kind != exit.Kind ||
					exitText(file, previousExit) != exitText(file, exit) ||
					exitIsUnsafe(exit) ||
					!canCombineBodies(file, previousStatements, statements) ||
					(!opts.CheckCompoundConditions && (!isSimpleCondition(previous.AsIfStatement().Expression, true) || !isSimpleCondition(node.AsIfStatement().Expression, true))) ||
					!isNarrowingPreserved(ctx.TypeChecker, previousStatements, statements) {
					return
				}

				start := unicorn_shared.TrimmedRange(file, previous).Pos()
				end := unicorn_shared.TrimmedRange(file, node).End()
				// The fix replaces everything from the first comment before the previous guard,
				// so a comment anywhere in that span withholds it.
				message := rule.RuleMessage{Id: messageID, Description: "Combine this guard with the previous one using `||`."}
				if unicorn_shared.HasCommentInRange(file, core.NewTextRange(previous.Pos(), end)) {
					ctx.ReportNode(node, message)
					return
				}

				ctx.ReportNodeWithFixes(node, message, func() []rule.RuleFix {
					left := conditionText(file, previous.AsIfStatement().Expression)
					right := conditionText(file, node.AsIfStatement().Expression)
					text := file.Text()
					expressionEnd := node.AsIfStatement().Expression.End()
					consequentStart := unicorn_shared.TrimmedRange(file, node.AsIfStatement().ThenStatement).Pos()
					closeEnd := expressionEnd + strings.IndexByte(text[expressionEnd:consequentStart], ')') + 1
					suffix := text[closeEnd:end]
					return []rule.RuleFix{rule.RuleFixReplaceRange(core.NewTextRange(start, end), "if ("+left+" || "+right+")"+suffix)}
				})
			},
		}
	},
}
