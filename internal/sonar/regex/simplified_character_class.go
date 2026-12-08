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
// Go translation of SonarJS rules/helpers/regex/simplified-regex-character-class.ts
// (master @ 7d097df4).
// Ported symbols: SimplifiedRegexCharacterClass (constructor, add,
// findIntersections, hasEntryBetween, isRangeEmpty, addRange, put) and its Builder.
//
// The TS file keeps the character class in a persistent red-black tree from the
// npm package functional-red-black-tree 1.0.1 (MIT, Copyright (c) 2013 Mikola
// Lysenko, https://github.com/mikolalysenko/functional-red-black-tree). No code of
// that package is copied: the Go file reimplements the few operations the helper
// uses (begin / next / hasNext, le, gt, find, insert, update, forEach over a key
// range) over a sorted slice. The package's licence is nevertheless reproduced:
//
//	The MIT License (MIT)
//
//	Copyright (c) 2013 Mikola Lysenko
//
//	Permission is hereby granted, free of charge, to any person obtaining a copy
//	of this software and associated documentation files (the "Software"), to deal
//	in the Software without restriction, including without limitation the rights
//	to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
//	copies of the Software, and to permit persons to whom the Software is
//	furnished to do so, subject to the following conditions:
//
//	The above copyright notice and this permission notice shall be included in
//	all copies or substantial portions of the Software.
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
//   - The persistent tree is a sorted slice of (code point, element) entries.
//     Observable behaviour of the tree that the TS relies on is reproduced,
//     including a quirk of the TS: addRange iterates `this.contents.begin` (the
//     tree as it was after the `put`) and, for every matching entry, assigns
//     `this.contents = iterator.update(element)`. `update` is persistent and is
//     computed from the iterator's own (unchanged) tree, so each assignment
//     discards the previous one: only the LAST matching entry is updated. The Go
//     code reproduces this (see addRange); it is verified against the real
//     functional-red-black-tree 1.0.1 in simplified_character_class_test.go.
//   - Elements are regexpp nodes (Node); a nil Node is TS `undefined`.
//   - `String.fromCodePoint(c).toUpperCase()` / `.toLowerCase()` followed by
//     `codePointAt(0)` is the first code point of the JS full case mapping. Go
//     has simple case mappings only (unicode.ToUpper / ToLower, Unicode data of
//     the Go toolchain); the code points whose JS uppercase is several code
//     points (SpecialCasing: sharp s, ligatures, Greek with ypogegrammeni, ...)
//     are in jsUpperFirstOverrides, generated from Node 26 (ICU 78). The mappings
//     of characters added in Unicode 16 and later are the toolchain's.
//   - The TS Builder is a nested class holding the class under construction; it
//     is the unexported type simplifiedRegexCharacterClassBuilder.
//   - `new SimplifiedRegexCharacterClass(flags, element?)` is
//     NewSimplifiedRegexCharacterClass(flags, element...).

package regex

import (
	"slices"
	"sort"
	"unicode"
)

const maxCodePointOfClass = 0x10ffff

// treeEntry is one `codepoint -> element` entry of the tree.
type treeEntry struct {
	key   int
	value Node // nil is TS undefined
}

// SimplifiedRegexCharacterClass is the Go form of `SimplifiedRegexCharacterClass`.
type SimplifiedRegexCharacterClass struct {
	// contents defines the contents of the character class in the following way:
	// for any entry {codepoint -> tree}, all the codepoints from codepoint up to
	// (and excluding) the next entry are in the character class and belong to the
	// given tree. For any entry {codepoint -> nil}, all the codepoints from
	// codepoint up to (and excluding) the next entry are not part of the
	// character class. So a codepoint is contained in this class if and only if
	// the value of `le(codePoint)` is non-nil and the tree returned by it will be
	// the element of the character class which matches that code point.
	// Entries are sorted by key, keys are unique.
	contents []treeEntry
	flags    *Flags
}

// NewSimplifiedRegexCharacterClass is the Go form of the constructor
// `new SimplifiedRegexCharacterClass(flags, element?)`.
func NewSimplifiedRegexCharacterClass(flags *Flags, element ...Node) *SimplifiedRegexCharacterClass {
	c := &SimplifiedRegexCharacterClass{flags: flags}
	if len(element) > 0 && element[0] != nil {
		c.Add(element[0])
	}
	return c
}

// Add is the Go form of `add(element)`.
func (c *SimplifiedRegexCharacterClass) Add(element Node) {
	(&simplifiedRegexCharacterClassBuilder{characters: c}).visit(element)
}

// FindIntersections is the Go form of `findIntersections(that)`.
func (c *SimplifiedRegexCharacterClass) FindIntersections(that *SimplifiedRegexCharacterClass) []Node {
	intersections := []Node{}
	if len(that.contents) == 0 {
		return intersections
	}
	// iter = that.contents.begin; `iter.hasNext` is true while iter is not on the
	// last entry; after iter.next() on the last entry iter is past the end, which
	// the loop never does (it stops on the last entry).
	i := 0
	for ; i < len(that.contents)-1; i++ {
		key, value := that.contents[i].key, that.contents[i].value
		next := that.contents[i+1]
		var to int
		if next.value != nil {
			to = next.key
		} else {
			to = next.key - 1
		}
		if value != nil && c.hasEntryBetween(key, to) {
			intersections = append(intersections, value)
		}
	}
	last := that.contents[i]
	if last.value != nil && c.hasEntryBetween(last.key, maxCodePointOfClass) {
		intersections = append(intersections, last.value)
	}
	return intersections
}

// le is `contents.le(key)`: the index of the entry with the greatest key that is
// less than or equal to key.
func (c *SimplifiedRegexCharacterClass) le(key int) (int, bool) {
	i := sort.Search(len(c.contents), func(i int) bool { return c.contents[i].key > key })
	return i - 1, i > 0
}

// gt is `contents.gt(key)`: the index of the entry with the smallest key greater
// than key.
func (c *SimplifiedRegexCharacterClass) gt(key int) (int, bool) {
	i := sort.Search(len(c.contents), func(i int) bool { return c.contents[i].key > key })
	return i, i < len(c.contents)
}

// find is `contents.find(key)`.
func (c *SimplifiedRegexCharacterClass) find(key int) (int, bool) {
	i := sort.Search(len(c.contents), func(i int) bool { return c.contents[i].key >= key })
	return i, i < len(c.contents) && c.contents[i].key == key
}

func (c *SimplifiedRegexCharacterClass) hasEntryBetween(from int, to int) bool {
	if i, ok := c.le(from); ok && c.contents[i].value != nil {
		return true
	}
	return !c.isRangeEmpty(from+1, to+1)
}

// isRangeEmpty is `contents.forEach(() => (isEmpty = false), from, to)`: the
// keys visited are from <= key < to, and nothing is visited when from >= to.
func (c *SimplifiedRegexCharacterClass) isRangeEmpty(from int, to int) bool {
	if from >= to {
		return true
	}
	i, _ := c.find(from)
	return !(i < len(c.contents) && c.contents[i].key < to)
}

func (c *SimplifiedRegexCharacterClass) addRange(from int, to int, element Node) {
	oldIndex, oldFound := c.le(to)
	var oldEntry treeEntry
	var oldEnd int
	oldEndDefined := false
	if oldFound {
		oldEntry = c.contents[oldIndex]
		if j, ok := c.gt(oldEntry.key); ok {
			oldEnd, oldEndDefined = c.contents[j].key, true
		}
	}
	c.put(from, element)
	// TS: `const iterator = this.contents.begin; while (iterator.key !== undefined)
	// { if (key > from && key <= to && value === undefined) { this.contents =
	// iterator.update(element) } iterator.next() }`. The iterator walks the tree
	// as it is now, and every update is built from that tree, so only the last
	// matching entry ends up updated (see DIVERGENCES).
	lastMatch := -1
	for i, entry := range c.contents {
		if entry.key > from && entry.key <= to && entry.value == nil {
			lastMatch = i
		}
	}
	if lastMatch >= 0 {
		c.contents[lastMatch].value = element
	}
	next := to + 1
	if next <= maxCodePointOfClass {
		if oldFound && oldEntry.value != nil && (!oldEndDefined || oldEnd > next) {
			c.put(next, oldEntry.value)
		} else if _, ok := c.find(next); !ok {
			c.put(next, nil)
		}
	}
}

// put is `put(key, value, tree)` applied to the contents.
func (c *SimplifiedRegexCharacterClass) put(key int, value Node) {
	i, ok := c.find(key)
	if ok {
		c.contents[i].value = value
		return
	}
	c.contents = slices.Insert(c.contents, i, treeEntry{key: key, value: value})
}

// simplifiedRegexCharacterClassBuilder is the nested class `Builder`.
type simplifiedRegexCharacterClassBuilder struct {
	characters *SimplifiedRegexCharacterClass
}

func (b *simplifiedRegexCharacterClassBuilder) visit(element Node) {
	switch e := element.(type) {
	case *Character:
		b.addRange(e.Value, e.Value, e)
	case *CharacterClassRange:
		b.addRange(e.Min.Value, e.Max.Value, e)
	case *CharacterSet:
		b.visitCharacterSet(e)
	}
}

func (b *simplifiedRegexCharacterClassBuilder) visitCharacterSet(characterSet *CharacterSet) {
	switch characterSet.Kind {
	case "digit":
		if characterSet.Negate {
			b.characters.addRange(0x00, codePoint('0')-1, characterSet)
			if b.characters.flags.Unicode {
				b.characters.addRange(codePoint('9')+1, 0xff, characterSet)
			} else {
				b.characters.addRange(codePoint('9')+1, maxCodePointOfClass, characterSet)
			}
		} else {
			b.characters.addRange(codePoint('0'), codePoint('9'), characterSet)
		}
	case "space":
		if characterSet.Negate {
			b.characters.addRange(0x00, codePoint('\t')-1, characterSet)
			b.characters.addRange(
				codePoint('\r')+1,
				codePoint(' ')-1,
				characterSet,
			)
			if b.characters.flags.Unicode {
				b.characters.addRange(codePoint(' ')+1, 0x84, characterSet)
				b.characters.addRange(0x86, 0x9f, characterSet)
				b.characters.addRange(0xa1, 0x167f, characterSet)
				b.characters.addRange(0x1681, 0x1fff, characterSet)
				b.characters.addRange(0x200b, 0x2027, characterSet)
				b.characters.addRange(0x202a, 0x202e, characterSet)
				b.characters.addRange(0x2030, 0x205e, characterSet)
				b.characters.addRange(0x2060, 0x2fff, characterSet)
				b.characters.addRange(0x3001, maxCodePointOfClass, characterSet)
			} else {
				b.characters.addRange(codePoint(' ')+1, maxCodePointOfClass, characterSet)
			}
		} else {
			b.characters.addRange(codePoint('\t'), codePoint('\r'), characterSet)
			b.characters.addRange(codePoint(' '), codePoint(' '), characterSet)
			if b.characters.flags.Unicode {
				b.characters.addRange(0x85, 0x85, characterSet)
				b.characters.addRange(0xa0, 0xa0, characterSet)
				b.characters.addRange(0x1680, 0x1680, characterSet)
				b.characters.addRange(0x2000, 0x200a, characterSet)
				b.characters.addRange(0x2028, 0x2029, characterSet)
				b.characters.addRange(0x202f, 0x202f, characterSet)
				b.characters.addRange(0x205f, 0x205f, characterSet)
				b.characters.addRange(0x3000, 0x3000, characterSet)
			}
		}
	case "word":
		if characterSet.Negate {
			b.characters.addRange(0x00, codePoint('0')-1, characterSet)
			b.characters.addRange(
				codePoint('9')+1,
				codePoint('A')-1,
				characterSet,
			)
			b.characters.addRange(
				codePoint('Z')+1,
				codePoint('_')-1,
				characterSet,
			)
			b.characters.addRange(codePoint('`'), codePoint('`'), characterSet)
			if b.characters.flags.Unicode {
				b.characters.addRange(
					codePoint('z')+1,
					codePoint('\u00b5')-1,
					characterSet,
				)
			} else {
				b.characters.addRange(codePoint('z')+1, maxCodePointOfClass, characterSet)
			}
		} else {
			b.characters.addRange(codePoint('0'), codePoint('9'), characterSet)
			b.characters.addRange(codePoint('A'), codePoint('Z'), characterSet)
			b.characters.addRange(codePoint('_'), codePoint('_'), characterSet)
			b.characters.addRange(codePoint('a'), codePoint('z'), characterSet)
		}
	}
}

func (b *simplifiedRegexCharacterClassBuilder) addRange(from int, to int, element Node) {
	upperCaseFrom := jsUpperFirst(from)
	upperCaseTo := jsUpperFirst(to)
	lowerCaseFrom := jsLowerFirst(upperCaseFrom)
	lowerCaseTo := jsLowerFirst(upperCaseTo)
	if b.characters.flags.IgnoreCase &&
		lowerCaseFrom != upperCaseFrom &&
		lowerCaseTo != upperCaseTo &&
		((isAscii(from) && isAscii(to)) || b.characters.flags.Unicode) {
		b.characters.addRange(upperCaseFrom, upperCaseTo, element)
		b.characters.addRange(lowerCaseFrom, lowerCaseTo, element)
	} else {
		b.characters.addRange(from, to, element)
	}
}

func isAscii(c int) bool {
	return c < 128
}

// codePoint is `this.codePoint(c)` for a one-code-point string.
func codePoint(c rune) int {
	return int(c)
}

// jsUpperFirstOverrides maps the code points whose JS `toUpperCase()` (full case
// mapping, SpecialCasing) is several code points to the first of them, where it
// differs from Go's simple mapping unicode.ToUpper. Read-only.
var jsUpperFirstOverrides = map[int]int{
	0xdf:   0x53,
	0x149:  0x2bc,
	0x1f0:  0x4a,
	0x390:  0x399,
	0x3b0:  0x3a5,
	0x587:  0x535,
	0x1e96: 0x48,
	0x1e97: 0x54,
	0x1e98: 0x57,
	0x1e99: 0x59,
	0x1e9a: 0x41,
	0x1f50: 0x3a5,
	0x1f52: 0x3a5,
	0x1f54: 0x3a5,
	0x1f56: 0x3a5,
	0x1f80: 0x1f08,
	0x1f81: 0x1f09,
	0x1f82: 0x1f0a,
	0x1f83: 0x1f0b,
	0x1f84: 0x1f0c,
	0x1f85: 0x1f0d,
	0x1f86: 0x1f0e,
	0x1f87: 0x1f0f,
	0x1f88: 0x1f08,
	0x1f89: 0x1f09,
	0x1f8a: 0x1f0a,
	0x1f8b: 0x1f0b,
	0x1f8c: 0x1f0c,
	0x1f8d: 0x1f0d,
	0x1f8e: 0x1f0e,
	0x1f8f: 0x1f0f,
	0x1f90: 0x1f28,
	0x1f91: 0x1f29,
	0x1f92: 0x1f2a,
	0x1f93: 0x1f2b,
	0x1f94: 0x1f2c,
	0x1f95: 0x1f2d,
	0x1f96: 0x1f2e,
	0x1f97: 0x1f2f,
	0x1f98: 0x1f28,
	0x1f99: 0x1f29,
	0x1f9a: 0x1f2a,
	0x1f9b: 0x1f2b,
	0x1f9c: 0x1f2c,
	0x1f9d: 0x1f2d,
	0x1f9e: 0x1f2e,
	0x1f9f: 0x1f2f,
	0x1fa0: 0x1f68,
	0x1fa1: 0x1f69,
	0x1fa2: 0x1f6a,
	0x1fa3: 0x1f6b,
	0x1fa4: 0x1f6c,
	0x1fa5: 0x1f6d,
	0x1fa6: 0x1f6e,
	0x1fa7: 0x1f6f,
	0x1fa8: 0x1f68,
	0x1fa9: 0x1f69,
	0x1faa: 0x1f6a,
	0x1fab: 0x1f6b,
	0x1fac: 0x1f6c,
	0x1fad: 0x1f6d,
	0x1fae: 0x1f6e,
	0x1faf: 0x1f6f,
	0x1fb2: 0x1fba,
	0x1fb3: 0x391,
	0x1fb4: 0x386,
	0x1fb6: 0x391,
	0x1fb7: 0x391,
	0x1fbc: 0x391,
	0x1fc2: 0x1fca,
	0x1fc3: 0x397,
	0x1fc4: 0x389,
	0x1fc6: 0x397,
	0x1fc7: 0x397,
	0x1fcc: 0x397,
	0x1fd2: 0x399,
	0x1fd3: 0x399,
	0x1fd6: 0x399,
	0x1fd7: 0x399,
	0x1fe2: 0x3a5,
	0x1fe3: 0x3a5,
	0x1fe4: 0x3a1,
	0x1fe6: 0x3a5,
	0x1fe7: 0x3a5,
	0x1ff2: 0x1ffa,
	0x1ff3: 0x3a9,
	0x1ff4: 0x38f,
	0x1ff6: 0x3a9,
	0x1ff7: 0x3a9,
	0x1ffc: 0x3a9,
	0xfb00: 0x46,
	0xfb01: 0x46,
	0xfb02: 0x46,
	0xfb03: 0x46,
	0xfb04: 0x46,
	0xfb05: 0x53,
	0xfb06: 0x53,
	0xfb13: 0x544,
	0xfb14: 0x544,
	0xfb15: 0x544,
	0xfb16: 0x54e,
	0xfb17: 0x544,
}

// jsUpperFirst is `String.fromCodePoint(c).toUpperCase().codePointAt(0)`.
func jsUpperFirst(c int) int {
	if first, ok := jsUpperFirstOverrides[c]; ok {
		return first
	}
	return int(unicode.ToUpper(rune(c)))
}

// jsLowerFirst is `String.fromCodePoint(c).toLowerCase().codePointAt(0)`.
func jsLowerFirst(c int) int {
	return int(unicode.ToLower(rune(c)))
}
