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
// Go translation of SonarJS rules/helpers/regex/range.ts (master @ 7d097df4).
// Ported symbols: getRegexpRange, nodeRange (internal), unquote (internal).
//
// DIVERGENCES:
//   - Ranges are [start, end) UTF-16 offsets relative to the start of the node,
//     as in TS; callers convert them to UTF-8 byte offsets (location.go).
//   - `node.raw` / `node.range` are the trimmed source range of the node
//     (utils.TrimNodeTextRange) and its text.
//   - TS reads `tokens[i]` past the end as `undefined` (handled by the fallbacks)
//     and would throw a TypeError on `last(tokens).range` for an empty token
//     list; Go bounds-checks every access and falls back to the whole node in the
//     latter case (unreachable: a non-empty string value always has a token).
//   - The `throw new Error(...)` cases (an unexpected node kind, a raw text that
//     does not start with a quote) panic with the same message.

package regex

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// GetRegexpRange is the Go form of `getRegexpRange(node, regexpNode)`: the
// location of regexpNode relative to the node, which is a regexp string or
// literal. If the computation of location fails, it returns the range of the
// whole node.
func GetRegexpRange(node *ast.Node, regexpNode Node) [2]int {
	if sonar.IsRegexLiteral(node) {
		return [2]int{regexpNode.NodeStart(), regexpNode.NodeEnd()}
	}
	if sonar.IsStringLiteral(node) {
		if node.Text() == "" {
			return [2]int{0, 2}
		}
		s := nodeRaw(node)
		tokens := TokenizeString(unquote(s))
		if len(tokens) == 0 {
			// TS: TypeError on `last(tokens).range`; unreachable for a non-empty value
			return nodeRange(node)
		}
		if regexpNode.NodeStart() == regexpNode.NodeEnd() {
			// this happens in case of empty alternative node like '|'
			if regexpNode.NodeStart()-1 < len(tokens) {
				// '|' first empty alternative will have start = 1, end = 1
				// +1 is to account for string quote
				return [2]int{
					tokens[regexpNode.NodeStart()-1].Range[0] + 1,
					tokens[regexpNode.NodeStart()-1].Range[0] + 1,
				}
			}
			// '|' second empty alternative regex node will have start = 2, end = 2
			// +1 is to account for string quote
			lastToken := sonar.Last(tokens)
			return [2]int{lastToken.Range[1] + 1, lastToken.Range[1] + 1}
		}
		// regexpNode positions are 1 - based, we need to -1 to report as 0 - based
		// it's possible for node start to be outside of range, e.g. `a` in new RegExp('//a')
		startToken := regexpNode.NodeStart() - 1
		if startToken < 0 || startToken >= len(tokens) {
			// fallback when something is broken
			return nodeRange(node)
		}
		start := tokens[startToken].Range[0]
		// it's possible for node end to be outside of range, e.g. new RegExp('\n(|)')
		endToken := min(regexpNode.NodeEnd()-2, len(tokens)-1)
		if endToken < 0 || endToken >= len(tokens) {
			// fallback when something is broken
			return nodeRange(node)
		}
		end := tokens[endToken].Range[1]
		// +1 is needed to account for string quotes
		return [2]int{start + 1, end + 1}
	}
	if sonar.IsTemplateLiteral(node) {
		// we don't support these properly
		return nodeRange(node)
	}
	panic("Expected regexp or string literal, got " + node.Kind.String())
}

// nodeRaw is ESTree `node.raw`: the source text of the node.
func nodeRaw(node *ast.Node) string {
	sourceFile := ast.GetSourceFileOfNode(node)
	r := utils.TrimNodeTextRange(sourceFile, node)
	return sourceFile.Text()[r.Pos():r.End()]
}

// nodeRange is `[0, node.range[1] - node.range[0]]` in UTF-16 units.
func nodeRange(node *ast.Node) [2]int {
	return [2]int{0, sonar.UTF16Length(nodeRaw(node))}
}

func unquote(s string) string {
	if !strings.HasPrefix(s, "'") && !strings.HasPrefix(s, "\"") {
		panic("invalid string to unquote: " + s)
	}
	// s.substring(1, s.length - 1); both quotes are one byte
	if len(s) < 2 {
		return ""
	}
	return s[1 : len(s)-1]
}
