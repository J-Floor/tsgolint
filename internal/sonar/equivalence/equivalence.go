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
// Go translation of SonarJS rules/helpers/equivalence.ts (master @ 7d097df4).
//
// Ported symbols: areEquivalent (AreEquivalent for one node, AreEquivalentLists for
// a node array), TokenComparator, sameTokenValue (the default comparator), and
// sourceCode.getTokens(node) as GetTokens (SonarJS S5976 also reads token values and
// ranges, so the token type is exported).
//
// SonarJS compares the ESLint token sequences of two nodes (ESLint `sourceCode.getTokens`,
// i.e. the `ast.tokens` that @typescript-eslint/typescript-estree builds from the
// TypeScript scanner) after checking that both nodes have the same ESTree `type`. This
// file rebuilds the same token sequence with the typescript-go scanner over the node's
// trimmed text, and an approximation of the ESTree `type` from the typescript-go kind.
//
// DIVERGENCES:
//   - Signature: the TS `sourceCode: SourceCode` parameter is the `*ast.SourceFile`
//     (callers pass `ctx.SourceFile`). TS overloads `Node | Node[]` become
//     AreEquivalent (one node each) and AreEquivalentLists (slices). A nil comparator
//     means the TS default parameter (sameTokenValue). Two nil nodes are equivalent,
//     one nil node is not (the TS would throw on `first.type`; callers never pass nil).
//   - Node type: ESTree `node.type` becomes an approximation of the type computed from
//     the typescript-go kind by estreeType: ParenthesizedExpression is skipped on both
//     operands (sonar.Unparen), a VariableStatement and a VariableDeclarationList are
//     the same ESTree VariableDeclaration, a NoSubstitutionTemplateLiteral and a
//     TemplateExpression are both TemplateLiteral, string / numeric / bigint / regex /
//     `true` / `false` / `null` are all ESTree Literal (matters with a custom comparator
//     that accepts different values, as S5976's), a method / accessor of an object
//     literal is a Property while the same node in a class is a MethodDefinition, an
//     array / object literal that is a destructuring target is a pattern, and the
//     outermost link of an optional chain is wrapped in a ChainExpression
//     (sonar.HasChainExpressionParent, so `a?.b` as a whole is not `a?.b` as the object
//     of `a?.b.c`). Every other kind pair is compared by kind. Known remaining
//     differences: (1) typescript-go Parameter / BindingElement / Identifier are three
//     kinds where ESTree has one Identifier or pattern type (pass ESTree-shaped nodes:
//     statements, expressions, function bodies, as the rules do); (2) the ESTree
//     BinaryExpression / LogicalExpression / AssignmentExpression / SequenceExpression
//     are all KindBinaryExpression here: with the default comparator the operator token
//     separates them anyway, a custom comparator that accepts different operator tokens
//     could make `a + b` and `a && b` equivalent where ESTree says no.
//   - Mixed arguments: TS `areEquivalent(first, second)` accepts `Node | Node[]` and
//     answers false for one node against one array. Go cannot mix them. No consumer can
//     reach that case: S1871 (`allEquivalentWithoutDefault`) and S3923 compare the
//     branches of one list, which are all nodes (`if` chain) or all arrays (`switch`);
//     use AreEquivalent for the former and AreEquivalentLists for the latter.
//   - Node range: the tokens are those inside the trimmed typescript-go range of the
//     node. It equals the ESTree range, except for nodes whose typescript-go node
//     includes more than its ESTree counterpart: every declaration keeps its `export` /
//     `export default` / `declare` modifiers (ESTree puts `export` on the wrapping
//     ExportNamedDeclaration / ExportDefaultDeclaration), and a method / accessor /
//     constructor node holds the key and modifiers that ESTree keeps outside the value
//     FunctionExpression. Only the segmentation of the tokens is checked against
//     typescript-estree (the golden test filters the typescript-estree tokens by the Go
//     node range); the Go node ranges themselves are not compared with ESTree ranges. Rules pass statements, expressions
//     and function bodies, where the ranges agree.
//   - Tokens (GetTokens) are checked token for token against typescript-estree 8.74.0
//     (the version SonarJS pins at 7d097df4, via @typescript-eslint/parser 8.74.0), see testdata/ and TestTokensMatchTypescriptEstree.
//     `value` is the raw source text of the token, as in typescript-estree, with
//     these differences from a plain scan, all reproduced:
//       * `>`, `>=`, `>>`, `>>>`, `>>=`, `>>>=`: the typescript-go scanner only
//         scans `>` (the parser re-scans it). Re-scanning is done where the AST says
//         the token is a binary operator; in a type argument list `Array<Array<T>>`
//         stays two `>` tokens, as typescript-estree has it.
//       * `/` and `/=`: a regular expression literal is one token (`/a+/gi`) where the
//         AST has a RegularExpressionLiteral.
//       * Template literals: typescript-estree has no template-string token, it has
//         `Template` tokens for the head (with its leading backtick and trailing `${`),
//         the middles (`}text${`) and the tail (`}text` + backtick), or one token for a
//         template without substitutions. The spans come from the AST.
//       * JSX: the text between tags is one `JSXText` token, even when it is only
//         whitespace; an attribute string is a `JSXText` token (its value includes the
//         quotes); tag and attribute names (also `data-foo`, and the members of
//         `A.B.C`) are `JSXIdentifier` tokens, with `.` punctuators between them;
//         `</div>` is the tokens `<` `/` `div` `>` and `/>` is `/` `>`; a namespaced
//         name `a:b` stays Identifier `:` Identifier (as typescript-estree does).
//       * A private identifier `#x` has the range of `#x` and the value `x`
//         (typescript-estree drops the `#`). The default comparator only looks at
//         values, so `this.#x` and `this.x` are equivalent, exactly as in SonarJS.
//       * An identifier written with unicode escapes keeps its raw spelling
//         (`abc` is not `abc`), as in typescript-estree.
//       * Quirk, token type only: inside a JSX element, typescript-estree gives the type
//         JSXIdentifier to every identifier that is an operand of a property access
//         (`{a.b}` inside a JSX expression: `a` and `b`); reproduced by isJsxName.
//       * `<<`: the scanner scans `<<` in `A<<T>() => void>`; it is split into `<` `<`
//         unless the AST says it is a shift operator (`<<`, `<<=` are scanned as
//         typescript-estree has them).
//       * Hyphens in JSX names: `data-foo`, and the parts of a namespaced name
//         (`a:b-c`, `g-h:i`, as one Identifier token each) are one token.
//       * `</` (JSX closing tag) is the two tokens `<` and `/`, as in typescript-estree.
//     Token `Type` follows typescript-estree: Keyword is the reserved and strict-mode
//     reserved words (contextual keywords such as `of`, `async`, `await`, `type` are
//     Identifier), `true` / `false` are Boolean and `null` is Null; a reserved word used
//     as a name (`a.default`, `{ if: 1 }`, a `this` parameter) is an Identifier. Ranges are UTF-8
//     byte offsets in the file (TS: UTF-16 offsets), and the tokens carry no `loc`.
//   - Comments are not tokens (as in ESLint); the scanner skips them.
//   - Not reproduced: tokens typescript-estree produces for JSDoc (never inside a
//     node's range) and the `Program` range quirk (a Program's tokens are every token
//     of the file; pass the statements instead).

package equivalence

import (
	"slices"
	"sort"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// Token is an ESLint `AST.Token`: its ESTree token type, its value and its range
// (UTF-8 byte offsets in the file, end exclusive).
type Token struct {
	Type  string
	Value string
	Start int
	End   int
}

// Range is the TS `token.range` as a core.TextRange.
func (t Token) Range() core.TextRange { return core.NewTextRange(t.Start, t.End) }

// TokenComparator is the TS `TokenComparator`.
type TokenComparator func(first, second Token) bool

// sameTokenValue is the TS function of the same name.
func sameTokenValue(first, second Token) bool {
	return first.Value == second.Value
}

// AreEquivalent is the TS `areEquivalent(first, second, sourceCode, tokenComparator)` for
// two nodes. A nil tokenComparator is the TS default (same token value).
func AreEquivalent(file *ast.SourceFile, first, second *ast.Node, tokenComparator TokenComparator) bool {
	if tokenComparator == nil {
		tokenComparator = sameTokenValue
	}
	first = sonar.Unparen(first)
	second = sonar.Unparen(second)
	if first == nil || second == nil {
		return first == second
	}
	return estreeType(first) == estreeType(second) &&
		compareTokens(GetTokens(file, first), GetTokens(file, second), tokenComparator)
}

// AreEquivalentLists is the TS `areEquivalent` for two arrays of nodes: same length and
// pairwise equivalent.
func AreEquivalentLists(file *ast.SourceFile, first, second []*ast.Node, tokenComparator TokenComparator) bool {
	if len(first) != len(second) {
		return false
	}
	for index, firstNode := range first {
		if !AreEquivalent(file, firstNode, second[index], tokenComparator) {
			return false
		}
	}
	return true
}

func compareTokens(firstTokens, secondTokens []Token, tokenComparator TokenComparator) bool {
	if len(firstTokens) != len(secondTokens) {
		return false
	}
	for index, firstToken := range firstTokens {
		if !tokenComparator(firstToken, secondTokens[index]) {
			return false
		}
	}
	return true
}

// nodeType is the approximation of an ESTree `node.type` (see DIVERGENCES).
type nodeType struct {
	kind    ast.Kind
	variant int
}

func estreeType(node *ast.Node) nodeType {
	if sonar.HasChainExpressionParent(node) {
		// ESTree wraps the optional chain in a ChainExpression: `a?.b` is not `a?.b.c`'s object.
		return nodeType{kind: node.Kind, variant: 3}
	}
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNumericLiteral, ast.KindBigIntLiteral, ast.KindRegularExpressionLiteral,
		ast.KindTrueKeyword, ast.KindFalseKeyword, ast.KindNullKeyword:
		// ESTree `Literal`
		return nodeType{kind: ast.KindStringLiteral}
	case ast.KindVariableStatement:
		return nodeType{kind: ast.KindVariableDeclarationList}
	case ast.KindNoSubstitutionTemplateLiteral:
		return nodeType{kind: ast.KindTemplateExpression}
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		if node.Parent != nil && node.Parent.Kind == ast.KindObjectLiteralExpression {
			return nodeType{kind: node.Kind, variant: 1}
		}
	case ast.KindObjectLiteralExpression, ast.KindArrayLiteralExpression:
		if sonar.IsDestructuringPattern(node) {
			return nodeType{kind: node.Kind, variant: 2}
		}
	}
	return nodeType{kind: node.Kind}
}

// GetTokens is ESLint `sourceCode.getTokens(node)`: the tokens, comments excluded, between
// the start and the end of the node (see DIVERGENCES for how they differ from the scanner's).
func GetTokens(file *ast.SourceFile, node *ast.Node) []Token {
	node = sonar.Unparen(node)
	if node == nil {
		return nil
	}
	start, end := nodeRange(file, node)
	text := file.Text()
	specials := collectSpecials(file, node)

	var tokens []Token
	s := scanner.GetScannerForSourceFile(file, start)
	next := 0
	for {
		tokenStart := end
		if s.Token() != ast.KindEndOfFile {
			tokenStart = s.TokenStart()
		}
		for next < len(specials) && specials[next].start < start {
			next++
		}
		if next < len(specials) && specials[next].start < end && specials[next].start <= tokenStart {
			span := specials[next]
			tokens = append(tokens, Token{Type: span.tokenType, Value: text[span.start:span.end], Start: span.start, End: span.end})
			start = span.end
			next++
			s.ResetPos(span.end)
			s.Scan()
			continue
		}
		if s.Token() == ast.KindEndOfFile || tokenStart >= end {
			break
		}
		if s.Token() == ast.KindLessThanLessThanToken {
			// not a `<<` operator (those are specials): `A<<T>() => void>` is `<` `<`
			tokens = append(tokens, Token{Type: "Punctuator", Value: "<", Start: tokenStart, End: tokenStart + 1})
			start = tokenStart + 1
			s.ResetPos(start)
			s.Scan()
			continue
		}
		if s.Token() == ast.KindLessThanSlashToken {
			// typescript-estree has the two tokens `<` and `/`
			tokens = append(tokens,
				Token{Type: "Punctuator", Value: "<", Start: tokenStart, End: tokenStart + 1},
				Token{Type: "Punctuator", Value: "/", Start: tokenStart + 1, End: tokenStart + 2})
			start = tokenStart + 2
			s.Scan()
			continue
		}
		t := Token{Type: tokenType(s.Token()), Value: text[tokenStart:s.TokenEnd()], Start: tokenStart, End: s.TokenEnd()}
		if s.Token() == ast.KindPrivateIdentifier {
			t.Value = strings.TrimPrefix(t.Value, "#")
		}
		tokens = append(tokens, t)
		start = t.End
		s.Scan()
	}
	return tokens
}

func nodeRange(file *ast.SourceFile, node *ast.Node) (int, int) {
	if node.Kind == ast.KindJsxText {
		return node.Pos(), node.End()
	}
	r := utils.TrimNodeTextRange(file, node)
	return r.Pos(), r.End()
}

func tokenType(kind ast.Kind) string {
	switch {
	case kind == ast.KindIdentifier:
		return "Identifier"
	case kind == ast.KindPrivateIdentifier:
		return "PrivateIdentifier"
	case kind == ast.KindStringLiteral:
		return "String"
	case kind == ast.KindNumericLiteral || kind == ast.KindBigIntLiteral:
		return "Numeric"
	case kind == ast.KindTrueKeyword || kind == ast.KindFalseKeyword:
		return "Boolean"
	case kind == ast.KindNullKeyword:
		return "Null"
	case kind == ast.KindRegularExpressionLiteral:
		return "RegularExpression"
	case kind == ast.KindNoSubstitutionTemplateLiteral || kind == ast.KindTemplateHead ||
		kind == ast.KindTemplateMiddle || kind == ast.KindTemplateTail:
		return "Template"
	case kind >= ast.KindFirstReservedWord && kind <= ast.KindLastFutureReservedWord:
		return "Keyword"
	case kind >= ast.KindFirstKeyword && kind <= ast.KindLastKeyword:
		return "Identifier"
	}
	return "Punctuator"
}

// special is a token whose extent only the AST knows (see DIVERGENCES).
type special struct {
	start, end int
	tokenType  string
}

// collectSpecials walks the node and returns the specials in source order.
func collectSpecials(file *ast.SourceFile, node *ast.Node) []special {
	var specials []special
	add := func(n *ast.Node, tokenType string) {
		start, end := nodeRange(file, n)
		specials = append(specials, special{start: start, end: end, tokenType: tokenType})
	}
	var visit func(n *ast.Node) bool
	visit = func(n *ast.Node) bool {
		switch n.Kind {
		case ast.KindRegularExpressionLiteral, ast.KindNoSubstitutionTemplateLiteral,
			ast.KindTemplateHead, ast.KindTemplateMiddle, ast.KindTemplateTail:
			add(n, tokenType(n.Kind))
		case ast.KindJsxText:
			add(n, "JSXText")
		case ast.KindBinaryExpression:
			operator := n.AsBinaryExpression().OperatorToken
			switch operator.Kind {
			case ast.KindLessThanLessThanToken, ast.KindGreaterThanGreaterThanToken, ast.KindGreaterThanGreaterThanGreaterThanToken,
				ast.KindGreaterThanEqualsToken, ast.KindGreaterThanGreaterThanEqualsToken,
				ast.KindGreaterThanGreaterThanGreaterThanEqualsToken:
				add(operator, "Punctuator")
			}
		case ast.KindIdentifier:
			if isJsxName(n) {
				add(n, "JSXIdentifier")
			} else if n.Parent != nil && n.Parent.Kind == ast.KindJsxNamespacedName {
				// `a:b-c`: a hyphenated part of a namespaced name is one Identifier token
				add(n, "Identifier")
			} else if kind := scanner.GetIdentifierToken(n.Text()); kind >= ast.KindFirstReservedWord && kind <= ast.KindLastFutureReservedWord {
				// typescript-estree: a reserved word used as a name (`a.default`, `{ if: 1 }`,
				// `a.null`) is an Identifier token. The scanner says keyword.
				add(n, "Identifier")
			}
		case ast.KindStringLiteral:
			if parent := n.Parent; parent != nil && parent.Kind == ast.KindJsxAttribute && parent.AsJsxAttribute().Initializer == n {
				add(n, "JSXText")
			}
		case ast.KindParameter:
			if name := n.Name(); name != nil && name.Kind == ast.KindThisKeyword {
				add(name, "Identifier")
			}
		}
		n.ForEachChild(visit)
		return false
	}
	visit(node)
	sortSpecials(specials)
	return specials
}

// isJsxName tells whether typescript-estree makes the identifier a JSXIdentifier token: a
// JSX tag name (`div`, the parts of `A.B.C`), a JSX attribute name (`data-foo`), or (a
// typescript-estree quirk) any name that is an operand of a property access inside a JSX
// element (`{a.b}`, `{() => a.b}`: both `a` and `b`).
func isJsxName(identifier *ast.Node) bool {
	if identifier.Parent != nil && identifier.Parent.Kind == ast.KindPropertyAccessExpression {
		for ancestor := identifier.Parent; ancestor != nil; ancestor = ancestor.Parent {
			switch ancestor.Kind {
			case ast.KindJsxElement, ast.KindJsxSelfClosingElement, ast.KindJsxFragment:
				return true
			}
		}
	}
	top := identifier
	for top.Parent != nil && top.Parent.Kind == ast.KindPropertyAccessExpression {
		top = top.Parent
	}
	parent := top.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement, ast.KindJsxClosingElement:
		return parent.TagName() == top
	case ast.KindJsxAttribute:
		return top == identifier && parent.Name() == identifier
	}
	return false
}

// sortSpecials orders by start (starts are unique, so the order is deterministic).
func sortSpecials(specials []special) {
	slices.SortStableFunc(specials, func(a, b special) int { return a.start - b.start })
}

// TokenCache memoizes GetTokens per node, for a rule that compares many nodes pairwise
// (S4144 compares function bodies, S1871 branches). It is owned by the rule: create it in
// Run with NewTokenCache(ctx.SourceFile), never in package-level state. Its answers are
// identical to GetTokens (it stores GetTokens' result). Not safe for concurrent use. The
// returned slices are shared: do not modify them.
type TokenCache struct {
	file       *ast.SourceFile
	tokens     map[*ast.Node][]Token
	lineStarts []core.TextPos
}

// NewTokenCache creates an empty cache for one source file.
func NewTokenCache(file *ast.SourceFile) *TokenCache {
	return &TokenCache{file: file, tokens: map[*ast.Node][]Token{}}
}

// Tokens is GetTokens(file, node), computed once per node.
func (c *TokenCache) Tokens(node *ast.Node) []Token {
	node = sonar.Unparen(node)
	if node == nil {
		return nil
	}
	if tokens, ok := c.tokens[node]; ok {
		return tokens
	}
	tokens := GetTokens(c.file, node)
	c.tokens[node] = tokens
	return tokens
}

// AreEquivalent is the package-level AreEquivalent with cached tokens.
func (c *TokenCache) AreEquivalent(first, second *ast.Node, tokenComparator TokenComparator) bool {
	if tokenComparator == nil {
		tokenComparator = sameTokenValue
	}
	first = sonar.Unparen(first)
	second = sonar.Unparen(second)
	if first == nil || second == nil {
		return first == second
	}
	return estreeType(first) == estreeType(second) &&
		compareTokens(c.Tokens(first), c.Tokens(second), tokenComparator)
}

// AreEquivalentLists is the package-level AreEquivalentLists with cached tokens.
func (c *TokenCache) AreEquivalentLists(first, second []*ast.Node, tokenComparator TokenComparator) bool {
	if len(first) != len(second) {
		return false
	}
	for index, firstNode := range first {
		if !c.AreEquivalent(firstNode, second[index], tokenComparator) {
			return false
		}
	}
	return true
}

// Line is the ESLint `loc.line` (1-based) of a token offset (Token.Start, or Token.End
// for the line where a token ends: pass End-1 for a token that ends a line). The line map
// is built once per cache.
func (c *TokenCache) Line(offset int) int {
	if c.lineStarts == nil {
		c.lineStarts = scanner.GetECMALineStarts(c.file)
	}
	return lineOf(c.lineStarts, offset)
}

// LineOf is the cache-less Line: ESLint `loc.line` (1-based) of a byte offset, e.g.
// LineOf(file, token.Start) for `token.loc.start.line` and LineOf(file, token.End-1) for
// `token.loc.end.line` (end is exclusive, tokens other than template / JSX text tokens
// never span lines). Token ranges are UTF-8 byte offsets, not TS UTF-16 offsets; lines are
// the same.
func LineOf(file *ast.SourceFile, offset int) int {
	return lineOf(scanner.GetECMALineStarts(file), offset)
}

func lineOf(lineStarts []core.TextPos, offset int) int {
	// first line start greater than offset; the line is the one before it
	return sort.Search(len(lineStarts), func(i int) bool { return int(lineStarts[i]) > offset })
}
