// Go port of eslint-plugin-unicorn's prefer-early-return (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Prefer early returns over conditionals wrapping the remainder of the function body.
package unicorn_prefer_early_return

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	messageID            = "prefer-early-return"
	suggestionID         = "prefer-early-return/suggestion"
	oppositeComparisonID = "prefer-early-return/opposite-comparison"
	shortBodyID          = "prefer-early-return/short-body"
)

// UnicornPreferEarlyReturnOptions mirrors schema.json. MaximumStatements is a
// pointer, because 0 is a valid value and the default is 1.
type UnicornPreferEarlyReturnOptions struct {
	MaximumStatements *int `json:"maximumStatements,omitempty"`
	CheckShortBodies  bool `json:"checkShortBodies,omitempty"`
}

// consequentStatementCount is getConsequentStatementCount.
func consequentStatementCount(ifStatement *ast.Node) int {
	consequent := ifStatement.AsIfStatement().ThenStatement
	switch consequent.Kind {
	case ast.KindEmptyStatement:
		return 0
	case ast.KindBlock:
		count := 0
		for _, statement := range consequent.AsBlock().Statements.Nodes {
			if statement.Kind != ast.KindEmptyStatement {
				count++
			}
		}
		return count
	}
	return 1
}

// isBlockScopedDeclaration: let, const, using, class, function and TypeScript declarations.
func isBlockScopedDeclaration(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindVariableStatement:
		flags := node.AsVariableStatement().DeclarationList.Flags
		return flags&(ast.NodeFlagsLet|ast.NodeFlagsConst|ast.NodeFlagsUsing) != 0
	case ast.KindClassDeclaration, ast.KindFunctionDeclaration, ast.KindEnumDeclaration,
		ast.KindInterfaceDeclaration, ast.KindModuleDeclaration, ast.KindTypeAliasDeclaration,
		ast.KindImportEqualsDeclaration:
		return true
	}
	return false
}

// isUnsupportedBlockScopedDeclaration: block-scoped, but not a plain let or const.
func isUnsupportedBlockScopedDeclaration(node *ast.Node) bool {
	if !isBlockScopedDeclaration(node) {
		return false
	}
	if node.Kind == ast.KindVariableStatement {
		flags := node.AsVariableStatement().DeclarationList.Flags
		return flags&ast.NodeFlagsUsing != 0 || flags&(ast.NodeFlagsLet|ast.NodeFlagsConst) == 0
	}
	return true
}

func blockStatements(node *ast.Node) []*ast.Node {
	if node.Kind == ast.KindBlock {
		return node.AsBlock().Statements.Nodes
	}
	return nil
}

func hasDirectUnsupportedBlockScopedDeclaration(consequent *ast.Node) bool {
	if isUnsupportedBlockScopedDeclaration(consequent) {
		return true
	}
	for _, statement := range blockStatements(consequent) {
		if isUnsupportedBlockScopedDeclaration(statement) {
			return true
		}
	}
	return false
}

// bindingNames lists the identifiers a binding name declares, through destructuring patterns.
func bindingNames(name *ast.Node, names map[string]bool) {
	if name == nil {
		return
	}
	switch name.Kind {
	case ast.KindIdentifier:
		names[name.AsIdentifier().Text] = true
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		for _, element := range name.Elements() {
			if element.Kind == ast.KindBindingElement {
				bindingNames(element.Name(), names)
			}
		}
	}
}

// lexicalNames are the names declared by let and const statements directly in a block.
func lexicalNames(consequent *ast.Node) map[string]bool {
	names := map[string]bool{}
	for _, statement := range blockStatements(consequent) {
		if statement.Kind != ast.KindVariableStatement {
			continue
		}
		flags := statement.AsVariableStatement().DeclarationList.Flags
		if flags&(ast.NodeFlagsLet|ast.NodeFlagsConst) == 0 {
			continue
		}
		for _, declaration := range statement.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
			bindingNames(declaration.Name(), names)
		}
	}
	return names
}

// functionScopeNames: the names the function scope holds: parameters and the
// top-level declarations of its body.
func functionScopeNames(function *ast.Node) map[string]bool {
	names := map[string]bool{}
	for _, parameter := range function.Parameters() {
		bindingNames(parameter.Name(), names)
	}
	body := function.Body()
	if body == nil || body.Kind != ast.KindBlock {
		return names
	}
	for _, statement := range body.AsBlock().Statements.Nodes {
		switch statement.Kind {
		case ast.KindVariableStatement:
			for _, declaration := range statement.AsVariableStatement().DeclarationList.AsVariableDeclarationList().Declarations.Nodes {
				bindingNames(declaration.Name(), names)
			}
		case ast.KindFunctionDeclaration, ast.KindClassDeclaration:
			if name := statement.Name(); name != nil && name.Kind == ast.KindIdentifier {
				names[name.AsIdentifier().Text] = true
			}
		}
	}
	return names
}

func isDirectEvalCall(node *ast.Node) bool {
	if node.Kind != ast.KindCallExpression {
		return false
	}
	callee := unicorn_shared.UnwrapExpression(node.AsCallExpression().Expression)
	return callee.Kind == ast.KindIdentifier && callee.AsIdentifier().Text == "eval"
}

// referencesName: an identifier in the test that reads one of names. Property names do not count.
func referencesName(c *checker.Checker, test *ast.Node, names map[string]bool) bool {
	testRange := unicorn_shared.TrimmedRange(unicorn_shared.SourceFileOf(test), test)
	return unicorn_shared.ContainsNode(test, func(node *ast.Node) bool {
		if node.Kind != ast.KindIdentifier || !names[node.AsIdentifier().Text] {
			return false
		}
		parent := node.Parent
		if parent.Kind == ast.KindPropertyAccessExpression && parent.Name() == node {
			return false
		}
		// A name the test declares itself (an arrow parameter, say) does not read the moved declaration.
		if symbol := c.GetSymbolAtLocation(node); symbol != nil {
			for _, declaration := range symbol.Declarations {
				if declaration.Pos() >= testRange.Pos() && declaration.End() <= testRange.End() {
					return false
				}
			}
		}
		return true
	})
}

// canSafelyMoveLexicalDeclarations: the declarations of the wrapped block can move
// up to the function body without a clash, and the test does not read them.
func canSafelyMoveLexicalDeclarations(c *checker.Checker, ifStatement *ast.Node) bool {
	names := lexicalNames(ifStatement.AsIfStatement().ThenStatement)
	if len(names) == 0 {
		return true
	}
	body := ifStatement.Parent
	if len(body.AsBlock().Statements.Nodes) > 1 {
		return false
	}
	test := ifStatement.AsIfStatement().Expression
	if unicorn_shared.ContainsNode(test, isDirectEvalCall) {
		return false
	}
	function := body.Parent
	if unicorn_shared.IsFunction(function) {
		for name := range functionScopeNames(function) {
			if names[name] {
				return false
			}
		}
	}
	return !referencesName(c, test, names)
}

// conditionRange is the text between the parentheses of the if condition.
func conditionRange(file *ast.SourceFile, ifStatement *ast.Node) core.TextRange {
	statement := ifStatement.AsIfStatement()
	ifStart := unicorn_shared.TrimmedRange(file, ifStatement).Pos()
	thenStart := unicorn_shared.TrimmedRange(file, statement.ThenStatement).Pos()
	open := unicorn_shared.Tokens(file, ifStart, thenStart)
	openEnd := open[1].End
	for _, token := range unicorn_shared.Tokens(file, statement.Expression.End(), thenStart) {
		if token.Kind == ast.KindCloseParenToken {
			return core.NewTextRange(openEnd, token.Pos)
		}
	}
	return core.NewTextRange(openEnd, thenStart)
}

// hasLineCommentBeforeSameLineToken: a braced body that ends with a line comment,
// followed by a token on the same line as its closing brace.
func hasLineCommentBeforeSameLineToken(file *ast.SourceFile, ifStatement *ast.Node) bool {
	consequent := ifStatement.AsIfStatement().ThenStatement
	if consequent.Kind != ast.KindBlock {
		return false
	}
	r := unicorn_shared.TrimmedRange(file, consequent)
	closingBrace := r.End() - 1
	before := unicorn_shared.Tokens(file, r.Pos(), closingBrace)
	if len(before) == 0 || before[len(before)-1].Kind != ast.KindSingleLineCommentTrivia {
		return false
	}
	after := unicorn_shared.Tokens(file, r.End(), len(file.Text()))
	if len(after) == 0 {
		return false
	}
	return !strings.ContainsAny(file.Text()[closingBrace:after[0].Pos], "\r\n  ")
}

// canRewriteToEarlyExit: the if statement can become an early return without
// changing behavior or losing comments.
func canRewriteToEarlyExit(file *ast.SourceFile, c *checker.Checker, ifStatement *ast.Node) bool {
	statement := ifStatement.AsIfStatement()
	consequent := statement.ThenStatement
	if hasDirectUnsupportedBlockScopedDeclaration(consequent) || !canSafelyMoveLexicalDeclarations(c, ifStatement) {
		return false
	}
	if unicorn_shared.HasMultilineToken(file, consequent) {
		return false
	}
	ifRange := unicorn_shared.TrimmedRange(file, ifStatement)
	condition := conditionRange(file, ifStatement)
	consequentRange := unicorn_shared.TrimmedRange(file, consequent)
	if unicorn_shared.HasCommentInRange(file, core.NewTextRange(ifRange.Pos(), condition.Pos())) ||
		unicorn_shared.HasCommentInRange(file, core.NewTextRange(condition.End(), consequentRange.Pos())) ||
		unicorn_shared.HasCommentInRange(file, core.NewTextRange(consequentRange.End(), ifRange.End())) {
		return false
	}
	if consequent.Kind != ast.KindBlock && strings.Contains(unicorn_shared.TrimmedText(file, consequent), "\n") {
		return false
	}
	return !hasLineCommentBeforeSameLineToken(file, ifStatement)
}

// unwrappedBranchText is getUnwrappedBranchText: the branch without its braces,
// re-indented to the line of the if statement.
func unwrappedBranchText(file *ast.SourceFile, branch *ast.Node) string {
	ifIndent := unicorn_shared.LineIndent(file, unicorn_shared.TrimmedRange(file, branch.Parent).Pos())
	if branch.Kind != ast.KindBlock {
		return ifIndent + unicorn_shared.TrimmedText(file, branch)
	}
	r := unicorn_shared.TrimmedRange(file, branch)
	openEnd := r.Pos() + 1
	closeStart := r.End() - 1
	bodyIndent := ""
	if tokens := unicorn_shared.Tokens(file, openEnd, closeStart); len(tokens) > 0 {
		bodyIndent = unicorn_shared.LineIndent(file, tokens[0].Pos)
	}
	text := strings.TrimSpace(unicorn_shared.ReindentText(file.Text()[openEnd:closeStart], bodyIndent, ifIndent))
	if text == "" {
		return ""
	}
	return ifIndent + text
}

// earlyExitReplacement is getEarlyExitReplacementText for `return`.
func earlyExitReplacement(file *ast.SourceFile, ifStatement *ast.Node, condition string) string {
	ifIndent := unicorn_shared.LineIndent(file, unicorn_shared.TrimmedRange(file, ifStatement).Pos())
	linebreak := unicorn_shared.Linebreak(file)
	unit := unicorn_shared.IndentUnit(file)
	return "if (" + condition + ") {" + linebreak + ifIndent + unit + "return;" + linebreak + ifIndent + "}" + linebreak + linebreak + unwrappedBranchText(file, ifStatement.AsIfStatement().ThenStatement)
}

// negatedIfConditionText is getNegatedIfConditionText.
func negatedIfConditionText(file *ast.SourceFile, ifStatement *ast.Node) string {
	statement := ifStatement.AsIfStatement()
	r := conditionRange(file, ifStatement)
	innerRange := unicorn_shared.TrimmedRange(file, unicorn_shared.Unparen(statement.Expression))
	if unicorn_shared.HasCommentBetween(file, r.Pos(), r.End(), innerRange.Pos(), innerRange.End()) {
		return "!(" + strings.TrimLeft(file.Text()[r.Pos():r.End()], " \t\r\n") + ")"
	}
	return unicorn_shared.NegatedConditionText(file, statement.Expression)
}

// oppositeComparisonFix returns the condition text with the relational operator negated.
func oppositeComparisonCondition(file *ast.SourceFile, ifStatement *ast.Node) (string, bool) {
	statement := ifStatement.AsIfStatement()
	comparison := unicorn_shared.UnwrapExpression(statement.Expression)
	if comparison.Kind != ast.KindBinaryExpression {
		return "", false
	}
	operator := comparison.AsBinaryExpression().OperatorToken
	opposite := map[ast.Kind]string{
		ast.KindLessThanToken:          ">=",
		ast.KindLessThanEqualsToken:    ">",
		ast.KindGreaterThanToken:       "<=",
		ast.KindGreaterThanEqualsToken: "<",
	}
	replacement, ok := opposite[operator.Kind]
	if !ok {
		return "", false
	}
	r := conditionRange(file, ifStatement)
	operatorRange := unicorn_shared.TrimmedRange(file, operator)
	text := file.Text()
	return strings.TrimLeft(text[r.Pos():operatorRange.Pos()], " \t\r\n") + replacement + text[operatorRange.End():r.End()], true
}

// statementsOf is getStatements: the body of a block, or the statement itself.
func statementsOf(node *ast.Node) []*ast.Node {
	if node.Kind == ast.KindBlock {
		return node.AsBlock().Statements.Nodes
	}
	return []*ast.Node{node}
}

// isExitGuard: an if without an else-if whose consequent is a bare `return;`.
func isExitGuard(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindIfStatement {
		return false
	}
	statement := node.AsIfStatement()
	if statement.ElseStatement != nil && statement.ElseStatement.Kind == ast.KindIfStatement {
		return false
	}
	exits := statementsOf(statement.ThenStatement)
	return len(exits) == 1 && exits[0].Kind == ast.KindReturnStatement && exits[0].AsReturnStatement().Expression == nil
}

// shortBodyNegatedText is the negated test of a short-body guard.
func shortBodyNegatedText(file *ast.SourceFile, test *ast.Node) string {
	inner := unicorn_shared.Unparen(test)
	if inner.Kind == ast.KindPrefixUnaryExpression && inner.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken {
		return unicorn_shared.TrimmedText(file, inner.AsPrefixUnaryExpression().Operand)
	}
	text := unicorn_shared.TrimmedText(file, inner)
	if unicorn_shared.ShouldAddParenthesesToUnaryArgument(inner) {
		return "!(" + text + ")"
	}
	return "!" + text
}

// isLabeledFunctionDeclaration: a labeled function declaration, possibly under more labels.
func isLabeledFunctionDeclaration(node *ast.Node) bool {
	if node.Kind != ast.KindLabeledStatement {
		return false
	}
	body := node.AsLabeledStatement().Statement
	return body.Kind == ast.KindFunctionDeclaration || isLabeledFunctionDeclaration(body)
}

// shortBodyFix is getFix of the short-body variant.
func shortBodyFix(file *ast.SourceFile, guard *ast.Node, statements []*ast.Node) []rule.RuleFix {
	statement := guard.AsIfStatement()
	last := guard
	if statement.ElseStatement == nil {
		last = statements[len(statements)-1]
	}
	guardRange := unicorn_shared.TrimmedRange(file, guard)
	lastRange := unicorn_shared.TrimmedRange(file, last)
	fixRange := core.NewTextRange(guardRange.Pos(), lastRange.End())
	if unicorn_shared.HasCommentInRange(file, fixRange) || unicorn_shared.HasCommentInRange(file, core.NewTextRange(lastRange.End(), unicorn_shared.TrimmedRange(file, guard.Parent).End()-1)) {
		return nil
	}
	condition := shortBodyNegatedText(file, statement.Expression)
	if statement.ElseStatement != nil && statement.ElseStatement.Kind == ast.KindBlock {
		return []rule.RuleFix{rule.RuleFixReplaceRange(fixRange, "if ("+condition+") "+unicorn_shared.TrimmedText(file, statement.ElseStatement))}
	}
	for _, s := range statements {
		if isBlockScopedDeclaration(s) || isLabeledFunctionDeclaration(s) || unicorn_shared.HasMultilineToken(file, s) {
			return nil
		}
	}
	indent := unicorn_shared.LineIndent(file, guardRange.Pos())
	bodyIndent := indent + unicorn_shared.IndentUnit(file)
	bodyStart := unicorn_shared.TrimmedRange(file, statements[0]).Pos()
	bodyEnd := unicorn_shared.TrimmedRange(file, statements[len(statements)-1]).End()
	bodyText := unicorn_shared.ReindentText(file.Text()[bodyStart:bodyEnd], unicorn_shared.LineIndent(file, bodyStart), bodyIndent)
	linebreak := unicorn_shared.Linebreak(file)
	return []rule.RuleFix{rule.RuleFixReplaceRange(fixRange, "if ("+condition+") {"+linebreak+bodyIndent+bodyText+linebreak+indent+"}")}
}

// shortBodyProblem is getShortBodyProblem: a trailing guard whose wrapped remainder is short.
func shortBodyProblem(file *ast.SourceFile, block *ast.Node, opts UnicornPreferEarlyReturnOptions, maximumStatements int) (*ast.Node, []rule.RuleFix, bool) {
	if !opts.CheckShortBodies || maximumStatements == 0 {
		return nil, nil, false
	}
	body := block.AsBlock().Statements.Nodes
	guardIndex := -1
	for index := len(body) - 1; index >= 0; index-- {
		if isExitGuard(body[index]) {
			guardIndex = index
			break
		}
	}
	if guardIndex == -1 {
		return nil, nil, false
	}
	guard := body[guardIndex]
	guardStatement := guard.AsIfStatement()
	var previous *ast.Node
	for index := guardIndex - 1; index >= 0; index-- {
		if body[index].Kind != ast.KindEmptyStatement {
			previous = body[index]
			break
		}
	}
	if (guardStatement.ElseStatement != nil && guardIndex != len(body)-1) || isExitGuard(previous) {
		return nil, nil, false
	}
	var statements []*ast.Node
	if guardStatement.ElseStatement != nil {
		statements = statementsOf(guardStatement.ElseStatement)
	} else {
		statements = body[guardIndex+1:]
	}
	count := 0
	for _, s := range statements {
		if s.Kind != ast.KindEmptyStatement {
			count++
		}
	}
	if count == 0 || count > maximumStatements {
		return nil, nil, false
	}
	return guard, shortBodyFix(file, guard, statements), true
}

var UnicornPreferEarlyReturnRule = rule.Rule{
	Name: "unicorn-prefer-early-return",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[UnicornPreferEarlyReturnOptions](options, "unicorn-prefer-early-return")
		maximumStatements := 1
		if opts.MaximumStatements != nil {
			maximumStatements = *opts.MaximumStatements
		}
		file := ctx.SourceFile

		check := func(function *ast.Node) {
			body := function.Body()
			if body == nil || body.Kind != ast.KindBlock {
				return
			}
			statements := body.AsBlock().Statements.Nodes
			if len(statements) == 0 {
				return
			}
			statement := statements[len(statements)-1]
			if statement.Kind != ast.KindIfStatement || statement.AsIfStatement().ElseStatement != nil ||
				consequentStatementCount(statement) <= maximumStatements {
				guard, fixes, ok := shortBodyProblem(file, body, opts, maximumStatements)
				if !ok {
					return
				}
				diagnostic := rule.RuleDiagnostic{Range: unicorn_shared.TrimmedRange(file, guard), Message: rule.RuleMessage{Id: shortBodyID, Description: "Prefer conditional wrapping over an early return for a short body."}, SourceFile: file, RuleName: "unicorn-prefer-early-return"}
				if fixes != nil {
					diagnostic.FixesPtr = &fixes
				}
				ctx.ReportDiagnostic(diagnostic)
				return
			}

			canRewrite := canRewriteToEarlyExit(file, ctx.TypeChecker, statement)
			ifRange := unicorn_shared.TrimmedRange(file, statement)
			closingBrace := unicorn_shared.TrimmedRange(file, body).End() - 1
			hasCommentAfter := unicorn_shared.HasCommentInRange(file, core.NewTextRange(ifRange.End(), closingBrace))
			message := rule.RuleMessage{Id: messageID, Description: "Prefer an early return over wrapping the remainder of the function body in an `if` statement."}

			var fixes []rule.RuleFix
			hasFix := canRewrite && !hasCommentAfter
			if hasFix {
				fixes = []rule.RuleFix{rule.RuleFixReplaceRange(ifRange, earlyExitReplacement(file, statement, negatedIfConditionText(file, statement)))}
			}
			var suggestions []rule.RuleSuggestion
			if hasFix {
				if condition, ok := oppositeComparisonCondition(file, statement); ok {
					suggestions = []rule.RuleSuggestion{{
						Message:  rule.RuleMessage{Id: oppositeComparisonID, Description: "Rewrite to an early return using the opposite comparison (changes behavior for NaN and values coerced to NaN)."},
						FixesArr: []rule.RuleFix{rule.RuleFixReplaceRange(ifRange, earlyExitReplacement(file, statement, condition))},
					}}
				}
			} else if canRewrite {
				suggestions = []rule.RuleSuggestion{{
					Message:  rule.RuleMessage{Id: suggestionID, Description: "Rewrite to an early return."},
					FixesArr: []rule.RuleFix{rule.RuleFixReplaceRange(ifRange, earlyExitReplacement(file, statement, negatedIfConditionText(file, statement)))},
				}}
			}

			diagnostic := rule.RuleDiagnostic{Range: ifRange, Message: message, SourceFile: file, RuleName: "unicorn-prefer-early-return"}
			if hasFix {
				diagnostic.FixesPtr = &fixes
			}
			if len(suggestions) > 0 {
				diagnostic.Suggestions = &suggestions
			}
			ctx.ReportDiagnostic(diagnostic)
		}

		return rule.RuleListeners{
			ast.KindFunctionDeclaration: check,
			ast.KindFunctionExpression:  check,
			ast.KindArrowFunction:       check,
			ast.KindMethodDeclaration:   check,
			ast.KindConstructor:         check,
			ast.KindGetAccessor:         check,
			ast.KindSetAccessor:         check,
		}
	},
}
