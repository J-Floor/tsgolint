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
// Go translation of SonarJS rules/S4144/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S4144/javascript
//
// DIVERGENCES:
//   - Listeners: the ESTree selectors `FunctionDeclaration`,
//     `VariableDeclarator > FunctionExpression, MethodDefinition > FunctionExpression`
//     and `VariableDeclarator > ArrowFunctionExpression, MethodDefinition > ArrowFunctionExpression`
//     are merged into one listener per typescript-go kind. A method, accessor or
//     constructor of a class (TS MethodDeclaration / GetAccessor / SetAccessor /
//     Constructor with a body, parent a class) is ESTree MethodDefinition plus its
//     FunctionExpression. Object-literal methods are ESTree Property, so they are not
//     visited, as in the TS. `MethodDefinition > ArrowFunctionExpression` can never
//     match in ESTree and has no Go counterpart. A bodiless declaration (overload,
//     abstract method) is a TSDeclareFunction / TSAbstractMethodDefinition and is skipped.
//   - `Program:exit` is the KindEndOfFile listener.
//   - Options: config.ts is `[ minLines ]` (integer, default 3). The options struct
//     accepts a bare integer, `[ minLines ]` (the ESLint form), `{ "minLines": n }`
//     and null (default 3).
//   - Token lines: tokens come from equivalence.TokenCache (one per file, created in
//     Run), `loc.start.line` is Line(tok.Start) and `loc.end.line` is Line(tok.End-1).
//   - `originalFunction.loc.start.line` is the line of the start of the ESTree function
//     node: for a method, accessor or constructor that is the `(` (or `<`) that opens
//     the FunctionExpression value (the key is outside it); for a function declaration
//     `export`, `default` and `declare` are not part of it.
//   - If getMainFunctionTokenLocation yields no location (not reachable with a valid
//     parse) the whole node is reported and the secondary location is dropped, where
//     ESLint would report with an undefined loc.
//   - Secondary locations are labeled ranges (sonarRuntime encoding is not used).
//   - The message id is `identicalFunctions`, as in the TS `meta.messages`.

package no_identical_functions

import (
	"encoding/json"
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/equivalence"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const defaultMinLines = 3

// NoIdenticalFunctionsOptions mirrors config.ts: a single integer, `minLines`
// (default 3).
type NoIdenticalFunctionsOptions struct {
	MinLines int `json:"minLines"`
}

// UnmarshalJSON accepts an integer, `[ integer ]`, `{ "minLines": n }` and null.
func (o *NoIdenticalFunctionsOptions) UnmarshalJSON(value []byte) error {
	var list []json.RawMessage
	if err := json.Unmarshal(value, &list); err == nil {
		if len(list) == 0 {
			return nil
		}
		value = list[0]
	}
	var n *int
	if err := json.Unmarshal(value, &n); err == nil {
		if n != nil {
			o.MinLines = *n
		}
		return nil
	}
	type plain NoIdenticalFunctionsOptions
	var p plain
	if err := json.Unmarshal(value, &p); err != nil {
		return err
	}
	*o = NoIdenticalFunctionsOptions(p)
	return nil
}

func buildIdenticalFunctionsMessage(line int) rule.RuleMessage {
	return rule.RuleMessage{
		Id: "identicalFunctions",
		Description: sonar.ExpandMessage(
			"Update this function so that its implementation is not identical to the one on line {{line}}.",
			sonar.MessageData{Key: "line", Value: strconv.Itoa(line)},
		),
	}
}

type functionEntry struct {
	function *ast.Node
}

var NoIdenticalFunctionsRule = rule.Rule{
	Name: "no-identical-functions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		var functions []functionEntry
		minLines := utils.UnmarshalOptions[NoIdenticalFunctionsOptions](options, "no-identical-functions").MinLines
		if minLines <= 0 {
			minLines = defaultMinLines
		}
		cache := equivalence.NewTokenCache(ctx.SourceFile)

		isBigEnough := func(node *ast.Node) bool {
			tokens := cache.Tokens(node)

			if len(tokens) > 0 && tokens[0].Value == "{" {
				tokens = tokens[1:]
			}

			if len(tokens) > 0 && sonar.Last(tokens).Value == "}" {
				tokens = tokens[:len(tokens)-1]
			}

			if len(tokens) > 0 {
				firstLine := cache.Line(tokens[0].Start)
				lastLine := cache.Line(sonar.Last(tokens).End - 1)

				return lastLine-firstLine+1 >= minLines
			}

			return false
		}

		visitFunction := func(node *ast.Node) {
			body := node.Body()
			if body == nil {
				return
			}
			if isBigEnough(body) {
				functions = append(functions, functionEntry{function: node})
			}
		}

		processFunctions := func() {
			for i := 1; i < len(functions); i++ {
				duplicatingFunction := functions[i].function

				for j := 0; j < i; j++ {
					originalFunction := functions[j].function

					if cache.AreEquivalent(duplicatingFunction.Body(), originalFunction.Body(), nil) {
						loc := sonar.GetMainFunctionTokenLocation(ctx.SourceFile, duplicatingFunction, sonar.GetParent(ctx, duplicatingFunction))
						originalFunctionLoc := sonar.GetMainFunctionTokenLocation(ctx.SourceFile, originalFunction, sonar.GetParent(ctx, originalFunction))
						descriptor := sonar.ReportDescriptor{
							Message: buildIdenticalFunctionsMessage(startLine(ctx, cache, originalFunction)),
						}
						var secondaryLocations []sonar.IssueLocation
						if loc.Pos() >= 0 {
							descriptor.Loc = &loc
							if originalFunctionLoc.Pos() >= 0 {
								secondaryLocations = append(secondaryLocations,
									sonar.ToSecondaryLocationRange(originalFunctionLoc, "Original implementation"))
							}
						} else {
							descriptor.Node = duplicatingFunction
						}
						sonar.Report(ctx, descriptor, secondaryLocations)
						break
					}
				}
			}
		}

		return rule.RuleListeners{
			ast.KindFunctionDeclaration: func(node *ast.Node) {
				visitFunction(node)
			},
			// 'VariableDeclarator > FunctionExpression'
			ast.KindFunctionExpression: func(node *ast.Node) {
				if isVariableDeclaratorInit(ctx, node) {
					visitFunction(node)
				}
			},
			// 'VariableDeclarator > ArrowFunctionExpression'
			ast.KindArrowFunction: func(node *ast.Node) {
				if isVariableDeclaratorInit(ctx, node) {
					visitFunction(node)
				}
			},
			// 'MethodDefinition > FunctionExpression'
			ast.KindMethodDeclaration: visitClassMethod(visitFunction),
			ast.KindGetAccessor:       visitClassMethod(visitFunction),
			ast.KindSetAccessor:       visitClassMethod(visitFunction),
			ast.KindConstructor:       visitClassMethod(visitFunction),
			// 'Program:exit'
			ast.KindEndOfFile: func(node *ast.Node) {
				processFunctions()
			},
		}
	},
}

func isVariableDeclaratorInit(ctx rule.RuleContext, node *ast.Node) bool {
	parent := sonar.GetParent(ctx, node)
	return parent != nil && parent.Kind == ast.KindVariableDeclaration
}

func visitClassMethod(visitFunction func(*ast.Node)) func(*ast.Node) {
	return func(node *ast.Node) {
		if node.Parent != nil && ast.IsClassLike(node.Parent) {
			visitFunction(node)
		}
	}
}

// startLine is `fn.loc.start.line` of the ESTree function node.
func startLine(ctx rule.RuleContext, cache *equivalence.TokenCache, fn *ast.Node) int {
	file := ctx.SourceFile
	var pos int
	switch fn.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		// The FunctionExpression value starts at `(` (or `<`), after the key.
		pos = fn.Pos()
		if name := fn.Name(); name != nil {
			pos = name.End()
		} else if modifiers := fn.Modifiers(); modifiers != nil && len(modifiers.Nodes) > 0 {
			pos = modifiers.Nodes[len(modifiers.Nodes)-1].End()
		}
		s := scanner.GetScannerForSourceFile(file, pos)
		for s.Token() != ast.KindEndOfFile && s.TokenStart() < fn.End() {
			if s.Token() == ast.KindOpenParenToken || s.Token() == ast.KindLessThanToken {
				return cache.Line(s.TokenStart())
			}
			s.Scan()
		}
		return cache.Line(utils.TrimNodeTextRange(file, fn).Pos())
	case ast.KindFunctionDeclaration:
		// `export`, `default` and `declare` belong to wrapping ESTree nodes.
		pos = fn.Pos()
		if modifiers := fn.Modifiers(); modifiers != nil {
			for _, modifier := range modifiers.Nodes {
				if modifier.Kind == ast.KindExportKeyword || modifier.Kind == ast.KindDefaultKeyword || modifier.Kind == ast.KindDeclareKeyword {
					pos = modifier.End()
				}
			}
		}
		s := scanner.GetScannerForSourceFile(file, pos)
		return cache.Line(s.TokenStart())
	}
	return cache.Line(utils.TrimNodeTextRange(file, fn).Pos())
}
