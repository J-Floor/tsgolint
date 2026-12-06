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
// Go translation of SonarJS rules/helpers/location.ts (master @ 7d097df4).
// Ported symbols: IssueLocation, toSecondaryLocation, report, expandMessage,
// getMainFunctionTokenLocation, getTokenByValue (internal). Not ported:
// encodeContents / toEncodedMessage / EncodedMessage (sonar-runtime encoding),
// getFirstTokenAfter, getFirstToken.
//
// DIVERGENCES:
//   - Locations are core.TextRange values in UTF-8 byte offsets of the source text
//     (tsgolint's unit), not ESLint line/column pairs. GetLineAndColumn converts a
//     position to ESLint's (1-based line, 0-based UTF-16 column) when needed.
//   - Secondary locations are not JSON-encoded into the message (SonarJS
//     "sonar-runtime"); Report always emits them as tsgolint labeled ranges
//     (rule.RuleDiagnostic.LabeledRanges), label = secondary message ("" when the
//     TS message is undefined). The `cost` argument does not exist (no ported
//     rule passes one).
//   - messageId / message / data: the Go descriptor carries a rule.RuleMessage whose
//     Description is the final text; use ExpandMessage for `{{key}}` placeholders.
//   - getMainFunctionTokenLocation: in TS a method/accessor/constructor is one node
//     (ESTree: MethodDefinition/Property wrapping a FunctionExpression), so the key
//     location is taken from the method node itself; a constructor's key is the
//     `constructor` token (keyword or string literal). Returns
//     core.UndefinedTextRange() where TS returns undefined.
//   - Token search scans with the typescript-go scanner from the end of the node's
//     modifiers; it does not re-scan regex/template/JSX tokens, which is safe for the
//     `function`/`constructor` keywords searched here since they precede any such
//     token.

package sonar

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// IssueLocation is the Go form of `IssueLocation`: a secondary location.
type IssueLocation struct {
	Range   core.TextRange // trimmed source range, UTF-8 byte offsets
	Message string         // "" stands for TS undefined
}

// ToSecondaryLocation is the Go form of `toSecondaryLocation(startLoc)` and
// `toSecondaryLocation(startLoc, message)`: the trimmed range of startLoc.
func ToSecondaryLocation(file *ast.SourceFile, startLoc *ast.Node, message string) IssueLocation {
	return IssueLocation{Range: utils.TrimNodeTextRange(file, startLoc), Message: message}
}

// ToSecondaryLocationSpan is the Go form of `toSecondaryLocation(startLoc, endLoc)`
// and `toSecondaryLocation(startLoc, endLoc, message)`: from the start of startLoc
// to the end of endLoc.
func ToSecondaryLocationSpan(file *ast.SourceFile, startLoc *ast.Node, endLoc *ast.Node, message string) IssueLocation {
	start := utils.TrimNodeTextRange(file, startLoc)
	end := start
	if endLoc != nil {
		end = utils.TrimNodeTextRange(file, endLoc)
	}
	return IssueLocation{Range: core.NewTextRange(start.Pos(), end.End()), Message: message}
}

// ToSecondaryLocationRange is the Go form of `toSecondaryLocation({ loc }, message)`
// for a token or a computed range.
func ToSecondaryLocationRange(r core.TextRange, message string) IssueLocation {
	return IssueLocation{Range: r, Message: message}
}

// ReportDescriptor is the Go form of ESLint's `Rule.ReportDescriptor`.
type ReportDescriptor struct {
	// Node is reported with its trimmed range unless Loc is set.
	Node *ast.Node
	// Loc, when non-nil, takes precedence over Node (as in ESLint).
	Loc *core.TextRange
	// Message is the final message (Id = ESLint messageId or a rule-local id,
	// Description = expanded text).
	Message rule.RuleMessage
	// Fixes (ESLint `fix`) or Suggestions (ESLint `suggest`); at most one is used,
	// Fixes first.
	Fixes       func() []rule.RuleFix
	Suggestions func() []rule.RuleSuggestion
}

// Report is the Go form of `report(context, reportDescriptor, secondaryLocations)`.
func Report(ctx rule.RuleContext, reportDescriptor ReportDescriptor, secondaryLocations []IssueLocation) {
	var r core.TextRange
	if reportDescriptor.Loc != nil {
		r = *reportDescriptor.Loc
	} else {
		r = utils.TrimNodeTextRange(ctx.SourceFile, reportDescriptor.Node)
	}
	var labeledRanges []rule.RuleLabeledRange
	for _, location := range secondaryLocations {
		labeledRanges = append(labeledRanges, rule.RuleLabeledRange{Label: location.Message, Range: location.Range})
	}
	diagnostic := rule.RuleDiagnostic{
		Range:         r,
		Message:       reportDescriptor.Message,
		LabeledRanges: labeledRanges,
	}
	switch {
	case reportDescriptor.Fixes != nil:
		ctx.ReportDiagnosticWithFixes(diagnostic, reportDescriptor.Fixes)
	case reportDescriptor.Suggestions != nil:
		ctx.ReportDiagnosticWithSuggestions(diagnostic, reportDescriptor.Suggestions)
	default:
		ctx.ReportDiagnostic(diagnostic)
	}
}

// MessageData is one `data` entry of an ESLint report descriptor. A slice keeps
// the insertion order of `Object.entries(data)`.
type MessageData struct {
	Key   string
	Value string
}

// ExpandMessage is the Go form of `expandMessage(message, data)`: replaces every
// `{{key}}`, in data order.
func ExpandMessage(message string, data ...MessageData) string {
	expandedMessage := message
	for _, entry := range data {
		expandedMessage = strings.ReplaceAll(expandedMessage, "{{"+entry.Key+"}}", entry.Value)
	}
	return expandedMessage
}

// GetLineAndColumn converts a byte offset into ESLint's location convention:
// 1-based line, 0-based column in UTF-16 code units.
func GetLineAndColumn(file *ast.SourceFile, pos int) (line int, column int) {
	l, c := scanner.GetECMALineAndUTF16CharacterOfPosition(file, pos)
	return l + 1, int(c)
}

// GetMainFunctionTokenLocation is the Go form of
// `getMainFunctionTokenLocation(fn, parent, context)`:
//   - function name for a function declaration, method or accessor
//   - "function" keyword for a function expression (or the property key when the
//     function is the value of an object property)
//   - "=>" for an arrow function
//
// parent is the ESTree parent of fn (sonar.GetParent); it only matters for
// function expressions.
func GetMainFunctionTokenLocation(file *ast.SourceFile, fn *ast.Node, parent *ast.Node) core.TextRange {
	switch fn.Kind {
	case ast.KindFunctionDeclaration:
		if name := fn.Name(); name != nil {
			return utils.TrimNodeTextRange(file, name)
		}
		if token, ok := getTokenByKind(file, fn, ast.KindFunctionKeyword); ok {
			return token
		}
	case ast.KindFunctionExpression:
		if parent != nil && parent.Kind == ast.KindPropertyAssignment {
			return propertyKeyRange(file, parent.Name())
		}
		if token, ok := getTokenByKind(file, fn, ast.KindFunctionKeyword); ok {
			return token
		}
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		return propertyKeyRange(file, fn.Name())
	case ast.KindConstructor:
		if token, ok := getConstructorKeyToken(file, fn); ok {
			return token
		}
	case ast.KindArrowFunction:
		arrow := fn.AsArrowFunction().EqualsGreaterThanToken
		if arrow != nil {
			return utils.TrimNodeTextRange(file, arrow)
		}
	}
	return core.UndefinedTextRange()
}

// propertyKeyRange is the location of ESTree `Property.key` / `MethodDefinition.key`:
// for a computed key the expression inside the brackets.
func propertyKeyRange(file *ast.SourceFile, name *ast.Node) core.TextRange {
	if name.Kind == ast.KindComputedPropertyName {
		return utils.TrimNodeTextRange(file, Unparen(name.AsComputedPropertyName().Expression))
	}
	return utils.TrimNodeTextRange(file, name)
}

func tokenScanStart(node *ast.Node) int {
	start := node.Pos()
	if modifiers := node.Modifiers(); modifiers != nil && len(modifiers.Nodes) > 0 {
		start = modifiers.Nodes[len(modifiers.Nodes)-1].End()
	}
	return start
}

// getTokenByKind is the Go form of `getTokenByValue(node, value, context)` for a
// keyword token.
func getTokenByKind(file *ast.SourceFile, node *ast.Node, kind ast.Kind) (core.TextRange, bool) {
	s := scanner.GetScannerForSourceFile(file, tokenScanStart(node))
	for s.Token() != ast.KindEndOfFile && s.TokenStart() < node.End() {
		if s.Token() == kind {
			return core.NewTextRange(s.TokenStart(), s.TokenEnd()), true
		}
		s.Scan()
	}
	return core.TextRange{}, false
}

func getConstructorKeyToken(file *ast.SourceFile, node *ast.Node) (core.TextRange, bool) {
	s := scanner.GetScannerForSourceFile(file, tokenScanStart(node))
	for s.Token() != ast.KindEndOfFile && s.TokenStart() < node.End() {
		if s.Token() == ast.KindConstructorKeyword || s.Token() == ast.KindStringLiteral {
			return core.NewTextRange(s.TokenStart(), s.TokenEnd()), true
		}
		s.Scan()
	}
	return core.TextRange{}, false
}
