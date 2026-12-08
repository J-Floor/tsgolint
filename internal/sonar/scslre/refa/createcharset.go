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
// Go port of refa 0.12.1 src/js/create-char-set.ts and the character property
// lookup of src/js/property.ts (`getCharacterProperty`): the construction of a
// CharSet equivalent to a JavaScript character class under the given flags,
// including ECMAScript case folding.
//
// Ported symbols: PredefinedCharacterSet, CharSetItem, CreateCharSet,
// getCharacterProperty.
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
//   - The TS iterable of `Char | CharRange | PredefinedCharacterSet` is a slice of
//     CharSetItem values (CharItem, RangeItem, SetItem).
//   - getCharacterProperty has no result cache (the TS caches per property key in
//     module-level maps); each call recomputes the set.
//   - Properties of strings reaching createCharSet throw like the TS
//     `StringPropertyCharacterSet` type exclusion cannot (it is a compile-time error
//     there); v-flag strings are out of scope, see ThrowUnsupported.

package refa

// PredefinedCharacterSet is refa's `PredefinedCharacterSet` (any, digit, property,
// space, word). Kind is "any", "digit", "space", "word" or "property".
type PredefinedCharacterSet struct {
	Kind     string
	Negate   bool
	Key      string
	Value    string
	HasValue bool
	// Strings is `strings: true` of a property of strings.
	Strings bool
}

// CharSetItem is one element of the iterable given to CreateCharSet: a character, a
// range or a predefined set.
type CharSetItem struct {
	set      *PredefinedCharacterSet
	rng      CharRange
	char     Char
	isRange  bool
	isPredef bool
}

// CharItem is a single character.
func CharItem(c Char) CharSetItem { return CharSetItem{char: c} }

// RangeItem is a character range.
func RangeItem(min, max Char) CharSetItem {
	return CharSetItem{rng: CharRange{min, max}, isRange: true}
}

// SetItem is a predefined set.
func SetItem(set PredefinedCharacterSet) CharSetItem {
	return CharSetItem{set: &set, isPredef: true}
}

// CreateCharSet is `JS.createCharSet(chars, flags)`.
func CreateCharSet(chars []CharSetItem, flags Flags) *CharSet {
	// https://tc39.es/ecma262/#sec-runtime-semantics-charactersetmatcher-abstract-operation

	// This works by first adding all characters and ranges to a single ranges array while keeping track of whether
	// added characters/ranges might vary in case (if ignoreCase).
	// If ignoreCase and the ranges might vary in case, the case variations of all characters will be added.

	env := GetCharEnv(flags)

	var ranges []CharRange
	fullCaseCheck := false

	addChar := func(char Char) {
		// We will only add all case variation for the given character if:
		//  1) the regexp has the i flag set.
		//  2) we don't already do a full case check. Since the full case check will add all case variations of this
		//     character anyway, there's no reason to do it here.
		//  3) the given character actually varies in case.
		if env.IgnoreCase && !fullCaseCheck {
			if fold := env.Fold(char); fold != nil {
				// add all case variations
				for _, variation := range fold {
					ranges = append(ranges, CharRange{variation, variation})
				}
				// all case variations also include the given character, so we are done
				return
			}
		}
		ranges = append(ranges, CharRange{char, char})
	}
	addRange := func(r CharRange) {
		if r.Min == r.Max {
			addChar(r.Min)
			return
		}
		if env.IgnoreCase && !fullCaseCheck && !env.CaseVarying().IsDisjointWithRange(r) {
			fullCaseCheck = true
		}
		ranges = append(ranges, r)
	}

	for _, item := range chars {
		switch {
		case item.isPredef:
			set := getPredefinedSet(*item.set, flags, env)
			if set.IsAll() {
				// since all character sets and ranges are combined using union, we can stop here
				return set
			}
			ranges = append(ranges, set.Ranges()...)
		case item.isRange:
			addRange(item.rng)
		default:
			addChar(item.char)
		}
	}

	cs := env.Empty.UnionRanges(ranges)
	if !env.IgnoreCase || !fullCaseCheck {
		// no full case check, so we're done here.
		return cs
	}
	return env.WithCaseVaryingCharacters(cs)
}

func getPredefinedSet(set PredefinedCharacterSet, flags Flags, env *CharEnv) *CharSet {
	switch set.Kind {
	case "any":
		if flags.DotAll {
			return env.All
		}
		return env.NonLineTerminator
	case "digit":
		if set.Negate {
			return env.NonDigit
		}
		return env.Digit
	case "space":
		if set.Negate {
			return env.NonSpace
		}
		return env.Space
	case "word":
		if set.Negate {
			return env.NonWord
		}
		return env.Word
	case "property":
		if set.Strings {
			Throw("The given property %s is a property of strings, which is invalid for 'getCharacterProperty'.", set.Key)
		}
		if !env.Unicode {
			Throw("Unicode property escapes cannot be used without the u flag.")
		}
		return getCharacterProperty(set.Key, set.Value, set.HasValue, set.Negate, env, flags.UnicodeSets)
	}
	Throw("Invalid predefined character set type")
	return nil
}

// getCharacterProperty is `getCharacterProperty(key, value, negated, env, unicodeSets)`
// of src/js/property.ts.
func getCharacterProperty(key, value string, hasValue, negated bool, env *CharEnv, unicodeSets bool) *CharSet {
	if !hasValue && isPropertyOfStrings(key) {
		Throw("The given property %s is a property of strings, which is invalid for 'getCharacterProperty'.", key)
	}
	set := Empty(MaximumUnicode).UnionRanges(propertyRanges(key, value, hasValue))

	if env.IgnoreCase {
		if unicodeSets {
			v := env.WithCaseVaryingCharacters(set)
			if negated {
				return v.Negate()
			}
			return v
		}
		if negated {
			return env.WithCaseVaryingCharacters(set.Negate())
		}
		return env.WithCaseVaryingCharacters(set)
	}
	if negated {
		return set.Negate()
	}
	return set
}
