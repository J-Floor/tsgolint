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
// Go port of refa 0.12.1 src/js/unicode-set.ts and src/js/parse-unicode-set.ts
// restricted to sets without strings: a UnicodeSet here is always a CharSet (its
// `accept` string set is always empty).
//
// Ported symbols: UnicodeSet (Empty, FromChars, Chars, Maximum, IsEmpty,
// Union, Intersect, Without, GetLengthRange), ParseUnicodeSet, ParseCharSet.
//
// refa 0.12.1 is the work of Michael Schmidt (https://github.com/RunDevelopment/refa, tag v0.12.1,
// commit f5f918c1914e4a854ffcccd95f7b718e20de2124) and is distributed under the MIT License:
//
//	MIT License
//
//	Copyright (c) 2020 Michael Schmidt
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
//
// DIVERGENCES:
//   - Unicode-sets (v flag) string alternatives are not supported: a
//     ClassStringDisjunction or StringAlternative with other than exactly one
//     character, and every property of strings, panic with an Unsupported *JSError
//     (the TS builds a StringSet there). Single-character `\q{a|b}` alternatives are
//     plain characters and are supported, as in refa. scslre.Analyse turns the
//     panic into "no reports" and also pre-scans the pattern for these constructs.
//   - Because `accept` is always empty, `hasEmptyWord` is false and
//     `getLengthRange` is `{1,1}` or undefined, exactly as for refa's empty
//     StringSet.

package refa

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

// UnicodeSet is refa's `UnicodeSet` without strings.
type UnicodeSet struct {
	chars *CharSet
}

// EmptyUnicodeSet is `UnicodeSet.empty(maximum)`.
func EmptyUnicodeSet(maximum Char) *UnicodeSet { return &UnicodeSet{Empty(maximum)} }

// UnicodeSetFromChars is `UnicodeSet.fromChars(chars)`.
func UnicodeSetFromChars(chars *CharSet) *UnicodeSet { return &UnicodeSet{chars} }

// Chars is `set.chars`.
func (u *UnicodeSet) Chars() *CharSet { return u.chars }

// Maximum is `set.maximum`.
func (u *UnicodeSet) Maximum() Char { return u.chars.Maximum() }

// IsEmpty is `set.isEmpty`.
func (u *UnicodeSet) IsEmpty() bool { return u.chars.IsEmpty() }

// Union is `set.union(...others)`.
func (u *UnicodeSet) Union(others ...*UnicodeSet) *UnicodeSet {
	chars := u.chars
	for _, o := range others {
		chars = chars.Union(o.chars)
	}
	return &UnicodeSet{chars}
}

// Intersect is `set.intersect(other)`.
func (u *UnicodeSet) Intersect(other *UnicodeSet) *UnicodeSet {
	return &UnicodeSet{u.chars.Intersect(other.chars)}
}

// Without is `set.without(other)`.
func (u *UnicodeSet) Without(other *UnicodeSet) *UnicodeSet {
	return &UnicodeSet{u.chars.Without(other.chars)}
}

// GetLengthRange is `set.getLengthRange()`; ok is false for TS `undefined`.
func (u *UnicodeSet) GetLengthRange() (min, max int, ok bool) {
	if u.chars.IsEmpty() {
		return 0, 0, false
	}
	return 1, 1, true
}

func flagsOf(f *regex.Flags) Flags {
	return Flags{
		DotAll: f.DotAll, Global: f.Global, HasIndices: f.HasIndices, IgnoreCase: f.IgnoreCase,
		Multiline: f.Multiline, Sticky: f.Sticky, Unicode: f.Unicode, UnicodeSets: f.UnicodeSets,
	}
}

// FlagsFromAST converts regexpp's `AST.Flags` to refa's Flags.
func FlagsFromAST(f *regex.Flags) Flags { return flagsOf(f) }

// ParseUnicodeSet is `JS.parseUnicodeSet(element, flags)`.
func ParseUnicodeSet(element regex.Node, flags Flags) *UnicodeSet {
	if !flags.UnicodeSets {
		switch e := element.(type) {
		case *regex.ExpressionCharacterClass, *regex.ClassIntersection, *regex.ClassSubtraction,
			*regex.ClassStringDisjunction, *regex.StringAlternative:
			Throw("Invalid flags. The AST contains elements exclusive to Unicode-sets mode even though the `v` flag is not set.")
		case *regex.CharacterClass:
			if e.UnicodeSets {
				Throw("Invalid flags. The AST contains elements exclusive to Unicode-sets mode even though the `v` flag is not set.")
			}
		case *regex.CharacterSet:
			if e.Kind == "property" && e.Strings {
				Throw("Invalid flags. The AST contains elements exclusive to Unicode-sets mode even though the `v` flag is not set.")
			}
		}
		return UnicodeSetFromChars(ParseCharSet(element, flags))
	}
	if cc, ok := element.(*regex.CharacterClass); ok && !cc.UnicodeSets {
		Throw("Invalid flags. The AST contains elements exclusive to non-Unicode-sets mode even though the `v` flag is set.")
	}
	return compileElement(element, flags)
}

func compileElement(element regex.Node, flags Flags) *UnicodeSet {
	switch e := element.(type) {
	case *regex.Character:
		return UnicodeSetFromChars(createCharSetFromChar(e.Value, flags))
	case *regex.CharacterClassRange:
		return UnicodeSetFromChars(CreateCharSet([]CharSetItem{RangeItem(e.Min.Value, e.Max.Value)}, flags))
	case *regex.CharacterSet:
		if e.Kind == "property" && e.Strings {
			ThrowUnsupported("Properties of strings (\\p{%s} with the v flag) are not supported.", e.Key)
		}
		return UnicodeSetFromChars(CreateCharSet([]CharSetItem{SetItem(predefinedFromAST(e))}, flags))
	case *regex.CharacterClass:
		chars := compileClassElement(e.Elements, flags)
		if !e.Negate {
			return chars
		}
		// negate (the accept set is always empty here)
		return UnicodeSetFromChars(chars.chars.Negate())
	case *regex.ClassIntersection:
		left := compileElement(e.Left, flags)
		right := compileElement(e.Right, flags)
		return left.Intersect(right)
	case *regex.ClassSubtraction:
		left := compileElement(e.Left, flags)
		right := compileElement(e.Right, flags)
		return left.Without(right)
	case *regex.ExpressionCharacterClass:
		expr := compileElement(e.Expression, flags)
		if !e.Negate {
			return expr
		}
		return UnicodeSetFromChars(expr.chars.Negate())
	case *regex.ClassStringDisjunction:
		env := GetCharEnv(flags)
		var chars []CharSetItem
		for _, alternative := range e.Alternatives {
			if len(alternative.Elements) != 1 {
				ThrowUnsupported("String alternatives of \\q{...} with other than one character are not supported.")
			}
			chars = append(chars, CharItem(alternative.Elements[0].Value))
		}
		charSet := env.Empty
		if len(chars) > 0 {
			charSet = CreateCharSet(chars, flags)
		}
		if env.IgnoreCase {
			charSet = env.WithCaseVaryingCharacters(charSet)
		}
		return UnicodeSetFromChars(charSet)
	case *regex.StringAlternative:
		if len(e.Elements) != 1 {
			ThrowUnsupported("String alternatives with other than one character are not supported.")
		}
		return UnicodeSetFromChars(charCaseFoldingToCharSet(e.Elements[0].Value, flags))
	}
	Throw("Unsupported element")
	return nil
}

func compileClassElement(elements []regex.Node, flags Flags) *UnicodeSet {
	empty := EmptyUnicodeSet(MaximumUnicode)

	if len(elements) == 0 {
		return empty
	} else if len(elements) == 1 {
		return compileElement(elements[0], flags)
	}

	var singleChars []CharSetItem
	var withStrings []*UnicodeSet

	for _, e := range elements {
		switch e := e.(type) {
		case *regex.Character:
			singleChars = append(singleChars, CharItem(e.Value))
		case *regex.CharacterClassRange:
			singleChars = append(singleChars, RangeItem(e.Min.Value, e.Max.Value))
		case *regex.CharacterSet:
			if e.Kind == "property" && e.Strings {
				withStrings = append(withStrings, compileElement(e, flags))
			} else {
				singleChars = append(singleChars, SetItem(predefinedFromAST(e)))
			}
		default:
			withStrings = append(withStrings, compileElement(e, flags))
		}
	}

	chars := UnicodeSetFromChars(CreateCharSet(singleChars, flags))
	if len(withStrings) == 0 {
		return chars
	}
	withStrings = append(withStrings, chars)
	return empty.Union(withStrings...)
}

func predefinedFromAST(e *regex.CharacterSet) PredefinedCharacterSet {
	return PredefinedCharacterSet{
		Kind: e.Kind, Negate: e.Negate, Key: e.Key, Value: e.Value, HasValue: e.HasValue, Strings: e.Strings,
	}
}

// ParseCharSet is `JS.parseCharSet(element, flags)`.
func ParseCharSet(element regex.Node, flags Flags) *CharSet {
	switch e := element.(type) {
	case *regex.Character:
		// e.g. a
		return createCharSetFromChar(e.Value, flags)
	case *regex.CharacterClassRange:
		return CreateCharSet([]CharSetItem{RangeItem(e.Min.Value, e.Max.Value)}, flags)
	case *regex.CharacterSet:
		// e.g. \w
		return CreateCharSet([]CharSetItem{SetItem(predefinedFromAST(e))}, flags)
	case *regex.CharacterClass:
		// e.g. [^a-f\s]
		items := make([]CharSetItem, 0, len(e.Elements))
		for _, c := range e.Elements {
			switch c := c.(type) {
			case *regex.Character:
				items = append(items, CharItem(c.Value))
			case *regex.CharacterClassRange:
				items = append(items, RangeItem(c.Min.Value, c.Max.Value))
			case *regex.CharacterSet:
				items = append(items, SetItem(predefinedFromAST(c)))
			default:
				Throw("Unsupported element")
			}
		}
		characters := CreateCharSet(items, flags)
		if e.Negate {
			return characters.Negate()
		}
		return characters
	}
	Throw("Unsupported element")
	return nil
}

func createCharSetFromChar(char Char, flags Flags) *CharSet {
	env := GetCharEnv(flags)
	if env.IgnoreCase {
		if eqClass := env.Fold(char); eqClass != nil {
			return FromCharacters(env.MaxCharacter, sortedCopy(eqClass))
		}
	}
	return FromCharacter(env.MaxCharacter, char)
}

// charCaseFoldingToCharSet is `env.charCaseFolding.toCharSet(char)`.
func charCaseFoldingToCharSet(char Char, flags Flags) *CharSet {
	env := GetCharEnv(flags)
	if env.IgnoreCase {
		if folding := env.Fold(char); folding != nil {
			return FromCharacters(env.MaxCharacter, sortedCopy(folding))
		}
	}
	return FromCharacter(env.MaxCharacter, char)
}
