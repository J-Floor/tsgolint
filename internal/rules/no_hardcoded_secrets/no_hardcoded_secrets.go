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
// Go translation of SonarJS rules/S6418/rule.ts (master @ 7d097df4); the options
// are rules/S6418/config.ts and meta.ts.
// https://sonarsource.github.io/rspec/#/rspec/S6418/javascript
//
// DIVERGENCES:
//   - Message id: the TS reports with `message:` (no messageId); the Go message id
//     is "message".
//   - Options: the TS reads `context.options[0]`; the Go struct
//     NoHardcodedSecretsOptions has the schema keys as JSON tags (secretWords,
//     randomnessSensibility) and defaults as in the TS (`api[_.-]?key,auth,credential,
//     secret,token` and 5). It decodes the object form and also the one-element
//     array form `[{...}]` that cb.options.json uses.
//   - ESTree listeners: AssignmentExpression is a KindBinaryExpression with an
//     assignment operator that is not an ESTree AssignmentPattern (an element
//     `a = 1` of a destructuring array or a destructuring property value is
//     AssignmentPattern in ESTree). AssignmentPattern is a Parameter,
//     BindingElement or ShorthandPropertyAssignment (`{a = 1} = o`) with a default,
//     or such a destructuring `=` element. Property is a PropertyAssignment (a
//     shorthand property and methods cannot yield a string value and are skipped).
//     PropertyDefinition is a PropertyDeclaration, except an abstract or `accessor`
//     one (ESTree TSAbstractPropertyDefinition / AccessorProperty). A computed key
//     `[secret]: 'x'` is checked through its expression, as the TS ignores
//     `computed`. Parentheses are removed from every operand. A member expression
//     that is a ChainExpression in ESTree yields no key.
//   - The TS `if (keySuspect && valueSuspect)` treats an empty key as falsy (only a
//     `''` string key can be empty); the Go code compares the key with "" likewise.
//     An empty secretWords option is the word `` (regexp `()`), which matches every
//     name, as in the TS.
//   - REGEXES (RE2 versus JS):
//     * POSTVALIDATION_PATTERN uses a negative lookahead, which RE2 lacks. It is
//       replaced by valuePassesPostValidation, a hand-written matcher with the same
//       language: the value must contain a substring that starts with a char of
//       [a-zA-Z0-9_.+/~$-], then 14 to 1022 items, then a char of
//       [a-zA-Z0-9_.+/=~$-], where an item is a char of the latter class or a group
//       of four backslashes that is not followed by n, t, r or a double quote. A run
//       of backslashes is only usable if its length is a multiple of 4 and the next
//       char is not one of those four. The test file checks it against results
//       recorded from Node (testdata/regex.json (generator: testdata/gen.js, run with node from the rule dir)).
//     * `new RegExp("(" + word + ")", "i")` for each secret word becomes
//       regexp2.Compile("(" + word + ")", regexp2.ECMAScript|regexp2.IgnoreCase)
//       (github.com/dlclark/regexp2/v2, as prefer_includes and no_hardcoded_passwords
//       do), which supports lookaround and backreferences. regexp2 is a .NET-style
//       engine with an ECMAScript option, not V8: small differences are possible
//       (Unicode-aware `\s` / `\w` / `\b`, case folding of non-ASCII chars, matching by
//       code point rather than UTF-16 unit, so `.` matches an astral char once).
//       Three known differences are repaired (all pinned by testdata/regex.json):
//       U+017F and U+212A fold to s and k in regexp2 but not in JS /i (the input is
//       cleaned of them unless the word contains them); `.` also matches U+2028 and
//       U+2029 in regexp2 (rewritten to [^\n\r\u2028\u2029]); and inline flags such
//       as `(?i)` are accepted by regexp2 but are a JS SyntaxError (rejected).
//       Only a boolean `test` is used, so no match indexes are needed. A word JS
//       rejects makes the TS log with console.error and use the default words; the
//       Go code writes the same message to stderr and does the same.
//   - `shannonEntropy` is secrets.ShannonEntropy and `isExcludedSecretValue` is
//     secrets.IsExcludedSecretValue (see sonar/secrets).
//   - `isIdentifier`, `isStringLiteral`, `isLogicalExpression` are the sonar helpers.
//     An ESTree string Literal is KindStringLiteral (a NoSubstitutionTemplateLiteral
//     is a TemplateLiteral and never matches).
//   - Module-level `randomnessSensibility` / `secretWordRegexps` are locals of Run.

package no_hardcoded_secrets

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/dlclark/regexp2/v2"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/secrets"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const defaultSecretWords = "api[_.-]?key,auth,credential,secret,token"
const defaultRandomnessSensibility = 5.0

// NoHardcodedSecretsOptions is the schema of meta.ts / config.ts: both keys are
// optional.
type NoHardcodedSecretsOptions struct {
	// Comma separated list of words identifying potential secrets.
	SecretWords *string `json:"secretWords"`
	// Minimum shannon entropy threshold of the secret.
	RandomnessSensibility *float64 `json:"randomnessSensibility"`
}

// UnmarshalJSON accepts the ESLint option array `[{...}]` as well as the object.
func (o *NoHardcodedSecretsOptions) UnmarshalJSON(data []byte) error {
	type plain NoHardcodedSecretsOptions
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "[") {
		var arr []plain
		if err := json.Unmarshal(data, &arr); err != nil {
			return err
		}
		if len(arr) > 0 {
			*o = NoHardcodedSecretsOptions(arr[0])
		}
		return nil
	}
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*o = NoHardcodedSecretsOptions(p)
	return nil
}

func buildMessage(name string) rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "message",
		Description: fmt.Sprintf("\"%s\" detected here, make sure this is not a hard-coded secret.", name),
	}
}

// isPostValidationFirstChar is [a-zA-Z0-9_.+/~$-].
func isPostValidationFirstChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
		c == '_' || c == '.' || c == '+' || c == '/' || c == '~' || c == '$' || c == '-'
}

// valuePassesPostValidation is POSTVALIDATION_PATTERN.test(value), where
//
//	POSTVALIDATION_PATTERN =
//	  /[a-zA-Z0-9_.+/~$-]([a-zA-Z0-9_.+/=~$-]|\\\\\\\\(?![ntr"])){14,1022}[a-zA-Z0-9_.+/=~$-]/
//
// RE2 has no lookahead, so the match is searched by hand (see DIVERGENCES). The
// value is cut into segments of atoms: a char of the body class, or a token of four
// backslashes. Anything else (a non-ASCII char, a double quote, a backslash run whose
// length is not a multiple of 4 or that is followed by n, t, r or a double quote)
// ends the segment. A match is an atom of the first class, then 14 to 1022 atoms,
// then a char atom of the body class, all in one segment.
func valuePassesPostValidation(value string) bool {
	const minItems, maxItems = 14, 1022
	// kinds of the atoms of the current segment: 'A' first-class char, 'B' body-only
	// char ('='), 'T' token of four backslashes.
	var atoms []byte
	// prefA[k] is the number of 'A' atoms among atoms[:k].
	prefA := []int{0}
	reset := func() {
		atoms = atoms[:0]
		prefA = prefA[:1]
	}
	// push adds an atom and reports whether a match now ends on it.
	push := func(kind byte) bool {
		atoms = append(atoms, kind)
		n := prefA[len(prefA)-1]
		if kind == 'A' {
			n++
		}
		prefA = append(prefA, n)
		if kind == 'T' {
			return false
		}
		// The match starts at atom i and ends at atom k with 15 <= k-i <= 1023.
		k := len(atoms) - 1
		hi := k - (minItems + 1)
		if hi < 0 {
			return false
		}
		lo := max(k-(maxItems+1), 0)
		return prefA[hi+1]-prefA[lo] > 0
	}
	for i := 0; i < len(value); {
		c := value[i]
		switch {
		case c == '\\':
			j := i
			for j < len(value) && value[j] == '\\' {
				j++
			}
			run := j - i
			if run%4 == 0 && j < len(value) && !strings.ContainsRune("ntr\"", rune(value[j])) {
				for range run / 4 {
					push('T')
				}
			} else {
				reset()
			}
			i = j
		case isPostValidationFirstChar(c):
			if push('A') {
				return true
			}
			i++
		case c == '=':
			if push('B') {
				return true
			}
			i++
		default:
			reset()
			i++
		}
	}
	return false
}

// secretWordRegexp is one compiled secret word. cleanInput is set when the word
// has neither U+017F nor U+212A, so that the input can be cleaned of them.
type secretWordRegexp struct {
	re         *regexp2.Regexp
	cleanInput bool
}

// jsIgnoreCaseFoldOnly: JS /i without the u flag does not fold U+017F (long s) to s
// nor U+212A (Kelvin) to k, regexp2 does; the chars become U+FFFD before matching.
var jsIgnoreCaseFoldOnly = strings.NewReplacer("\u017f", "\ufffd", "\u212a", "\ufffd")

// translateJSWord rewrites an unescaped `.` outside a character class to
// [^\n\r\u2028\u2029] (regexp2's ECMAScript `.` excludes only \n) and reports whether
// the word has a `(?` group that is not `(?:`, `(?=`, `(?!` or `(?<` (inline flags
// such as `(?i)` are valid in regexp2 but a SyntaxError in JS).
func translateJSWord(word string) (string, bool) {
	var b strings.Builder
	inClass := false
	for i := 0; i < len(word); i++ {
		c := word[i]
		switch {
		case c == '\\' && i+1 < len(word):
			b.WriteByte(c)
			i++
			b.WriteByte(word[i])
			continue
		case inClass:
			if c == ']' {
				inClass = false
			}
		case c == '[':
			inClass = true
		case c == '.':
			b.WriteString(`[^\n\r\u2028\u2029]`)
			continue
		case c == '(' && strings.HasPrefix(word[i:], "(?"):
			rest := word[i+2:]
			if !strings.HasPrefix(rest, ":") && !strings.HasPrefix(rest, "=") && !strings.HasPrefix(rest, "!") && !strings.HasPrefix(rest, "<") {
				return "", false
			}
		}
		b.WriteByte(c)
	}
	return b.String(), true
}

// compileSecretWordRegexps is the `try` part of buildSecretWordRegexps: the error is
// what `new RegExp` would throw.
func compileSecretWordRegexps(secretWords string) ([]secretWordRegexp, error) {
	words := strings.Split(secretWords, ",")
	result := make([]secretWordRegexp, 0, len(words))
	for _, word := range words {
		translated, ok := translateJSWord(word)
		if !ok {
			return nil, fmt.Errorf("SyntaxError: Invalid group in /(%s)/i", word)
		}
		re, err := regexp2.Compile("("+translated+")", regexp2.ECMAScript|regexp2.IgnoreCase)
		if err != nil {
			return nil, err
		}
		result = append(result, secretWordRegexp{re: re, cleanInput: !strings.ContainsAny(word, "\u017f\u212a")})
	}
	return result, nil
}

func buildSecretWordRegexps(secretWords string) []secretWordRegexp {
	result, err := compileSecretWordRegexps(secretWords)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid characters provided to rule S6418 'no-hardcoded-secrets' parameter \"secretWords\": \"%s\" falling back to default: \"%s\". Error: %v\n", secretWords, defaultSecretWords, err)
		result, _ = compileSecretWordRegexps(defaultSecretWords)
	}
	return result
}

// isSecretWord is `secretWordRegexps.some(pattern => pattern.test(value))`.
func isSecretWord(secretWordRegexps []secretWordRegexp, value string) bool {
	cleaned := jsIgnoreCaseFoldOnly.Replace(value)
	for _, pattern := range secretWordRegexps {
		input := value
		if pattern.cleanInput {
			input = cleaned
		}
		if ok, err := pattern.re.MatchString(input); err == nil && ok {
			return true
		}
	}
	return false
}

var NoHardcodedSecretsRule = rule.Rule{
	Name: "no-hardcoded-secrets",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoHardcodedSecretsOptions](options, "no-hardcoded-secrets")
		secretWords := defaultSecretWords
		if opts.SecretWords != nil {
			secretWords = *opts.SecretWords
		}
		secretWordRegexps := buildSecretWordRegexps(secretWords)
		randomnessSensibility := defaultRandomnessSensibility
		if opts.RandomnessSensibility != nil {
			randomnessSensibility = *opts.RandomnessSensibility
		}

		entropyShouldRaise := func(value string) bool {
			return secrets.ShannonEntropy(value) > randomnessSensibility
		}

		var findKeySuspect func(node *ast.Node) string
		findKeySuspect = func(node *ast.Node) string {
			if node == nil || sonar.HasChainExpressionParent(node) {
				return ""
			}
			if sonar.IsIdentifier(node) && isSecretWord(secretWordRegexps, node.Text()) {
				return node.Text()
			} else if sonar.IsStringLiteral(node) && isSecretWord(secretWordRegexps, node.Text()) {
				return node.Text()
			} else if sonar.IsMemberExpression(node) {
				return findKeySuspect(sonar.MemberProperty(node))
			}
			return ""
		}

		var findValueSuspect func(node *ast.Node) *ast.Node
		findValueSuspect = func(node *ast.Node) *ast.Node {
			node = sonar.Unparen(node)
			if node == nil {
				return nil
			}
			if sonar.IsStringLiteral(node) &&
				valuePassesPostValidation(node.Text()) &&
				!secrets.IsExcludedSecretValue(node.Text()) &&
				entropyShouldRaise(node.Text()) {
				return node
			}
			// Check ternary expressions (ConditionalExpression)
			if node.Kind == ast.KindConditionalExpression {
				cond := node.AsConditionalExpression()
				if suspect := findValueSuspect(cond.WhenTrue); suspect != nil {
					return suspect
				}
				return findValueSuspect(cond.WhenFalse)
			}
			return nil
		}

		// propertyKey is ESTree Property.key / PropertyDefinition.key.
		propertyKey := func(name *ast.Node) *ast.Node {
			if name != nil && name.Kind == ast.KindComputedPropertyName {
				return sonar.Unparen(name.Expression())
			}
			return name
		}

		handleAssignmentExpression := func(node *ast.Node) {
			expr := node.AsBinaryExpression()
			keySuspect := findKeySuspect(sonar.Unparen(expr.Left))
			right := sonar.Unparen(expr.Right)
			extractDefaultOperatorIfNeeded := func() *ast.Node {
				if sonar.IsLogicalExpression(right) {
					op := right.AsBinaryExpression().OperatorToken.Kind
					if op == ast.KindQuestionQuestionToken || op == ast.KindBarBarToken {
						return right.AsBinaryExpression().Right
					}
				}
				return right
			}
			valueSuspect := findValueSuspect(extractDefaultOperatorIfNeeded())
			if keySuspect != "" && valueSuspect != nil {
				ctx.ReportNode(right, buildMessage(keySuspect))
			}
		}
		handleAssignmentPattern := func(left, right *ast.Node) {
			keySuspect := findKeySuspect(sonar.Unparen(left))
			valueSuspect := findValueSuspect(right)
			if keySuspect != "" && valueSuspect != nil {
				ctx.ReportNode(sonar.Unparen(right), buildMessage(keySuspect))
			}
		}
		handlePropertyAndPropertyDefinition := func(name, value *ast.Node) {
			keySuspect := findKeySuspect(propertyKey(name))
			valueSuspect := findValueSuspect(value)
			if keySuspect != "" && valueSuspect != nil {
				ctx.ReportNode(sonar.Unparen(value), buildMessage(keySuspect))
			}
		}
		handleVariableDeclarator := func(node *ast.Node) {
			decl := node.AsVariableDeclaration()
			keySuspect := findKeySuspect(decl.Name())
			valueSuspect := findValueSuspect(decl.Initializer)
			if keySuspect != "" && valueSuspect != nil {
				ctx.ReportNode(sonar.Unparen(decl.Initializer), buildMessage(keySuspect))
			}
		}

		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				if !sonar.IsAssignmentExpression(node) {
					return
				}
				expr := node.AsBinaryExpression()
				if isAssignmentPatternElement(node) {
					handleAssignmentPattern(expr.Left, expr.Right)
				} else {
					handleAssignmentExpression(node)
				}
			},
			ast.KindParameter: func(node *ast.Node) {
				if init := node.AsParameterDeclaration().Initializer; init != nil {
					handleAssignmentPattern(node.Name(), init)
				}
			},
			ast.KindBindingElement: func(node *ast.Node) {
				if init := node.AsBindingElement().Initializer; init != nil {
					handleAssignmentPattern(node.Name(), init)
				}
			},
			ast.KindShorthandPropertyAssignment: func(node *ast.Node) {
				// `({ secret = 'x' } = o)`: ESTree Property whose value is an AssignmentPattern.
				if init := node.AsShorthandPropertyAssignment().ObjectAssignmentInitializer; init != nil {
					handleAssignmentPattern(node.Name(), init)
				}
			},
			ast.KindPropertyAssignment: func(node *ast.Node) {
				handlePropertyAndPropertyDefinition(node.Name(), node.AsPropertyAssignment().Initializer)
			},
			ast.KindPropertyDeclaration: func(node *ast.Node) {
				// ESTree: abstract is TSAbstractPropertyDefinition, `accessor` is AccessorProperty.
				if ast.HasSyntacticModifier(node, ast.ModifierFlagsAbstract) || ast.HasSyntacticModifier(node, ast.ModifierFlagsAccessor) {
					return
				}
				handlePropertyAndPropertyDefinition(node.Name(), node.AsPropertyDeclaration().Initializer)
			},
			ast.KindVariableDeclaration: handleVariableDeclarator,
		}
	},
}

// isAssignmentPatternElement reports whether an assignment BinaryExpression is, in
// ESTree, an AssignmentPattern: the default `a = 1` of an element of a destructuring
// array assignment or of a property value of a destructuring object assignment.
func isAssignmentPatternElement(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindArrayLiteralExpression:
		return sonar.IsDestructuringPattern(parent)
	case ast.KindPropertyAssignment:
		return parent.AsPropertyAssignment().Initializer == node && sonar.IsDestructuringPattern(parent.Parent)
	}
	return false
}
