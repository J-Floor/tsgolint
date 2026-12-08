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
// Go translation of SonarJS rules/S1264/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1264/javascript
//
// DIVERGENCES:
//   - ESLint's getFirstToken(forLoop) is the `for` keyword; it is located as the
//     first characters of the trimmed node range (a ForStatement always starts with it).
//   - ESLint's getTokenBefore(forLoop.body) is found with the typescript-go scanner,
//     scanning from the end of the condition up to the start of the body and keeping
//     the last token (the closing parenthesis). Comments are skipped by the scanner,
//     as ESLint's token API skips them.
//   - ESTree has no parentheses: a parenthesised condition `for (;(a);)` has the test
//     `a`, so the condition is unparenthesised before reading its text.
//   - The TS fixer is `undefined` when the closing parenthesis token is missing; the
//     Go fixer is then an empty list.
//   - The message id is the rule-local `replaceForWithWhileLoop` (same as the TS).

package prefer_while

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

func buildReplaceForWithWhileLoopMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "replaceForWithWhileLoop",
		Description: `Replace this "for" loop with a "while" loop.`,
	}
}

var PreferWhileRule = rule.Rule{
	Name: "prefer-while",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		// getTokenBefore(forLoop.body): the last token ending before the body.
		getTokenBeforeBody := func(forLoop *ast.Node) (core.TextRange, bool) {
			stmt := forLoop.AsForStatement()
			bodyStart := utils.TrimNodeTextRange(ctx.SourceFile, stmt.Statement).Pos()
			s := scanner.GetScannerForSourceFile(ctx.SourceFile, stmt.Condition.End())
			var last core.TextRange
			found := false
			for s.Token() != ast.KindEndOfFile && s.TokenStart() < bodyStart {
				last = core.NewTextRange(s.TokenStart(), s.TokenEnd())
				found = true
				s.Scan()
			}
			return last, found
		}

		getFix := func(forLoop *ast.Node) []rule.RuleFix {
			forLoopRange := utils.TrimNodeTextRange(ctx.SourceFile, forLoop)
			closingParenthesisToken, ok := getTokenBeforeBody(forLoop)
			condition := forLoop.AsForStatement().Condition

			if condition != nil && ok {
				start := forLoopRange.Pos()
				end := closingParenthesisToken.End()
				conditionRange := utils.TrimNodeTextRange(ctx.SourceFile, sonar.Unparen(condition))
				conditionText := ctx.SourceFile.Text()[conditionRange.Pos():conditionRange.End()]
				return []rule.RuleFix{rule.RuleFixReplaceRange(core.NewTextRange(start, end), "while ("+conditionText+")")}
			}

			return nil
		}

		return rule.RuleListeners{
			ast.KindForStatement: func(forLoop *ast.Node) {
				stmt := forLoop.AsForStatement()
				forRange := utils.TrimNodeTextRange(ctx.SourceFile, forLoop)
				forKeyword := core.NewTextRange(forRange.Pos(), forRange.Pos()+len("for"))
				if stmt.Initializer == nil && stmt.Incrementor == nil && stmt.Condition != nil {
					ctx.ReportDiagnosticWithFixes(rule.RuleDiagnostic{
						Range:   forKeyword,
						Message: buildReplaceForWithWhileLoopMessage(),
					}, func() []rule.RuleFix { return getFix(forLoop) })
				}
			},
		}
	},
}
