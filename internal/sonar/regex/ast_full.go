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
// Go translation of the AST of @eslint-community/regexpp 4.12.4 (src/ast.ts, tag
// v4.12.4, commit 85e5eb27ed8bc11440a8553a4f51728fd191728f), as used by the SonarJS
// rules/helpers/regex/*.ts helpers (master @ 7d097df4).
// Ported symbols: every `AST.*` node of regexpp (RegExpLiteral, Pattern,
// Alternative, Group, CapturingGroup, Assertion, Quantifier, CharacterClass,
// CharacterClassRange, CharacterSet, ExpressionCharacterClass, ClassIntersection,
// ClassSubtraction, ClassStringDisjunction, StringAlternative, Character,
// Backreference, Modifiers, ModifierFlags, Flags).
//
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
//   - TS discriminated unions become Go structs, one per regexpp `type` string:
//     `Assertion` covers EdgeAssertion, WordBoundaryAssertion, LookaheadAssertion
//     and LookbehindAssertion (field Kind: "start", "end", "word", "lookahead",
//     "lookbehind"); `CharacterSet` covers AnyCharacterSet, EscapeCharacterSet and
//     both UnicodePropertyCharacterSet forms (Kind: "any", "digit", "space",
//     "word", "property"); `CharacterClass` covers both character-class forms.
//     Fields that exist only for some kinds are zero for the others.
//   - Node.Type() returns the regexpp `type` string (TS `node.type`), so
//     `switch node.Type()` ports a TS `switch (node.type)`; a Go type switch on the
//     concrete pointer type is the equivalent of the TS narrowing.
//   - `parent` is Node.NodeParent(); the field Parent is nil where TS has `null`
//     (RegExpLiteral, and a Pattern or Flags parsed on their own). It is never a
//     typed nil pointer.
//   - TS `T | null` fields: CapturingGroup.Name (HasName), CharacterSet.Value
//     (HasValue) are a value plus a bool; Group.Modifiers, Modifiers.Remove are
//     nil pointers.
//   - Quantifier.Min / Max are float64 (JS numbers; Max may be math.Inf(1)).
//   - Backreference keeps the representation of the earlier port: RefIsName tells
//     whether `ref` is the string RefName or the number RefNumber, and Resolved is
//     always a slice (one element when Ambiguous is false).
//   - Start, End are UTF-16 offsets into the literal source `/pattern/flags` (the
//     first pattern character is at offset 1), Raw is the Go (UTF-8) string of
//     `source.slice(start, end)`.
//     A lone surrogate inside that slice becomes U+FFFD in Raw (a Go string cannot hold
//     it), while Start and End stay the UTF-16 offsets of the JS source.

package regex

// Node is the Go form of regexpp's `AST.Node`.
type Node interface {
	// Type is regexpp's `node.type`.
	Type() string
	// NodeStart is `node.start`.
	NodeStart() int
	// NodeEnd is `node.end`.
	NodeEnd() int
	// NodeRaw is `node.raw`.
	NodeRaw() string
	// NodeParent is `node.parent`; nil for TS `null`.
	NodeParent() Node

	setParent(parent Node)
}

// Alternation is the Go form of helpers/regex/alternation.ts: a node that has an
// `alternatives` field (Pattern, CapturingGroup, Group, a lookaround Assertion).
// GetAlternatives returns the TS `alternatives` array (nil for an Assertion that
// is not a lookaround).
type Alternation interface {
	Node
	GetAlternatives() []*Alternative
}

// RegExpLiteral is regexpp's `AST.RegExpLiteral`.
type RegExpLiteral struct {
	Start, End int
	Raw        string
	Parent     Node
	Pattern    *Pattern
	Flags      *Flags
}

// Pattern is regexpp's `AST.Pattern`.
type Pattern struct {
	Start, End   int
	Raw          string
	Parent       Node // *RegExpLiteral or nil
	Alternatives []*Alternative
}

// Alternative is regexpp's `AST.Alternative`.
type Alternative struct {
	Start, End int
	Raw        string
	Parent     Node // *CapturingGroup, *Group, *Assertion (lookaround) or *Pattern
	// Elements are Assertion, Backreference, CapturingGroup, Character,
	// CharacterClass, CharacterSet, ExpressionCharacterClass, Group, Quantifier.
	Elements []Node
}

// Group is regexpp's `AST.Group`.
type Group struct {
	Start, End   int
	Raw          string
	Parent       Node // *Alternative or *Quantifier
	Modifiers    *Modifiers
	Alternatives []*Alternative
}

// CapturingGroup is regexpp's `AST.CapturingGroup`.
type CapturingGroup struct {
	Start, End int
	Raw        string
	Parent     Node // *Alternative or *Quantifier
	// Name is the group name; HasName is false for an unnamed group (TS `null`).
	Name         string
	HasName      bool
	Alternatives []*Alternative
	// References are the backreferences that resolve to this group, in pattern
	// order.
	References []*Backreference
}

// Assertion is regexpp's `AST.Assertion` (`type: "Assertion"`).
type Assertion struct {
	Start, End int
	Raw        string
	Parent     Node // *Alternative or *Quantifier
	// Kind is "start" or "end" (EdgeAssertion), "word" (WordBoundaryAssertion),
	// "lookahead" or "lookbehind" (LookaroundAssertion).
	Kind string
	// Negate is set for "word", "lookahead" and "lookbehind".
	Negate bool
	// Alternatives is set for "lookahead" and "lookbehind".
	Alternatives []*Alternative
}

// Quantifier is regexpp's `AST.Quantifier`.
type Quantifier struct {
	Start, End int
	Raw        string
	Parent     Node // *Alternative
	Min        float64
	Max        float64 // can be math.Inf(1)
	Greedy     bool
	// Element is a QuantifiableElement: Backreference, CapturingGroup, Character,
	// CharacterClass, CharacterSet, ExpressionCharacterClass, Group or a lookahead
	// Assertion.
	Element Node
}

// CharacterClass is regexpp's `AST.CharacterClass`.
type CharacterClass struct {
	Start, End  int
	Raw         string
	Parent      Node
	UnicodeSets bool
	Negate      bool
	// Elements are Character, CharacterClassRange, CharacterSet and, with
	// UnicodeSets, ClassStringDisjunction, ExpressionCharacterClass and nested
	// CharacterClass.
	Elements []Node
}

// CharacterClassRange is regexpp's `AST.CharacterClassRange`.
type CharacterClassRange struct {
	Start, End int
	Raw        string
	Parent     Node // *CharacterClass
	Min, Max   *Character
}

// CharacterSet is regexpp's `AST.CharacterSet` (`type: "CharacterSet"`).
type CharacterSet struct {
	Start, End int
	Raw        string
	Parent     Node
	// Kind is "any", "digit", "space", "word" or "property".
	Kind string
	// Negate is set for "digit", "space", "word" and "property".
	Negate bool
	// Strings, Key, Value and HasValue are set for "property"; HasValue is false
	// where TS `value` is null.
	Strings  bool
	Key      string
	Value    string
	HasValue bool
}

// ExpressionCharacterClass is regexpp's `AST.ExpressionCharacterClass`.
type ExpressionCharacterClass struct {
	Start, End int
	Raw        string
	Parent     Node
	Negate     bool
	// Expression is a *ClassIntersection or a *ClassSubtraction.
	Expression Node
}

// ClassIntersection is regexpp's `AST.ClassIntersection`.
type ClassIntersection struct {
	Start, End int
	Raw        string
	Parent     Node // *ClassIntersection or *ExpressionCharacterClass
	Left       Node
	Right      Node
}

// ClassSubtraction is regexpp's `AST.ClassSubtraction`.
type ClassSubtraction struct {
	Start, End int
	Raw        string
	Parent     Node // *ClassSubtraction or *ExpressionCharacterClass
	Left       Node
	Right      Node
}

// ClassStringDisjunction is regexpp's `AST.ClassStringDisjunction`.
type ClassStringDisjunction struct {
	Start, End   int
	Raw          string
	Parent       Node
	Alternatives []*StringAlternative
}

// StringAlternative is regexpp's `AST.StringAlternative`.
type StringAlternative struct {
	Start, End int
	Raw        string
	Parent     Node // *ClassStringDisjunction
	Elements   []*Character
}

// Character is regexpp's `AST.Character`.
type Character struct {
	Start, End int
	Raw        string
	Parent     Node
	Value      int // a code point
}

// Backreference is regexpp's `AST.Backreference`.
type Backreference struct {
	Start, End int
	Raw        string
	Parent     Node // *Alternative or *Quantifier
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

// Modifiers is regexpp's `AST.Modifiers`.
type Modifiers struct {
	Start, End int
	Raw        string
	Parent     Node // *Group
	Add        *ModifierFlags
	Remove     *ModifierFlags
}

// ModifierFlags is regexpp's `AST.ModifierFlags`.
type ModifierFlags struct {
	Start, End int
	Raw        string
	Parent     Node // *Modifiers
	DotAll     bool
	IgnoreCase bool
	Multiline  bool
}

// Flags is regexpp's `AST.Flags`.
type Flags struct {
	Start, End  int
	Raw         string
	Parent      Node // *RegExpLiteral or nil
	Global      bool
	IgnoreCase  bool
	Multiline   bool
	Unicode     bool
	Sticky      bool
	DotAll      bool
	HasIndices  bool
	UnicodeSets bool
}

func (n *RegExpLiteral) Type() string          { return "RegExpLiteral" }
func (n *RegExpLiteral) NodeStart() int        { return n.Start }
func (n *RegExpLiteral) NodeEnd() int          { return n.End }
func (n *RegExpLiteral) NodeRaw() string       { return n.Raw }
func (n *RegExpLiteral) NodeParent() Node      { return n.Parent }
func (n *RegExpLiteral) setParent(parent Node) { n.Parent = parent }

func (n *Pattern) Type() string          { return "Pattern" }
func (n *Pattern) NodeStart() int        { return n.Start }
func (n *Pattern) NodeEnd() int          { return n.End }
func (n *Pattern) NodeRaw() string       { return n.Raw }
func (n *Pattern) NodeParent() Node      { return n.Parent }
func (n *Pattern) setParent(parent Node) { n.Parent = parent }

func (n *Alternative) Type() string          { return "Alternative" }
func (n *Alternative) NodeStart() int        { return n.Start }
func (n *Alternative) NodeEnd() int          { return n.End }
func (n *Alternative) NodeRaw() string       { return n.Raw }
func (n *Alternative) NodeParent() Node      { return n.Parent }
func (n *Alternative) setParent(parent Node) { n.Parent = parent }

func (n *Group) Type() string          { return "Group" }
func (n *Group) NodeStart() int        { return n.Start }
func (n *Group) NodeEnd() int          { return n.End }
func (n *Group) NodeRaw() string       { return n.Raw }
func (n *Group) NodeParent() Node      { return n.Parent }
func (n *Group) setParent(parent Node) { n.Parent = parent }

func (n *CapturingGroup) Type() string          { return "CapturingGroup" }
func (n *CapturingGroup) NodeStart() int        { return n.Start }
func (n *CapturingGroup) NodeEnd() int          { return n.End }
func (n *CapturingGroup) NodeRaw() string       { return n.Raw }
func (n *CapturingGroup) NodeParent() Node      { return n.Parent }
func (n *CapturingGroup) setParent(parent Node) { n.Parent = parent }

func (n *Assertion) Type() string          { return "Assertion" }
func (n *Assertion) NodeStart() int        { return n.Start }
func (n *Assertion) NodeEnd() int          { return n.End }
func (n *Assertion) NodeRaw() string       { return n.Raw }
func (n *Assertion) NodeParent() Node      { return n.Parent }
func (n *Assertion) setParent(parent Node) { n.Parent = parent }

func (n *Quantifier) Type() string          { return "Quantifier" }
func (n *Quantifier) NodeStart() int        { return n.Start }
func (n *Quantifier) NodeEnd() int          { return n.End }
func (n *Quantifier) NodeRaw() string       { return n.Raw }
func (n *Quantifier) NodeParent() Node      { return n.Parent }
func (n *Quantifier) setParent(parent Node) { n.Parent = parent }

func (n *CharacterClass) Type() string          { return "CharacterClass" }
func (n *CharacterClass) NodeStart() int        { return n.Start }
func (n *CharacterClass) NodeEnd() int          { return n.End }
func (n *CharacterClass) NodeRaw() string       { return n.Raw }
func (n *CharacterClass) NodeParent() Node      { return n.Parent }
func (n *CharacterClass) setParent(parent Node) { n.Parent = parent }

func (n *CharacterClassRange) Type() string          { return "CharacterClassRange" }
func (n *CharacterClassRange) NodeStart() int        { return n.Start }
func (n *CharacterClassRange) NodeEnd() int          { return n.End }
func (n *CharacterClassRange) NodeRaw() string       { return n.Raw }
func (n *CharacterClassRange) NodeParent() Node      { return n.Parent }
func (n *CharacterClassRange) setParent(parent Node) { n.Parent = parent }

func (n *CharacterSet) Type() string          { return "CharacterSet" }
func (n *CharacterSet) NodeStart() int        { return n.Start }
func (n *CharacterSet) NodeEnd() int          { return n.End }
func (n *CharacterSet) NodeRaw() string       { return n.Raw }
func (n *CharacterSet) NodeParent() Node      { return n.Parent }
func (n *CharacterSet) setParent(parent Node) { n.Parent = parent }

func (n *ExpressionCharacterClass) Type() string          { return "ExpressionCharacterClass" }
func (n *ExpressionCharacterClass) NodeStart() int        { return n.Start }
func (n *ExpressionCharacterClass) NodeEnd() int          { return n.End }
func (n *ExpressionCharacterClass) NodeRaw() string       { return n.Raw }
func (n *ExpressionCharacterClass) NodeParent() Node      { return n.Parent }
func (n *ExpressionCharacterClass) setParent(parent Node) { n.Parent = parent }

func (n *ClassIntersection) Type() string          { return "ClassIntersection" }
func (n *ClassIntersection) NodeStart() int        { return n.Start }
func (n *ClassIntersection) NodeEnd() int          { return n.End }
func (n *ClassIntersection) NodeRaw() string       { return n.Raw }
func (n *ClassIntersection) NodeParent() Node      { return n.Parent }
func (n *ClassIntersection) setParent(parent Node) { n.Parent = parent }

func (n *ClassSubtraction) Type() string          { return "ClassSubtraction" }
func (n *ClassSubtraction) NodeStart() int        { return n.Start }
func (n *ClassSubtraction) NodeEnd() int          { return n.End }
func (n *ClassSubtraction) NodeRaw() string       { return n.Raw }
func (n *ClassSubtraction) NodeParent() Node      { return n.Parent }
func (n *ClassSubtraction) setParent(parent Node) { n.Parent = parent }

func (n *ClassStringDisjunction) Type() string          { return "ClassStringDisjunction" }
func (n *ClassStringDisjunction) NodeStart() int        { return n.Start }
func (n *ClassStringDisjunction) NodeEnd() int          { return n.End }
func (n *ClassStringDisjunction) NodeRaw() string       { return n.Raw }
func (n *ClassStringDisjunction) NodeParent() Node      { return n.Parent }
func (n *ClassStringDisjunction) setParent(parent Node) { n.Parent = parent }

func (n *StringAlternative) Type() string          { return "StringAlternative" }
func (n *StringAlternative) NodeStart() int        { return n.Start }
func (n *StringAlternative) NodeEnd() int          { return n.End }
func (n *StringAlternative) NodeRaw() string       { return n.Raw }
func (n *StringAlternative) NodeParent() Node      { return n.Parent }
func (n *StringAlternative) setParent(parent Node) { n.Parent = parent }

func (n *Character) Type() string          { return "Character" }
func (n *Character) NodeStart() int        { return n.Start }
func (n *Character) NodeEnd() int          { return n.End }
func (n *Character) NodeRaw() string       { return n.Raw }
func (n *Character) NodeParent() Node      { return n.Parent }
func (n *Character) setParent(parent Node) { n.Parent = parent }

func (n *Backreference) Type() string          { return "Backreference" }
func (n *Backreference) NodeStart() int        { return n.Start }
func (n *Backreference) NodeEnd() int          { return n.End }
func (n *Backreference) NodeRaw() string       { return n.Raw }
func (n *Backreference) NodeParent() Node      { return n.Parent }
func (n *Backreference) setParent(parent Node) { n.Parent = parent }

func (n *Modifiers) Type() string          { return "Modifiers" }
func (n *Modifiers) NodeStart() int        { return n.Start }
func (n *Modifiers) NodeEnd() int          { return n.End }
func (n *Modifiers) NodeRaw() string       { return n.Raw }
func (n *Modifiers) NodeParent() Node      { return n.Parent }
func (n *Modifiers) setParent(parent Node) { n.Parent = parent }

func (n *ModifierFlags) Type() string          { return "ModifierFlags" }
func (n *ModifierFlags) NodeStart() int        { return n.Start }
func (n *ModifierFlags) NodeEnd() int          { return n.End }
func (n *ModifierFlags) NodeRaw() string       { return n.Raw }
func (n *ModifierFlags) NodeParent() Node      { return n.Parent }
func (n *ModifierFlags) setParent(parent Node) { n.Parent = parent }

func (n *Flags) Type() string          { return "Flags" }
func (n *Flags) NodeStart() int        { return n.Start }
func (n *Flags) NodeEnd() int          { return n.End }
func (n *Flags) NodeRaw() string       { return n.Raw }
func (n *Flags) NodeParent() Node      { return n.Parent }
func (n *Flags) setParent(parent Node) { n.Parent = parent }

// GetAlternatives implements Alternation.
func (n *Pattern) GetAlternatives() []*Alternative { return n.Alternatives }

// GetAlternatives implements Alternation.
func (n *Group) GetAlternatives() []*Alternative { return n.Alternatives }

// GetAlternatives implements Alternation.
func (n *CapturingGroup) GetAlternatives() []*Alternative { return n.Alternatives }

// GetAlternatives implements Alternation; it is nil unless n is a lookaround.
func (n *Assertion) GetAlternatives() []*Alternative { return n.Alternatives }
