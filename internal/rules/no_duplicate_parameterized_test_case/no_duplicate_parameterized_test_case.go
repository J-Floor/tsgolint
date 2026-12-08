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
// Go translation of SonarJS rules/S9078/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S9078/javascript
//
// DIVERGENCES:
//   - ESLint's SourceCode token APIs (getTokenBefore, getTokenAfter,
//     getCommentsBefore, includeComments) are replaced by a local token sequence of
//     the dataset array (buildArrayItems): the array brackets, the punctuation and
//     comments found between the elements (scanned by hand, so no template or regex
//     re-scanning is needed), and every non-hole element as one opaque item. Since
//     only the gaps between elements are scanned, the sequence matches the ESLint
//     token stream around an element.
//   - ESTree has no parentheses: an element `(row)` is the node `row`, so its
//     surrounding `(` and `)` are separate punctuators in the sequence, exactly as
//     in ESLint's token stream. The fix then behaves as the TS fix does (it can
//     leave a stray parenthesis).
//   - ESLint merges the array of fixes of one report into a single fix covering the
//     whole range between them; here every removal is a separate RuleFix. The
//     removals never overlap, so the resulting text is the same.
//   - tsgolint's fixer applies adjacent (touching) fixes in one pass; ESLint skips a
//     fix that starts where the previous one ended.
//   - JS `\s` is reproduced by isJSWhitespace; offsets are UTF-8 byte offsets.
//   - The `data: { index }` of the TS test errors is not a message placeholder; the
//     message has none.
//   - `unwrapTypeScriptExpression` is sonar.UnwrapTypeScriptExpression (skips
//     parentheses). The ChainExpression cases are handled here: a parenthesised
//     optional chain used as the callee or the member is an ESTree ChainExpression,
//     not a CallExpression / MemberExpression, so getDataset returns undefined.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression: ignored.
//   - Secondary locations are labelled ranges of the diagnostic (see
//     sonar.Report), not JSON in the message.

package no_duplicate_parameterized_test_case

import (
	"strings"
	"unicode/utf8"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
	sonartesting "github.com/typescript-eslint/tsgolint/internal/sonar/testing"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildDuplicateMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "duplicate",
		Description: "Remove this duplicate test case.",
	}
}

var NoDuplicateParameterizedTestCaseRule = rule.Rule{
	Name: "no-duplicate-parameterized-test-case",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		activeFrameworks := sonartesting.GetParameterizedTestFrameworks(ctx)

		if !(activeFrameworks.Bun || activeFrameworks.Jest || activeFrameworks.Vitest) {
			return rule.RuleListeners{}
		}

		// One token cache per file (CONTRACT.md, equivalence).
		tokens := equivalence.NewTokenCache(ctx.SourceFile)

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					// ESTree ImportExpression
					return
				}
				dataset := getDataset(node)
				if dataset == nil ||
					!sonartesting.HasSupportedParameterizedCallback(ctx, node) ||
					len(node.Arguments()) < 2 ||
					!sonartesting.IsSupportedParameterizedDeclaration(ctx, node, activeFrameworks) {
					return
				}

				reportDuplicateRows(ctx, tokens, dataset)
			},
		}
	},
}

type duplicateRow struct {
	index int
	node  *ast.Node
}

type rowGroup struct {
	original   *ast.Node
	duplicates []duplicateRow
}

func reportDuplicateRows(ctx rule.RuleContext, tokens *equivalence.TokenCache, dataset *ast.Node) {
	var rowGroups []*rowGroup

	for index, rawElement := range dataset.AsArrayLiteralExpression().Elements.Nodes {
		// ESTree: holes are null, parentheses do not exist.
		if rawElement.Kind == ast.KindOmittedExpression || rawElement.Kind == ast.KindSpreadElement {
			continue
		}
		element := sonar.Unparen(rawElement)

		var group *rowGroup
		for _, row := range rowGroups {
			if tokens.AreEquivalent(row.original, element, nil) {
				group = row
				break
			}
		}
		if group == nil {
			rowGroups = append(rowGroups, &rowGroup{original: element})
			continue
		}

		group.duplicates = append(group.duplicates, duplicateRow{index: index, node: element})
	}

	var items []arrayItem
	for _, group := range rowGroups {
		if len(group.duplicates) == 0 {
			continue
		}
		original, duplicates := group.original, group.duplicates
		firstDuplicate := duplicates[0]
		secondaryLocations := []sonar.IssueLocation{
			sonar.ToSecondaryLocation(ctx.SourceFile, original, "Original test case."),
		}
		for _, duplicate := range duplicates[1:] {
			secondaryLocations = append(secondaryLocations,
				sonar.ToSecondaryLocation(ctx.SourceFile, duplicate.node, "Additional duplicate test case."))
		}
		sonar.Report(
			ctx,
			sonar.ReportDescriptor{
				Node:    firstDuplicate.node,
				Message: buildDuplicateMessage(),
				Fixes: func() []rule.RuleFix {
					if items == nil {
						items = buildArrayItems(ctx.SourceFile, dataset)
					}
					return removeDuplicateRows(ctx.SourceFile, items, duplicates)
				},
			},
			secondaryLocations,
		)
	}
}

func removeDuplicateRows(file *ast.SourceFile, items []arrayItem, duplicates []duplicateRow) []rule.RuleFix {
	var fixes []rule.RuleFix
	for position := 0; position < len(duplicates); {
		firstDuplicate := duplicates[position]
		lastDuplicate := firstDuplicate
		position++
		for position < len(duplicates) && duplicates[position].index == lastDuplicate.index+1 {
			lastDuplicate = duplicates[position]
			position++
		}
		fixes = append(fixes, removeDuplicateRow(file, items, firstDuplicate.node, lastDuplicate.node))
	}
	return fixes
}

func removeDuplicateRow(file *ast.SourceFile, items []arrayItem, firstElement *ast.Node, lastElement *ast.Node) rule.RuleFix {
	text := file.Text()
	firstElementRange := utils.TrimNodeTextRange(file, firstElement)
	lastElementRange := utils.TrimNodeTextRange(file, lastElement)
	firstIndex := indexOfElement(items, firstElement)
	lastIndex := indexOfElement(items, lastElement)
	previousToken := tokenBefore(items, firstIndex)
	removalStart := getRemovalStart(file, items, firstIndex, firstElementRange)
	trailingCommentEnd, hasTrailingComment := getTrailingCommentEnd(file, items, lastIndex, lastElementRange)

	if hasTrailingComment {
		end := trailingCommentEnd
		if length := leadingNewlineLength(text[trailingCommentEnd:]); length > 0 {
			end = trailingCommentEnd + length
		}
		return rule.RuleFixRemoveRange(core.NewTextRange(removalStart, end))
	}

	if hasCommentBefore(items, firstIndex, previousToken) {
		nextToken := tokenAfter(items, lastIndex)
		end := lastElementRange.End()
		if nextToken != nil && nextToken.value == "," {
			end = nextToken.end
		}
		endWithNewline := end
		if length := leadingNewlineLength(text[end:]); length > 0 {
			endWithNewline = end + length
		}
		return rule.RuleFixRemoveRange(core.NewTextRange(removalStart, endWithNewline))
	}

	start := firstElementRange.Pos()
	if previousToken != nil && previousToken.value == "," {
		start = previousToken.start
	}
	return rule.RuleFixRemoveRange(core.NewTextRange(start, lastElementRange.End()))
}

func getRemovalStart(file *ast.SourceFile, items []arrayItem, firstIndex int, firstElementRange core.TextRange) int {
	if standaloneLeadingCommentStart, ok := getStandaloneLeadingCommentStart(file, items, firstIndex, firstElementRange); ok {
		return standaloneLeadingCommentStart
	}

	lineStart := lineStartOf(file, firstElementRange.Pos())
	isOnlyElementOnLine := isBlank(file.Text()[lineStart:firstElementRange.Pos()])
	if isOnlyElementOnLine {
		return lineStart
	}
	return firstElementRange.Pos()
}

// hasCommentBefore is `getTokenBefore(first, { includeComments: true }) !== previousToken`.
func hasCommentBefore(items []arrayItem, firstIndex int, previousToken *arrayItem) bool {
	if firstIndex == 0 {
		return previousToken != nil
	}
	return &items[firstIndex-1] != previousToken
}

// getTrailingCommentEnd returns the end of a comment that starts on the last line of
// lastElement, directly after it or after its comma.
func getTrailingCommentEnd(file *ast.SourceFile, items []arrayItem, lastIndex int, lastElementRange core.TextRange) (int, bool) {
	possibleTrailingCommentIndex := lastIndex + 1
	if possibleTrailingCommentIndex < len(items) && items[possibleTrailingCommentIndex].value == "," {
		possibleTrailingCommentIndex++
	}
	if possibleTrailingCommentIndex >= len(items) || !items[possibleTrailingCommentIndex].isComment {
		return 0, false
	}
	possibleTrailingComment := items[possibleTrailingCommentIndex]

	if lineOf(file, possibleTrailingComment.start) != lineOf(file, lastElementRange.End()) {
		return 0, false
	}
	return possibleTrailingComment.end, true
}

func getStandaloneLeadingCommentStart(file *ast.SourceFile, items []arrayItem, firstIndex int, firstElementRange core.TextRange) (int, bool) {
	// The last of `sourceCode.getCommentsBefore(firstElement)`.
	if firstIndex == 0 || !items[firstIndex-1].isComment {
		return 0, false
	}
	comment := items[firstIndex-1]
	if lineOf(file, comment.end) >= lineOf(file, firstElementRange.Pos()) {
		return 0, false
	}

	text := file.Text()
	commentLineStart := lineStartOf(file, comment.start)
	beforeComment := text[commentLineStart:comment.start]
	afterComment := text[comment.end:firstElementRange.Pos()]
	if isBlank(beforeComment) && isBlank(afterComment) {
		return commentLineStart, true
	}
	return 0, false
}

func getDataset(node *ast.Node) *ast.Node {
	calleeNode := node.Expression()
	callee := sonar.Unparen(calleeNode)
	if callee.Kind != ast.KindCallExpression || callee.Expression().Kind == ast.KindImportKeyword ||
		sonar.HasChainExpressionParent(callee) {
		// ESTree: not a CallExpression (ImportExpression / ChainExpression).
		return nil
	}

	member := sonar.Unparen(callee.Expression())
	args := callee.Arguments()
	if member.Kind != ast.KindPropertyAccessExpression || sonar.HasChainExpressionParent(member) ||
		member.Name().Kind != ast.KindIdentifier || member.Name().Text() != "each" ||
		len(args) == 0 {
		return nil
	}

	dataset := args[0]
	if dataset.Kind == ast.KindSpreadElement {
		return nil
	}

	unwrapped := sonar.UnwrapTypeScriptExpression(dataset)
	if unwrapped != nil && unwrapped.Kind == ast.KindArrayLiteralExpression {
		return unwrapped
	}
	return nil
}

// arrayItem is one ESLint token (or comment) of the dataset array, or an element.
type arrayItem struct {
	start, end int
	value      string // punctuator text; "" for comments and elements
	isComment  bool
	element    *ast.Node
}

// buildArrayItems builds the token sequence of the array: `[`, the punctuators and
// comments between the elements, each (non-hole) element as one item, and `]`.
func buildArrayItems(file *ast.SourceFile, array *ast.Node) []arrayItem {
	text := file.Text()
	arrayRange := utils.TrimNodeTextRange(file, array)
	var items []arrayItem
	items = append(items, arrayItem{start: arrayRange.Pos(), end: arrayRange.Pos() + 1, value: "["})
	position := arrayRange.Pos() + 1
	for _, rawElement := range array.AsArrayLiteralExpression().Elements.Nodes {
		if rawElement.Kind == ast.KindOmittedExpression {
			continue
		}
		element := sonar.Unparen(rawElement)
		elementRange := utils.TrimNodeTextRange(file, element)
		items = scanGap(text, items, position, elementRange.Pos())
		items = append(items, arrayItem{start: elementRange.Pos(), end: elementRange.End(), element: element})
		position = elementRange.End()
	}
	items = scanGap(text, items, position, arrayRange.End()-1)
	items = append(items, arrayItem{start: arrayRange.End() - 1, end: arrayRange.End(), value: "]"})
	return items
}

// scanGap scans text[from:to] (whitespace, comments and punctuators only).
func scanGap(text string, items []arrayItem, from int, to int) []arrayItem {
	for position := from; position < to; {
		switch {
		case strings.HasPrefix(text[position:to], "//"):
			end := position + 2
			for end < to && !isLineTerminatorAt(text, end) {
				end++
			}
			items = append(items, arrayItem{start: position, end: end, isComment: true})
			position = end
		case strings.HasPrefix(text[position:to], "/*"):
			end := to
			if closing := strings.Index(text[position+2:to], "*/"); closing >= 0 {
				end = position + 2 + closing + 2
			}
			items = append(items, arrayItem{start: position, end: end, isComment: true})
			position = end
		default:
			r, size := decodeRuneAt(text, position)
			if !isJSWhitespace(r) {
				items = append(items, arrayItem{start: position, end: position + size, value: text[position : position+size]})
			}
			position += size
		}
	}
	return items
}

func indexOfElement(items []arrayItem, element *ast.Node) int {
	for index := range items {
		if items[index].element == element {
			return index
		}
	}
	return -1
}

// tokenBefore is `sourceCode.getTokenBefore(element)`: the previous non-comment item.
func tokenBefore(items []arrayItem, index int) *arrayItem {
	for i := index - 1; i >= 0; i-- {
		if !items[i].isComment {
			return &items[i]
		}
	}
	return nil
}

// tokenAfter is `sourceCode.getTokenAfter(element)`: the next non-comment item.
func tokenAfter(items []arrayItem, index int) *arrayItem {
	for i := index + 1; i < len(items); i++ {
		if !items[i].isComment {
			return &items[i]
		}
	}
	return nil
}

func lineOf(file *ast.SourceFile, position int) int {
	return scanner.GetECMALineOfPosition(file, position)
}

// lineStartOf is `sourceCode.getIndexFromLoc({ line, column: 0 })` for the line of position.
func lineStartOf(file *ast.SourceFile, position int) int {
	return int(scanner.GetECMALineStarts(file)[lineOf(file, position)])
}

// leadingNewlineLength is the length of the match of /^\s*(\r?\n)/ (0 when no match):
// the whitespace run up to and including its last line feed.
func leadingNewlineLength(text string) int {
	length := 0
	for position := 0; position < len(text); {
		r, size := decodeRuneAt(text, position)
		if !isJSWhitespace(r) {
			break
		}
		position += size
		if r == '\n' {
			length = position
		}
	}
	return length
}

// isBlank is /^\s*$/.test(text).
func isBlank(text string) bool {
	for position := 0; position < len(text); {
		r, size := decodeRuneAt(text, position)
		if !isJSWhitespace(r) {
			return false
		}
		position += size
	}
	return true
}

func isLineTerminatorAt(text string, position int) bool {
	r, _ := decodeRuneAt(text, position)
	return r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029'
}

// isJSWhitespace is the set matched by the JS regex class `\s`.
func isJSWhitespace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', '\u00a0', '\u1680', '\u2028', '\u2029', '\u202f', '\u205f', '\u3000', '\ufeff':
		return true
	}
	return r >= ' ' && r <= ' '
}

func decodeRuneAt(text string, position int) (rune, int) {
	return utf8.DecodeRuneInString(text[position:])
}
