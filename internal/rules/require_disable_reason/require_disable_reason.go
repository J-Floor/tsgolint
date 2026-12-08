// J-OS's own rule, require-disable-reason. Every oxlint or tsgolint disable
// directive needs a reason after ` -- `, and eslint-disable directives are
// refused outright. Only real comments count: the scanner runs over the gaps
// between literal and JSX text tokens, so a directive-looking string or
// template never matches.
package require_disable_reason

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	missingReasonMessage   = "Give a reason after ` -- `: why this rule does not apply here."
	eslintDirectiveMessage = "Use oxlint-disable (or tsgolint-disable for type-aware J-OS rules), with a reason."
)

// reasonPattern matches a separator of two or more dashes, set off by
// whitespace, followed by some text.
var reasonPattern = regexp.MustCompile(`\s-{2,}\s+\S`)

// directiveKeywords are the oxlint and tsgolint directives, as oxlint 1.95
// reads them in line and block comments. Longer names come first so that
// -line and -next-line win over the bare form. The enable forms need no reason.
var directiveKeywords = []string{
	"oxlint-disable-next-line",
	"oxlint-disable-line",
	"oxlint-disable",
	"oxlint-enable",
	"tsgolint-disable-next-line",
	"tsgolint-disable-line",
	"tsgolint-disable",
	"tsgolint-enable",
}

// eslintDirectiveNames are the ESLint directive names. Each must end the word:
// eslint-disable-nextline is not one.
var eslintDirectiveNames = []string{
	"eslint-disable-next-line",
	"eslint-disable-line",
	"eslint-disable",
	"eslint-enable",
}

var RequireDisableReasonRule = rule.Rule{
	Name: "require-disable-reason",
	// Comments are not nodes, so the file is checked once, here.
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		file := ctx.SourceFile
		for _, comment := range realComments(file) {
			checkComment(ctx, file.Text(), comment)
		}
		return rule.RuleListeners{}
	},
}

// realComments returns the comments of the file, in order. The source is
// scanned only where no literal or JSX text token starts, so text inside those
// tokens is never read as a comment.
func realComments(file *ast.SourceFile) []core.TextRange {
	text := file.Text()
	literals := literalRanges(file)

	s := scanner.NewScanner()
	s.SetText(text)
	s.SetSkipTrivia(false)

	var comments []core.TextRange
	scanSegment := func(from, to int) {
		if from >= to {
			return
		}
		s.ResetTokenState(from)
		for {
			kind := s.Scan()
			if kind == ast.KindEndOfFile || s.TokenStart() >= to {
				return
			}
			if kind == ast.KindSingleLineCommentTrivia || kind == ast.KindMultiLineCommentTrivia {
				comments = append(comments, core.NewTextRange(s.TokenStart(), s.TokenEnd()))
			}
		}
	}

	cursor := 0
	for _, literal := range literals {
		scanSegment(cursor, literal.Pos())
		cursor = literal.End()
	}
	scanSegment(cursor, len(text))
	return comments
}

// literalRanges are the tokens whose text can look like a comment but is not
// one: strings, templates, regular expressions and JSX text.
func literalRanges(file *ast.SourceFile) []core.TextRange {
	var ranges []core.TextRange
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		switch node.Kind {
		case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral,
			ast.KindTemplateHead, ast.KindTemplateMiddle, ast.KindTemplateTail,
			ast.KindRegularExpressionLiteral:
			ranges = append(ranges, utils.TrimNodeTextRange(file, node))
			return false
		case ast.KindJsxText, ast.KindJsxTextAllWhiteSpaces:
			ranges = append(ranges, core.NewTextRange(node.Pos(), node.End()))
			return false
		}
		return node.ForEachChild(visit)
	}
	file.AsNode().ForEachChild(visit)
	return ranges
}

func checkComment(ctx rule.RuleContext, text string, comment core.TextRange) {
	raw := text[comment.Pos():comment.End()]
	isLine := strings.HasPrefix(raw, "//")
	body := raw
	if isLine {
		body = raw[2:]
	} else {
		body = strings.TrimPrefix(body, "/*")
		body = strings.TrimSuffix(body, "*/")
	}
	body = strings.TrimLeftFunc(body, unicode.IsSpace)

	if isESLintDirective(body) {
		ctx.ReportRange(comment, rule.RuleMessage{Id: "eslintDirective", Description: eslintDirectiveMessage})
		return
	}

	for _, keyword := range directiveKeywords {
		if !strings.HasPrefix(body, keyword) {
			continue
		}
		rest := body[len(keyword):]
		if rest != "" && !startsWithSpace(rest) {
			return
		}
		if strings.HasSuffix(keyword, "-enable") || reasonPattern.MatchString(rest) {
			return
		}
		ctx.ReportRange(comment, rule.RuleMessage{Id: "missingReason", Description: missingReasonMessage})
		return
	}
}

// isESLintDirective matches the ESLint directive names as whole words, so
// eslint-enabled and eslint-disable-nextline are prose.
func isESLintDirective(body string) bool {
	for _, name := range eslintDirectiveNames {
		if !strings.HasPrefix(body, name) {
			continue
		}
		rest := body[len(name):]
		if rest == "" || startsWithSpace(rest) {
			return true
		}
	}
	return false
}

func startsWithSpace(s string) bool {
	r := []rune(s)
	return len(r) > 0 && unicode.IsSpace(r[0])
}
