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
// Go translation of SonarJS rules/S101/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S101/javascript
//
// DIVERGENCES:
//   - Options: tsgolint passes one options object (`{"format": ...}`), not ESLint's
//     `[{...}]` array, so the struct is decoded directly. `format` is a pointer so
//     that an absent key falls back to DEFAULT_FORMAT, as `?.format ?? DEFAULT_FORMAT`
//     does; an explicit empty string is kept, as `??` keeps it.
//   - The user-supplied format is compiled with regexp2 in ECMAScript mode, not V8.
//     `String#match(string)` searches unanchored, and regexp2 MatchString also
//     searches. Remaining engine differences (Unicode classes, case folding) are
//     possible for exotic formats; the default format is plain ASCII.
//   - The TS compiles the format lazily, on the first `String#match` call. An invalid
//     format therefore throws only when a class or interface with an id is checked.
//     The Go port compiles it at that same point; an invalid format panics there
//     (ESLint reports the same failure as a crash).
//   - Message ids: the TS `renameClass` messageId is kept.

package class_name

import (
	"fmt"

	"github.com/dlclark/regexp2/v2"
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// DEFAULT_FORMAT from rule.ts (String.raw`^\$?[A-Z][a-zA-Z0-9]*$`).
const defaultFormat = `^\$?[A-Z][a-zA-Z0-9]*$`

// ClassNameOptions mirrors config.ts: a single optional field, `format`.
type ClassNameOptions struct {
	Format *string `json:"format"`
}

func buildRenameClassMessage(symbolType string, symbol string, format string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "renameClass",
		Description: fmt.Sprintf("Rename %s \"%s\" to match the regular expression %s.", symbolType, symbol, format),
	}
}

var ClassNameRule = rule.Rule{
	Name: "class-name",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[ClassNameOptions](options, "class-name")
		// const format = (context.options)[0]?.format ?? DEFAULT_FORMAT;
		format := defaultFormat
		if opts.Format != nil {
			format = *opts.Format
		}

		// `name.match(format)` compiles `format` on first use, so do the same here.
		var compiled *regexp2.Regexp
		matchName := func(name string) bool {
			if compiled == nil {
				re, err := regexp2.Compile(format, regexp2.ECMAScript)
				if err != nil {
					panic(fmt.Sprintf("class-name: invalid format %q: %v", format, err))
				}
				compiled = re
			}
			matched, err := compiled.MatchString(name)
			if err != nil {
				panic(fmt.Sprintf("class-name: failed to match %q against format %q: %v", name, format, err))
			}
			return matched
		}

		// function checkName(node, declarationType, context)
		checkName := func(nameNode *ast.Node, declarationType string) {
			// if (node.id) { ... }
			if nameNode == nil {
				return
			}
			name := nameNode.Text()
			if !matchName(name) {
				ctx.ReportNode(nameNode, buildRenameClassMessage(declarationType, name, format))
			}
		}

		return rule.RuleListeners{
			// ClassDeclaration: (node) => checkName(node, 'class', context)
			ast.KindClassDeclaration: func(node *ast.Node) {
				checkName(node.AsClassDeclaration().Name(), "class")
			},
			// TSInterfaceDeclaration: (node) => checkName(node, 'interface', context)
			ast.KindInterfaceDeclaration: func(node *ast.Node) {
				checkName(node.AsInterfaceDeclaration().Name(), "interface")
			},
		}
	},
}
