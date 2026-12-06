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
// Minimal ECMAScript regular expression parser for the Go translations of the
// SonarJS rules/helpers/regex/*.ts helpers (master @ 7d097df4). It replaces the
// `@eslint-community/regexpp` calls those helpers make: `parseRegExpLiteral`,
// `visitRegExpAST`, and the `new RegExp(pattern, flags)` + `String(regexp)` round
// trip of extract.ts.
//
// The validator is a method-for-method translation of regexpp 4.12.4
// (`RegExpValidator`, `Reader`, `GroupSpecifiersAsES2025`, `BranchID`, and the
// parts of `RegExpParserState` that build CapturingGroup and Backreference
// nodes), ecmaVersion 2025 (regexpp's latestEcmaVersion), `strict: false`.
// regexpp is distributed under the MIT License:
//
//	Copyright (c) 2018 Toru Nagashima
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy
//	of this software and associated documentation files (the "Software"), to deal
//	in the Software without restriction, including without limitation the rights
//	to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
//	copies of the Software, and to permit persons to whom the Software is
//	furnished to do so, subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in all
//	copies or substantial portions of the Software.
//
//	THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
//	IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
//	FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
//	AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
//	LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
//	OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
//	SOFTWARE.
//
// DIVERGENCES:
//   - Ported from regexpp 4.12.4, found in a local npm cache. The regexpp version
//     SonarJS pins at 7d097df4 is not in the checkout; a different minor version
//     may accept or reject a few patterns differently (Unicode property tables,
//     ES2025 features).
//   - Only CapturingGroup and Backreference nodes (plus the literal, its pattern
//     and its flags) are built. Every other node kind is validated exactly as
//     regexpp does but not materialised. VisitRegExpAST therefore only offers
//     OnCapturingGroupEnter and OnBackreferenceEnter, called in regexpp's visit
//     order (pre-order, which is source order for these two node kinds).
//   - The validator runs at ecmaVersion 2025 only (the constant branches for
//     older versions are kept as written); GroupSpecifiersAsES2018 is not ported
//     because it is unreachable at 2025.
//   - extract.ts first runs `new RegExp(pattern, flags)` in the JS engine (V8 under
//     Node) and parses `String(regexp)`. Go cannot run V8: NewRegExpLiteralSource
//     reproduces V8's source escaping (EscapeRegExpSource) and the flag checks, and
//     the pattern itself is only validated by this regexpp port. A pattern that V8
//     rejects but regexpp accepts (or the reverse) is parsed here where the TS
//     helper returns null (or the reverse). No such pattern is known for V8 in
//     Node 20+ at ecmaVersion 2025, except Unicode property names/values that the
//     two Unicode tables disagree on.
//   - Quantifier bounds and decimal escapes are accumulated in float64 (JS number
//     semantics); hex code point escapes are clamped above 0x10FFFF so that they
//     stay invalid instead of overflowing.
//   - Input strings are Go strings. A lone surrogate is accepted when it is
//     encoded as a 3-byte CESU-8/WTF-8 sequence (how typescript-go stores
//     `\uD800` in a cooked string); any other invalid UTF-8 byte becomes U+FFFD.
//   - Errors are returned as *RegExpSyntaxError with regexpp's message and index;
//     the message text is not part of the contract (callers only test for
//     failure).

package regex

import (
	"math"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// latestEcmaVersion of regexpp 4.12.4.
const ecmaVersion = 2025

// ---------------------------------------------------------------------------
// AST (the subset of regexpp/ast the ported helpers and rules read)
// ---------------------------------------------------------------------------

// Node is the Go form of regexpp's `AST.Node` restricted to what the helpers
// read: `start` and `end`, UTF-16 offsets into the literal source `/pattern/flags`
// (so the first pattern character is at offset 1).
type Node interface {
	NodeStart() int
	NodeEnd() int
}

// RegExpLiteral is regexpp's `AST.RegExpLiteral`.
type RegExpLiteral struct {
	Start, End int
	Raw        string
	Pattern    *Pattern
	Flags      *Flags

	// nodes holds the CapturingGroup and Backreference nodes in visit order.
	nodes []Node
}

// Pattern is regexpp's `AST.Pattern` without its alternatives.
type Pattern struct {
	Start, End int
	Raw        string
}

// Flags is regexpp's `AST.Flags`.
type Flags struct {
	Start, End  int
	Raw         string
	Global      bool
	IgnoreCase  bool
	Multiline   bool
	Unicode     bool
	Sticky      bool
	DotAll      bool
	HasIndices  bool
	UnicodeSets bool
}

// CapturingGroup is regexpp's `AST.CapturingGroup` without its alternatives.
type CapturingGroup struct {
	Start, End int
	Raw        string
	// Name is the group name; HasName is false for an unnamed group (TS `null`).
	Name    string
	HasName bool
	// References are the backreferences that resolve to this group, in pattern
	// order.
	References []*Backreference
}

// Backreference is regexpp's `AST.Backreference`.
type Backreference struct {
	Start, End int
	Raw        string
	// Ref is `ref`: RefIsName tells whether it is the string RefName (`\k<name>`)
	// or the number RefNumber (`\1`).
	RefIsName bool
	RefNumber int
	RefName   string
	// Ambiguous is `ambiguous`. When false, Resolved has exactly one element
	// (TS `resolved: CapturingGroup`); when true, Resolved is the TS array.
	Ambiguous bool
	Resolved  []*CapturingGroup
}

func (n *RegExpLiteral) NodeStart() int  { return n.Start }
func (n *RegExpLiteral) NodeEnd() int    { return n.End }
func (n *Pattern) NodeStart() int        { return n.Start }
func (n *Pattern) NodeEnd() int          { return n.End }
func (n *Flags) NodeStart() int          { return n.Start }
func (n *Flags) NodeEnd() int            { return n.End }
func (n *CapturingGroup) NodeStart() int { return n.Start }
func (n *CapturingGroup) NodeEnd() int   { return n.End }
func (n *Backreference) NodeStart() int  { return n.Start }
func (n *Backreference) NodeEnd() int    { return n.End }

// RegExpVisitorHandlers is the subset of regexpp's `RegExpVisitor.Handlers` that
// the ported code uses.
type RegExpVisitorHandlers struct {
	OnCapturingGroupEnter func(group *CapturingGroup)
	OnBackreferenceEnter  func(reference *Backreference)
}

// VisitRegExpAST is the Go form of `visitRegExpAST(literal, handlers)` for the
// handlers above.
func VisitRegExpAST(literal *RegExpLiteral, handlers RegExpVisitorHandlers) {
	for _, node := range literal.nodes {
		switch n := node.(type) {
		case *CapturingGroup:
			if handlers.OnCapturingGroupEnter != nil {
				handlers.OnCapturingGroupEnter(n)
			}
		case *Backreference:
			if handlers.OnBackreferenceEnter != nil {
				handlers.OnBackreferenceEnter(n)
			}
		}
	}
}

// RegExpSyntaxError is regexpp's `RegExpSyntaxError`.
type RegExpSyntaxError struct {
	Message string
	Index   int
}

func (e *RegExpSyntaxError) Error() string { return e.Message }

// ParseRegExpLiteral is the Go form of `regexpp.parseRegExpLiteral(source)` for a
// literal source text `/pattern/flags`. It returns an error where regexpp throws.
func ParseRegExpLiteral(source string) (literal *RegExpLiteral, err error) {
	s := toUTF16(source)
	v := &validator{source: s}
	v.groupSpecifiers = newGroupSpecifiersAsES2025()
	defer func() {
		if r := recover(); r != nil {
			if syntaxErr, ok := r.(*RegExpSyntaxError); ok {
				literal = nil
				err = syntaxErr
				return
			}
			panic(r)
		}
	}()
	v.validateLiteral(s, 0, len(s))
	if v.pattern == nil || v.flags == nil {
		// regexpp: `throw new Error("UnknownError")` from the state getters.
		return nil, &RegExpSyntaxError{Message: "UnknownError", Index: 0}
	}
	literal = &RegExpLiteral{
		Start:   0,
		End:     len(s),
		Raw:     source,
		Pattern: v.pattern,
		Flags:   v.flags,
		nodes:   v.nodes,
	}
	return literal, nil
}

// NewRegExpLiteralSource is the Go form of `String(new RegExp(pattern, flags))`:
// the literal text V8 produces, `/escapedSource/flags`. ok is false where the
// RegExp constructor throws because of the flags (an invalid or duplicated flag,
// or both `u` and `v`). Pattern errors are left to ParseRegExpLiteral.
func NewRegExpLiteralSource(pattern string, flags string) (string, bool) {
	seen := map[rune]bool{}
	for _, f := range flags {
		if !strings.ContainsRune("dgimsuvy", f) || seen[f] {
			return "", false
		}
		seen[f] = true
	}
	if seen['u'] && seen['v'] {
		return "", false
	}
	// String(regexp) prints the flags in the canonical order of
	// RegExp.prototype.flags ("dgimsuvy").
	var canonical strings.Builder
	for _, f := range "dgimsuvy" {
		if seen[f] {
			canonical.WriteRune(f)
		}
	}
	return "/" + fromUTF16(escapeRegExpSource(toUTF16(pattern))) + "/" + canonical.String(), true
}

// escapeRegExpSource reproduces V8's EscapeRegExpSource (RegExp.prototype.source):
// an empty pattern becomes `(?:)`; an unescaped `/` outside a character class is
// escaped; line terminators become `\n`, `\r`, `\u2028`, `\u2029`; a backslash
// that precedes a line terminator is dropped (the terminator itself is escaped).
func escapeRegExpSource(src []uint16) []uint16 {
	if len(src) == 0 {
		return toUTF16("(?:)")
	}
	dst := make([]uint16, 0, len(src)+8)
	inCharacterClass := false
	s := 0
	for s < len(src) {
		c := src[s]
		if c == reverseSolidus {
			if s+1 < len(src) && isLineTerminator(int(src[s+1])) {
				// This '\' is ignored since the next character itself will be escaped.
				s++
				continue
			}
			// Escape. Copy this and next character.
			dst = append(dst, src[s])
			s++
			if s == len(src) {
				break
			}
		} else if c == solidus && !inCharacterClass {
			// Not escaped forward-slash needs escape.
			dst = append(dst, reverseSolidus)
		} else if c == leftSquareBracket {
			inCharacterClass = true
		} else if c == rightSquareBracket {
			inCharacterClass = false
		} else if c == lineFeed {
			dst = append(dst, toUTF16(`\n`)...)
			s++
			continue
		} else if c == carriageReturn {
			dst = append(dst, toUTF16(`\r`)...)
			s++
			continue
		} else if c == lineSeparator {
			dst = append(dst, toUTF16(`\u2028`)...)
			s++
			continue
		} else if c == paragraphSeparator {
			dst = append(dst, toUTF16(`\u2029`)...)
			s++
			continue
		}
		dst = append(dst, src[s])
		s++
	}
	return dst
}

// toUTF16 converts a Go string to JS UTF-16 code units. A 3-byte encoded
// surrogate (CESU-8 / WTF-8) becomes that lone code unit.
func toUTF16(s string) []uint16 {
	out := make([]uint16, 0, len(s))
	for i := 0; i < len(s); {
		if i+2 < len(s) && s[i] == 0xED && s[i+1] >= 0xA0 && s[i+1] <= 0xBF && s[i+2] >= 0x80 && s[i+2] <= 0xBF {
			out = append(out, uint16(0xD000|uint16(s[i+1]&0x3F)<<6|uint16(s[i+2]&0x3F)))
			i += 3
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		if r >= 0x10000 {
			r1, r2 := utf16.EncodeRune(r)
			out = append(out, uint16(r1), uint16(r2))
		} else {
			out = append(out, uint16(r))
		}
		i += size
	}
	return out
}

// fromUTF16 converts UTF-16 code units back to a Go string. A lone surrogate is
// written as its 3-byte CESU-8 / WTF-8 form, the inverse of toUTF16.
func fromUTF16(s []uint16) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := rune(s[i])
		if isLeadSurrogate(int(c)) && i+1 < len(s) && isTrailSurrogate(int(s[i+1])) {
			b.WriteRune(utf16.DecodeRune(c, rune(s[i+1])))
			i++
			continue
		}
		if c >= 0xD800 && c <= 0xDFFF {
			b.WriteByte(0xED)
			b.WriteByte(byte(0x80 | (c>>6)&0x3F))
			b.WriteByte(byte(0x80 | c&0x3F))
			continue
		}
		b.WriteRune(c)
	}
	return b.String()
}

// ---------------------------------------------------------------------------
// Unicode helpers (regexpp src/unicode)
// ---------------------------------------------------------------------------

const (
	backspace           = 0x08
	characterTabulation = 0x09
	lineFeed            = 0x0a
	lineTabulation      = 0x0b
	formFeed            = 0x0c
	carriageReturn      = 0x0d
	exclamationMark     = 0x21
	numberSign          = 0x23
	dollarSign          = 0x24
	percentSign         = 0x25
	ampersand           = 0x26
	leftParenthesis     = 0x28
	rightParenthesis    = 0x29
	asterisk            = 0x2a
	plusSign            = 0x2b
	comma               = 0x2c
	hyphenMinus         = 0x2d
	fullStop            = 0x2e
	solidus             = 0x2f
	digitZero           = 0x30
	digitOne            = 0x31
	digitSeven          = 0x37
	digitNine           = 0x39
	colon               = 0x3a
	semicolon           = 0x3b
	lessThanSign        = 0x3c
	equalsSign          = 0x3d
	greaterThanSign     = 0x3e
	questionMark        = 0x3f
	commercialAt        = 0x40
	latinCapitalA       = 0x41
	latinCapitalB       = 0x42
	latinCapitalD       = 0x44
	latinCapitalF       = 0x46
	latinCapitalP       = 0x50
	latinCapitalS       = 0x53
	latinCapitalW       = 0x57
	latinCapitalZ       = 0x5a
	lowLine             = 0x5f
	latinSmallA         = 0x61
	latinSmallB         = 0x62
	latinSmallC         = 0x63
	latinSmallD         = 0x64
	latinSmallF         = 0x66
	latinSmallG         = 0x67
	latinSmallI         = 0x69
	latinSmallK         = 0x6b
	latinSmallM         = 0x6d
	latinSmallN         = 0x6e
	latinSmallP         = 0x70
	latinSmallQ         = 0x71
	latinSmallR         = 0x72
	latinSmallS         = 0x73
	latinSmallT         = 0x74
	latinSmallU         = 0x75
	latinSmallV         = 0x76
	latinSmallW         = 0x77
	latinSmallX         = 0x78
	latinSmallY         = 0x79
	latinSmallZ         = 0x7a
	leftSquareBracket   = 0x5b
	reverseSolidus      = 0x5c
	rightSquareBracket  = 0x5d
	circumflexAccent    = 0x5e
	graveAccent         = 0x60
	leftCurlyBracket    = 0x7b
	verticalLine        = 0x7c
	rightCurlyBracket   = 0x7d
	tilde               = 0x7e
	zeroWidthNonJoiner  = 0x200c
	zeroWidthJoiner     = 0x200d
	lineSeparator       = 0x2028
	paragraphSeparator  = 0x2029
	minCodePoint        = 0x00
	maxCodePoint        = 0x10ffff
)

func isLatinLetter(code int) bool {
	return (code >= latinCapitalA && code <= latinCapitalZ) ||
		(code >= latinSmallA && code <= latinSmallZ)
}

func isDecimalDigit(code int) bool {
	return code >= digitZero && code <= digitNine
}

func isOctalDigit(code int) bool {
	return code >= digitZero && code <= digitSeven
}

func isHexDigit(code int) bool {
	return (code >= digitZero && code <= digitNine) ||
		(code >= latinCapitalA && code <= latinCapitalF) ||
		(code >= latinSmallA && code <= latinSmallF)
}

func isLineTerminator(code int) bool {
	return code == lineFeed ||
		code == carriageReturn ||
		code == lineSeparator ||
		code == paragraphSeparator
}

func isValidUnicode(code int) bool {
	return code >= minCodePoint && code <= maxCodePoint
}

func digitToInt(code int) int {
	if code >= latinSmallA && code <= latinSmallF {
		return code - latinSmallA + 10
	}
	if code >= latinCapitalA && code <= latinCapitalF {
		return code - latinCapitalA + 10
	}
	return code - digitZero
}

func isLeadSurrogate(code int) bool {
	return code >= 0xd800 && code <= 0xdbff
}

func isTrailSurrogate(code int) bool {
	return code >= 0xdc00 && code <= 0xdfff
}

func combineSurrogatePair(lead int, trail int) int {
	return (lead-0xd800)*0x400 + (trail - 0xdc00) + 0x10000
}

func isIDStart(cp int) bool {
	if cp < 0x41 {
		return false
	}
	if cp < 0x5b {
		return true
	}
	if cp < 0x61 {
		return false
	}
	if cp < 0x7b {
		return true
	}
	return isLargeIDStart(cp)
}

func isIDContinue(cp int) bool {
	if cp < 0x30 {
		return false
	}
	if cp < 0x3a {
		return true
	}
	if cp < 0x41 {
		return false
	}
	if cp < 0x5b {
		return true
	}
	if cp == 0x5f {
		return true
	}
	if cp < 0x61 {
		return false
	}
	if cp < 0x7b {
		return true
	}
	return isLargeIDStart(cp) || isLargeIDContinue(cp)
}

func isLargeIDStart(cp int) bool {
	return isInRange(cp, largeIDStartRanges)
}

func isLargeIDContinue(cp int) bool {
	return isInRange(cp, largeIDContinueRanges)
}

func isInRange(cp int, ranges []int32) bool {
	l, r := 0, len(ranges)/2
	for l < r {
		i := (l + r) / 2
		lo := int(ranges[2*i])
		hi := int(ranges[2*i+1])
		if cp < lo {
			r = i
		} else if cp > hi {
			l = i + 1
		} else {
			return true
		}
	}
	return false
}

func isValidUnicodeProperty(name string, value string) bool {
	// gcNameSet
	if name == "General_Category" || name == "gc" {
		_, ok := generalCategoryValues[value]
		return ok
	}
	// scNameSet
	if name == "Script" || name == "Script_Extensions" || name == "sc" || name == "scx" {
		_, ok := scriptValues[value]
		return ok
	}
	return false
}

func isValidLoneUnicodeProperty(value string) bool {
	_, ok := binaryProperties[value]
	return ok
}

func isValidLoneUnicodePropertyOfString(value string) bool {
	_, ok := binaryPropertiesOfStrings[value]
	return ok
}

// ---------------------------------------------------------------------------
// Group specifiers (ES2025: duplicate named groups in separate alternatives)
// ---------------------------------------------------------------------------

type branchID struct {
	parent      *branchID
	base        *branchID
	mark        *branchID
	markedChild *branchID
}

func newBranchID(parent *branchID, base *branchID) *branchID {
	b := &branchID{parent: parent}
	if base != nil {
		b.base = base
	} else {
		b.base = b
	}
	return b
}

// areSeparated tells whether first and second are in separate alternatives of
// the same disjunction.
func areSeparated(first *branchID, second *branchID) bool {
	var child *branchID
	for branch := first; branch != nil; branch = branch.parent {
		branch.mark = first
		branch.markedChild = child
		child = branch
	}
	child = nil
	for branch := second; branch != nil; branch = branch.parent {
		if branch.mark == first {
			return child != nil && branch.markedChild != nil && branch.markedChild.base == child.base
		}
		child = branch
	}
	return false
}

func (b *branchID) child() *branchID {
	return newBranchID(b, nil)
}

func (b *branchID) sibling() *branchID {
	return newBranchID(b.parent, b.base)
}

type groupSpecifiersAsES2025 struct {
	branchID   *branchID
	groupNames map[string][]*branchID // lookup only
}

func newGroupSpecifiersAsES2025() *groupSpecifiersAsES2025 {
	return &groupSpecifiersAsES2025{
		branchID:   newBranchID(nil, nil),
		groupNames: map[string][]*branchID{},
	}
}

func (g *groupSpecifiersAsES2025) clear() {
	g.branchID = newBranchID(nil, nil)
	g.groupNames = map[string][]*branchID{}
}

func (g *groupSpecifiersAsES2025) isEmpty() bool {
	return len(g.groupNames) == 0
}

func (g *groupSpecifiersAsES2025) enterDisjunction() {
	g.branchID = g.branchID.child()
}

func (g *groupSpecifiersAsES2025) enterAlternative(index int) {
	if index == 0 {
		return
	}
	g.branchID = g.branchID.sibling()
}

func (g *groupSpecifiersAsES2025) leaveDisjunction() {
	g.branchID = g.branchID.parent
}

func (g *groupSpecifiersAsES2025) hasInPattern(name string) bool {
	_, ok := g.groupNames[name]
	return ok
}

func (g *groupSpecifiersAsES2025) hasInScope(name string) bool {
	branches, ok := g.groupNames[name]
	if !ok {
		return false
	}
	for _, branch := range branches {
		if !areSeparated(branch, g.branchID) {
			return true
		}
	}
	return false
}

func (g *groupSpecifiersAsES2025) addToScope(name string) {
	g.groupNames[name] = append(g.groupNames[name], g.branchID)
}

// ---------------------------------------------------------------------------
// Reader
// ---------------------------------------------------------------------------

type reader struct {
	unicode bool
	s       []uint16
	i       int
	end     int
	cp1     int
	w1      int
	cp2     int
	w2      int
	cp3     int
	w3      int
	cp4     int
}

// at is legacyImpl.at / unicodeImpl.at (`charCodeAt` / `codePointAt`).
func (r *reader) at(i int) int {
	if i >= r.end || i < 0 || i >= len(r.s) {
		return -1
	}
	c := int(r.s[i])
	if r.unicode && isLeadSurrogate(c) && i+1 < len(r.s) {
		// codePointAt looks at the whole string, not only up to `end`.
		if d := int(r.s[i+1]); isTrailSurrogate(d) {
			return combineSurrogatePair(c, d)
		}
	}
	return c
}

func (r *reader) width(c int) int {
	if r.unicode && c > 0xffff {
		return 2
	}
	return 1
}

func (r *reader) reset(source []uint16, start int, end int, uFlag bool) {
	r.unicode = uFlag
	r.s = source
	r.end = end
	r.rewind(start)
}

func (r *reader) rewind(index int) {
	r.i = index
	r.cp1 = r.at(index)
	r.w1 = r.width(r.cp1)
	r.cp2 = r.at(index + r.w1)
	r.w2 = r.width(r.cp2)
	r.cp3 = r.at(index + r.w1 + r.w2)
	r.w3 = r.width(r.cp3)
	r.cp4 = r.at(index + r.w1 + r.w2 + r.w3)
}

func (r *reader) advance() {
	if r.cp1 != -1 {
		r.i += r.w1
		r.cp1 = r.cp2
		r.w1 = r.w2
		r.cp2 = r.cp3
		r.w2 = r.width(r.cp2)
		r.cp3 = r.cp4
		r.w3 = r.width(r.cp3)
		r.cp4 = r.at(r.i + r.w1 + r.w2 + r.w3)
	}
}

func (r *reader) eat(cp int) bool {
	if r.cp1 == cp {
		r.advance()
		return true
	}
	return false
}

func (r *reader) eat2(cp1 int, cp2 int) bool {
	if r.cp1 == cp1 && r.cp2 == cp2 {
		r.advance()
		r.advance()
		return true
	}
	return false
}

func (r *reader) eat3(cp1 int, cp2 int, cp3 int) bool {
	if r.cp1 == cp1 && r.cp2 == cp2 && r.cp3 == cp3 {
		r.advance()
		r.advance()
		r.advance()
		return true
	}
	return false
}

// ---------------------------------------------------------------------------
// Validator
// ---------------------------------------------------------------------------

func isSyntaxCharacter(cp int) bool {
	switch cp {
	case circumflexAccent, dollarSign, reverseSolidus, fullStop, asterisk, plusSign, questionMark,
		leftParenthesis, rightParenthesis, leftSquareBracket, rightSquareBracket,
		leftCurlyBracket, rightCurlyBracket, verticalLine:
		return true
	}
	return false
}

func isClassSetReservedDoublePunctuatorCharacter(cp int) bool {
	switch cp {
	case ampersand, exclamationMark, numberSign, dollarSign, percentSign, asterisk, plusSign, comma,
		fullStop, colon, semicolon, lessThanSign, equalsSign, greaterThanSign, questionMark,
		commercialAt, circumflexAccent, graveAccent, tilde:
		return true
	}
	return false
}

func isClassSetSyntaxCharacter(cp int) bool {
	switch cp {
	case leftParenthesis, rightParenthesis, leftSquareBracket, rightSquareBracket,
		leftCurlyBracket, rightCurlyBracket, solidus, hyphenMinus, reverseSolidus, verticalLine:
		return true
	}
	return false
}

func isClassSetReservedPunctuator(cp int) bool {
	switch cp {
	case ampersand, hyphenMinus, exclamationMark, numberSign, percentSign, comma, colon, semicolon,
		lessThanSign, equalsSign, greaterThanSign, commercialAt, graveAccent, tilde:
		return true
	}
	return false
}

func isIdentifierStartChar(cp int) bool {
	return isIDStart(cp) || cp == dollarSign || cp == lowLine
}

func isIdentifierPartChar(cp int) bool {
	return isIDContinue(cp) ||
		cp == dollarSign ||
		cp == zeroWidthNonJoiner ||
		cp == zeroWidthJoiner
}

func isUnicodePropertyNameCharacter(cp int) bool {
	return isLatinLetter(cp) || cp == lowLine
}

func isUnicodePropertyValueCharacter(cp int) bool {
	return isUnicodePropertyNameCharacter(cp) || isDecimalDigit(cp)
}

func isRegularExpressionModifier(ch int) bool {
	return ch == latinSmallI || ch == latinSmallM || ch == latinSmallS
}

// classResult is regexpp's `{ mayContainStrings?: boolean }` (a nil
// *classResult is TS `null`).
type classResult struct {
	mayContainStrings bool
}

type unicodePropertyResult struct {
	key     string
	value   string
	strings bool
}

type modifierFlags struct {
	ignoreCase bool
	multiline  bool
	dotAll     bool
}

type validator struct {
	source []uint16

	reader          reader
	unicodeMode     bool
	unicodeSetsMode bool
	nFlag           bool
	lastIntValue    int
	// lastNumValue holds `_lastIntValue` where regexpp lets it grow beyond the
	// int range (decimal digits of quantifiers and decimal escapes).
	lastNumValue                float64
	lastRangeMin                float64
	lastRangeMax                float64
	lastStrValue                string
	lastAssertionIsQuantifiable bool
	numCapturingParens          int
	backreferenceNames          []string // Set, insertion order
	groupSpecifiers             *groupSpecifiersAsES2025

	// RegExpParserState
	pattern         *Pattern
	flags           *Flags
	nodes           []Node
	capturingGroups []*CapturingGroup
	backreferences  []*Backreference
	groupStack      []*CapturingGroup
}

// strict is `Boolean(this._options.strict) || this._unicodeMode` with
// `strict: false`.
func (v *validator) strict() bool {
	return v.unicodeMode
}

func (v *validator) validateLiteral(source []uint16, start int, end int) {
	v.unicodeSetsMode = false
	v.unicodeMode = false
	v.nFlag = false
	v.reset(source, start, end)
	if v.eat(solidus) && v.eatRegExpBody() && v.eat(solidus) {
		flagStart := v.index()
		unicode := containsCodeUnit(source, flagStart, latinSmallU)
		unicodeSets := containsCodeUnit(source, flagStart, latinSmallV)
		v.validateFlagsInternal(source, flagStart, end)
		v.validatePatternInternal(source, start+1, flagStart-1, unicode, unicodeSets)
	} else if start >= end {
		v.raise("Empty")
	} else {
		v.raise("Unexpected character '" + string(rune(v.currentCodePoint())) + "'")
	}
}

// containsCodeUnit is `source.includes(c, from)`.
func containsCodeUnit(source []uint16, from int, c uint16) bool {
	for i := from; i < len(source); i++ {
		if source[i] == c {
			return true
		}
	}
	return false
}

func (v *validator) validatePatternInternal(source []uint16, start int, end int, unicode bool, unicodeSets bool) {
	unicodeMode, nFlag, unicodeSetsMode := v.parseFlagsOptionToMode(unicode, unicodeSets, end)
	v.unicodeMode = unicodeMode
	v.nFlag = nFlag
	v.unicodeSetsMode = unicodeSetsMode
	v.reset(source, start, end)
	v.consumePattern()
	if !v.nFlag && ecmaVersion >= 2018 && !v.groupSpecifiers.isEmpty() {
		v.nFlag = true
		v.rewind(start)
		v.consumePattern()
	}
}

func (v *validator) validateFlagsInternal(source []uint16, start int, end int) {
	flags := v.parseFlags(source, start, end)
	v.onRegExpFlags(start, end, flags)
}

func (v *validator) parseFlagsOptionToMode(unicode bool, unicodeSets bool, sourceEnd int) (unicodeMode bool, nFlag bool, unicodeSetsMode bool) {
	if ecmaVersion < 2015 {
		unicode = false
		unicodeSets = false
	}
	if ecmaVersion < 2024 {
		unicodeSets = false
	}
	if unicode && unicodeSets {
		v.raiseAt("Invalid regular expression flags", sourceEnd+1)
	}
	unicodeMode = unicode || unicodeSets
	nFlag = (unicode && ecmaVersion >= 2018) || unicodeSets
	unicodeSetsMode = unicodeSets
	return unicodeMode, nFlag, unicodeSetsMode
}

// --- RegExpParserState hooks (only the nodes this package builds) ---

func (v *validator) onRegExpFlags(start int, end int, flags Flags) {
	flags.Start = start
	flags.End = end
	flags.Raw = fromUTF16(v.source[start:end])
	v.flags = &flags
}

func (v *validator) onPatternEnter(start int) {
	v.pattern = &Pattern{Start: start, End: start}
	v.nodes = nil
	v.backreferences = nil
	v.capturingGroups = nil
	v.groupStack = nil
}

func (v *validator) onPatternLeave(start int, end int) {
	v.pattern.End = end
	v.pattern.Raw = fromUTF16(v.source[start:end])
	for _, reference := range v.backreferences {
		var groups []*CapturingGroup
		if !reference.RefIsName {
			// regexpp: [this._capturingGroups[ref - 1]]. The validator guarantees
			// ref <= the number of '(' that open a capturing group.
			if reference.RefNumber-1 < len(v.capturingGroups) {
				groups = []*CapturingGroup{v.capturingGroups[reference.RefNumber-1]}
			} else {
				groups = []*CapturingGroup{nil}
			}
		} else {
			for _, g := range v.capturingGroups {
				if g.HasName && g.Name == reference.RefName {
					groups = append(groups, g)
				}
			}
		}
		if len(groups) == 1 {
			reference.Ambiguous = false
			reference.Resolved = groups
		} else {
			reference.Ambiguous = true
			reference.Resolved = groups
		}
		for _, group := range groups {
			if group != nil {
				group.References = append(group.References, reference)
			}
		}
	}
}

func (v *validator) onCapturingGroupEnter(start int, name string, hasName bool) {
	group := &CapturingGroup{Start: start, End: start, Name: name, HasName: hasName}
	v.nodes = append(v.nodes, group)
	v.capturingGroups = append(v.capturingGroups, group)
	v.groupStack = append(v.groupStack, group)
}

func (v *validator) onCapturingGroupLeave(start int, end int) {
	group := v.groupStack[len(v.groupStack)-1]
	v.groupStack = v.groupStack[:len(v.groupStack)-1]
	group.End = end
	group.Raw = fromUTF16(v.source[start:end])
}

func (v *validator) onBackreferenceNumber(start int, end int, ref int) {
	node := &Backreference{Start: start, End: end, Raw: fromUTF16(v.source[start:end]), RefNumber: ref}
	v.nodes = append(v.nodes, node)
	v.backreferences = append(v.backreferences, node)
}

func (v *validator) onBackreferenceName(start int, end int, ref string) {
	node := &Backreference{Start: start, End: end, Raw: fromUTF16(v.source[start:end]), RefIsName: true, RefName: ref}
	v.nodes = append(v.nodes, node)
	v.backreferences = append(v.backreferences, node)
}

// --- reader delegation ---

func (v *validator) index() int             { return v.reader.i }
func (v *validator) currentCodePoint() int  { return v.reader.cp1 }
func (v *validator) nextCodePoint() int     { return v.reader.cp2 }
func (v *validator) nextCodePoint2() int    { return v.reader.cp3 }
func (v *validator) nextCodePoint3() int    { return v.reader.cp4 }
func (v *validator) rewind(index int)       { v.reader.rewind(index) }
func (v *validator) advance()               { v.reader.advance() }
func (v *validator) eat(cp int) bool        { return v.reader.eat(cp) }
func (v *validator) eat2(a int, b int) bool { return v.reader.eat2(a, b) }
func (v *validator) eat3(a, b, c int) bool  { return v.reader.eat3(a, b, c) }

func (v *validator) reset(source []uint16, start int, end int) {
	v.reader.reset(source, start, end, v.unicodeMode)
}

func (v *validator) raise(message string) {
	v.raiseAt(message, v.index())
}

func (v *validator) raiseAt(message string, index int) {
	panic(&RegExpSyntaxError{Message: "Invalid regular expression: " + message, Index: index})
}

func (v *validator) eatRegExpBody() bool {
	start := v.index()
	inClass := false
	escaped := false
	for {
		cp := v.currentCodePoint()
		if cp == -1 || isLineTerminator(cp) {
			kind := "regular expression"
			if inClass {
				kind = "character class"
			}
			v.raise("Unterminated " + kind)
		}
		if escaped {
			escaped = false
		} else if cp == reverseSolidus {
			escaped = true
		} else if cp == leftSquareBracket {
			inClass = true
		} else if cp == rightSquareBracket {
			inClass = false
		} else if (cp == solidus && !inClass) || (cp == asterisk && v.index() == start) {
			break
		}
		v.advance()
	}
	return v.index() != start
}

func (v *validator) consumePattern() {
	start := v.index()
	v.numCapturingParens = v.countCapturingParens()
	v.groupSpecifiers.clear()
	v.backreferenceNames = nil
	v.onPatternEnter(start)
	v.consumeDisjunction()
	cp := v.currentCodePoint()
	if v.currentCodePoint() != -1 {
		if cp == rightParenthesis {
			v.raise("Unmatched ')'")
		}
		if cp == reverseSolidus {
			v.raise("\\ at end of pattern")
		}
		if cp == rightSquareBracket || cp == rightCurlyBracket {
			v.raise("Lone quantifier brackets")
		}
		v.raise("Unexpected character '" + string(rune(cp)) + "'")
	}
	for _, name := range v.backreferenceNames {
		if !v.groupSpecifiers.hasInPattern(name) {
			v.raise("Invalid named capture referenced")
		}
	}
	v.onPatternLeave(start, v.index())
}

func (v *validator) countCapturingParens() int {
	start := v.index()
	inClass := false
	escaped := false
	count := 0
	for {
		cp := v.currentCodePoint()
		if cp == -1 {
			break
		}
		if escaped {
			escaped = false
		} else if cp == reverseSolidus {
			escaped = true
		} else if cp == leftSquareBracket {
			inClass = true
		} else if cp == rightSquareBracket {
			inClass = false
		} else if cp == leftParenthesis &&
			!inClass &&
			(v.nextCodePoint() != questionMark ||
				(v.nextCodePoint2() == lessThanSign &&
					v.nextCodePoint3() != equalsSign &&
					v.nextCodePoint3() != exclamationMark)) {
			count++
		}
		v.advance()
	}
	v.rewind(start)
	return count
}

func (v *validator) consumeDisjunction() {
	i := 0
	v.groupSpecifiers.enterDisjunction()
	for {
		v.consumeAlternative(i)
		i++
		if !v.eat(verticalLine) {
			break
		}
	}
	if v.consumeQuantifier(true) {
		v.raise("Nothing to repeat")
	}
	if v.eat(leftCurlyBracket) {
		v.raise("Lone quantifier brackets")
	}
	v.groupSpecifiers.leaveDisjunction()
}

func (v *validator) consumeAlternative(i int) {
	v.groupSpecifiers.enterAlternative(i)
	for v.currentCodePoint() != -1 && v.consumeTerm() {
	}
}

func (v *validator) consumeTerm() bool {
	if v.unicodeMode || v.strict() {
		return v.consumeAssertion() ||
			(v.consumeAtom() && v.consumeOptionalQuantifier())
	}
	return (v.consumeAssertion() &&
		(!v.lastAssertionIsQuantifiable || v.consumeOptionalQuantifier())) ||
		(v.consumeExtendedAtom() && v.consumeOptionalQuantifier())
}

func (v *validator) consumeOptionalQuantifier() bool {
	v.consumeQuantifier(false)
	return true
}

func (v *validator) consumeAssertion() bool {
	start := v.index()
	v.lastAssertionIsQuantifiable = false
	if v.eat(circumflexAccent) {
		return true
	}
	if v.eat(dollarSign) {
		return true
	}
	if v.eat2(reverseSolidus, latinCapitalB) {
		return true
	}
	if v.eat2(reverseSolidus, latinSmallB) {
		return true
	}
	if v.eat2(leftParenthesis, questionMark) {
		lookbehind := ecmaVersion >= 2018 && v.eat(lessThanSign)
		if v.eat(equalsSign) || v.eat(exclamationMark) {
			v.consumeDisjunction()
			if !v.eat(rightParenthesis) {
				v.raise("Unterminated group")
			}
			v.lastAssertionIsQuantifiable = !lookbehind && !v.strict()
			return true
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) consumeQuantifier(noConsume bool) bool {
	// `*` {0,Infinity}, `+` {1,Infinity}, `?` {0,1}, or a braced quantifier; the
	// bounds only feed regexpp's onQuantifier, which builds no node here.
	if !(v.eat(asterisk) || v.eat(plusSign) || v.eat(questionMark) || v.eatBracedQuantifier(noConsume)) {
		return false
	}
	// greedy = !this.eat(QUESTION_MARK)
	v.eat(questionMark)
	return true
}

func (v *validator) eatBracedQuantifier(noError bool) bool {
	start := v.index()
	if v.eat(leftCurlyBracket) {
		if v.eatDecimalDigits() {
			min := v.lastNumValue
			max := min
			if v.eat(comma) {
				if v.eatDecimalDigits() {
					max = v.lastNumValue
				} else {
					max = math.Inf(1)
				}
			}
			if v.eat(rightCurlyBracket) {
				if !noError && max < min {
					v.raise("numbers out of order in {} quantifier")
				}
				v.lastRangeMin = min
				v.lastRangeMax = max
				return true
			}
		}
		if !noError && (v.unicodeMode || v.strict()) {
			v.raise("Incomplete quantifier")
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) consumeAtom() bool {
	return v.consumePatternCharacter() ||
		v.consumeDot() ||
		v.consumeReverseSolidusAtomEscape() ||
		v.consumeCharacterClass() != nil ||
		v.consumeCapturingGroup() ||
		v.consumeUncapturingGroup()
}

func (v *validator) consumeDot() bool {
	return v.eat(fullStop)
}

func (v *validator) consumeReverseSolidusAtomEscape() bool {
	start := v.index()
	if v.eat(reverseSolidus) {
		if v.consumeAtomEscape() {
			return true
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) consumeUncapturingGroup() bool {
	start := v.index()
	if v.eat2(leftParenthesis, questionMark) {
		if ecmaVersion >= 2025 {
			v.consumeModifiers()
		}
		if !v.eat(colon) {
			v.rewind(start + 1)
			v.raise("Invalid group")
		}
		v.consumeDisjunction()
		if !v.eat(rightParenthesis) {
			v.raise("Unterminated group")
		}
		return true
	}
	return false
}

func (v *validator) consumeModifiers() bool {
	start := v.index()
	hasAddModifiers := v.eatModifiers()
	addModifiersEnd := v.index()
	hasHyphen := v.eat(hyphenMinus)
	if !hasAddModifiers && !hasHyphen {
		return false
	}
	addModifiers := v.parseModifiers(start, addModifiersEnd)
	if hasHyphen {
		modifiersStart := v.index()
		if !v.eatModifiers() &&
			!hasAddModifiers &&
			v.currentCodePoint() == colon {
			v.raise("Invalid empty flags")
		}
		modifiers := v.parseModifiers(modifiersStart, v.index())
		// Object.entries(modifiers) order: ignoreCase, multiline, dotAll.
		if modifiers.ignoreCase && addModifiers.ignoreCase {
			v.raise("Duplicated flag 'i'")
		}
		if modifiers.multiline && addModifiers.multiline {
			v.raise("Duplicated flag 'm'")
		}
		if modifiers.dotAll && addModifiers.dotAll {
			v.raise("Duplicated flag 's'")
		}
	}
	return true
}

func (v *validator) consumeCapturingGroup() bool {
	start := v.index()
	if v.eat(leftParenthesis) {
		name := ""
		hasName := false
		if ecmaVersion >= 2018 {
			if v.consumeGroupSpecifier() {
				name = v.lastStrValue
				hasName = true
			} else if v.currentCodePoint() == questionMark {
				v.rewind(start)
				return false
			}
		} else if v.currentCodePoint() == questionMark {
			v.rewind(start)
			return false
		}
		v.onCapturingGroupEnter(start, name, hasName)
		v.consumeDisjunction()
		if !v.eat(rightParenthesis) {
			v.raise("Unterminated group")
		}
		v.onCapturingGroupLeave(start, v.index())
		return true
	}
	return false
}

func (v *validator) consumeExtendedAtom() bool {
	return v.consumeDot() ||
		v.consumeReverseSolidusAtomEscape() ||
		v.consumeReverseSolidusFollowedByC() ||
		v.consumeCharacterClass() != nil ||
		v.consumeCapturingGroup() ||
		v.consumeUncapturingGroup() ||
		v.consumeInvalidBracedQuantifier() ||
		v.consumeExtendedPatternCharacter()
}

func (v *validator) consumeReverseSolidusFollowedByC() bool {
	if v.currentCodePoint() == reverseSolidus &&
		v.nextCodePoint() == latinSmallC {
		v.lastIntValue = v.currentCodePoint()
		v.advance()
		return true
	}
	return false
}

func (v *validator) consumeInvalidBracedQuantifier() bool {
	if v.eatBracedQuantifier(true) {
		v.raise("Nothing to repeat")
	}
	return false
}

func (v *validator) consumePatternCharacter() bool {
	cp := v.currentCodePoint()
	if cp != -1 && !isSyntaxCharacter(cp) {
		v.advance()
		return true
	}
	return false
}

func (v *validator) consumeExtendedPatternCharacter() bool {
	cp := v.currentCodePoint()
	if cp != -1 &&
		cp != circumflexAccent &&
		cp != dollarSign &&
		cp != reverseSolidus &&
		cp != fullStop &&
		cp != asterisk &&
		cp != plusSign &&
		cp != questionMark &&
		cp != leftParenthesis &&
		cp != rightParenthesis &&
		cp != leftSquareBracket &&
		cp != verticalLine {
		v.advance()
		return true
	}
	return false
}

func (v *validator) consumeGroupSpecifier() bool {
	start := v.index()
	if v.eat(questionMark) {
		if v.eatGroupName() {
			if !v.groupSpecifiers.hasInScope(v.lastStrValue) {
				v.groupSpecifiers.addToScope(v.lastStrValue)
				return true
			}
			v.raise("Duplicate capture group name")
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) consumeAtomEscape() bool {
	if v.consumeBackreference() ||
		v.consumeCharacterClassEscape() != nil ||
		v.consumeCharacterEscape() ||
		(v.nFlag && v.consumeKGroupName()) {
		return true
	}
	if v.strict() || v.unicodeMode {
		v.raise("Invalid escape")
	}
	return false
}

func (v *validator) consumeBackreference() bool {
	start := v.index()
	if v.eatDecimalEscape() {
		n := v.lastNumValue
		if n <= float64(v.numCapturingParens) {
			v.onBackreferenceNumber(start-1, v.index(), int(n))
			return true
		}
		if v.strict() || v.unicodeMode {
			v.raise("Invalid escape")
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) consumeCharacterClassEscape() *classResult {
	if v.eat(latinSmallD) {
		v.lastIntValue = -1
		return &classResult{}
	}
	if v.eat(latinCapitalD) {
		v.lastIntValue = -1
		return &classResult{}
	}
	if v.eat(latinSmallS) {
		v.lastIntValue = -1
		return &classResult{}
	}
	if v.eat(latinCapitalS) {
		v.lastIntValue = -1
		return &classResult{}
	}
	if v.eat(latinSmallW) {
		v.lastIntValue = -1
		return &classResult{}
	}
	if v.eat(latinCapitalW) {
		v.lastIntValue = -1
		return &classResult{}
	}
	negate := false
	if v.unicodeMode && ecmaVersion >= 2018 {
		matched := v.eat(latinSmallP)
		if !matched {
			negate = v.eat(latinCapitalP)
			matched = negate
		}
		if matched {
			v.lastIntValue = -1
			if v.eat(leftCurlyBracket) {
				if result := v.eatUnicodePropertyValueExpression(); result != nil && v.eat(rightCurlyBracket) {
					if negate && result.strings {
						v.raise("Invalid property name")
					}
					return &classResult{mayContainStrings: result.strings}
				}
			}
			v.raise("Invalid property name")
		}
	}
	return nil
}

func (v *validator) consumeCharacterEscape() bool {
	if v.eatControlEscape() ||
		v.eatCControlLetter() ||
		v.eatZero() ||
		v.eatHexEscapeSequence() ||
		v.eatRegExpUnicodeEscapeSequence(false) ||
		(!v.strict() &&
			!v.unicodeMode &&
			v.eatLegacyOctalEscapeSequence()) ||
		v.eatIdentityEscape() {
		return true
	}
	return false
}

func (v *validator) consumeKGroupName() bool {
	start := v.index()
	if v.eat(latinSmallK) {
		if v.eatGroupName() {
			groupName := v.lastStrValue
			if !containsString(v.backreferenceNames, groupName) {
				v.backreferenceNames = append(v.backreferenceNames, groupName)
			}
			v.onBackreferenceName(start-1, v.index(), groupName)
			return true
		}
		v.raise("Invalid named reference")
	}
	return false
}

func containsString(values []string, value string) bool {
	for _, s := range values {
		if s == value {
			return true
		}
	}
	return false
}

func (v *validator) consumeCharacterClass() *classResult {
	if v.eat(leftSquareBracket) {
		negate := v.eat(circumflexAccent)
		result := v.consumeClassContents()
		if !v.eat(rightSquareBracket) {
			if v.currentCodePoint() == -1 {
				v.raise("Unterminated character class")
			}
			v.raise("Invalid character in character class")
		}
		if negate && result.mayContainStrings {
			v.raise("Negated character class may contain strings")
		}
		return result
	}
	return nil
}

func (v *validator) consumeClassContents() *classResult {
	if v.unicodeSetsMode {
		if v.currentCodePoint() == rightSquareBracket {
			return &classResult{}
		}
		return v.consumeClassSetExpression()
	}
	strict := v.strict() || v.unicodeMode
	for {
		if !v.consumeClassAtom() {
			break
		}
		min := v.lastIntValue
		if !v.eat(hyphenMinus) {
			continue
		}
		if !v.consumeClassAtom() {
			break
		}
		max := v.lastIntValue
		if min == -1 || max == -1 {
			if strict {
				v.raise("Invalid character class")
			}
			continue
		}
		if min > max {
			v.raise("Range out of order in character class")
		}
	}
	return &classResult{}
}

func (v *validator) consumeClassAtom() bool {
	start := v.index()
	cp := v.currentCodePoint()
	if cp != -1 &&
		cp != reverseSolidus &&
		cp != rightSquareBracket {
		v.advance()
		v.lastIntValue = cp
		return true
	}
	if v.eat(reverseSolidus) {
		if v.consumeClassEscape() {
			return true
		}
		if !v.strict() &&
			v.currentCodePoint() == latinSmallC {
			v.lastIntValue = reverseSolidus
			return true
		}
		if v.strict() || v.unicodeMode {
			v.raise("Invalid escape")
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) consumeClassEscape() bool {
	if v.eat(latinSmallB) {
		v.lastIntValue = backspace
		return true
	}
	if v.unicodeMode && v.eat(hyphenMinus) {
		v.lastIntValue = hyphenMinus
		return true
	}
	if !v.strict() &&
		!v.unicodeMode &&
		v.currentCodePoint() == latinSmallC {
		if cp := v.nextCodePoint(); isDecimalDigit(cp) || cp == lowLine {
			v.advance()
			v.advance()
			v.lastIntValue = cp % 0x20
			return true
		}
	}
	return v.consumeCharacterClassEscape() != nil ||
		v.consumeCharacterEscape()
}

func (v *validator) consumeClassSetExpression() *classResult {
	start := v.index()
	mayContainStrings := false
	var result *classResult
	if v.consumeClassSetCharacter() {
		if v.consumeClassSetRangeFromOperator(start) {
			v.consumeClassUnionRight(classResult{})
			return &classResult{}
		}
		mayContainStrings = false
	} else if result = v.consumeClassSetOperand(); result != nil {
		mayContainStrings = result.mayContainStrings
	} else {
		cp := v.currentCodePoint()
		if cp == reverseSolidus {
			v.advance()
			v.raise("Invalid escape")
		}
		if cp == v.nextCodePoint() &&
			isClassSetReservedDoublePunctuatorCharacter(cp) {
			v.raise("Invalid set operation in character class")
		}
		v.raise("Invalid character in character class")
	}
	if v.eat2(ampersand, ampersand) {
		for v.currentCodePoint() != ampersand {
			result = v.consumeClassSetOperand()
			if result == nil {
				break
			}
			if !result.mayContainStrings {
				mayContainStrings = false
			}
			if v.eat2(ampersand, ampersand) {
				continue
			}
			return &classResult{mayContainStrings: mayContainStrings}
		}
		v.raise("Invalid character in character class")
	}
	if v.eat2(hyphenMinus, hyphenMinus) {
		for v.consumeClassSetOperand() != nil {
			if v.eat2(hyphenMinus, hyphenMinus) {
				continue
			}
			return &classResult{mayContainStrings: mayContainStrings}
		}
		v.raise("Invalid character in character class")
	}
	return v.consumeClassUnionRight(classResult{mayContainStrings: mayContainStrings})
}

func (v *validator) consumeClassUnionRight(leftResult classResult) *classResult {
	mayContainStrings := leftResult.mayContainStrings
	for {
		start := v.index()
		if v.consumeClassSetCharacter() {
			v.consumeClassSetRangeFromOperator(start)
			continue
		}
		result := v.consumeClassSetOperand()
		if result != nil {
			if result.mayContainStrings {
				mayContainStrings = true
			}
			continue
		}
		break
	}
	return &classResult{mayContainStrings: mayContainStrings}
}

func (v *validator) consumeClassSetRangeFromOperator(start int) bool {
	_ = start // regexpp passes it to onCharacterClassRange
	currentStart := v.index()
	min := v.lastIntValue
	if v.eat(hyphenMinus) {
		if v.consumeClassSetCharacter() {
			max := v.lastIntValue
			if min == -1 || max == -1 {
				v.raise("Invalid character class")
			}
			if min > max {
				v.raise("Range out of order in character class")
			}
			return true
		}
		v.rewind(currentStart)
	}
	return false
}

func (v *validator) consumeClassSetOperand() *classResult {
	if result := v.consumeNestedClass(); result != nil {
		return result
	}
	if result := v.consumeClassStringDisjunction(); result != nil {
		return result
	}
	if v.consumeClassSetCharacter() {
		return &classResult{}
	}
	return nil
}

func (v *validator) consumeNestedClass() *classResult {
	start := v.index()
	if v.eat(leftSquareBracket) {
		negate := v.eat(circumflexAccent)
		result := v.consumeClassContents()
		if !v.eat(rightSquareBracket) {
			v.raise("Unterminated character class")
		}
		if negate && result.mayContainStrings {
			v.raise("Negated character class may contain strings")
		}
		return result
	}
	if v.eat(reverseSolidus) {
		if result := v.consumeCharacterClassEscape(); result != nil {
			return result
		}
		v.rewind(start)
	}
	return nil
}

func (v *validator) consumeClassStringDisjunction() *classResult {
	if v.eat3(reverseSolidus, latinSmallQ, leftCurlyBracket) {
		mayContainStrings := false
		for {
			if v.consumeClassString().mayContainStrings {
				mayContainStrings = true
			}
			if !v.eat(verticalLine) {
				break
			}
		}
		if v.eat(rightCurlyBracket) {
			return &classResult{mayContainStrings: mayContainStrings}
		}
		v.raise("Unterminated class string disjunction")
	}
	return nil
}

func (v *validator) consumeClassString() classResult {
	count := 0
	for v.currentCodePoint() != -1 &&
		v.consumeClassSetCharacter() {
		count++
	}
	return classResult{mayContainStrings: count != 1}
}

func (v *validator) consumeClassSetCharacter() bool {
	start := v.index()
	cp := v.currentCodePoint()
	if cp != v.nextCodePoint() ||
		!isClassSetReservedDoublePunctuatorCharacter(cp) {
		if cp != -1 && !isClassSetSyntaxCharacter(cp) {
			v.lastIntValue = cp
			v.advance()
			return true
		}
	}
	if v.eat(reverseSolidus) {
		if v.consumeCharacterEscape() {
			return true
		}
		if isClassSetReservedPunctuator(v.currentCodePoint()) {
			v.lastIntValue = v.currentCodePoint()
			v.advance()
			return true
		}
		if v.eat(latinSmallB) {
			v.lastIntValue = backspace
			return true
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) eatGroupName() bool {
	if v.eat(lessThanSign) {
		if v.eatRegExpIdentifierName() && v.eat(greaterThanSign) {
			return true
		}
		v.raise("Invalid capture group name")
	}
	return false
}

func (v *validator) eatRegExpIdentifierName() bool {
	if v.eatRegExpIdentifierStart() {
		var b strings.Builder
		b.WriteRune(rune(v.lastIntValue))
		for v.eatRegExpIdentifierPart() {
			b.WriteRune(rune(v.lastIntValue))
		}
		v.lastStrValue = b.String()
		return true
	}
	return false
}

func (v *validator) eatRegExpIdentifierStart() bool {
	start := v.index()
	forceUFlag := !v.unicodeMode && ecmaVersion >= 2020
	cp := v.currentCodePoint()
	v.advance()
	if cp == reverseSolidus &&
		v.eatRegExpUnicodeEscapeSequence(forceUFlag) {
		cp = v.lastIntValue
	} else if forceUFlag &&
		isLeadSurrogate(cp) &&
		isTrailSurrogate(v.currentCodePoint()) {
		cp = combineSurrogatePair(cp, v.currentCodePoint())
		v.advance()
	}
	if isIdentifierStartChar(cp) {
		v.lastIntValue = cp
		return true
	}
	if v.index() != start {
		v.rewind(start)
	}
	return false
}

func (v *validator) eatRegExpIdentifierPart() bool {
	start := v.index()
	forceUFlag := !v.unicodeMode && ecmaVersion >= 2020
	cp := v.currentCodePoint()
	v.advance()
	if cp == reverseSolidus &&
		v.eatRegExpUnicodeEscapeSequence(forceUFlag) {
		cp = v.lastIntValue
	} else if forceUFlag &&
		isLeadSurrogate(cp) &&
		isTrailSurrogate(v.currentCodePoint()) {
		cp = combineSurrogatePair(cp, v.currentCodePoint())
		v.advance()
	}
	if isIdentifierPartChar(cp) {
		v.lastIntValue = cp
		return true
	}
	if v.index() != start {
		v.rewind(start)
	}
	return false
}

func (v *validator) eatCControlLetter() bool {
	start := v.index()
	if v.eat(latinSmallC) {
		if v.eatControlLetter() {
			return true
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) eatZero() bool {
	if v.currentCodePoint() == digitZero &&
		!isDecimalDigit(v.nextCodePoint()) {
		v.lastIntValue = 0
		v.advance()
		return true
	}
	return false
}

func (v *validator) eatControlEscape() bool {
	if v.eat(latinSmallF) {
		v.lastIntValue = formFeed
		return true
	}
	if v.eat(latinSmallN) {
		v.lastIntValue = lineFeed
		return true
	}
	if v.eat(latinSmallR) {
		v.lastIntValue = carriageReturn
		return true
	}
	if v.eat(latinSmallT) {
		v.lastIntValue = characterTabulation
		return true
	}
	if v.eat(latinSmallV) {
		v.lastIntValue = lineTabulation
		return true
	}
	return false
}

func (v *validator) eatControlLetter() bool {
	cp := v.currentCodePoint()
	if isLatinLetter(cp) {
		v.advance()
		v.lastIntValue = cp % 0x20
		return true
	}
	return false
}

func (v *validator) eatRegExpUnicodeEscapeSequence(forceUFlag bool) bool {
	start := v.index()
	uFlag := forceUFlag || v.unicodeMode
	if v.eat(latinSmallU) {
		if (uFlag && v.eatRegExpUnicodeSurrogatePairEscape()) ||
			v.eatFixedHexDigits(4) ||
			(uFlag && v.eatRegExpUnicodeCodePointEscape()) {
			return true
		}
		if v.strict() || uFlag {
			v.raise("Invalid unicode escape")
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) eatRegExpUnicodeSurrogatePairEscape() bool {
	start := v.index()
	if v.eatFixedHexDigits(4) {
		lead := v.lastIntValue
		if isLeadSurrogate(lead) &&
			v.eat(reverseSolidus) &&
			v.eat(latinSmallU) &&
			v.eatFixedHexDigits(4) {
			trail := v.lastIntValue
			if isTrailSurrogate(trail) {
				v.lastIntValue = combineSurrogatePair(lead, trail)
				return true
			}
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) eatRegExpUnicodeCodePointEscape() bool {
	start := v.index()
	if v.eat(leftCurlyBracket) &&
		v.eatHexDigits() &&
		v.eat(rightCurlyBracket) &&
		isValidUnicode(v.lastIntValue) {
		return true
	}
	v.rewind(start)
	return false
}

func (v *validator) eatIdentityEscape() bool {
	cp := v.currentCodePoint()
	if v.isValidIdentityEscape(cp) {
		v.lastIntValue = cp
		v.advance()
		return true
	}
	return false
}

func (v *validator) isValidIdentityEscape(cp int) bool {
	if cp == -1 {
		return false
	}
	if v.unicodeMode {
		return isSyntaxCharacter(cp) || cp == solidus
	}
	if v.strict() {
		return !isIDContinue(cp)
	}
	if v.nFlag {
		return !(cp == latinSmallC || cp == latinSmallK)
	}
	return cp != latinSmallC
}

func (v *validator) eatDecimalEscape() bool {
	v.lastNumValue = 0
	cp := v.currentCodePoint()
	if cp >= digitOne && cp <= digitNine {
		for {
			v.lastNumValue = 10*v.lastNumValue + float64(cp-digitZero)
			v.advance()
			cp = v.currentCodePoint()
			if !(cp >= digitZero && cp <= digitNine) {
				break
			}
		}
		return true
	}
	return false
}

func (v *validator) eatUnicodePropertyValueExpression() *unicodePropertyResult {
	start := v.index()
	if v.eatUnicodePropertyName() && v.eat(equalsSign) {
		key := v.lastStrValue
		if v.eatUnicodePropertyValue() {
			value := v.lastStrValue
			if isValidUnicodeProperty(key, value) {
				return &unicodePropertyResult{key: key, value: value}
			}
			v.raise("Invalid property name")
		}
	}
	v.rewind(start)
	if v.eatLoneUnicodePropertyNameOrValue() {
		nameOrValue := v.lastStrValue
		if isValidUnicodeProperty("General_Category", nameOrValue) {
			return &unicodePropertyResult{key: "General_Category", value: nameOrValue}
		}
		if isValidLoneUnicodeProperty(nameOrValue) {
			return &unicodePropertyResult{key: nameOrValue}
		}
		if v.unicodeSetsMode &&
			isValidLoneUnicodePropertyOfString(nameOrValue) {
			return &unicodePropertyResult{key: nameOrValue, strings: true}
		}
		v.raise("Invalid property name")
	}
	return nil
}

func (v *validator) eatUnicodePropertyName() bool {
	var b strings.Builder
	for isUnicodePropertyNameCharacter(v.currentCodePoint()) {
		b.WriteRune(rune(v.currentCodePoint()))
		v.advance()
	}
	v.lastStrValue = b.String()
	return v.lastStrValue != ""
}

func (v *validator) eatUnicodePropertyValue() bool {
	var b strings.Builder
	for isUnicodePropertyValueCharacter(v.currentCodePoint()) {
		b.WriteRune(rune(v.currentCodePoint()))
		v.advance()
	}
	v.lastStrValue = b.String()
	return v.lastStrValue != ""
}

func (v *validator) eatLoneUnicodePropertyNameOrValue() bool {
	return v.eatUnicodePropertyValue()
}

func (v *validator) eatHexEscapeSequence() bool {
	start := v.index()
	if v.eat(latinSmallX) {
		if v.eatFixedHexDigits(2) {
			return true
		}
		if v.unicodeMode || v.strict() {
			v.raise("Invalid escape")
		}
		v.rewind(start)
	}
	return false
}

func (v *validator) eatDecimalDigits() bool {
	start := v.index()
	v.lastNumValue = 0
	for isDecimalDigit(v.currentCodePoint()) {
		v.lastNumValue = 10*v.lastNumValue + float64(digitToInt(v.currentCodePoint()))
		v.advance()
	}
	return v.index() != start
}

func (v *validator) eatHexDigits() bool {
	start := v.index()
	v.lastIntValue = 0
	for isHexDigit(v.currentCodePoint()) {
		v.lastIntValue = 16*v.lastIntValue + digitToInt(v.currentCodePoint())
		if v.lastIntValue > maxCodePoint+1 {
			// JS numbers do not overflow; keep the value out of the valid range.
			v.lastIntValue = maxCodePoint + 1
		}
		v.advance()
	}
	return v.index() != start
}

func (v *validator) eatLegacyOctalEscapeSequence() bool {
	if v.eatOctalDigit() {
		n1 := v.lastIntValue
		if v.eatOctalDigit() {
			n2 := v.lastIntValue
			if n1 <= 3 && v.eatOctalDigit() {
				v.lastIntValue = n1*64 + n2*8 + v.lastIntValue
			} else {
				v.lastIntValue = n1*8 + n2
			}
		} else {
			v.lastIntValue = n1
		}
		return true
	}
	return false
}

func (v *validator) eatOctalDigit() bool {
	cp := v.currentCodePoint()
	if isOctalDigit(cp) {
		v.advance()
		v.lastIntValue = cp - digitZero
		return true
	}
	v.lastIntValue = 0
	return false
}

func (v *validator) eatFixedHexDigits(length int) bool {
	start := v.index()
	v.lastIntValue = 0
	for i := 0; i < length; i++ {
		cp := v.currentCodePoint()
		if !isHexDigit(cp) {
			v.rewind(start)
			return false
		}
		v.lastIntValue = 16*v.lastIntValue + digitToInt(cp)
		v.advance()
	}
	return true
}

func (v *validator) eatModifiers() bool {
	ate := false
	for isRegularExpressionModifier(v.currentCodePoint()) {
		v.advance()
		ate = true
	}
	return ate
}

func (v *validator) parseModifiers(start int, end int) modifierFlags {
	flags := v.parseFlags(v.reader.s, start, end)
	return modifierFlags{ignoreCase: flags.IgnoreCase, multiline: flags.Multiline, dotAll: flags.DotAll}
}

func (v *validator) parseFlags(source []uint16, start int, end int) Flags {
	var flags Flags
	for i := start; i < end; i++ {
		flag := int(source[i])
		var prop *bool
		switch flag {
		case latinSmallG:
			prop = &flags.Global
		case latinSmallI:
			prop = &flags.IgnoreCase
		case latinSmallM:
			prop = &flags.Multiline
		case latinSmallU:
			if ecmaVersion >= 2015 {
				prop = &flags.Unicode
			}
		case latinSmallY:
			if ecmaVersion >= 2015 {
				prop = &flags.Sticky
			}
		case latinSmallS:
			if ecmaVersion >= 2018 {
				prop = &flags.DotAll
			}
		case latinSmallD:
			if ecmaVersion >= 2022 {
				prop = &flags.HasIndices
			}
		case latinSmallV:
			if ecmaVersion >= 2024 {
				prop = &flags.UnicodeSets
			}
		}
		if prop != nil {
			if *prop {
				v.raiseAt("Duplicated flag '"+fromUTF16(source[i:i+1])+"'", start)
			}
			*prop = true
		} else {
			v.raiseAt("Invalid flag '"+fromUTF16(source[i:i+1])+"'", start)
		}
	}
	return flags
}
