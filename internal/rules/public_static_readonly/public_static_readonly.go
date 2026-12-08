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
// Go translation of SonarJS rules/S1444/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1444/javascript
//
// DIVERGENCES:
//   - The ESQuery selector 'PropertyDefinition[readonly!=true][static=true]
//     [accessibility!="private"][accessibility!="protected"]' is a
//     KindPropertyDeclaration listener with explicit modifier checks. An ESTree
//     AccessorProperty (`static accessor x`) is not a PropertyDefinition, so a
//     declaration with the `accessor` modifier is skipped.
//   - A `#x` key has no accessibility, so (as in the TS) `static #x = 1` is reported.
//   - The `context.filename` test /\.tsx?$/i is applied to ctx.SourceFile.FileName(),
//     so .mts and .cts files are skipped, as in the TS.
//   - getTokens(node).find(t => t.value === 'static') is a scan with the
//     typescript-go scanner, starting at the first non-decorator modifier (so
//     decorator arguments are never tokenized), for the first token whose text is
//     `static`; ESTree and TS scanner tokens agree here.
//   - The suggestion is built through ReportNodeWithSuggestions; the insertion is a
//     zero-width replacement right after the `static` token.

package public_static_readonly

import (
	"regexp"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var tsFileName = regexp.MustCompile(`(?i)\.tsx?$`)

func buildMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: `Make this public static property readonly.`,
	}
}

func buildFixMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "fix",
		Description: `Add "readonly" keyword`,
	}
}

var PublicStaticReadonlyRule = rule.Rule{
	Name: "public-static-readonly",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		// The `readonly` modifier is TypeScript-only, so this rule should not run on JavaScript files
		if !tsFileName.MatchString(ctx.SourceFile.FileName()) {
			return rule.RuleListeners{}
		}
		return rule.RuleListeners{
			ast.KindPropertyDeclaration: func(node *ast.Node) {
				flags := node.ModifierFlags()
				if flags&(ast.ModifierFlagsReadonly|ast.ModifierFlagsAccessor|ast.ModifierFlagsPrivate|ast.ModifierFlagsProtected) != 0 ||
					flags&ast.ModifierFlagsStatic == 0 {
					return
				}
				// ESTree `key` of a computed property is the inner expression, not the brackets.
				key := node.Name()
				if key.Kind == ast.KindComputedPropertyName {
					key = sonar.Unparen(key.AsComputedPropertyName().Expression)
				}
				ctx.ReportNodeWithSuggestions(key, buildMessage(), func() []rule.RuleSuggestion {
					var fixes []rule.RuleFix
					// Scan from the first non-decorator modifier so decorator arguments are never tokenized.
					start := node.Pos()
					for _, m := range node.Modifiers().Nodes {
						if m.Kind != ast.KindDecorator {
							start = m.Pos()
							break
						}
					}
					s := scanner.GetScannerForSourceFile(ctx.SourceFile, start)
					for s.Token() != ast.KindEndOfFile && s.TokenStart() < node.End() {
						if ctx.SourceFile.Text()[s.TokenStart():s.TokenEnd()] == "static" {
							fixes = append(fixes, rule.RuleFixReplaceRange(core.NewTextRange(s.TokenEnd(), s.TokenEnd()), " readonly"))
							break
						}
						s.Scan()
					}
					return []rule.RuleSuggestion{{Message: buildFixMessage(), FixesArr: fixes}}
				})
			},
		}
	},
}
