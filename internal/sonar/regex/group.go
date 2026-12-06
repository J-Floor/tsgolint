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
// Go translation of SonarJS rules/helpers/regex/group.ts (master @ 7d097df4).
// Ported symbols: GroupReference, extractReferences.
//
// DIVERGENCES:
//   - The JS regex /\$(\d+)|\$<([a-zA-Z]\w*)>/g has no `u` flag, so `\d` and `\w`
//     are ASCII-only, as in Go RE2; leftmost-first alternation and the
//     non-overlapping global scan are the same. No rewrite was needed.

package regex

import (
	"regexp"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// GroupReference is the Go form of `GroupReference`.
type GroupReference struct {
	Raw   string
	Value string
}

var groupReferenceRegex = regexp.MustCompile(`\$(\d+)|\$<([a-zA-Z]\w*)>`)

// ExtractReferences is the Go form of `extractReferences(node)`: the `$1` and
// `$<name>` references of a string literal, in order.
func ExtractReferences(node *ast.Node) []GroupReference {
	references := []GroupReference{}
	if sonar.IsStringLiteral(node) {
		str := node.Text()
		for _, match := range groupReferenceRegex.FindAllStringSubmatch(str, -1) {
			raw, index, name := match[0], match[1], match[2]
			value := index
			if value == "" {
				value = name
			}
			references = append(references, GroupReference{Raw: raw, Value: value})
		}
	}
	return references
}
