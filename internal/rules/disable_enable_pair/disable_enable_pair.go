// Go port of @eslint-community/eslint-plugin-eslint-comments' disable-enable-pair
// (MIT License, Copyright (c) 2016 Toru Nagashima). Every block disable needs a
// matching block enable in the same file. J-OS directives are checked as well:
// oxlint-disable and tsgolint-disable pair only with their own enable, and
// eslint-disable pairs with eslint-enable, as upstream does. Messages name
// the enable of the directive's own prefix.
//
// Only block comments count, as upstream reads them. Line comments and the
// -line and -next-line forms have no enable to pair with, so they are ignored.
// Only real comments count: text inside strings, templates, regular expressions
// and JSX text never matches.
package disable_enable_pair

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	missingPairMessageID     = "missingPair"
	missingRulePairMessageID = "missingRulePair"
)

// Options mirrors the upstream option object. J-OS sets allowWholeFile, so a
// disable at the top of the file, before the first token, is not reported.
type Options struct {
	AllowWholeFile bool `json:"allowWholeFile"`
}

// directivePattern reads a block comment body as a directive. The prefix is
// one of the three directive families; the keyword must end at whitespace or
// the end, so eslint-disable-line and eslint-enabled are not matched.
var directivePattern = regexp.MustCompile(`(?s)^\s*(oxlint|tsgolint|eslint)-(disable|enable)(?:\s|$)(.*)$`)

// reasonSeparator is the ` -- ` that starts a description after the rule list.
var reasonSeparator = regexp.MustCompile(`\s-{2,}(?:\s|$)`)

// ruleIDLineBreak splits a comment body into lines, as ESLint's LINE_PATTERN does.
var ruleIDLineBreak = regexp.MustCompile("\r\n|[\r\n  ]")

// area is one block disable: the whole rule set is one area when ruleID is
// empty, otherwise one area per rule named. open is false once an enable closes it.
type area struct {
	prefix  string
	ruleID  string
	comment core.TextRange
	open    bool
}

var DisableEnablePairRule = rule.Rule{
	Name: "disable-enable-pair",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[Options](options, "disable-enable-pair")
		file := ctx.SourceFile
		text := file.Text()

		firstToken, hasTokens := firstTokenStart(file)
		if opts.AllowWholeFile && !hasTokens {
			return rule.RuleListeners{}
		}

		for _, a := range findAreas(text, realComments(file)) {
			if !a.open {
				continue
			}
			if opts.AllowWholeFile && a.comment.Pos() < firstToken {
				continue
			}
			if a.ruleID == "" {
				ctx.ReportRange(a.comment, rule.RuleMessage{Id: missingPairMessageID, Description: "Requires '" + a.prefix + "-enable' directive."})
				continue
			}
			loc, ok := ruleIDRange(text, a.comment, a.ruleID)
			if !ok {
				loc = a.comment
			}
			ctx.ReportRange(loc, rule.RuleMessage{
				Id:          missingRulePairMessageID,
				Description: "Requires '" + a.prefix + "-enable' directive for '" + a.ruleID + "'.",
			})
		}
		return rule.RuleListeners{}
	},
}

// findAreas pairs the block directives in source order. A disable opens an
// area, and an enable closes the open areas of its own prefix: all of them when
// it names no rule, otherwise those for the rules it names.
func findAreas(text string, comments []core.TextRange) []*area {
	var areas []*area
	for _, comment := range comments {
		raw := text[comment.Pos():comment.End()]
		if !strings.HasPrefix(raw, "/*") {
			continue
		}
		body := strings.TrimSuffix(raw[2:], "*/")
		m := directivePattern.FindStringSubmatch(body)
		if m == nil {
			continue
		}
		prefix, action := m[1], m[2]
		ids := ruleIDs(m[3])

		if action == "disable" {
			if len(ids) == 0 {
				areas = append(areas, &area{prefix: prefix, comment: comment, open: true})
			}
			for _, id := range ids {
				areas = append(areas, &area{prefix: prefix, ruleID: id, comment: comment, open: true})
			}
			continue
		}
		for _, a := range areas {
			if !a.open || a.prefix != prefix {
				continue
			}
			if len(ids) == 0 || slices.Contains(ids, a.ruleID) {
				a.open = false
			}
		}
	}
	return areas
}

// ruleIDs returns the rule names before the description, split on commas and
// whitespace. A directive with no rule names returns nil.
func ruleIDs(rest string) []string {
	// The leading space lets a description written right after the keyword match.
	s := " " + rest
	if loc := reasonSeparator.FindStringIndex(s); loc != nil {
		s = s[:loc[0]]
	}
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
}

// ruleIDRange finds the first whole-word occurrence of the rule name in the
// comment, as upstream's toRuleIdLocation does, and returns its range.
func ruleIDRange(text string, comment core.TextRange, ruleID string) (core.TextRange, bool) {
	raw := text[comment.Pos():comment.End()]
	bodyStart := comment.Pos() + 2
	body := strings.TrimSuffix(raw[2:], "*/")
	pattern := regexp.MustCompile(`([\s,]|^)` + regexp.QuoteMeta(ruleID) + `(?:[\s,]|$)`)

	breaks := ruleIDLineBreak.FindAllStringIndex(body, -1)
	lo := 0
	for i := 0; i <= len(breaks); i++ {
		hi, next := len(body), len(body)
		if i < len(breaks) {
			hi, next = breaks[i][0], breaks[i][1]
		}
		if m := pattern.FindStringSubmatchIndex(body[lo:hi]); m != nil {
			start := bodyStart + lo + m[3]
			return core.NewTextRange(start, start+len(ruleID)), true
		}
		lo = next
	}
	return core.TextRange{}, false
}

// firstTokenStart returns the start of the first token, skipping comments and
// whitespace. The second result is false when the file has no token at all.
func firstTokenStart(file *ast.SourceFile) (int, bool) {
	s := scanner.NewScanner()
	s.SetText(file.Text())
	s.SetSkipTrivia(true)
	if s.Scan() == ast.KindEndOfFile {
		return 0, false
	}
	return s.TokenStart(), true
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
