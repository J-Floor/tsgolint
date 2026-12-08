// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/S1126/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1126/javascript
//
// DIVERGENCES:
//   - The ESTree `BlockStatement` parent test is a TS `Block` that is not the body of a
//     class static block (ESTree `StaticBlock` has a plain `body` array, so the TS rule
//     treats it as a non-block parent). Other TS-only containers (SourceFile,
//     ModuleBlock, CaseClause, ...) are non-BlockStatement parents in both trees.
//   - `statement.argument.type === 'Literal' && typeof value === 'boolean'` is a
//     `return` whose unparenthesised argument is a `true` or `false` keyword.
//   - Operands (`ifStmt.test`, return arguments) are read unparenthesised, as in
//     ESTree; the suggestion text of the test excludes its own parentheses.
//   - `sourceCode.getText(ifStmt.test)` is the source slice over the trimmed range of
//     the unparenthesised test.
//   - `sourceCode.getAllComments()` has no Go counterpart. `hasCommentsInRange` walks the
//     typescript-go AST of the replaced statements and, in every gap between children
//     and before every leaf, scans the punctuation tokens and collects the comments
//     between them (`utils.GetCommentsInRange`). Comments are then filtered with the
//     TS test `commentRange[0] >= range[0] && commentRange[1] <= range[1]`. Comment
//     ranges are UTF-8 byte offsets, like the replacement range.
//   - Suggestions are only attached when non-empty, as in the TS (`suggest` is omitted
//     for an empty list); the message ids are the TS ids.
//   - JsxText never holds comments; text leaves (identifiers, literals, template parts)
//     only contribute their leading trivia; other childless nodes (empty block, array,
//     object, JSX expression) are scanned over their whole span.
//   - Only the ifStmt (and, for the "no else" form, the next statement) are walked for
//     comments, which are exactly the nodes covered by the replacement range.

package prefer_single_boolean_return

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildReplaceIfThenElseByReturnMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "replaceIfThenElseByReturn",
		Description: "Replace this if-then-else flow by a single return statement.",
	}
}

func buildSuggestMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggest",
		Description: "Replace with single return statement",
	}
}

func buildSuggestCastMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestCast",
		Description: `Replace with single return statement using "!!" cast`,
	}
}

func buildSuggestBooleanMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "suggestBoolean",
		Description: "Replace with single return statement without cast (condition should be boolean!)",
	}
}

var PreferSingleBooleanReturnRule = rule.Rule{
	Name: "prefer-single-boolean-return",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindIfStatement: func(node *ast.Node) {
				parent := sonar.ESTreeParent(node)
				if parent == nil {
					return
				}
				// ignore `else if`
				if parent.Kind != ast.KindIfStatement &&
					returnsBoolean(node.AsIfStatement().ThenStatement) &&
					alternateReturnsBoolean(node) {
					ctx.ReportNodeWithSuggestions(node, buildReplaceIfThenElseByReturnMessage(), func() []rule.RuleSuggestion {
						return getSuggestion(ctx, node, parent)
					})
				}
			},
		}
	},
}

func getSuggestion(ctx rule.RuleContext, ifStmt *ast.Node, parent *ast.Node) []rule.RuleSuggestion {
	replacementRange, ok := getReplacementRange(ctx, ifStmt, parent)
	if !ok || hasCommentsInRange(ctx, ifStmt, parent, replacementRange) {
		return nil
	}
	getFix := func(condition string) []rule.RuleFix {
		singleReturn := "return " + condition + ";"
		return []rule.RuleFix{rule.RuleFixReplaceRange(replacementRange, singleReturn)}
	}
	ifData := ifStmt.AsIfStatement()
	test := sonar.Unparen(ifData.Expression)
	shouldNegate := isReturningFalse(ifData.ThenStatement)
	shouldCast := !isBooleanExpression(test)
	testRange := utils.TrimNodeTextRange(ctx.SourceFile, test)
	testText := ctx.SourceFile.Text()[testRange.Pos():testRange.End()]

	if shouldNegate {
		return []rule.RuleSuggestion{{Message: buildSuggestMessage(), FixesArr: getFix("!(" + testText + ")")}}
	} else if shouldCast {
		return []rule.RuleSuggestion{
			{Message: buildSuggestCastMessage(), FixesArr: getFix("!!(" + testText + ")")},
			{Message: buildSuggestBooleanMessage(), FixesArr: getFix(testText)},
		}
	}
	return []rule.RuleSuggestion{{Message: buildSuggestMessage(), FixesArr: getFix(testText)}}
}

// isBlockStatement is ESTree `node.type === 'BlockStatement'`: a TS Block that is not the
// body of a class static block.
func isBlockStatement(node *ast.Node) bool {
	return node != nil && node.Kind == ast.KindBlock &&
		(node.Parent == nil || node.Parent.Kind != ast.KindClassStaticBlockDeclaration)
}

func blockBody(node *ast.Node) []*ast.Node {
	return node.AsBlock().Statements.Nodes
}

func indexOf(nodes []*ast.Node, node *ast.Node) int {
	for i, n := range nodes {
		if n == node {
			return i
		}
	}
	return -1
}

func getReplacementRange(ctx rule.RuleContext, ifStmt *ast.Node, parent *ast.Node) (core.TextRange, bool) {
	ifStmtRange := utils.TrimNodeTextRange(ctx.SourceFile, ifStmt)

	if ifStmt.AsIfStatement().ElseStatement != nil || !isBlockStatement(parent) {
		return ifStmtRange, true
	}

	body := blockBody(parent)
	ifStmtIndex := indexOf(body, ifStmt)
	if ifStmtIndex+1 >= len(body) {
		return core.TextRange{}, false
	}
	returnStmt := body[ifStmtIndex+1]
	returnStmtRange := utils.TrimNodeTextRange(ctx.SourceFile, returnStmt)
	return core.NewTextRange(ifStmtRange.Pos(), returnStmtRange.End()), true
}

// hasCommentsInRange is the TS `sourceCode.getAllComments().some(...)`, limited to the
// nodes covered by the replacement range (see DIVERGENCES).
func hasCommentsInRange(ctx rule.RuleContext, ifStmt *ast.Node, parent *ast.Node, rng core.TextRange) bool {
	found := false
	visit := func(c ast.CommentRange) {
		if c.Pos() >= rng.Pos() && c.End() <= rng.End() {
			found = true
		}
	}
	collectComments(ctx.SourceFile, ifStmt, visit)
	if ifStmt.AsIfStatement().ElseStatement == nil && isBlockStatement(parent) {
		body := blockBody(parent)
		if i := indexOf(body, ifStmt); i >= 0 && i+1 < len(body) {
			collectComments(ctx.SourceFile, body[i+1], visit)
		}
	}
	return found
}

// isTextLeaf is a leaf whose text is not trivia-delimited code (identifier, literal,
// template part, JSX text): only its leading trivia can hold comments.
func isTextLeaf(kind ast.Kind) bool {
	switch kind {
	case ast.KindIdentifier, ast.KindPrivateIdentifier, ast.KindStringLiteral, ast.KindNumericLiteral,
		ast.KindBigIntLiteral, ast.KindRegularExpressionLiteral, ast.KindNoSubstitutionTemplateLiteral,
		ast.KindTemplateHead, ast.KindTemplateMiddle, ast.KindTemplateTail:
		return true
	}
	return false
}

// collectComments reports every comment of the node's full range (leading trivia
// included). Between the children of a node (and over a childless non-text node)
// there are only punctuation and keyword tokens, which the scanner tokenises safely;
// text leaves contribute only their leading trivia, and JsxText none.
func collectComments(file *ast.SourceFile, node *ast.Node, visit func(ast.CommentRange)) {
	if node.Kind == ast.KindJsxText {
		return
	}
	scanGap := func(from, to int, stopAtFirstToken bool) {
		prevEnd := from
		s := scanner.GetScannerForSourceFile(file, from)
		for s.Token() != ast.KindEndOfFile && s.TokenEnd() <= to {
			for c := range utils.GetCommentsInRange(file, core.NewTextRange(prevEnd, s.TokenStart())) {
				visit(c)
			}
			prevEnd = s.TokenEnd()
			if stopAtFirstToken {
				return
			}
			s.Scan()
		}
		if stopAtFirstToken {
			for c := range utils.GetCommentsInRange(file, core.NewTextRange(prevEnd, min(s.TokenStart(), to))) {
				visit(c)
			}
		}
	}

	pos := node.Pos()
	hasChild := false
	node.ForEachChild(func(child *ast.Node) bool {
		hasChild = true
		scanGap(pos, child.Pos(), false)
		collectComments(file, child, visit)
		pos = child.End()
		return false
	})
	if hasChild {
		scanGap(pos, node.End(), false)
	} else {
		scanGap(node.Pos(), node.End(), isTextLeaf(node.Kind))
	}
}

func isBlockReturningBooleanLiteral(statement *ast.Node) bool {
	return isBlockStatement(statement) &&
		len(blockBody(statement)) == 1 &&
		isSimpleReturnBooleanLiteral(blockBody(statement)[0])
}

func isSimpleReturnBooleanLiteral(statement *ast.Node) bool {
	if statement == nil || statement.Kind != ast.KindReturnStatement {
		return false
	}
	argument := sonar.Unparen(statement.AsReturnStatement().Expression)
	return argument != nil && (argument.Kind == ast.KindTrueKeyword || argument.Kind == ast.KindFalseKeyword)
}

func isReturningFalse(stmt *ast.Node) bool {
	returnStmt := stmt
	if isBlockStatement(stmt) {
		returnStmt = blockBody(stmt)[0]
	}
	return sonar.Unparen(returnStmt.AsReturnStatement().Expression).Kind == ast.KindFalseKeyword
}

func isBooleanExpression(expr *ast.Node) bool {
	if expr.Kind == ast.KindPrefixUnaryExpression {
		return expr.AsPrefixUnaryExpression().Operator == ast.KindExclamationToken
	}
	if sonar.IsESTreeBinaryExpression(expr) {
		switch expr.AsBinaryExpression().OperatorToken.Kind {
		case ast.KindEqualsEqualsToken, ast.KindEqualsEqualsEqualsToken,
			ast.KindExclamationEqualsToken, ast.KindExclamationEqualsEqualsToken,
			ast.KindLessThanToken, ast.KindLessThanEqualsToken,
			ast.KindGreaterThanToken, ast.KindGreaterThanEqualsToken,
			ast.KindInKeyword, ast.KindInstanceOfKeyword:
			return true
		}
	}
	return false
}

func returnsBoolean(statement *ast.Node) bool {
	return statement != nil &&
		(isBlockReturningBooleanLiteral(statement) || isSimpleReturnBooleanLiteral(statement))
}

func alternateReturnsBoolean(node *ast.Node) bool {
	if alternate := node.AsIfStatement().ElseStatement; alternate != nil {
		return returnsBoolean(alternate)
	}

	parent := sonar.ESTreeParent(node)
	if isBlockStatement(parent) {
		body := blockBody(parent)
		for index, stmt := range body {
			if stmt == node {
				if index+1 >= len(body) {
					return false
				}
				return isSimpleReturnBooleanLiteral(body[index+1])
			} else if stmt.Kind == ast.KindIfStatement &&
				// We check if there are more ifStatements to look for validator patterns
				returnsBoolean(stmt.AsIfStatement().ThenStatement) {
				return false
			}
		}
	}

	return false
}
