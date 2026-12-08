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
// Go port of the CharSet class of refa 0.12.1 (src/char-set.ts, src/char-types.ts,
// src/char-base.ts is not needed). A CharSet is an immutable, canonical (sorted,
// non-overlapping, non-adjacent) list of inclusive code point ranges below a maximum.
//
// Ported symbols: CharRange, CharSet (Empty, All, FromCharacters, FromRange,
// FromCharacter, IsEmpty, IsAll, Size, Maximum, Ranges, Equals, Negate, Union,
// UnionRanges, Intersect, Without, Has, IsSupersetOf, IsSubsetOf, IsDisjointWith).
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
//   - The range algorithms are written from the documented semantics of the TS
//     class (sorted merge for union, intersection and difference) rather than
//     copied line by line; the results are identical for canonical inputs, which is
//     the only kind this port creates.
//   - Methods taking `CharSet | CharRange` are split (Union/UnionRanges,
//     IsSupersetOf/IsSupersetOfRange, ...) where the scslre subset needs both forms.
//   - Not ported: toString, toUnicodeString, characters(), compare, resize,
//     commonCharacter, proper super/subset, which analyse() never calls.
//   - TS `RangeError` / `Error` throws become panics of *JSError (see Throw).

package refa

import (
	"fmt"
	"slices"
)

// Char is a UTF-16 code unit or a Unicode code point, depending on the maximum.
type Char = int

// Maximum values of a CharSet (src/js/maximum.ts).
const (
	MaximumUTF16   Char = 0xffff
	MaximumUnicode Char = 0x10ffff
)

// CharRange is an inclusive range of characters.
type CharRange struct {
	Min, Max Char
}

// JSError is a TS `Error`/`RangeError` throw of refa, regexp-ast-analysis or scslre.
// The Go port panics with *JSError where TS throws; scslre.Analyse recovers it.
type JSError struct {
	Message string
	// Unsupported marks the documented subset limits (v-flag string sets) where the
	// TS library would not throw but the Go port cannot continue.
	Unsupported bool
}

func (e *JSError) Error() string { return e.Message }

// Throw panics with a *JSError (TS `throw new Error(message)`).
func Throw(format string, args ...any) {
	panic(&JSError{Message: fmt.Sprintf(format, args...)})
}

// ThrowUnsupported panics with an Unsupported *JSError.
func ThrowUnsupported(format string, args ...any) {
	panic(&JSError{Message: fmt.Sprintf(format, args...), Unsupported: true})
}

// CharSet is refa's `CharSet`.
type CharSet struct {
	maximum Char
	ranges  []CharRange
}

var (
	emptyUTF16   = &CharSet{maximum: MaximumUTF16}
	emptyUnicode = &CharSet{maximum: MaximumUnicode}
	allUTF16     = &CharSet{maximum: MaximumUTF16, ranges: []CharRange{{0, MaximumUTF16}}}
	allUnicode   = &CharSet{maximum: MaximumUnicode, ranges: []CharRange{{0, MaximumUnicode}}}
)

// Empty is `CharSet.empty(maximum)`.
func Empty(maximum Char) *CharSet {
	switch maximum {
	case MaximumUTF16:
		return emptyUTF16
	case MaximumUnicode:
		return emptyUnicode
	}
	return &CharSet{maximum: maximum}
}

// All is `CharSet.all(maximum)`.
func All(maximum Char) *CharSet {
	switch maximum {
	case MaximumUTF16:
		return allUTF16
	case MaximumUnicode:
		return allUnicode
	}
	return &CharSet{maximum: maximum, ranges: []CharRange{{0, maximum}}}
}

// FromCharacters is `CharSet.fromCharacters(maximum, characters)`. The characters
// have to be sorted (duplicates are ignored), as in TS.
func FromCharacters(maximum Char, characters []Char) *CharSet {
	var ranges []CharRange
	for i, c := range characters {
		if i > 0 && c < characters[i-1] {
			panic(&JSError{Message: "The character iterable has to be sorted."})
		}
		if n := len(ranges); n > 0 {
			last := &ranges[n-1]
			if c <= last.Max {
				continue
			}
			if c == last.Max+1 {
				last.Max = c
				continue
			}
		}
		ranges = append(ranges, CharRange{c, c})
	}
	if len(ranges) == 0 {
		return Empty(maximum)
	}
	if last := ranges[len(ranges)-1]; last.Max > maximum {
		Throw("The character iterable contained the char %d but all chars have to be <= maximum=%d.", last.Max, maximum)
	}
	if len(ranges) == 1 && ranges[0].Min == 0 && ranges[0].Max == maximum {
		return All(maximum)
	}
	return &CharSet{maximum: maximum, ranges: ranges}
}

// FromRange is `CharSet.fromRange(maximum, range)`.
func FromRange(maximum Char, r CharRange) *CharSet {
	if r.Max > maximum {
		Throw("The range [min=%d, max=%d] contains characters greater than the maximum=%d.", r.Min, r.Max, maximum)
	}
	return &CharSet{maximum: maximum, ranges: []CharRange{r}}
}

// FromCharacter is `CharSet.fromCharacter(maximum, char)`.
func FromCharacter(maximum Char, c Char) *CharSet {
	if c > maximum {
		Throw("The character %d is greater than the maximum=%d.", c, maximum)
	}
	return &CharSet{maximum: maximum, ranges: []CharRange{{c, c}}}
}

// Maximum is `cs.maximum`.
func (cs *CharSet) Maximum() Char { return cs.maximum }

// Ranges is `cs.ranges`. The slice must not be modified.
func (cs *CharSet) Ranges() []CharRange { return cs.ranges }

// IsEmpty is `cs.isEmpty`.
func (cs *CharSet) IsEmpty() bool { return len(cs.ranges) == 0 }

// IsAll is `cs.isAll`.
func (cs *CharSet) IsAll() bool {
	return len(cs.ranges) == 1 && cs.ranges[0].Min == 0 && cs.ranges[0].Max == cs.maximum
}

// Size is `cs.size`.
func (cs *CharSet) Size() int {
	size := 0
	for _, r := range cs.ranges {
		size += r.Max - r.Min + 1
	}
	return size
}

// Equals is `cs.equals(other)` for a CharSet.
func (cs *CharSet) Equals(other *CharSet) bool {
	if cs == other {
		return true
	}
	return cs.maximum == other.maximum && slices.Equal(cs.ranges, other.ranges)
}

func checkCompatibility(a, b *CharSet) {
	if a.maximum != b.maximum {
		Throw("The maximum of the other set (%d) has to be equal the maximum of this set (%d).", b.maximum, a.maximum)
	}
}

// Negate is `cs.negate()`.
func (cs *CharSet) Negate() *CharSet {
	if len(cs.ranges) == 0 {
		return All(cs.maximum)
	}
	result := make([]CharRange, 0, len(cs.ranges)+1)
	if first := cs.ranges[0]; first.Min > 0 {
		result = append(result, CharRange{0, first.Min - 1})
	}
	for i := 1; i < len(cs.ranges); i++ {
		result = append(result, CharRange{cs.ranges[i-1].Max + 1, cs.ranges[i].Min - 1})
	}
	if last := cs.ranges[len(cs.ranges)-1]; last.Max < cs.maximum {
		result = append(result, CharRange{last.Max + 1, cs.maximum})
	}
	if len(result) == 0 {
		return Empty(cs.maximum)
	}
	return &CharSet{maximum: cs.maximum, ranges: result}
}

// Union is `cs.union(...others)` for CharSets.
func (cs *CharSet) Union(others ...*CharSet) *CharSet {
	ranges := slices.Clone(cs.ranges)
	for _, o := range others {
		checkCompatibility(cs, o)
		ranges = append(ranges, o.ranges...)
	}
	if len(ranges) == len(cs.ranges) {
		return cs
	}
	return &CharSet{maximum: cs.maximum, ranges: optimizeRanges(ranges)}
}

// UnionRanges is `cs.union(ranges)` for an iterable of CharRanges (unsorted allowed).
func (cs *CharSet) UnionRanges(ranges []CharRange) *CharSet {
	merged := slices.Clone(cs.ranges)
	for _, r := range ranges {
		if r.Max > cs.maximum {
			Throw("max=%d has to be <= maximum=%d.", r.Max, cs.maximum)
		}
		merged = append(merged, r)
	}
	return &CharSet{maximum: cs.maximum, ranges: optimizeRanges(merged)}
}

func optimizeRanges(ranges []CharRange) []CharRange {
	slices.SortStableFunc(ranges, func(a, b CharRange) int { return a.Min - b.Min })
	out := ranges[:0:0]
	for _, r := range ranges {
		if n := len(out); n > 0 && r.Min <= out[n-1].Max+1 {
			if r.Max > out[n-1].Max {
				out[n-1].Max = r.Max
			}
			continue
		}
		out = append(out, r)
	}
	return out
}

// Intersect is `cs.intersect(other)` for a CharSet.
func (cs *CharSet) Intersect(other *CharSet) *CharSet {
	checkCompatibility(cs, other)
	a, b := cs.ranges, other.ranges
	var out []CharRange
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		ar, br := a[i], b[j]
		if ar.Max < br.Min {
			i++
			continue
		}
		if br.Max < ar.Min {
			j++
			continue
		}
		out = append(out, CharRange{max(ar.Min, br.Min), min(ar.Max, br.Max)})
		switch {
		case ar.Max < br.Max:
			i++
		case br.Max < ar.Max:
			j++
		default:
			i++
			j++
		}
	}
	if len(out) == 0 {
		return Empty(cs.maximum)
	}
	return &CharSet{maximum: cs.maximum, ranges: out}
}

// Without is `cs.without(other)` for a CharSet.
func (cs *CharSet) Without(other *CharSet) *CharSet {
	checkCompatibility(cs, other)
	a, b := cs.ranges, other.ranges
	var out []CharRange
	i, j := 0, 0
	var ar CharRange
	haveA := i < len(a)
	if haveA {
		ar = a[i]
	}
	for haveA && j < len(b) {
		br := b[j]
		switch {
		case ar.Max < br.Min:
			out = append(out, ar)
			i++
			haveA = i < len(a)
			if haveA {
				ar = a[i]
			}
		case br.Max < ar.Min:
			j++
		default:
			if ar.Min < br.Min {
				out = append(out, CharRange{ar.Min, br.Min - 1})
				if br.Max < ar.Max {
					ar = CharRange{br.Max + 1, ar.Max}
					j++
				} else {
					i++
					haveA = i < len(a)
					if haveA {
						ar = a[i]
					}
				}
			} else if ar.Max > br.Max {
				ar = CharRange{br.Max + 1, ar.Max}
				j++
			} else {
				i++
				haveA = i < len(a)
				if haveA {
					ar = a[i]
				}
			}
		}
	}
	for haveA {
		out = append(out, ar)
		i++
		haveA = i < len(a)
		if haveA {
			ar = a[i]
		}
	}
	if len(out) == 0 {
		return Empty(cs.maximum)
	}
	return &CharSet{maximum: cs.maximum, ranges: out}
}

// Has is `cs.has(character)`.
func (cs *CharSet) Has(c Char) bool {
	lo, hi := 0, len(cs.ranges)
	for lo < hi {
		m := lo + (hi-lo)/2
		r := cs.ranges[m]
		switch {
		case c < r.Min:
			hi = m
		case c > r.Max:
			lo = m + 1
		default:
			return true
		}
	}
	return false
}

// IsSupersetOf is `cs.isSupersetOf(other)` for a CharSet.
func (cs *CharSet) IsSupersetOf(other *CharSet) bool {
	i := 0
	for _, o := range other.ranges {
		for i < len(cs.ranges) && cs.ranges[i].Max < o.Min {
			i++
		}
		if i == len(cs.ranges) || cs.ranges[i].Min > o.Min || cs.ranges[i].Max < o.Max {
			return false
		}
	}
	return true
}

// IsSubsetOf is `cs.isSubsetOf(other)` for a CharSet.
func (cs *CharSet) IsSubsetOf(other *CharSet) bool { return other.IsSupersetOf(cs) }

// IsDisjointWith is `cs.isDisjointWith(other)` for a CharSet.
func (cs *CharSet) IsDisjointWith(other *CharSet) bool {
	a, b := cs.ranges, other.ranges
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case b[j].Max < a[i].Min:
			j++
		case a[i].Max < b[j].Min:
			i++
		default:
			return false
		}
	}
	return true
}

// IsDisjointWithRange is `cs.isDisjointWith(range)` for a CharRange.
func (cs *CharSet) IsDisjointWithRange(r CharRange) bool {
	for _, x := range cs.ranges {
		if x.Max < r.Min {
			continue
		}
		return x.Min > r.Max
	}
	return true
}

func sortedCopy(chars []Char) []Char {
	out := slices.Clone(chars)
	slices.Sort(out)
	return out
}
