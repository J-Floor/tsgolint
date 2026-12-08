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
// Go translation of SonarJS rules/S2245/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S2245/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint; the rule does not use
//     it beyond sonar.GetFullyQualifiedName (always the typed form).
//   - ESLint tokens. The TS rule asks sourceCode.getTokens for the tokens in a
//     range and keeps those of type Identifier / PrivateIdentifier. Scanning
//     with the typescript-go scanner would misread template continuations after
//     `}`, regular expression bodies and JSX, so the Go rule collects instead
//     every KindIdentifier / KindPrivateIdentifier node of the file once (in
//     source order, lazily, in a local slice) and treats a token as inside a
//     range when it starts and ends inside it, as getTokens does. Differences:
//       * contextual keywords that typescript-estree reports as Identifier tokens
//         (`type`, `of`, `get`, `async`, ...) are not collected; none of them
//         can match a security keyword, so no result changes;
//       * JSX tag names, member parts of JSX tag names and attribute names are
//         JSXIdentifier tokens in ESTree and are skipped;
//       * the token value is the raw source text (escapes such as a are not
//         cooked), like an ESLint token value.
//   - hasKeyword: `String.prototype.toLowerCase` of U+0130 gives "i" followed by
//     U+0307; strings.ToLower gives "i". The Go code maps U+0130 first, so the
//     word split is the same. The camelCase split regex (lookbehind) is a manual
//     scan over ASCII letters and digits, the only characters the regex classes
//     match.
//   - ESTree ranges are rebuilt from TS nodes:
//       * a class method, accessor or constructor is ESTree MethodDefinition
//         (a member of the `functionLike` set, range = the whole TS node, except
//         `abstract` members, which are TSAbstractMethodDefinition and not in
//         the set) plus its value FunctionExpression, which starts after the
//         key and modifiers; ancestorsChain keeps the FunctionExpression only
//         (the TS filter drops MethodDefinition), so a call in the key,
//         decorators or modifiers has no enclosing function;
//       * an object literal method / accessor is ESTree Property (not in the
//         set) plus its FunctionExpression; nestedFunctionRanges starts its
//         range at the key (directBinding);
//       * a TS FunctionDeclaration without body is TSDeclareFunction and a
//         bodiless method is a TSEmptyBodyFunctionExpression; neither is a
//         function-like for the enclosing-function search;
//       * the id of a variable declarator with a type annotation has the
//         annotation inside its ESTree range, so the naming range is extended
//         to the end of the declaration's type.
//   - ESTree parents. TS-only nodes between a function and its ESTree parent
//     (parentheses, TemplateSpan, ComputedPropertyName) are skipped. PASS_THROUGH
//     is mapped from TS kinds: BinaryExpression is every binary operator except
//     assignments (ESTree AssignmentExpression, or AssignmentPattern for a
//     default inside a destructuring pattern, neither is in the set);
//     UnaryExpression excludes `++` / `--` (UpdateExpression) and
//     PostfixUnaryExpression; ArrayExpression excludes array patterns; a call
//     of `import(...)` is ESTree ImportExpression and does not pass through;
//     ChainExpression has no node, its links are CallExpression /
//     MemberExpression and pass through.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression, and is
//     not reported.
//   - Module-level mutable state does not exist: the TS `hasCryptoImport` and the
//     three caches live in Run, per file.
//   - Message id: the TS messageId `safeGenerator`.

package pseudo_random

import (
	"slices"
	"sort"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

func buildSafeGeneratorMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "safeGenerator",
		Description: "Make sure that using this pseudorandom number generator is safe here.",
	}
}

var cryptoModules = map[string]struct{}{
	"crypto":          {},
	"node:crypto":     {},
	"jsonwebtoken":    {},
	"jose":            {},
	"passport":        {},
	"express-session": {},
	"cookie-session":  {},
	"crypto-js":       {},
	"node-forge":      {},
	"tweetnacl":       {},
	"sjcl":            {},
	"jsrsasign":       {},
	"elliptic":        {},
	"bcrypt":          {},
	"bcryptjs":        {},
	"argon2":          {},
	"scrypt":          {},
	"pbkdf2":          {},
	"jws":             {},
	"jwt-simple":      {},
	"express-jwt":     {},
	"otplib":          {},
	"speakeasy":       {},
	"next-auth":       {},
}

var cryptoPrefixes = []string{"@noble/", "@aws-crypto/", "@auth/"}

var securityKeywords = map[string]struct{}{
	"aes":            {},
	"asymmetric":     {},
	"auth":           {},
	"certificate":    {},
	"chacha20":       {},
	"cipher":         {},
	"crypto":         {},
	"cryptography":   {},
	"decrypt":        {},
	"ecc":            {},
	"encrypt":        {},
	"encryption":     {},
	"hmac":           {},
	"insecurerandom": {}, // not in the ticket's list: class/function names like `InsecureRandomService`
	"iv":             {},
	"nonce":          {},
	"password":       {},
	"pbkdf2":         {},
	"poly1305":       {},
	"randombytes":    {},
	"rsa":            {},
	"salt":           {},
	"scrypt":         {},
	"secret":         {},
	"secure":         {},
	"security":       {},
	"sessionid":      {},
	"signature":      {},
	"token":          {},
	"verify":         {},
}

func isSecurityKeyword(word string) bool {
	_, ok := securityKeywords[word]
	return ok
}

// `import x from 'crypto-js/aes'` counts as 'crypto-js'; `@scope/pkg/sub` as '@scope/pkg'
func packageName(moduleName string) string {
	parts := strings.Split(moduleName, "/")
	if strings.HasPrefix(moduleName, "@") {
		return strings.Join(parts[:min(2, len(parts))], "/")
	}
	return parts[0]
}

func isCryptoModule(moduleName string) bool {
	if _, ok := cryptoModules[moduleName]; ok {
		return true
	}
	if _, ok := cryptoModules[packageName(moduleName)]; ok {
		return true
	}
	return slices.ContainsFunc(cryptoPrefixes, func(prefix string) bool {
		return strings.HasPrefix(moduleName, prefix)
	})
}

func isLowerOrDigit(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') }
func isUpper(c byte) bool        { return c >= 'A' && c <= 'Z' }
func isLower(c byte) bool        { return c >= 'a' && c <= 'z' }
func isDigit(r rune) bool        { return r >= '0' && r <= '9' }

// Splits camelCase/snake_case names into lowercase words. A word matches a keyword when the word itself,
// its letters-only parts (`aes256` -> `aes`, but `pbkdf2` still matches whole), or the word joined with the
// previous one match, so that `sessionId` matches `sessionid` and `randomBytes` matches `randombytes`.
func hasKeyword(identifier string) bool {
	// .replaceAll(/(?<=[a-z\d])(?=[A-Z])|(?<=[A-Z])(?=[A-Z][a-z])/g, ' ')
	spaced := make([]byte, 0, len(identifier)+4)
	for i := 0; i < len(identifier); i++ {
		if i > 0 {
			prev, cur := identifier[i-1], identifier[i]
			if (isLowerOrDigit(prev) && isUpper(cur)) ||
				(isUpper(prev) && isUpper(cur) && i+1 < len(identifier) && isLower(identifier[i+1])) {
				spaced = append(spaced, ' ')
			}
		}
		spaced = append(spaced, identifier[i])
	}
	// .toLowerCase(): JS maps U+0130 to "i" + U+0307, Go to "i".
	lowered := strings.ToLower(strings.ReplaceAll(string(spaced), "İ", "i̇"))
	// .split(/[^a-z\d]+/).filter(Boolean)
	words := strings.FieldsFunc(lowered, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || isDigit(r))
	})
	for i, word := range words {
		if isSecurityKeyword(word) {
			return true
		}
		// word.split(/\d+/).some(...)
		if slices.ContainsFunc(strings.FieldsFunc(word, isDigit), isSecurityKeyword) {
			return true
		}
		if i > 0 && isSecurityKeyword(words[i-1]+word) {
			return true
		}
	}
	return false
}

func isTSWrapper(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindAsExpression, ast.KindSatisfiesExpression, ast.KindNonNullExpression, ast.KindTypeAssertionExpression:
		return true
	}
	return false
}

func isMethodLike(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return true
	}
	return false
}

func isClass(node *ast.Node) bool {
	return node.Kind == ast.KindClassDeclaration || node.Kind == ast.KindClassExpression
}

// ESTree FunctionDeclaration, FunctionExpression or ArrowFunctionExpression. A method's
// value is a FunctionExpression; bodiless declarations are TSDeclareFunction /
// TSEmptyBodyFunctionExpression.
func isESTreeFunction(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	case ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		return node.Body() != nil
	}
	return false
}

// A destructuring default (`[a = f] = x`, `({ a: b = f } = x)`) is an ESTree AssignmentPattern.
func isPatternDefault(node *ast.Node) bool {
	if node.AsBinaryExpression().OperatorToken.Kind != ast.KindEqualsToken {
		return false
	}
	parent := node.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindArrayLiteralExpression:
		return sonar.IsDestructuringPattern(parent)
	case ast.KindPropertyAssignment:
		return parent.Initializer() == node && sonar.IsDestructuringPattern(parent.Parent)
	}
	return false
}

// ESTree AssignmentExpression
func isAssignmentExpression(node *ast.Node) bool {
	return sonar.IsAssignmentExpression(node) && !isPatternDefault(node)
}

// the ESTree key of a member: the expression inside a computed name
func keyNode(name *ast.Node) *ast.Node {
	if name != nil && name.Kind == ast.KindComputedPropertyName {
		return sonar.Unparen(name.Expression())
	}
	return name
}

// the ESTree parent, also skipping the TS-only nodes TemplateSpan and ComputedPropertyName
func esParent(node *ast.Node) *ast.Node {
	parent := node.Parent
	for parent != nil && (parent.Kind == ast.KindParenthesizedExpression ||
		parent.Kind == ast.KindTemplateSpan || parent.Kind == ast.KindComputedPropertyName) {
		parent = parent.Parent
	}
	return parent
}

// PASS_THROUGH: wrappers and expression nodes that may sit between a function and the
// variable/property receiving its result, e.g. `const token = Array.from({ length: 16 }, () => Math.random())`
// or `(() => ...) as T`
func isPassThrough(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindCallExpression:
		return node.Expression().Kind != ast.KindImportKeyword
	case ast.KindNewExpression, ast.KindPropertyAccessExpression, ast.KindElementAccessExpression,
		ast.KindSpreadElement, ast.KindSpreadAssignment, ast.KindAwaitExpression, ast.KindConditionalExpression,
		ast.KindTemplateExpression, ast.KindTypeOfExpression, ast.KindVoidExpression, ast.KindDeleteExpression:
		return true
	case ast.KindArrayLiteralExpression:
		return sonar.IsArrayExpression(node)
	case ast.KindBinaryExpression:
		return !isAssignmentExpression(node) && !isPatternDefault(node)
	case ast.KindPrefixUnaryExpression:
		op := node.AsPrefixUnaryExpression().Operator
		return op != ast.KindPlusPlusToken && op != ast.KindMinusMinusToken
	}
	return isTSWrapper(node)
}

// the name a function is directly bound to (`const f = () => {}`, `{ f: () => {} }`), as opposed to the
// name receiving the result of a call that takes the function as an argument
func directBinding(fn *ast.Node) *ast.Node {
	child := fn
	parent := sonar.ESTreeParent(fn)
	for parent != nil && isTSWrapper(parent) {
		child = parent
		parent = sonar.ESTreeParent(parent)
	}
	if parent == nil {
		return nil
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration:
		if sonar.Init(parent) == child {
			return parent.Name()
		}
	case ast.KindBinaryExpression:
		if isAssignmentExpression(parent) && sonar.Unparen(parent.AsBinaryExpression().Right) == child {
			return sonar.Unparen(parent.AsBinaryExpression().Left)
		}
	case ast.KindPropertyAssignment:
		if sonar.Unparen(parent.Initializer()) == child {
			return keyNode(parent.Name())
		}
	case ast.KindPropertyDeclaration:
		if !ast.HasSyntacticModifier(parent, ast.ModifierFlagsAccessor) && sonar.Unparen(parent.Initializer()) == child {
			return keyNode(parent.Name())
		}
	}
	return nil
}

// the name receiving the function or its result: `const generateToken = () => ...`,
// `{ makeSecret() {} }`, `const token = Array.from(..., () => Math.random())`, `(() => ...) as T`
func namingTarget(fn *ast.Node) *ast.Node {
	if isMethodLike(fn) {
		// the FunctionExpression value of a MethodDefinition / Property: its parent holds the key
		return keyNode(fn.Name())
	}
	parent := esParent(fn)
	for parent != nil && isPassThrough(parent) {
		parent = esParent(parent)
	}
	if parent == nil {
		return nil
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration:
		return parent.Name()
	case ast.KindBinaryExpression:
		if isAssignmentExpression(parent) {
			return sonar.Unparen(parent.AsBinaryExpression().Left)
		}
	case ast.KindPropertyAssignment:
		return keyNode(parent.Name())
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		if !ast.HasSyntacticModifier(parent, ast.ModifierFlagsAbstract) {
			return keyNode(parent.Name())
		}
	case ast.KindPropertyDeclaration:
		if !ast.HasSyntacticModifier(parent, ast.ModifierFlagsAccessor) {
			return keyNode(parent.Name())
		}
	}
	return nil
}

type span struct{ start, end int }

type token struct {
	start, end int
	value      string
}

func cached[K comparable](cache map[K]bool, key K, scan func() bool) bool {
	if result, ok := cache[key]; ok {
		return result
	}
	result := scan()
	cache[key] = result
	return result
}

// isJsxName reports ESTree JSXIdentifier tokens: tag names, their member parts and attribute names.
func isJsxName(node *ast.Node) bool {
	parent := node.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindJsxAttribute:
		return parent.Name() == node
	case ast.KindJsxNamespacedName:
		return true
	}
	top := node
	for top.Parent != nil && top.Parent.Kind == ast.KindPropertyAccessExpression {
		top = top.Parent
	}
	return ast.IsJsxTagName(top)
}

var PseudoRandomRule = rule.Rule{
	Name: "pseudo-random",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		sourceFile := ctx.SourceFile
		text := sourceFile.Text()

		var hasCryptoImport *bool

		importsCrypto := func() bool {
			if hasCryptoImport == nil {
				result := slices.ContainsFunc(sonar.GetCurrentFileModuleReferences(ctx), isCryptoModule)
				hasCryptoImport = &result
			}
			return *hasCryptoImport
		}

		startOf := func(node *ast.Node) int {
			return scanner.SkipTrivia(text, node.Pos())
		}

		// the Identifier / PrivateIdentifier tokens of the file, in source order
		var tokens []token
		tokensBuilt := false
		identifierTokens := func() []token {
			if tokensBuilt {
				return tokens
			}
			tokensBuilt = true
			var visit func(node *ast.Node) bool
			visit = func(node *ast.Node) bool {
				if node.Kind == ast.KindIdentifier || node.Kind == ast.KindPrivateIdentifier {
					if !isJsxName(node) {
						start := startOf(node)
						tokens = append(tokens, token{start, node.End(), text[start:node.End()]})
					}
					return false
				}
				node.ForEachChild(visit)
				return false
			}
			sourceFile.AsNode().ForEachChild(visit)
			sort.SliceStable(tokens, func(i, j int) bool { return tokens[i].start < tokens[j].start })
			return tokens
		}

		// first token starting at or after start
		firstTokenFrom := func(start int) int {
			all := identifierTokens()
			return sort.Search(len(all), func(i int) bool { return all[i].start >= start })
		}

		// ESTree range of the function-like node (a method's FunctionExpression starts after its key and modifiers)
		functionRange := func(fn *ast.Node) span {
			start := startOf(fn)
			if isMethodLike(fn) {
				if modifiers := fn.Modifiers(); modifiers != nil && len(modifiers.Nodes) > 0 {
					start = max(start, modifiers.Nodes[len(modifiers.Nodes)-1].End())
				}
				if name := fn.Name(); name != nil {
					start = max(start, name.End())
				}
			}
			return span{start, fn.End()}
		}

		// the range of a node holding a name; the ESTree id of a declarator includes its type annotation
		nameRange := func(target *ast.Node) span {
			end := target.End()
			if parent := target.Parent; parent != nil && parent.Kind == ast.KindVariableDeclaration &&
				parent.Name() == target && sonar.ESTreeTypeAnnotation(parent.Type()) != nil {
				end = parent.Type().End()
			}
			return span{startOf(target), end}
		}

		// range of an outermost function, including the name they are bound to
		functionLikeSpan := func(child *ast.Node) (span, bool) {
			var functionSpan span
			var binding *ast.Node
			switch child.Kind {
			case ast.KindFunctionDeclaration:
				if child.Body() == nil {
					return span{}, false
				}
				functionSpan = functionRange(child)
				binding = directBinding(child)
			case ast.KindFunctionExpression, ast.KindArrowFunction:
				functionSpan = functionRange(child)
				binding = directBinding(child)
			case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
				parent := child.Parent
				switch {
				case parent == nil:
					return span{}, false
				case isClass(parent):
					// ESTree MethodDefinition is in functionLike; TSAbstractMethodDefinition is not
					if ast.HasSyntacticModifier(child, ast.ModifierFlagsAbstract) {
						return span{}, false
					}
					return span{startOf(child), child.End()}, true
				case parent.Kind == ast.KindObjectLiteralExpression:
					if child.Body() == nil {
						return span{}, false
					}
					functionSpan = functionRange(child)
					binding = keyNode(child.Name())
				default:
					return span{}, false
				}
			default:
				return span{}, false
			}
			bindingStart := functionSpan.start
			if binding != nil {
				bindingStart = startOf(binding)
			}
			return span{min(bindingStart, functionSpan.start), functionSpan.end}, true
		}

		// ranges of the outermost functions inside the scope, including the name they are bound to, sorted by position
		nestedFunctionRanges := func(scope *ast.Node) []span {
			var ranges []span
			var visit func(node *ast.Node)
			visit = func(node *ast.Node) {
				node.ForEachChild(func(child *ast.Node) bool {
					if functionSpan, ok := functionLikeSpan(child); ok {
						ranges = append(ranges, functionSpan)
					} else {
						visit(child)
					}
					return false
				})
			}
			visit(scope)
			sort.SliceStable(ranges, func(i, j int) bool { return ranges[i].start < ranges[j].start })
			return ranges
		}

		// identifiers in the range, nested functions included (used for headers and naming targets)
		scanRange := func(r span) bool {
			all := identifierTokens()
			for i := firstTokenFrom(r.start); i < len(all) && all[i].start < r.end; i++ {
				if all[i].end <= r.end && hasKeyword(all[i].value) {
					return true
				}
			}
			return false
		}

		// identifiers of the scope itself; nested functions are other scopes and are skipped
		scanLocal := func(scope *ast.Node) bool {
			var scopeRange span
			if scope.Kind == ast.KindSourceFile {
				scopeRange = span{0, len(text)}
			} else {
				scopeRange = functionRange(scope)
			}
			skipped := nestedFunctionRanges(scope)
			next := 0
			all := identifierTokens()
			for i := firstTokenFrom(scopeRange.start); i < len(all) && all[i].start < scopeRange.end; i++ {
				if all[i].end > scopeRange.end {
					continue
				}
				start := all[i].start
				for next < len(skipped) && skipped[next].end <= start {
					next++
				}
				inNestedFunction := next < len(skipped) && skipped[next].start <= start
				if !inNestedFunction && hasKeyword(all[i].value) {
					return true
				}
			}
			return false
		}

		// one scan per scope: Math.random() is often called many times in the same scope
		localCache := map[*ast.Node]bool{}
		headerCache := map[*ast.Node]bool{}
		namingCache := map[*ast.Node]bool{}

		targetHasKeyword := func(target *ast.Node) bool {
			return cached(namingCache, target, func() bool { return scanRange(nameRange(target)) })
		}

		nameHasKeyword := func(fn *ast.Node) bool {
			target := namingTarget(fn)
			return target != nil && targetHasKeyword(target)
		}

		// name and parameters only, so that an anonymous module wrapper (IIFE/AMD) does not drag the whole file in
		headerHasKeyword := func(fn *ast.Node) bool {
			return cached(headerCache, fn, func() bool {
				return scanRange(span{functionRange(fn).start, startOf(fn.Body())})
			})
		}

		// names of enclosing classes, e.g. `InsecureRandomService` around its methods
		classNameHasKeyword := func(node *ast.Node) bool {
			return slices.ContainsFunc(sonar.AncestorsChain(node), func(cls *ast.Node) bool {
				if !isClass(cls) {
					return false
				}
				target := cls.Name()
				if target == nil {
					target = namingTarget(cls)
				}
				return target != nil && targetHasKeyword(target)
			})
		}

		isSecurityContext := func(node *ast.Node) bool {
			if importsCrypto() {
				return true
			}
			// innermost function first; callbacks inside `generatePassword` are still reported via its header.
			// A method is its FunctionExpression: a call in its key, decorators or modifiers is outside it.
			var functions []*ast.Node
			child := node
			for _, ancestor := range sonar.AncestorsChain(node) {
				if isESTreeFunction(ancestor) &&
					(!isMethodLike(ancestor) || (child != ancestor.Name() && !ast.IsModifierLike(child))) {
					functions = append(functions, ancestor)
				}
				child = ancestor
			}
			var inScope bool
			if len(functions) == 0 {
				program := sourceFile.AsNode()
				inScope = cached(localCache, program, func() bool { return scanLocal(program) })
			} else {
				inner := functions[0]
				inScope = cached(localCache, inner, func() bool { return scanLocal(inner) }) ||
					nameHasKeyword(inner) ||
					slices.ContainsFunc(functions[1:], func(fn *ast.Node) bool {
						return headerHasKeyword(fn) || nameHasKeyword(fn)
					})
			}
			return inScope || classNameHasKeyword(node)
		}

		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					return
				}
				fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
				if ok && fqn == "Math.random" && isSecurityContext(node) {
					ctx.ReportNode(node, buildSafeGeneratorMessage())
				}
			},
		}
	},
}
