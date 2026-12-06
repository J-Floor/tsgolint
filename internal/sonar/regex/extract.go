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
// Go translation of SonarJS rules/helpers/regex/extract.ts (master @ 7d097df4).
// Ported symbols: ExtractedRegexPattern, getParsedRegex, getPatternFromNode,
// literalPattern (internal), concatPatterns (internal).
//
// DIVERGENCES:
//   - getParsedRegex runs `regexpp.parseRegExpLiteral(new RegExp(pattern, flags))`
//     in TS. Go builds V8's `String(regexp)` with NewRegExpLiteralSource and parses
//     it with the regexpp port (regexpp.go); the JS engine's own pattern validation
//     is approximated by regexpp's (see regexpp.go DIVERGENCES).
//   - Seams are UTF-16 offsets (JS `pattern.length`), computed with
//     sonar.UTF16Length.
//   - A regex literal's `regex.pattern` / `regex.flags` are split from the
//     literal text at its last `/`. ESTree sets `regex` even when the engine
//     cannot compile the pattern, but `isRegexLiteral` is then false (its `value`
//     is null); Go's sonar.IsRegexLiteral only rejects bad flags, so such a
//     literal yields a pattern here and then fails to parse, which gives the same
//     null result from GetParsedRegex.
//   - A static template literal's `quasis[0].value.raw` is the source text between
//     the backticks (typescript-go does not keep it on the node), without CRLF
//     normalisation, like typescript-estree.
//   - ESTree has no parentheses: the RegExp argument and the operands of `+` are
//     unparenthesised; `assignedExpression.parent` is the ESTree parent
//     (sonar.ESTreeParent) and a VariableDeclarator is KindVariableDeclaration.

package regex

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// ExtractedRegexPattern is the Go form of `ExtractedRegexPattern`.
type ExtractedRegexPattern struct {
	Pattern       string
	Flags         string
	Seams         []int // UTF-16 offsets into Pattern
	IsPureLiteral bool
}

// GetParsedRegex is the Go form of `getParsedRegex(node, context)`: nil for TS
// null.
func GetParsedRegex(node *ast.Node, ctx rule.RuleContext) *RegExpLiteral {
	patternAndFlags := GetPatternFromNode(node, ctx)
	if patternAndFlags != nil {
		// new RegExp(pattern, flags) throws for invalid flags
		if source, ok := NewRegExpLiteralSource(patternAndFlags.Pattern, patternAndFlags.Flags); ok {
			if literal, err := ParseRegExpLiteral(source); err == nil {
				return literal
			}
			// do nothing for invalid regex
		}
	}

	return nil
}

// GetPatternFromNode is the Go form of `getPatternFromNode(node, context)`: nil
// for TS null.
func GetPatternFromNode(node *ast.Node, ctx rule.RuleContext) *ExtractedRegexPattern {
	node = sonar.Unparen(node)
	if node == nil {
		return nil
	}
	if IsRegExpConstructor(node) {
		patternOnly := GetPatternFromNode(node.Arguments()[0], ctx)
		flags, ok := GetFlags(node, ctx, true)
		if patternOnly != nil && ok {
			// if we can't extract flags correctly, we skip this
			// to avoid FPs
			result := *patternOnly
			result.Flags = flags
			return &result
		}
	} else if sonar.IsRegexLiteral(node) {
		pattern, flags := regexLiteralParts(node)
		return literalPattern(pattern, flags)
	} else if sonar.IsStringLiteral(node) {
		return literalPattern(node.Text(), "")
	} else if sonar.IsStaticTemplateLiteral(node) {
		return literalPattern(staticTemplateRaw(node), "")
	} else if sonar.IsSimpleRawString(node) {
		return literalPattern(sonar.GetSimpleRawStringValue(node), "")
	} else if sonar.IsIdentifier(node) {
		assignedExpression := sonar.GetUniqueWriteUsage(ctx, node.Text(), node)
		if assignedExpression != nil {
			parent := sonar.ESTreeParent(assignedExpression)
			if parent != nil && parent.Kind == ast.KindVariableDeclaration {
				pattern := GetPatternFromNode(assignedExpression, ctx)
				if pattern == nil {
					return nil
				}
				result := *pattern
				result.IsPureLiteral = false
				return &result
			}
		}
	} else if sonar.IsBinaryPlus(node) {
		binary := node.AsBinaryExpression()
		left := GetPatternFromNode(binary.Left, ctx)
		right := GetPatternFromNode(binary.Right, ctx)
		if left != nil && right != nil {
			return concatPatterns(left, right)
		}
		return nil
	}

	return nil
}

// regexLiteralParts splits a regex literal's text into ESTree's
// `regex.pattern` and `regex.flags`.
func regexLiteralParts(node *ast.Node) (pattern string, flags string) {
	text := node.Text()
	lastSlash := strings.LastIndex(text, "/")
	return text[1:lastSlash], text[lastSlash+1:]
}

// staticTemplateRaw is ESTree `quasis[0].value.raw` of a template literal
// without substitutions: the source text between the backticks.
func staticTemplateRaw(node *ast.Node) string {
	sourceFile := ast.GetSourceFileOfNode(node)
	text := sourceFile.Text()
	r := utils.TrimNodeTextRange(sourceFile, node)
	start := r.Pos() + 1 // after the opening backtick
	end := r.End()
	if end > start && text[end-1] == '`' {
		end--
	}
	if start > end {
		return ""
	}
	return text[start:end]
}

func literalPattern(pattern string, flags string) *ExtractedRegexPattern {
	return &ExtractedRegexPattern{Pattern: pattern, Flags: flags, Seams: []int{}, IsPureLiteral: true}
}

func concatPatterns(left *ExtractedRegexPattern, right *ExtractedRegexPattern) *ExtractedRegexPattern {
	splitOffset := sonar.UTF16Length(left.Pattern)
	var splitSeams []int
	if !(left.IsPureLiteral && right.IsPureLiteral) {
		splitSeams = []int{splitOffset}
	}
	seams := make([]int, 0, len(left.Seams)+len(splitSeams)+len(right.Seams))
	seams = append(seams, left.Seams...)
	seams = append(seams, splitSeams...)
	for _, s := range right.Seams {
		seams = append(seams, s+splitOffset)
	}
	return &ExtractedRegexPattern{
		Pattern:       left.Pattern + right.Pattern,
		Flags:         "",
		Seams:         seams,
		IsPureLiteral: left.IsPureLiteral && right.IsPureLiteral,
	}
}
