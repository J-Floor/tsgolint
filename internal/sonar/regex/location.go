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
// Go translation of SonarJS rules/helpers/regex/location.ts (master @ 7d097df4).
// Ported symbols: getRegexpLocation.
//
// DIVERGENCES:
//   - Returns a UTF-8 byte range (core.TextRange) instead of an ESLint
//     line/column SourceLocation; nil stands for TS null. The UTF-16 offsets of
//     getRegexpRange (relative to the node start) are converted against the
//     source text that starts at the node with sonar.UTF16IndexToByteOffset; the
//     empty-range test (`locationStart === locationEnd`) is done on the UTF-16
//     values, as in TS.
//   - `node.loc` / `node.range[0]` use the trimmed node range
//     (utils.TrimNodeTextRange), i.e. without leading trivia.

package regex

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// GetRegexpLocation is the Go form of
// `getRegexpLocation(node, regexpNode, context, offset = [0, 0])`: the location
// of the regexp node regexpNode in the source referential, where node is the
// node holding the regex. Pass [2]int{} for the TS default offset.
func GetRegexpLocation(node *ast.Node, regexpNode Node, ctx rule.RuleContext, offset [2]int) *core.TextRange {
	var loc core.TextRange
	nodeRange := utils.TrimNodeTextRange(ctx.SourceFile, node)
	if sonar.IsRegexLiteral(node) || sonar.IsStringLiteral(node) {
		start := nodeRange.Pos()
		reRange := GetRegexpRange(node, regexpNode)
		// UTF-16 offsets relative to the node start
		locationStart := reRange[0] + offset[0]
		locationEnd := reRange[1] + offset[1]
		if locationStart == locationEnd {
			return nil
		}
		text := ctx.SourceFile.Text()[start:]
		loc = core.NewTextRange(
			start+sonar.UTF16IndexToByteOffset(text, locationStart),
			start+sonar.UTF16IndexToByteOffset(text, locationEnd),
		)
	} else {
		loc = nodeRange
	}
	return &loc
}
