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
// Go port of refa 0.12.1 src/js/char-env.ts, src/js/flags.ts and src/js/maximum.ts:
// the predefined character sets (`.`, `\d`, `\s`, `\w` and their negations) and the
// case folding behaviour of the four flag environments (non-Unicode / Unicode, with
// and without the `i` flag).
//
// Ported symbols: Flags, IsFlags, CharEnv, GetCharEnv, WithCaseVaryingCharacters.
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
//   - `CharEnv.charCaseFolding` (used only for string sets of the v flag) is not
//     ported.
//   - The four environments are built lazily with sync.OnceValue instead of at
//     module load; they are immutable afterwards.

package refa

import (
	"slices"
	"sync"
)

// Flags is refa's `UncheckedFlags`.
type Flags struct {
	DotAll      bool
	Global      bool
	HasIndices  bool
	IgnoreCase  bool
	Multiline   bool
	Sticky      bool
	Unicode     bool
	UnicodeSets bool
}

// IsFlags is `JS.isFlags(flags)`: the u and v flags exclude each other.
func IsFlags(flags Flags) bool { return !(flags.Unicode && flags.UnicodeSets) }

// IsUnicodeMode is `flags.unicode || flags.unicodeSets`.
func (f Flags) IsUnicodeMode() bool { return f.Unicode || f.UnicodeSets }

// CharEnv is refa's `CharEnv`.
type CharEnv struct {
	MaxCharacter Char

	All   *CharSet
	Empty *CharSet

	LineTerminator    *CharSet
	NonLineTerminator *CharSet

	Space    *CharSet
	NonSpace *CharSet

	Digit    *CharSet
	NonDigit *CharSet

	Word    *CharSet
	NonWord *CharSet

	IgnoreCase bool
	Unicode    bool

	// caseFolding and caseVarying are only set if IgnoreCase.
	caseFolding *caseFolding
}

// Fold is `env.caseFolding[char]`: all case variations of the char (including itself)
// or nil.
func (env *CharEnv) Fold(c Char) []Char {
	if env.caseFolding == nil {
		return nil
	}
	return env.caseFolding.fold(c)
}

// CaseVarying is `env.caseVarying`.
func (env *CharEnv) CaseVarying() *CharSet { return env.caseFolding.varying }

// WithCaseVaryingCharacters is `env.withCaseVaryingCharacters(cs)`.
func (env *CharEnv) WithCaseVaryingCharacters(cs *CharSet) *CharSet {
	return withCaseVaryingCharacters(cs, env.caseFolding)
}

func withCaseVaryingCharacters(cs *CharSet, folding *caseFolding) *CharSet {
	if cs.IsSupersetOf(folding.varying) {
		// this set already includes all case varying characters
		return cs
	}
	actual := cs.Intersect(folding.varying)
	if actual.IsEmpty() {
		return cs
	}
	seen := map[Char]struct{}{}
	var variations []Char
	for _, r := range actual.Ranges() {
		for i := r.Min; i <= r.Max; i++ {
			for _, v := range folding.fold(i) {
				if _, ok := seen[v]; !ok {
					seen[v] = struct{}{}
					variations = append(variations, v)
				}
			}
		}
	}
	slices.Sort(variations)
	return cs.Union(FromCharacters(cs.Maximum(), variations))
}

var (
	digitRanges = []CharRange{{0x30, 0x39}}
	spaceRanges = []CharRange{
		{0x09, 0x0d}, {0x20, 0x20}, {0xa0, 0xa0}, {0x1680, 0x1680}, {0x2000, 0x200a},
		{0x2028, 0x2029}, {0x202f, 0x202f}, {0x205f, 0x205f}, {0x3000, 0x3000}, {0xfeff, 0xfeff},
	}
	wordRanges           = []CharRange{{0x30, 0x39}, {0x41, 0x5a}, {0x5f, 0x5f}, {0x61, 0x7a}}
	lineTerminatorRanges = []CharRange{{0x0a, 0x0a}, {0x0d, 0x0d}, {0x2028, 0x2029}}
)

func newCharEnv(maximum Char, ignoreCase, unicode bool) *CharEnv {
	empty := Empty(maximum)
	env := &CharEnv{
		MaxCharacter: maximum,
		All:          All(maximum),
		Empty:        empty,
		IgnoreCase:   ignoreCase,
		Unicode:      unicode,
	}
	env.LineTerminator = empty.UnionRanges(lineTerminatorRanges)
	env.NonLineTerminator = env.LineTerminator.Negate()
	env.Space = empty.UnionRanges(spaceRanges)
	env.NonSpace = env.Space.Negate()
	env.Digit = empty.UnionRanges(digitRanges)
	env.NonDigit = env.Digit.Negate()
	env.Word = empty.UnionRanges(wordRanges)
	if ignoreCase {
		if unicode {
			env.caseFolding = unicodeCaseFolding()
			env.Word = withCaseVaryingCharacters(env.Word, env.caseFolding)
		} else {
			env.caseFolding = utf16CaseFolding()
		}
	}
	env.NonWord = env.Word.Negate()
	return env
}

var (
	charEnv   = sync.OnceValue(func() *CharEnv { return newCharEnv(MaximumUTF16, false, false) })
	charEnvI  = sync.OnceValue(func() *CharEnv { return newCharEnv(MaximumUTF16, true, false) })
	charEnvU  = sync.OnceValue(func() *CharEnv { return newCharEnv(MaximumUnicode, false, true) })
	charEnvIU = sync.OnceValue(func() *CharEnv { return newCharEnv(MaximumUnicode, true, true) })
)

// GetCharEnv is `getCharEnv(flags)`.
func GetCharEnv(flags Flags) *CharEnv {
	if flags.Unicode || flags.UnicodeSets {
		if flags.IgnoreCase {
			return charEnvIU()
		}
		return charEnvU()
	}
	if flags.IgnoreCase {
		return charEnvI()
	}
	return charEnv()
}
