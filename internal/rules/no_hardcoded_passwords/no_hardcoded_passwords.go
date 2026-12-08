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
// Go translation of SonarJS rules/S2068/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2068/javascript
//
// DIVERGENCES:
//   - The rule has no type-dependent behaviour; types are not used.
//   - Options: tsgolint passes the options object, ESLint passes `[ { ... } ]`.
//     The options struct accepts both forms (UnmarshalJSON below). `passwordWords`
//     defaults to the four default names only when it is absent or null, like
//     `?? DEFAULT_NAMES`; an empty array stays empty.
//   - ESTree listeners map to TS kinds: VariableDeclarator = VariableDeclaration;
//     AssignmentExpression = BinaryExpression with an assignment operator;
//     Property = PropertyAssignment (the shorthand, method, accessor and
//     BindingElement forms have a value that findValueSuspect never accepts, so
//     they cannot report); PropertyDefinition = PropertyDeclaration without the
//     `accessor` modifier (that one is an ESTree AccessorProperty); Literal =
//     StringLiteral; TemplateLiteral = NoSubstitutionTemplateLiteral (the other
//     template literals are not static and return at once).
//   - Parenthesised operands are unwrapped (ESTree has no parentheses): the
//     initializer, the variable and the operands of the conditional/logical
//     expressions are all unparenthesised, and the report range is the
//     unparenthesised initializer.
//   - `sourceCode.getText(variable)` of a binding name with a type annotation
//     (`const x: T = ...`) spans the annotation too in typescript-estree; the Go
//     text spans from the name to the end of the type, so a name inside the type
//     can match a password word, as in the TS. A computed key (`[expr]: v`) is the
//     inner expression in ESTree, so its text has no brackets.
//   - A static template literal has `cooked == null` when it contains an invalid
//     escape sequence (TokenFlagsContainsInvalidEscape).
//   - JS strings are UTF-16: lengths and indices use UTF-16 units
//     (sonar.UTF16Length, utf16 slices). `String.prototype.toLowerCase` is
//     jsToLowerCase: Go simple case mapping plus the two unconditional or
//     contextual JS special cases (U+0130 becomes two code units; final sigma).
//     The final-sigma "cased" and "case-ignorable" tests use Go unicode
//     categories, an approximation of the Unicode properties.
//   - `new RegExp(`${name}=.+`)`: the password words are regular expression
//     sources. They are compiled with regexp2 in ECMAScript mode (the engine
//     used by prefer_includes), which supports lookaround and backreferences.
//     regexp2 is a .NET-style engine with an ECMAScript option, not V8: small
//     differences are possible (Unicode-aware `\s` / `\w` / `\b`, case folding
//     is not used because the TS has no `i` flag, `.` and line terminators,
//     rune-based rather than code-unit-based matching). Match indexes are
//     converted from runes to UTF-16 units. A source that JS rejects makes
//     `new RegExp` throw while the rule is created; Go panics in Run with the
//     same intent (an invalid user option).
//   - A JSX attribute string value is entity-decoded (jsx.UnescapeStringLiteralText),
//     as ESTree's Literal.value is.
//   - Message id: reviewPassword (the TS messageId).

package no_hardcoded_passwords

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/dlclark/regexp2/v2"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/jsx"
	"github.com/typescript-eslint/tsgolint/internal/sonar/secrets"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

var defaultNames = []string{"password", "pwd", "passwd", "passphrase"}

const entropyThreshold = 3
const minPasswordLength = 5

// NON_CREDENTIAL_CHARS = /[\s/["'\]<>]/
func hasNonCredentialChars(value string) bool {
	for _, r := range value {
		if utils.IsStrWhiteSpace(r) {
			return true
		}
		switch r {
		case '/', '[', '"', '\'', ']', '<', '>':
			return true
		}
	}
	return false
}

// NoHardcodedPasswordsOptions mirrors config.ts: a single optional field,
// `passwordWords`, a list of words (regular expression sources) that identify
// potential passwords. A nil slice means "absent": use the defaults.
type NoHardcodedPasswordsOptions struct {
	PasswordWords []string `json:"passwordWords"`
}

// UnmarshalJSON accepts the options object, the ESLint form `[ {...} ]`, and null.
func (o *NoHardcodedPasswordsOptions) UnmarshalJSON(value []byte) error {
	type plain NoHardcodedPasswordsOptions
	var list []json.RawMessage
	if err := json.Unmarshal(value, &list); err == nil {
		if len(list) == 0 {
			return nil
		}
		value = list[0]
	}
	var p plain
	if err := json.Unmarshal(value, &p); err != nil {
		return err
	}
	*o = NoHardcodedPasswordsOptions(p)
	return nil
}

func buildReviewPasswordMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "reviewPassword",
		Description: "Review this potentially hard-coded password.",
	}
}

var NoHardcodedPasswordsRule = rule.Rule{
	Name: "no-hardcoded-passwords",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoHardcodedPasswordsOptions](options, "no-hardcoded-passwords")
		variableNames := opts.PasswordWords
		if variableNames == nil {
			variableNames = defaultNames
		}
		lowerCaseVariableNames := make([]string, len(variableNames))
		for i, name := range variableNames {
			lowerCaseVariableNames[i] = jsToLowerCase(name)
		}
		literalRegExp := make([]*regexp2.Regexp, len(lowerCaseVariableNames))
		for i, name := range lowerCaseVariableNames {
			compiled, err := regexp2.Compile(name+"=.+", regexp2.ECMAScript)
			if err != nil {
				panic(fmt.Sprintf("no-hardcoded-passwords: invalid password word %q: %v", name, err))
			}
			literalRegExp[i] = compiled
		}
		return rule.RuleListeners{
			ast.KindVariableDeclaration: func(node *ast.Node) {
				declaration := node.AsVariableDeclaration()
				checkAssignment(ctx, lowerCaseVariableNames, bindingNameRange(ctx, node), declaration.Initializer)
			},
			ast.KindBinaryExpression: func(node *ast.Node) {
				if !sonar.IsAssignmentExpression(node) {
					return
				}
				assignment := node.AsBinaryExpression()
				left := sonar.Unparen(assignment.Left)
				checkAssignment(ctx, lowerCaseVariableNames, nodeText(ctx, left), assignment.Right)
			},
			ast.KindPropertyAssignment: func(node *ast.Node) {
				property := node.AsPropertyAssignment()
				checkAssignment(ctx, lowerCaseVariableNames, keyText(ctx, property.Name()), property.Initializer)
			},
			ast.KindStringLiteral: func(node *ast.Node) {
				checkLiteral(ctx, literalRegExp, node)
			},
			ast.KindNoSubstitutionTemplateLiteral: func(node *ast.Node) {
				checkTemplateLiteral(ctx, literalRegExp, node)
			},
			ast.KindPropertyDeclaration: func(node *ast.Node) {
				// ESTree AccessorProperty is not a PropertyDefinition.
				if ast.HasAccessorModifier(node) {
					return
				}
				property := node.AsPropertyDeclaration()
				checkAssignment(ctx, lowerCaseVariableNames, keyText(ctx, property.Name()), property.Initializer)
			},
		}
	},
}

// nodeText is `context.sourceCode.getText(node)` for an unparenthesised node.
func nodeText(ctx rule.RuleContext, node *ast.Node) string {
	r := utils.TrimNodeTextRange(ctx.SourceFile, node)
	return ctx.SourceFile.Text()[r.Pos():r.End()]
}

// keyText is the text of an ESTree Property / PropertyDefinition key: the inner
// expression of a computed key, without brackets.
func keyText(ctx rule.RuleContext, name *ast.Node) string {
	if name == nil {
		return ""
	}
	if name.Kind == ast.KindComputedPropertyName {
		return nodeText(ctx, sonar.Unparen(name.AsComputedPropertyName().Expression))
	}
	return nodeText(ctx, name)
}

// bindingNameRange is the text of a VariableDeclarator id: typescript-estree
// extends the id to the end of its type annotation.
func bindingNameRange(ctx rule.RuleContext, declarator *ast.Node) string {
	declaration := declarator.AsVariableDeclaration()
	name := declaration.Name()
	r := utils.TrimNodeTextRange(ctx.SourceFile, name)
	end := r.End()
	if typeNode := sonar.ESTreeTypeAnnotation(declaration.Type); typeNode != nil {
		end = typeNode.End()
	}
	return ctx.SourceFile.Text()[r.Pos():end]
}

func checkAssignment(ctx rule.RuleContext, patterns []string, variable string, initializer *ast.Node) {
	if initializer == nil {
		return
	}
	initializer = sonar.Unparen(initializer)
	if !findValueSuspect(initializer) {
		return
	}
	lowerVariable := jsToLowerCase(variable)
	matched := false
	for _, pattern := range patterns {
		if strings.Contains(lowerVariable, pattern) {
			matched = true
			break
		}
	}
	if matched {
		ctx.ReportNode(initializer, buildReviewPasswordMessage())
	}
}

// staticTemplateCooked is `node.quasis[0].value.cooked` (ok=false for null).
func staticTemplateCooked(node *ast.Node) (string, bool) {
	template := node.AsNoSubstitutionTemplateLiteral()
	if template.TemplateFlags&ast.TokenFlagsContainsInvalidEscape != 0 {
		return "", false
	}
	return node.Text(), true
}

func isSuspectValue(value string) bool {
	return sonar.UTF16Length(value) >= minPasswordLength &&
		!hasNonCredentialChars(value) &&
		!secrets.IsExcludedSecretValue(value) &&
		hasHighEntropy(value)
}

func findValueSuspect(node *ast.Node) bool {
	if node == nil {
		return false
	}
	node = sonar.Unparen(node)
	if sonar.IsStaticTemplateLiteral(node) {
		value, ok := staticTemplateCooked(node)
		return ok && isSuspectValue(value)
	}
	if sonar.IsStringLiteral(node) {
		return isSuspectValue(node.Text())
	}
	if node.Kind == ast.KindConditionalExpression {
		conditional := node.AsConditionalExpression()
		return findValueSuspect(conditional.WhenTrue) || findValueSuspect(conditional.WhenFalse)
	}
	if sonar.IsLogicalExpression(node) {
		logical := node.AsBinaryExpression()
		if logical.OperatorToken.Kind == ast.KindQuestionQuestionToken || logical.OperatorToken.Kind == ast.KindBarBarToken {
			return findValueSuspect(logical.Right)
		}
	}
	return false
}

func checkLiteral(ctx rule.RuleContext, patterns []*regexp2.Regexp, literal *ast.Node) {
	if !sonar.IsStringLiteral(literal) {
		return
	}
	value := literal.Text()
	if literal.Parent != nil && literal.Parent.Kind == ast.KindJsxAttribute {
		value = jsx.UnescapeStringLiteralText(value)
	}
	checkStringValue(ctx, patterns, value, literal)
}

func checkTemplateLiteral(ctx rule.RuleContext, patterns []*regexp2.Regexp, templateLiteral *ast.Node) {
	if !sonar.IsStaticTemplateLiteral(templateLiteral) {
		return
	}
	value, ok := staticTemplateCooked(templateLiteral)
	if !ok {
		return
	}
	checkStringValue(ctx, patterns, value, templateLiteral)
}

func checkStringValue(ctx rule.RuleContext, patterns []*regexp2.Regexp, value string, node *ast.Node) {
	lowerValue := jsToLowerCase(value)
	valueUnits := utf16.Encode([]rune(value))
	for _, pattern := range patterns {
		if pattern == nil {
			continue
		}
		match, err := pattern.FindStringMatch(lowerValue)
		if err != nil || match == nil {
			continue
		}
		matchIndex := runeIndexToUTF16(lowerValue, match.RuneIndex)
		eqIndex := indexOfUnit(valueUnits, '=', matchIndex)
		if eqIndex == -1 {
			continue
		}
		passwordUnits := extractPasswordValue(valueUnits, eqIndex)
		passwordValue := string(utf16.Decode(passwordUnits))
		if len(passwordUnits) >= minPasswordLength &&
			!secrets.IsExcludedSecretValue(passwordValue) &&
			hasHighEntropy(passwordValue) {
			ctx.ReportNode(node, buildReviewPasswordMessage())
			return
		}
	}
}

// runeIndexToUTF16 converts a rune index into s to a UTF-16 index.
func runeIndexToUTF16(s string, runeIndex int) int {
	units := 0
	n := 0
	for _, r := range s {
		if n >= runeIndex {
			break
		}
		units += utf16.RuneLen(r)
		n++
	}
	return units
}

// indexOfUnit is `str.indexOf(unit, from)` on UTF-16 code units.
func indexOfUnit(units []uint16, unit uint16, from int) int {
	if from < 0 {
		from = 0
	}
	for i := from; i < len(units); i++ {
		if units[i] == unit {
			return i
		}
	}
	return -1
}

func extractPasswordValue(value []uint16, eqIndex int) []uint16 {
	passwordPart := value[eqIndex+1:]
	nextSep := findNextSeparator(passwordPart)
	if nextSep == -1 {
		return passwordPart
	}
	return passwordPart[:nextSep]
}

func findNextSeparator(str []uint16) int {
	separators := []uint16{'&', ' ', ';'}
	minIndex := -1
	for _, sep := range separators {
		idx := indexOfUnit(str, sep, 0)
		if idx != -1 && (minIndex == -1 || idx < minIndex) {
			minIndex = idx
		}
	}
	return minIndex
}

func hasHighEntropy(value string) bool {
	return secrets.ShannonEntropy(value) > entropyThreshold
}

// jsToLowerCase is JS `String.prototype.toLowerCase`.
func jsToLowerCase(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		switch {
		case r == 0x130:
			b.WriteString("i̇")
		case r == 0x3A3:
			if isFinalSigma(runes, i) {
				b.WriteRune('ς')
			} else {
				b.WriteRune('σ')
			}
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func isCased(r rune) bool {
	return unicode.IsUpper(r) || unicode.IsLower(r) || unicode.IsTitle(r)
}

func isCaseIgnorable(r rune) bool {
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk) {
		return true
	}
	switch r {
	case '\'', '.', ':', 0xB7, 0x387, 0x55F, 0x5F4, 0x2018, 0x2019, 0x2024, 0x2027, 0xFE13, 0xFE52, 0xFE55, 0xFF07, 0xFF0E, 0xFF1A:
		return true
	}
	return false
}

// isFinalSigma: preceded by a cased letter and not followed by one (skipping
// case-ignorable characters), per the Unicode Final_Sigma condition.
func isFinalSigma(runes []rune, i int) bool {
	before := false
	for j := i - 1; j >= 0; j-- {
		if isCaseIgnorable(runes[j]) {
			continue
		}
		before = isCased(runes[j])
		break
	}
	if !before {
		return false
	}
	for j := i + 1; j < len(runes); j++ {
		if isCaseIgnorable(runes[j]) {
			continue
		}
		return !isCased(runes[j])
	}
	return true
}
