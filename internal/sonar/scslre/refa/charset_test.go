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
// Tests ported from refa 0.12.1 tests/char-set.ts ("Basic functionality", "Function
// tests", fromCharacters, "Combinations", "should throw for incompatible sets"), with
// Go-only tests of createCharSet case folding.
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
//   - `commonCharacter`, `compare` and `toRangesString` are not ported, so the
//     assertions that use them are dropped (the same relations are asserted with
//     IsDisjointWith / Intersect / Has).
//   - TS `assert.throws` is a recovered *JSError panic.

package refa

import (
	"fmt"
	"slices"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
)

// charsFromRegex is tests/helper/chars.ts `charsFromRegex`.
func charsFromRegex(t *testing.T, literal string) *CharSet {
	t.Helper()
	ast, err := regex.ParseRegExpLiteral(literal)
	if err != nil {
		t.Fatalf("%s: %v", literal, err)
	}
	return ParseUnicodeSet(ast.Pattern.Alternatives[0].Elements[0], FlagsFromAST(ast.Flags)).Chars()
}

func rangesString(cs *CharSet) string {
	s := ""
	for _, r := range cs.Ranges() {
		if s != "" {
			s += ", "
		}
		if r.Min == r.Max {
			s += fmt.Sprintf("%x", r.Min)
		} else {
			s += fmt.Sprintf("%x..%x", r.Min, r.Max)
		}
	}
	return s
}

func chars(s string) []CharRange {
	var out []CharRange
	for _, c := range s {
		out = append(out, CharRange{Char(c), Char(c)})
	}
	return out
}

func throws(f func()) (thrown bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(*JSError); !ok {
				panic(r)
			}
			thrown = true
		}
	}()
	f()
	return false
}

func TestCharSetBasicFunctionality(t *testing.T) {
	empty := Empty(0xffff)
	for _, c := range []struct {
		title    string
		set      *CharSet
		expected string
	}{
		{"Empty set", empty, ""},
		{"[abc]", empty.UnionRanges(chars("ccbbaa")), "61..63"},
		{"[^abc]", empty.UnionRanges(chars("ccbbaa")).Negate(), "0..60, 64..ffff"},
		{"White spaces", empty.UnionRanges(chars("\n\r\f\t\v \u00a0 \n\r")), "9..d, 20, a0"},
		{"Not white spaces", empty.UnionRanges(chars("\n\r\f\t\v \u00a0 \n\r")).Negate(), "0..8, e..1f, 21..9f, a1..ffff"},
		{"[abc123] & [cdf321]", empty.UnionRanges(chars("abc123")).Intersect(empty.UnionRanges(chars("cdf123"))), "31..33, 63"},
	} {
		if got := rangesString(c.set); got != c.expected {
			t.Errorf("%s: %q, want %q", c.title, got, c.expected)
		}
	}
}

func TestCharSetFunctions(t *testing.T) {
	cs := func(lit string) *CharSet { return charsFromRegex(t, lit) }
	az := CharRange{'a', 'z'}
	for name, cases := range map[string][]bool{
		"size": {
			cs(`/[]/`).Size() == 0, cs(`/[^\s\S]/`).Size() == 0, cs(`/a/`).Size() == 1, cs(`/a/i`).Size() == 2,
			cs(`/\d/`).Size() == 10, cs(`/\w/`).Size() == 10+26+26+1,
		},
		"has": {
			cs(`/a/`).Has('a'), !cs(`/b/`).Has('a'), cs(`/\w/`).Has('a'), !cs(`/\W/`).Has('a'),
		},
		"isSupersetOf": {
			cs(`/a/`).IsSupersetOf(cs(`/a/`)), cs(`/[a-z]/`).IsSupersetOf(cs(`/a/`)),
			cs(`/[a-z]/`).IsSupersetOf(cs(`/[a-z]/`)), cs(`/\w/`).IsSupersetOf(cs(`/[a-z]/`)),
			cs(`/\w/`).IsSupersetOf(cs(`/\d/`)), cs(`/\w/`).IsSupersetOf(cs(`/\w/`)), cs(`/\W/`).IsSupersetOf(cs(`/\W/`)),
			!cs(`/\w/`).IsSupersetOf(cs(`/,/`)), !cs(`/\w/`).IsSupersetOf(cs(`/[,a]/`)),
			!cs(`/\d/`).IsSupersetOf(FromRange(0xffff, az)), cs(`/[a-z]/`).IsSupersetOf(FromRange(0xffff, az)),
			cs(`/\w/`).IsSupersetOf(FromRange(0xffff, az)),
		},
		"isSubsetOf": {
			cs(`/a/`).IsSubsetOf(cs(`/a/`)), cs(`/a/`).IsSubsetOf(cs(`/[a-z]/`)), cs(`/[a-z]/`).IsSubsetOf(cs(`/[a-z]/`)),
			cs(`/[a-z]/`).IsSubsetOf(cs(`/\w/`)), cs(`/\d/`).IsSubsetOf(cs(`/\w/`)), cs(`/\w/`).IsSubsetOf(cs(`/\w/`)),
			cs(`/\W/`).IsSubsetOf(cs(`/\W/`)), !cs(`/,/`).IsSubsetOf(cs(`/\w/`)), !cs(`/[,a]/`).IsSubsetOf(cs(`/\w/`)),
			cs(`/a/`).IsSubsetOf(FromRange(0xffff, az)), !cs(`/\d/`).IsSubsetOf(FromRange(0xffff, az)),
			cs(`/[a-z]/`).IsSubsetOf(FromRange(0xffff, az)), !cs(`/\w/`).IsSubsetOf(FromRange(0xffff, az)),
		},
		"isDisjointWith": {
			cs(`/a/`).IsDisjointWith(cs(`/b/`)), !cs(`/\d/`).IsDisjointWith(cs(`/\w/`)), cs(`/\w/`).IsDisjointWith(cs(`/\W/`)),
			!cs(`/\W/`).IsDisjointWith(cs(`/\W/`)), cs(`/,/`).IsDisjointWith(cs(`/\w/`)), !cs(`/[,a]/`).IsDisjointWith(cs(`/\w/`)),
			!cs(`/a/`).IsDisjointWithRange(az), cs(`/\d/`).IsDisjointWithRange(az), !cs(`/[a-z]/`).IsDisjointWithRange(az),
			cs(`/\W/`).IsDisjointWithRange(az),
		},
	} {
		for i, ok := range cases {
			if !ok {
				t.Errorf("%s case %d", name, i)
			}
		}
	}
}

func TestCharSetFromCharacters(t *testing.T) {
	valid := []Char{1, 2, 3, 5, 6, 9, 10, 11, 17}
	expected := []CharRange{{1, 3}, {5, 6}, {9, 11}, {17, 17}}
	if got := FromCharacters(255, valid).Ranges(); !slices.Equal(got, expected) {
		t.Errorf("simple: %v", got)
	}
	withDuplicates := append(slices.Clone(valid), valid...)
	slices.Sort(withDuplicates)
	if got := FromCharacters(255, withDuplicates).Ranges(); !slices.Equal(got, expected) {
		t.Errorf("with duplicates: %v", got)
	}
	unsorted := slices.Clone(valid)
	slices.Reverse(unsorted)
	if !throws(func() { FromCharacters(255, unsorted) }) {
		t.Error("unsorted should throw")
	}
	if !throws(func() { FromCharacters(8, valid) }) {
		t.Error("maximum should throw")
	}
}

func TestCharSetCombinations(t *testing.T) {
	var names []string
	var sets []*CharSet
	for _, lit := range []string{`/[]/`, `/[\s\S]/`, `/a/`, `/a/i`, `/b/`, `/B/i`, `/c/`, `/C/i`, `/\d/`, `/\w/`, `/,/`,
		`/[\0-\xF7]/`, `/[a-z]/`, `/[,a]/`} {
		names = append(names, lit)
		sets = append(sets, charsFromRegex(t, lit))
	}
	for i, left := range sets {
		for j, right := range sets {
			name := names[i] + " and " + names[j]
			// symmetry
			if left.Equals(right) != right.Equals(left) ||
				!left.Intersect(right).Equals(right.Intersect(left)) ||
				!left.Union(right).Equals(right.Union(left)) ||
				left.IsDisjointWith(right) != right.IsDisjointWith(left) {
				t.Errorf("%s: not symmetric", name)
			}
			// correctness
			if left.IsDisjointWith(right) != left.Intersect(right).IsEmpty() ||
				left.IsSupersetOf(right) != right.Without(left).IsEmpty() ||
				left.IsSubsetOf(right) != left.Without(right).IsEmpty() ||
				!left.Without(right).IsDisjointWith(right) ||
				!left.Without(right).Equals(left.Intersect(right.Negate())) {
				t.Errorf("%s: incorrect", name)
			}
			for _, r := range right.Ranges() {
				if left.IsDisjointWithRange(r) != left.Intersect(FromRange(0xffff, r)).IsEmpty() {
					t.Errorf("%s: IsDisjointWithRange(%v)", name, r)
				}
			}
		}
	}
}

func TestCharSetIncompatible(t *testing.T) {
	a, b := Empty(0xff), Empty(0xffff)
	for name, f := range map[string]func(){
		"a.union(b)":     func() { a.Union(b) },
		"b.union(a)":     func() { b.Union(a) },
		"a.intersect(b)": func() { a.Intersect(b) },
		"b.intersect(a)": func() { b.Intersect(a) },
		"a.without(b)":   func() { a.Without(b) },
		"b.without(a)":   func() { b.Without(a) },
	} {
		if !throws(f) {
			t.Errorf("%s should throw", name)
		}
	}
	// should not throw
	a.Equals(b)
	b.Equals(a)
	a.IsDisjointWith(b)
	b.IsDisjointWith(a)
	a.IsSubsetOf(b)
	b.IsSubsetOf(a)
	a.IsSupersetOf(b)
	b.IsSupersetOf(a)
}

// Go-only: createCharSet case folding in the four flag environments.
func TestCreateCharSetCaseFolding(t *testing.T) {
	for _, c := range []struct {
		literal  string
		expected string
	}{
		{`/k/i`, "4b, 6b"},
		{`/k/iu`, "4b, 6b, 212a"},
		{`/K/iu`, "4b, 6b, 212a"},
		{`/K/i`, "212a"},
		{`/s/iu`, "53, 73, 17f"},
		{`/ſ/i`, "17f"},
		{`/[a-z]/iu`, "41..5a, 61..7a, 17f, 212a"},
		{`/[^k]/iu`, "0..4a, 4c..6a, 6c..2129, 212b..10ffff"},
		{`/\w/iu`, "30..39, 41..5a, 5f, 61..7a, 17f, 212a"},
		{`/\w/i`, "30..39, 41..5a, 5f, 61..7a"},
		{`/./`, "0..9, b..c, e..2027, 202a..ffff"},
		{`/./su`, "0..10ffff"},
	} {
		if got := rangesString(charsFromRegex(t, c.literal)); got != c.expected {
			t.Errorf("%s: %s, want %s", c.literal, got, c.expected)
		}
	}
}
