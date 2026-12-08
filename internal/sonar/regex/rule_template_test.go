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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/regex/rule-template.test.ts
// and range.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS tests run ESLint's RuleTester with a rule built by createRegExpRule.
//     The Go tests run CreateRegExpRule through rule_tester as a single "valid"
//     case whose context records the reported diagnostics instead of reporting
//     them (so no snapshot file is written), and compare the recorded locations
//     (line, column, endLine, endColumn as ESLint prints them: 1-based line and
//     column, UTF-16 columns) with the TS expectations. Every location the TS gives
//     is checked; where the TS gives only `errors: N` or a line, only the count or
//     the line is checked.
//   - `\u0061` inside the TS template literal of one case is the character `a`.
//   - range.test.ts parses its subjects with esprima and regexpp; the Go tests find
//     the same literal through a throw-away rule on the TypeScript AST and parse
//     String(new RegExp(value)) with ParseRegExpLiteral (NewRegExpLiteralSource).
//     The last range.test.ts case (`getRegexpLocation`) checks the byte range
//     (5, 10) of the whole literal and its ESLint line/column (1, 5)-(1, 10),
//     where the TS expects `{start: {column: 5, line: 1}, end: {column: 10, line: 1}}`.
//     The 'should throw for wrong node' case passes the SourceFile as node (the
//     ESTree Program) and expects the panic message prefix of the Go port.

package regex

import (
	"sort"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

type reportedIssue struct {
	message                          string
	line, column, endLine, endColumn int
}

// runRecording runs r as a valid rule_tester case on code, with every diagnostic
// recorded instead of reported, and returns the recorded issues sorted by position.
func runRecording(t *testing.T, r rule.Rule, code string) []reportedIssue {
	t.Helper()
	var mu sync.Mutex
	var issues []reportedIssue
	recording := rule.Rule{
		Name: r.Name,
		Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
			ctx.ReportDiagnostic = func(d rule.RuleDiagnostic) {
				line, column := sonar.GetLineAndColumn(ctx.SourceFile, d.Range.Pos())
				endLine, endColumn := sonar.GetLineAndColumn(ctx.SourceFile, d.Range.End())
				mu.Lock()
				issues = append(issues, reportedIssue{d.Message.Description, line, column + 1, endLine, endColumn + 1})
				mu.Unlock()
			}
			return r.Run(ctx, options)
		},
	}
	// rule_tester runs its cases as parallel subtests; t.Run returns when they are done.
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &recording,
			[]rule_tester.ValidTestCase{{Code: code}}, nil)
	})
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].line != issues[j].line {
			return issues[i].line < issues[j].line
		}
		return issues[i].column < issues[j].column
	})
	return issues
}

func foundCharacterRule() rule.Rule {
	return CreateRegExpRule("regex-template-test", func(context *RegexRuleContext) RegExpVisitorHandlers {
		return RegExpVisitorHandlers{
			OnCharacterEnter: func(character *Character) {
				if character.Value == int('a') {
					context.ReportRegExpNode(RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "message", Description: "Found character 'a'."},
						Node:       context.Node,
						RegexpNode: character,
					})
				}
			},
		}
	})
}

func TestRuleTemplateValid(t *testing.T) {
	for _, code := range []string{
		`const str = 'abc123';`,
		`const re = RegExpression();`,
		`const re = RegExp();`,
		`const re = new RegExp();`,
		`const re = new RegExp(pattern);`,
		`const re = new RegExp(pattern, flags);`,
		`const re = /z/;`,
		`const re = new RegExp('z');`,
		`const re = new RegExp(42);`,
		`const re = new RegExp('[malformed');`,
		`        
        let pattern = 'a';
        pattern = 'b';
        const re = new RegExp(pattern);
      `,
		"const re = RegExp(`a ${pattern}`);",
		// FN
		"\n        const pattern = 'a';\n        const re = RegExp(`b ${pattern}`);",
		`const re = RegExp('42' - '24');`,
		// should work for 'recursive' reassignments
		`
      let regex;
      if (isString(regex)) {
        regex = new RegExp('^' + regex + '$');
      }`,
	} {
		t.Run(code, func(t *testing.T) {
			if issues := runRecording(t, foundCharacterRule(), code); len(issues) != 0 {
				t.Errorf("expected no issue, got %v", issues)
			}
		})
	}
}

func TestRuleTemplateInvalid(t *testing.T) {
	const message = "Found character 'a'."
	for _, c := range []struct {
		code string
		// want: zero fields are not checked; count is len(want)
		want []reportedIssue
	}{
		{"\n        const re = /a/u;\n                 // ^\n      ", []reportedIssue{{message, 2, 21, 2, 22}}},
		{`const re = RegExp('ab');`, []reportedIssue{{message, 1, 20, 1, 21}}},
		{`const re = new RegExp('a');`, []reportedIssue{{message, 1, 24, 1, 25}}},
		{`const re = new RegExp('a', 'u');`, []reportedIssue{{}}},
		{"const re = RegExp(`a`);", []reportedIssue{{}}},
		{`
        const pattern = 'a';
        const re = new RegExp(pattern);
        //                    ^^^^^^^
        `, []reportedIssue{{message, 3, 31, 0, 38}}},
		{`
        const re = new RegExp(('a' + 'c') + 'b');
                           // ^^^^^^^^^^^^^^^^^
      `, []reportedIssue{{message, 2, 31, 0, 48}}},
		{`
        const pattern = 'a';
        const re = new RegExp('c' + pattern + 'b');`, []reportedIssue{{}}},
		{`
        'str'.match('a');
        'str'.matchAll('a');
        'str'.search('a');
      `, []reportedIssue{{}, {}, {}}},
		{
			// test we are reporting only once
			`
        const pattern = 'a';
        const regexPattern = /a/;
        'str'.search(pattern);
        'str'.search('a');
        'str'.search(/a/);
        'str'.search(regexPattern); // we should not report here, as we are reporting on regex literal
        'str'.search(new RegExp(pattern));
      `,
			[]reportedIssue{{message, 3, 0, 0, 0}, {message, 4, 0, 0, 0}, {message, 5, 0, 0, 0}, {message, 6, 0, 0, 0}, {message, 8, 0, 0, 0}},
		},
		{`RegExp('//a')`, []reportedIssue{{}}},
	} {
		t.Run(c.code, func(t *testing.T) {
			issues := runRecording(t, foundCharacterRule(), c.code)
			if len(issues) != len(c.want) {
				t.Fatalf("expected %d issues, got %v", len(c.want), issues)
			}
			for i, want := range c.want {
				got := issues[i]
				if want.message != "" && got.message != want.message {
					t.Errorf("issue %d: message %q, want %q", i, got.message, want.message)
				}
				if want.line != 0 && got.line != want.line {
					t.Errorf("issue %d: line %d, want %d", i, got.line, want.line)
				}
				if want.column != 0 && got.column != want.column {
					t.Errorf("issue %d: column %d, want %d", i, got.column, want.column)
				}
				if want.endLine != 0 && got.endLine != want.endLine {
					t.Errorf("issue %d: endLine %d, want %d", i, got.endLine, want.endLine)
				}
				if want.endColumn != 0 && got.endColumn != want.endColumn {
					t.Errorf("issue %d: endColumn %d, want %d", i, got.endColumn, want.endColumn)
				}
			}
		})
	}
}

// Go-only: the template's context options, the node default and the secondary
// locations of ReportRegExpNode.
func TestRuleTemplateReportRegExpNodeSecondaries(t *testing.T) {
	var labels []string
	var primary int
	var mu sync.Mutex
	inner := CreateRegExpRule("regex-template-test", func(context *RegexRuleContext) RegExpVisitorHandlers {
		return RegExpVisitorHandlers{
			OnPatternEnter: func(pattern *Pattern) {
				context.ReportRegExpNode(RegexReportDescriptor{
					Message:    rule.RuleMessage{Id: "message", Description: "primary"},
					RegexpNode: pattern, // Node defaults to context.Node
				}, sonar.ToSecondaryLocationRange(core.NewTextRange(0, 1), "second"))
			},
		}
	})
	recording := rule.Rule{
		Name: inner.Name,
		Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
			ctx.ReportDiagnostic = func(d rule.RuleDiagnostic) {
				mu.Lock()
				primary = d.Range.Pos()
				for _, l := range d.LabeledRanges {
					labels = append(labels, l.Label)
				}
				mu.Unlock()
			}
			return inner.Run(ctx, options)
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &recording,
			[]rule_tester.ValidTestCase{{Code: "const re = /ab/;"}}, nil)
	})
	if primary != len("const re = /") || strings.Join(labels, ",") != "second" {
		t.Errorf("primary at %d, labels %v", primary, labels)
	}
}

// --- range.test.ts ---

// collectLiterals runs a throw-away rule on code and calls visit for every node of
// the given kinds.
func collectLiterals(t *testing.T, code string, kinds []ast.Kind, visit func(ctx rule.RuleContext, node *ast.Node)) {
	t.Helper()
	r := rule.Rule{
		Name: "regex-range-test",
		Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
			listeners := rule.RuleListeners{}
			for _, kind := range kinds {
				listeners[kind] = func(node *ast.Node) { visit(ctx, node) }
			}
			return listeners
		},
	}
	t.Run("run", func(t *testing.T) {
		rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &r,
			[]rule_tester.ValidTestCase{{Code: code}}, nil)
	})
}

// parseStringValue is `regexpp.parseRegExpLiteral(new RegExp(value))`.
func parseStringValue(t *testing.T, value string) *RegExpLiteral {
	t.Helper()
	source, ok := NewRegExpLiteralSource(value, "")
	if !ok {
		t.Fatalf("invalid flags")
	}
	literal, err := ParseRegExpLiteral(source)
	if err != nil {
		t.Fatal(err)
	}
	return literal
}

func TestGetRegexpRange(t *testing.T) {
	stringKinds := []ast.Kind{ast.KindStringLiteral}
	t.Run("should get range for regexp /s*", func(t *testing.T) {
		called := false
		collectLiterals(t, `'/s*'`, stringKinds, func(ctx rule.RuleContext, literal *ast.Node) {
			called = true
			regexNode := parseStringValue(t, literal.Text())
			quantifier := regexNode.Pattern.Alternatives[0].Elements[1] // s*
			if got := GetRegexpRange(literal, quantifier); got != [2]int{2, 4} {
				t.Errorf("range %v, want [2 4]", got)
			}
		})
		if !called {
			t.Fatal("no literal visited")
		}
	})
	t.Run("should get range for regexp |/?[a-z]", func(t *testing.T) {
		collectLiterals(t, `'|/?[a-z]'`, stringKinds, func(ctx rule.RuleContext, literal *ast.Node) {
			regexNode := parseStringValue(t, literal.Text())
			alternative := regexNode.Pattern.Alternatives[1] // /?[a-z]
			if got := GetRegexpRange(literal, alternative); got != [2]int{2, 9} {
				t.Errorf("range %v, want [2 9]", got)
			}
		})
	})
	t.Run(`should get range for \ns`, func(t *testing.T) {
		collectLiterals(t, `'\ns'`, stringKinds, func(ctx rule.RuleContext, literal *ast.Node) {
			regexNode := parseStringValue(t, literal.Text())
			quantifier := regexNode.Pattern.Alternatives[0].Elements[1]
			// this fails to compute, so we return range of the whole node
			if got := GetRegexpRange(literal, quantifier); got != [2]int{0, 5} {
				t.Errorf("range %v, want [0 5]", got)
			}
		})
	})
	t.Run("should get range for template literal", func(t *testing.T) {
		called := false
		collectLiterals(t, "`\\ns`", []ast.Kind{ast.KindNoSubstitutionTemplateLiteral}, func(ctx rule.RuleContext, literal *ast.Node) {
			called = true
			regexNode := parseStringValue(t, "\\ns") // quasis[0].value.raw
			quantifier := regexNode.Pattern.Alternatives[0].Elements[1]
			// this fails to compute, so we return range of the whole node
			if got := GetRegexpRange(literal, quantifier); got != [2]int{0, 5} {
				t.Errorf("range %v, want [0 5]", got)
			}
		})
		if !called {
			t.Fatal("no literal visited")
		}
	})
	t.Run("should throw for wrong node", func(t *testing.T) {
		collectLiterals(t, `'\ns'`, []ast.Kind{ast.KindEndOfFile}, func(ctx rule.RuleContext, _ *ast.Node) {
			defer func() {
				r := recover()
				message, _ := r.(string)
				if !strings.HasPrefix(message, "Expected regexp or string literal, got ") {
					t.Errorf("unexpected panic %v", r)
				}
			}()
			GetRegexpRange(ctx.SourceFile.AsNode(), nil)
		})
	})
	t.Run("should report correct range when fails to determine real range", func(t *testing.T) {
		called := false
		collectLiterals(t, `     '\ns'`, stringKinds, func(ctx rule.RuleContext, literal *ast.Node) {
			called = true
			regexNode := parseStringValue(t, literal.Text())
			quantifier := regexNode.Pattern.Alternatives[0].Elements[1]
			loc := GetRegexpLocation(literal, quantifier, ctx, [2]int{})
			if loc == nil || loc.Pos() != 5 || loc.End() != 10 {
				t.Fatalf("location %v, want 5-10", loc)
			}
			line, column := sonar.GetLineAndColumn(ctx.SourceFile, loc.Pos())
			endLine, endColumn := sonar.GetLineAndColumn(ctx.SourceFile, loc.End())
			if line != 1 || column != 5 || endLine != 1 || endColumn != 10 {
				t.Errorf("(%d,%d)-(%d,%d), want (1,5)-(1,10)", line, column, endLine, endColumn)
			}
		})
		if !called {
			t.Fatal("no literal visited")
		}
	})
}

// Go-only: ReportRegExpNode converts UTF-16 offsets (regexpp, Offset) to UTF-8 byte
// ranges. Multi-byte and non-BMP characters before and inside the reported node,
// in a regex literal and in a string literal source.
func TestRuleTemplateReportUTF16Conversion(t *testing.T) {
	utf16Len := func(s string) int { return len(utf16.Encode([]rune(s))) }
	reportAt := func(offset [2]int) rule.Rule {
		return CreateRegExpRule("regex-template-test", func(context *RegexRuleContext) RegExpVisitorHandlers {
			return RegExpVisitorHandlers{
				OnPatternEnter: func(p *Pattern) {
					context.ReportRegExpNode(RegexReportDescriptor{
						Message:    rule.RuleMessage{Id: "message", Description: "m"},
						RegexpNode: p,
						Offset:     offset,
					})
				},
			}
		})
	}
	foundA := foundCharacterRule()
	for _, c := range []struct {
		name   string
		prefix string // code before the literal
		open   string // literal opener (counted in the columns)
		body   string // text inside the literal
		code   string
		rule   rule.Rule
		// start/end UTF-16 index inside body of the expected range; first match.
		start, end int
	}{
		{"regex literal, character after astral", "const s = '𝒳é'; const re = ", "/", "é😀a", "const s = '𝒳é'; const re = /é😀a/;", foundA, 3, 4},
		// TokenizeString yields one token per code point while regexpp offsets count UTF-16
		// units (as in the TS), so after an astral character the range falls back to the
		// whole string literal, quotes included.
		{"string literal, character after astral", "const s = '𝒳é'; new RegExp(", "", "'é😀a'", "const s = '𝒳é'; new RegExp('é😀a');", foundA, 0, 6},
		{"regex literal, offset", "const x = 'é'; ", "/", "é😀a", "const x = 'é'; /é😀a/;", reportAt([2]int{1, -1}), 1, 3},
		{"string literal, offset", "const x = '😀'; new RegExp(", "", "'é😀a'", "const x = '😀'; new RegExp('é😀a');", reportAt([2]int{1, -1}), 2, 4},
		{"string literal, multi-byte only", "const x = '😀'; new RegExp(", "", "'éaé'", "const x = '😀'; new RegExp('éaé');", foundA, 2, 3},
	} {
		code := c.code
		issues := runRecording(t, c.rule, code)
		if len(issues) != 1 {
			t.Errorf("%s: got %d issues", c.name, len(issues))
			continue
		}
		col := utf16Len(c.prefix) + utf16Len(c.open) + 1
		got := issues[0]
		if got.line != 1 || got.column != col+c.start || got.endColumn != col+c.end {
			t.Errorf("%s: got columns %d-%d, want %d-%d", c.name, got.column, got.endColumn, col+c.start, col+c.end)
		}
	}
}
