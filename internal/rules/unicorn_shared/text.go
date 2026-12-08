// Go port of eslint-plugin-unicorn's source-text helpers (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_shared

import (
	"strings"
	"sync"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
)

// Token is a token or a comment, with its source range.
type Token struct {
	Kind ast.Kind
	Pos  int
	End  int
}

// Tokens lists the tokens and comments inside [pos, end), in order. Whitespace
// and line breaks are left out.
func Tokens(file *ast.SourceFile, pos, end int) []Token {
	s := scanner.NewScanner()
	s.SetText(file.Text())
	s.SetSkipTrivia(false)
	s.ResetTokenState(pos)
	var tokens []Token
	for {
		kind := s.Scan()
		if kind == ast.KindEndOfFile || s.TokenStart() >= end {
			return tokens
		}
		if kind == ast.KindWhitespaceTrivia || kind == ast.KindNewLineTrivia {
			continue
		}
		tokens = append(tokens, Token{Kind: kind, Pos: s.TokenStart(), End: s.TokenEnd()})
	}
}

// IsComment reports whether the token is a comment.
func (t Token) IsComment() bool {
	return t.Kind == ast.KindSingleLineCommentTrivia || t.Kind == ast.KindMultiLineCommentTrivia
}

// isLineBreak matches ESLint's line terminators.
func isLineBreak(r rune) bool {
	return r == '\n' || r == '\r' || r == ' ' || r == ' '
}

// LineIndent is getLineIndent: the leading tabs and spaces of the line where pos sits.
func LineIndent(file *ast.SourceFile, pos int) string {
	text := file.Text()
	start := pos
	for start > 0 && !isLineBreak(rune(text[start-1])) {
		start--
	}
	end := start
	for end < len(text) && (text[end] == ' ' || text[end] == '\t') {
		end++
	}
	return text[start:end]
}

// Linebreak is getLinebreak: the file's first line break, or "\n".
func Linebreak(file *ast.SourceFile) string {
	text := file.Text()
	for index := 0; index < len(text); index++ {
		switch text[index] {
		case '\r':
			if index+1 < len(text) && text[index+1] == '\n' {
				return "\r\n"
			}
			return "\r"
		case '\n':
			return "\n"
		}
	}
	return "\n"
}

var indentUnits sync.Map

// IndentUnit is getIndentUnit: the most common indentation step of the file,
// or a tab. It reads the indentation of the lines, not the tokens, so text in
// multi-line tokens counts too.
func IndentUnit(file *ast.SourceFile) string {
	if unit, ok := indentUnits.Load(file); ok {
		return unit.(string)
	}
	unit := detectIndentUnit(file.Text())
	indentUnits.Store(file, unit)
	return unit
}

func detectIndentUnit(text string) string {
	counts := map[int]int{}
	spaces, tabs := 0, 0
	previous := 0
	for _, line := range strings.FieldsFunc(text, isLineBreak) {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := len(line) - len(strings.TrimLeft(line, " \t"))
		leading := line[:indent]
		if strings.Contains(leading, "\t") {
			tabs++
		} else if indent > 0 {
			spaces++
		}
		if diff := indent - previous; diff != 0 {
			if diff < 0 {
				diff = -diff
			}
			counts[diff]++
		}
		previous = indent
	}
	if spaces <= tabs {
		return "\t"
	}
	amount, best := 0, 0
	for diff, count := range counts {
		if count > best || (count == best && diff < amount) {
			amount, best = diff, count
		}
	}
	return strings.Repeat(" ", amount)
}

// ReindentText moves each line that starts with sourceIndent to targetIndent.
// The first line stays as it is, blank lines become empty, and line breaks are kept.
func ReindentText(text, sourceIndent, targetIndent string) string {
	var out strings.Builder
	first := true
	for index := 0; index < len(text); {
		lineEnd := index
		for lineEnd < len(text) && !isLineBreak(rune(text[lineEnd])) {
			lineEnd++
		}
		line := text[index:lineEnd]
		out.WriteString(reindentLine(line, sourceIndent, targetIndent, first))
		if lineEnd >= len(text) {
			break
		}
		lineBreakLength := 1
		if strings.HasPrefix(text[lineEnd:], "\r\n") {
			lineBreakLength = 2
		}
		out.WriteString(text[lineEnd : lineEnd+lineBreakLength])
		index = lineEnd + lineBreakLength
		first = false
	}
	return out.String()
}

func reindentLine(line, sourceIndent, targetIndent string, first bool) string {
	if first {
		return line
	}
	if strings.TrimSpace(line) == "" {
		return ""
	}
	if strings.HasPrefix(line, sourceIndent) {
		return targetIndent + line[len(sourceIndent):]
	}
	return line
}

// HasMultilineToken: a token of the node spans more than one line. Text that
// the scanner does not split into tokens (JSX text, template and string
// literals) counts as a token of its own.
func HasMultilineToken(file *ast.SourceFile, node *ast.Node) bool {
	r := TrimmedRange(file, node)
	text := file.Text()
	for _, token := range Tokens(file, r.Pos(), r.End()) {
		if strings.ContainsAny(text[token.Pos:token.End], lineBreakChars) {
			return true
		}
	}
	return ContainsNode(node, func(child *ast.Node) bool {
		switch child.Kind {
		case ast.KindJsxText, ast.KindJsxTextAllWhiteSpaces, ast.KindNoSubstitutionTemplateLiteral,
			ast.KindTemplateHead, ast.KindTemplateMiddle, ast.KindTemplateTail,
			ast.KindStringLiteral, ast.KindRegularExpressionLiteral:
			return strings.ContainsAny(TrimmedText(file, child), lineBreakChars)
		}
		return false
	})
}

const lineBreakChars = "\r\n  "

// HasCommentBetween is wouldRemoveComments for a range with a preserved node:
// a comment in the range that the node does not cover.
func HasCommentBetween(file *ast.SourceFile, outerStart int, outerEnd int, innerStart int, innerEnd int) bool {
	return HasCommentInRange(file, core.NewTextRange(outerStart, innerStart)) ||
		HasCommentInRange(file, core.NewTextRange(innerEnd, outerEnd))
}

// SourceFileOf is the source file a node belongs to.
func SourceFileOf(node *ast.Node) *ast.SourceFile {
	return ast.GetSourceFileOfNode(node)
}

// ContainsNodeSkipping is ContainsNode that does not look inside the nodes that skip matches.
func ContainsNodeSkipping(node *ast.Node, predicate func(*ast.Node) bool, skip func(*ast.Node) bool) bool {
	if predicate(node) {
		return true
	}
	if skip(node) {
		return false
	}
	found := false
	node.ForEachChild(func(child *ast.Node) bool {
		if ContainsNodeSkipping(child, predicate, skip) {
			found = true
		}
		return found
	})
	return found
}

// SymbolOfIdentifier is the symbol an identifier refers to. For the name of a
// shorthand property (`{line}`) that is the variable, not the property.
func SymbolOfIdentifier(c *checker.Checker, node *ast.Node) *ast.Symbol {
	if parent := node.Parent; parent != nil && parent.Kind == ast.KindShorthandPropertyAssignment && parent.Name() == node {
		return c.GetShorthandAssignmentValueSymbol(parent)
	}
	return c.GetSymbolAtLocation(node)
}
