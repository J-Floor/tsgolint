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
// Go port of the Unicode data access of refa 0.12.1 (src/js/unicode/index.ts and the
// lookups of src/js/property.ts, src/js/char-case-folding.ts). The data itself is
// either taken from Go's `unicode` package (General_Category, Script; Unicode 15.0.0,
// the version refa 0.12.1 ships) or generated from refa's own data files by
// generate/gen_unicode.mjs into unicode_data_gen.go (Binary_Property,
// Script_Extensions, aliases, case folding).
//
// Ported symbols: the Alias lookups, General_Category / Script / Script_Extensions /
// Binary_Property range access, UnicodeCaseFolding, UnicodeCaseVarying,
// UTF16CaseFolding, UTF16CaseVarying.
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
//   - General_Category and Script ranges come from Go's `unicode` package instead of
//     refa's data files; unicode_data_test.go compares them with refa's data through
//     checksums (a Go toolchain with another Unicode version fails that test).
//     refa's Other is Go's C plus Cn (Cased_Letter is LC, Unassigned is Cn).
//   - Properties of strings (RGI_Emoji, ...) are not available: they are only
//     recognised by name and rejected with an Unsupported error (v-flag strings are
//     out of scope).
//   - Lookups use refa's alias tables with Go map lookups; JS `key in Alias.X` is
//     also true for inherited Object properties (`constructor`, `toString`, ...), a
//     case regexpp's own property validation never lets through.

package refa

import (
	"slices"
	"sync"
	"unicode"
)

// flatRanges converts the generated flat min,max pairs to CharRanges.
func flatRanges(flat []int32) []CharRange {
	out := make([]CharRange, 0, len(flat)/2)
	for i := 0; i+1 < len(flat); i += 2 {
		out = append(out, CharRange{Char(flat[i]), Char(flat[i+1])})
	}
	return out
}

// rangeTableRanges expands a Go RangeTable into canonical CharRanges.
func rangeTableRanges(tables ...*unicode.RangeTable) []CharRange {
	var ranges []CharRange
	add := func(lo, hi, stride Char) {
		if stride == 1 {
			ranges = append(ranges, CharRange{lo, hi})
			return
		}
		for c := lo; c <= hi; c += stride {
			ranges = append(ranges, CharRange{c, c})
		}
	}
	for _, t := range tables {
		for _, r := range t.R16 {
			add(Char(r.Lo), Char(r.Hi), Char(r.Stride))
		}
		for _, r := range t.R32 {
			add(Char(r.Lo), Char(r.Hi), Char(r.Stride))
		}
	}
	return Empty(MaximumUnicode).UnionRanges(ranges).Ranges()
}

// lazySets is a read-only map of lazily computed (and then shared) Unicode sets.
type lazySets map[string]func() []CharRange

func newLazySets[V any](data map[string]V, ranges func(name string, v V) []CharRange) lazySets {
	m := make(lazySets, len(data))
	for name, v := range data {
		m[name] = sync.OnceValue(func() []CharRange { return ranges(name, v) })
	}
	return m
}

var (
	binaryPropertySets = newLazySets(binaryPropertyData, func(_ string, v []int32) []CharRange { return flatRanges(v) })
	scriptExtSets      = newLazySets(scriptExtensionsData, func(_ string, v []int32) []CharRange { return flatRanges(v) })
	scriptSets         = newLazySets(scriptChecksumNames(), func(name string, _ struct{}) []CharRange {
		return rangeTableRanges(unicode.Scripts[name])
	})
	generalCategorySets = newLazySets(generalCategoryNames(), func(name string, _ struct{}) []CharRange {
		return generalCategoryRanges(name)
	})
)

func scriptChecksumNames() map[string]struct{} {
	m := make(map[string]struct{}, len(refaScriptChecksum))
	for name := range refaScriptChecksum {
		m[name] = struct{}{}
	}
	return m
}

func generalCategoryNames() map[string]struct{} {
	m := make(map[string]struct{}, len(refaGeneralCategoryChecksum))
	for name := range refaGeneralCategoryChecksum {
		m[name] = struct{}{}
	}
	return m
}

// generalCategoryRanges returns the General_Category value with the given canonical
// (long) name from Go's unicode tables.
func generalCategoryRanges(canonical string) []CharRange {
	single := func(short string) *unicode.RangeTable {
		t, ok := unicode.Categories[short]
		if !ok {
			panic("unicode.Categories misses " + short)
		}
		return t
	}
	if canonical == "Other" {
		// refa's Other (C) includes the unassigned code points (Cn); Go's "C" may not.
		return rangeTableRanges(single("C"), single("Cn"))
	}
	return rangeTableRanges(single(generalCategoryShortName[canonical]))
}

// propertyRanges is `getPropertyRanges(key, value)` of src/js/property.ts for
// properties that are not properties of strings. hasValue is false for a lone name.
func propertyRanges(key, value string, hasValue bool) []CharRange {
	if !hasValue {
		if name, ok := aliasBinaryProperty[key]; ok {
			return binaryPropertySets[name]()
		} else if name, ok := aliasGeneralCategory[key]; ok {
			return generalCategorySets[name]()
		}
		Throw("Unknown lone Unicode property name or value %s.", key)
	}
	keyName, ok := aliasNonBinaryProperty[key]
	if !ok {
		Throw("Unknown Unicode property name %s.", key)
	}
	switch keyName {
	case "General_Category":
		valueName, ok := aliasGeneralCategory[value]
		if !ok {
			Throw("Unknown Unicode property value %s for the name %s.", value, key)
		}
		return generalCategorySets[valueName]()
	case "Script", "Script_Extensions":
		valueName, ok := aliasScriptAndScriptExtensions[value]
		if !ok {
			Throw("Unknown Unicode property value %s for the name %s.", value, key)
		}
		if keyName == "Script" {
			return scriptSets[valueName]()
		}
		return scriptExtSets[valueName]()
	}
	panic("unreachable")
}

// isPropertyOfStrings is `key in Alias.Binary_Property_Of_String`.
func isPropertyOfStrings(key string) bool {
	_, ok := aliasBinaryPropertyOfString[key]
	return ok
}

// caseFolding is a case folding table: every character with case variations maps to
// its whole equivalence class (which includes the character), plus the set of all
// those characters (`...CaseVarying`).
type caseFolding struct {
	classes map[Char][]Char
	varying *CharSet
}

func (t *caseFolding) fold(c Char) []Char { return t.classes[c] }

func buildCaseFolding(maximum Char, classes [][]int32) *caseFolding {
	t := &caseFolding{classes: map[Char][]Char{}}
	var chars []Char
	for _, cls := range classes {
		members := make([]Char, len(cls))
		for i, c := range cls {
			members[i] = Char(c)
			t.classes[Char(c)] = members
			chars = append(chars, Char(c))
		}
	}
	slices.Sort(chars)
	t.varying = FromCharacters(maximum, chars)
	return t
}

var (
	unicodeCaseFolding = sync.OnceValue(func() *caseFolding {
		return buildCaseFolding(MaximumUnicode, unicodeCaseFoldingClasses)
	})
	utf16CaseFolding = sync.OnceValue(func() *caseFolding {
		return buildCaseFolding(MaximumUTF16, utf16CaseFoldingClasses)
	})
)
