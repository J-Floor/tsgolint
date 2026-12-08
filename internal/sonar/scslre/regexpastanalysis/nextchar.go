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
// Go port of the `getFirstCharAfter` chain of regexp-ast-analysis 0.7.1
// src/next-char.ts and the CharUnion / inexact set helpers of src/util.ts.
//
// Ported symbols: FirstLookChar, FirstConsumedChar, FirstLookChars (All, Edge,
// ToConsumed), FirstConsumedChars (EmptyConcat, ToLook, Union, Concat, MakeOptional;
// all unexported here), getFirstConsumedChar(After) (unexported) and the exported
// GetFirstCharAfter.
//
// regexp-ast-analysis 0.7.1 is the work of Michael Schmidt (https://github.com/RunDevelopment/regexp-ast-analysis, tag v0.7.1,
// commit 8f743678e4f4ddb3985b92769e3a79271bf0aff9) and is distributed under the MIT License:
//
//	MIT License
//
//	Copyright (c) 2021 Michael Schmidt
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
//   - The `FirstConsumedChar` union (`FirstFullyConsumedChar | FirstPartiallyConsumedChar`)
//     is one struct whose Look is only meaningful if Empty is true.
//   - The generator-fed `concat(chars: Iterable)` is fed by a pull function so that
//     elements after the one that decides the result are still not evaluated (a
//     later element that would throw is never reached, as in TS).
//   - The `exact`/`char` of a character element with strings is not handled (a
//     UnicodeSet here never has strings, so `set.accept.isEmpty` always holds).
//   - Not ported: getFirstConsumedCharAfterWithContributors and the other
//     WithContributors variants, FirstConsumedChars is only the used subset.
//   - Each call of GetFirstConsumedChar / GetFirstCharAfter / GetFirstConsumedCharAfter
//     creates its own ImplOptions (the TS cache is only shared for `Cache` flags,
//     which scslre never passes).

package regexpastanalysis

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
)

// FirstLookChar is `FirstLookChar`.
type FirstLookChar struct {
	// Char is a super set of the first character.
	Char *refa.CharSet
	// Edge: the first character can be the start/end of the string.
	Edge bool
	// Exact: Char is exactly the first character, not just a super set.
	Exact bool
}

// FirstConsumedChar is `FirstConsumedChar` (fully or partially consumed). Look is
// only set if Empty.
type FirstConsumedChar struct {
	Char  *refa.CharSet
	Empty bool
	Exact bool
	Look  FirstLookChar
}

// firstLookCharsAll is `FirstLookChars.all(flags)`.
func firstLookCharsAll(flags refa.Flags) FirstLookChar {
	return FirstLookChar{Char: CharsAll(flags), Exact: true, Edge: true}
}

// firstLookCharsEdge is `FirstLookChars.edge(flags)`.
func firstLookCharsEdge(flags refa.Flags) FirstLookChar {
	return FirstLookChar{Char: CharsEmpty(flags), Exact: true, Edge: true}
}

// firstLookCharsToConsumed is `FirstLookChars.toConsumed(look)`.
func firstLookCharsToConsumed(look FirstLookChar) FirstConsumedChar {
	if !look.Edge && look.Char.IsEmpty() {
		// the given look trivially rejects everything
		return FirstConsumedChar{Char: refa.Empty(look.Char.Maximum()), Exact: true, Empty: false}
	}
	return FirstConsumedChar{Char: refa.Empty(look.Char.Maximum()), Exact: true, Empty: true, Look: look}
}

// inexactCharSet is `InexactCharSet`.
type inexactCharSet struct {
	char  *refa.CharSet
	exact bool
}

// charUnion is `CharUnion`.
type charUnion struct {
	exactChars   *refa.CharSet
	inexactChars *refa.CharSet
}

func newCharUnion(flags refa.Flags) *charUnion {
	return &charUnion{CharsEmpty(flags), CharsEmpty(flags)}
}

func (u *charUnion) char() *refa.CharSet { return u.exactChars.Union(u.inexactChars) }

// exact: the union or an exact superset with an inexact subset will be exact
func (u *charUnion) exact() bool { return u.exactChars.IsSupersetOf(u.inexactChars) }

func (u *charUnion) add(char *refa.CharSet, exact bool) {
	if exact {
		u.exactChars = u.exactChars.Union(char)
	} else {
		u.inexactChars = u.inexactChars.Union(char)
	}
}

func unionInexact(left, right inexactCharSet) inexactCharSet {
	char := left.char.Union(right.char)

	var exact bool
	if left.exact {
		if right.exact {
			exact = true
		} else {
			exact = left.char.IsSupersetOf(right.char)
		}
	} else if right.exact {
		exact = right.char.IsSupersetOf(left.char)
	} else {
		exact = false
	}
	return inexactCharSet{char, exact}
}

func intersectInexact(left, right inexactCharSet) inexactCharSet {
	char := left.char.Intersect(right.char)
	exact := (left.exact && right.exact) || char.IsEmpty()
	return inexactCharSet{char, exact}
}

// firstConsumedCharsEmptyConcat is `FirstConsumedChars.emptyConcat(flags)`.
func firstConsumedCharsEmptyConcat(flags refa.Flags) FirstConsumedChar {
	return FirstConsumedChar{Char: CharsEmpty(flags), Exact: true, Empty: true, Look: firstLookCharsAll(flags)}
}

// toLook is `FirstConsumedChars.toLook(consumed)`.
func toLook(consumed FirstConsumedChar) FirstLookChar {
	if consumed.Empty {
		// We have 2 cases:
		//   (1) (?=a|(?=b))  =>  (?=[ab])
		//   (2) (?=a|(?=b|$))  =>  (?=[ab]|$)
		union := unionInexact(inexactCharSet{consumed.Char, consumed.Exact}, inexactCharSet{consumed.Look.Char, consumed.Look.Exact})
		return FirstLookChar{Char: union.char, Exact: union.exact, Edge: consumed.Look.Edge}
	}
	// It's already in the correct form: (?=a)
	return FirstLookChar{Char: consumed.Char, Exact: consumed.Exact, Edge: false}
}

// firstConsumedCharsUnion is `FirstConsumedChars.union(chars, flags)`.
func firstConsumedCharsUnion(chars []FirstConsumedChar, flags refa.Flags) FirstConsumedChar {
	union := newCharUnion(flags)
	var looks []FirstLookChar

	for _, itemChar := range chars {
		union.add(itemChar.Char, itemChar.Exact)
		if itemChar.Empty {
			looks = append(looks, itemChar.Look)
		}
	}

	if len(looks) > 0 {
		if len(looks) == 1 {
			return FirstConsumedChar{Char: union.char(), Exact: union.exact(), Empty: true, Look: looks[0]}
		}

		// This means that the unioned elements look something like this: (a|(?=g)|b?|x)
		// To union the looks, we can simply use the fact that `(?=a)|(?=b)` == `(?=a|b)`
		lookUnion := newCharUnion(flags)
		edge := false
		for _, look := range looks {
			lookUnion.add(look.Char, look.Exact)
			edge = edge || look.Edge
		}
		return FirstConsumedChar{
			Char: union.char(), Exact: union.exact(), Empty: true,
			Look: FirstLookChar{Char: lookUnion.char(), Exact: lookUnion.exact(), Edge: edge},
		}
	}
	return FirstConsumedChar{Char: union.char(), Exact: union.exact(), Empty: false}
}

// firstConsumedCharsConcat is `FirstConsumedChars.concat(chars, flags)`. next is the
// lazily evaluated iterable: it returns false when the iterable is exhausted.
func firstConsumedCharsConcat(next func() (FirstConsumedChar, bool), flags refa.Flags) FirstConsumedChar {
	union := newCharUnion(flags)
	look := firstLookCharsAll(flags)

	for {
		item, ok := next()
		if !ok {
			break
		}
		itemInexact := inexactCharSet{item.Char, item.Exact}
		inter := intersectInexact(itemInexact, inexactCharSet{look.Char, look.Exact})
		union.add(inter.char, inter.exact)

		if item.Empty {
			// This is the hard case. We need to convert the expression (a|(?=b))(c|(?=d)) into e|(?=f).
			// The look char is always the intersection `D` of b and d and the edge is only accepted if it's
			// accepted by both.
			lookIntersection := intersectInexact(inexactCharSet{look.Char, look.Exact}, inexactCharSet{item.Look.Char, item.Look.Exact})
			look = FirstLookChar{Char: lookIntersection.char, Exact: lookIntersection.exact, Edge: look.Edge && item.Look.Edge}

			if !look.Edge && look.Char.IsEmpty() {
				// The look trivially rejects everything
				return FirstConsumedChar{Char: union.char(), Exact: union.exact(), Empty: false}
			}
		} else {
			return FirstConsumedChar{Char: union.char(), Exact: union.exact(), Empty: false}
		}
	}

	return FirstConsumedChar{Char: union.char(), Exact: union.exact(), Empty: true, Look: look}
}

func sliceIter(items []FirstConsumedChar) func() (FirstConsumedChar, bool) {
	i := 0
	return func() (FirstConsumedChar, bool) {
		if i >= len(items) {
			return FirstConsumedChar{}, false
		}
		i++
		return items[i-1], true
	}
}

// makeOptional is `FirstConsumedChars.makeOptional(consumed)`.
func makeOptional(consumed FirstConsumedChar) FirstConsumedChar {
	return FirstConsumedChar{
		Char: consumed.Char, Exact: consumed.Exact, Empty: true,
		Look: FirstLookChar{Char: refa.All(consumed.Char.Maximum()), Exact: true, Edge: true},
	}
}

// implOptions is `ImplOptions`.
type implOptions struct {
	currentWordBoundaries []*regex.Assertion
	ltrCache              map[regex.Node]FirstConsumedChar
	rtlCache              map[regex.Node]FirstConsumedChar
}

func newImplOptions() *implOptions {
	// We need a cache to avoid an exponential worst case regarding boundary assertions.
	return &implOptions{ltrCache: map[regex.Node]FirstConsumedChar{}, rtlCache: map[regex.Node]FirstConsumedChar{}}
}

func (o *implOptions) isCurrentWordBoundary(element *regex.Assertion) bool {
	for _, e := range o.currentWordBoundaries {
		if e == element {
			return true
		}
	}
	return false
}

func (o *implOptions) pushWordBoundary(element *regex.Assertion) {
	o.currentWordBoundaries = append(o.currentWordBoundaries, element)
}

func (o *implOptions) popWordBoundary() {
	o.currentWordBoundaries = o.currentWordBoundaries[:len(o.currentWordBoundaries)-1]
}

func (o *implOptions) getCached(element regex.Node, dir MatchingDirection) (FirstConsumedChar, bool) {
	if dir == LTR {
		r, ok := o.ltrCache[element]
		return r, ok
	}
	r, ok := o.rtlCache[element]
	return r, ok
}

func (o *implOptions) setCached(element regex.Node, dir MatchingDirection, result FirstConsumedChar) {
	if dir == LTR {
		o.ltrCache[element] = result
	} else {
		o.rtlCache[element] = result
	}
}

func getFirstConsumedCharAlternativesImpl(alternatives []*regex.Alternative, direction MatchingDirection, flags refa.Flags, options *implOptions) FirstConsumedChar {
	chars := make([]FirstConsumedChar, len(alternatives))
	for i, e := range alternatives {
		chars[i] = getFirstConsumedCharImpl(e, direction, flags, options)
	}
	return firstConsumedCharsUnion(chars, flags)
}

func getFirstConsumedCharImpl(element regex.Node, direction MatchingDirection, flags refa.Flags, options *implOptions) FirstConsumedChar {
	result, ok := options.getCached(element, direction)
	if !ok {
		result = getFirstConsumedCharUncachedImpl(element, direction, flags, options)
		options.setCached(element, direction, result)
	}
	return result
}

func getFirstConsumedCharAssertionImpl(element *regex.Assertion, direction MatchingDirection, flags refa.Flags, options *implOptions) FirstConsumedChar {
	// The result for an assertion that (partly) assert for the wrong matching direction.
	misdirectedAssertion := func() FirstConsumedChar {
		return firstLookCharsToConsumed(FirstLookChar{
			Char: CharsAll(flags),
			Edge: true,
			// This is the important part.
			// Since the allowed chars depend on the previous chars, we don't know which will be allowed.
			Exact: false,
		})
	}
	edgeAssertion := func() FirstConsumedChar {
		return firstLookCharsToConsumed(firstLookCharsEdge(flags))
	}
	lineAssertion := func() FirstConsumedChar {
		return firstLookCharsToConsumed(FirstLookChar{Char: CharsLineTerminator(flags), Edge: true, Exact: true})
	}
	wordAssertion := func(negate bool) FirstConsumedChar {
		word := CharsWord(flags)
		char := word
		if negate {
			char = word.Negate()
		}
		return firstLookCharsToConsumed(FirstLookChar{Char: char, Edge: negate, Exact: true})
	}

	switch element.Kind {
	case "word":
		if options.isCurrentWordBoundary(element) {
			// this means that the value of a word boundary assertion depends on itself indirectly.
			// we have to stop the recursion here because infinite recursion is possible otherwise.
			return misdirectedAssertion()
		}
		options.pushWordBoundary(element)
		before := getFirstCharAfterImpl(element, InvertMatchingDirection(direction), flags, options)
		options.popWordBoundary()

		// Remember:
		//   \B == (?<=\w)(?=\w)|(?<!\w)(?!\w)
		//   \b == (?<!\w)(?=\w)|(?<=\w)(?!\w)

		word := CharsWord(flags)

		if before.Edge {
			// this forces our hand a little. Since the previous "character" might be the start/end of
			// the string, we have to enter the alternative that starts with `(?<!\w)`
			if before.Char.IsDisjointWith(word) {
				return wordAssertion(element.Negate)
			}
			// it might be either of the alternatives
			return misdirectedAssertion()
		}
		if before.Char.IsDisjointWith(word) {
			return wordAssertion(element.Negate)
		} else if before.Char.IsSubsetOf(word) {
			return wordAssertion(!element.Negate)
		}
		// it might be either of the alternatives
		return misdirectedAssertion()
	case "end", "start":
		if GetMatchingDirectionFromAssertionKind(element.Kind) == direction {
			if flags.Multiline {
				return lineAssertion()
			}
			return edgeAssertion()
		}
		return misdirectedAssertion()
	case "lookahead", "lookbehind":
		if GetMatchingDirectionFromAssertionKind(element.Kind) == direction {
			if element.Negate {
				// Negation is hard because it throws the idea of exactness on its heads: we can only do
				// _exact_ negation, e.g. single-character negations like `(?!a)` or `(?!a|b|\d)`.

				if HasSomeDescendant(element, func(d regex.Node) bool {
					_, isAssertion := d.(*regex.Assertion)
					return d != regex.Node(element) && isAssertion
				}) {
					return misdirectedAssertion()
				}
				firstChar := getFirstConsumedCharAlternativesImpl(element.Alternatives, direction, flags, options)
				rng := getLengthRangeAlternatives(element.Alternatives, flags)
				if firstChar.Empty {
					// trivially rejecting
					return FirstConsumedChar{Char: CharsEmpty(flags), Empty: false, Exact: true}
				}

				if !firstChar.Exact || rng.Max != 1 {
					// the goal to to convert `(?![a])` to `(?=[^a]|$)` but this negation is only correct
					// if the characters are exact and if the assertion asserts at most one character
					// E.g. `(?![a][b])` == `(?=$|[^a]|[a][^b])`
					return misdirectedAssertion()
				}
				return firstLookCharsToConsumed(FirstLookChar{Char: firstChar.Char.Negate(), Edge: true, Exact: true})
			}
			firstChar := getFirstConsumedCharAlternativesImpl(element.Alternatives, direction, flags, options)
			return firstLookCharsToConsumed(toLook(firstChar))
		}
		return misdirectedAssertion()
	}
	refa.Throw("unexpected assertion kind %s", element.Kind)
	return FirstConsumedChar{}
}

func getFirstConsumedCharUncachedImpl(element regex.Node, direction MatchingDirection, flags refa.Flags, options *implOptions) FirstConsumedChar {
	switch e := element.(type) {
	case *regex.Assertion:
		return getFirstConsumedCharAssertionImpl(e, direction, flags, options)

	case *regex.Character, *regex.CharacterSet, *regex.CharacterClass, *regex.ExpressionCharacterClass:
		set := ToUnicodeSet(element, flags)
		// set.accept is always empty in this port
		return FirstConsumedChar{Char: set.Chars(), Empty: false, Exact: true}

	case *regex.Quantifier:
		if e.Max == 0 {
			return firstConsumedCharsEmptyConcat(flags)
		}
		firstChar := getFirstConsumedCharImpl(e.Element, direction, flags, options)
		if e.Min == 0 {
			return makeOptional(firstChar)
		}
		return firstChar

	case *regex.Alternative:
		elements := e.Elements
		i := 0
		next := func() (FirstConsumedChar, bool) {
			if i >= len(elements) {
				return FirstConsumedChar{}, false
			}
			var el regex.Node
			if direction == RTL {
				el = elements[len(elements)-1-i]
			} else {
				el = elements[i]
			}
			i++
			return getFirstConsumedCharImpl(el, direction, flags, options), true
		}
		return firstConsumedCharsConcat(next, flags)

	case *regex.CapturingGroup:
		return getFirstConsumedCharAlternativesImpl(e.Alternatives, direction, flags, options)
	case *regex.Group:
		return getFirstConsumedCharAlternativesImpl(e.Alternatives, direction, flags, options)

	case *regex.Backreference:
		if IsEmptyBackreference(e, flags) {
			return firstConsumedCharsEmptyConcat(flags)
		}
		resolvedChar := getFirstConsumedCharImpl(resolvedGroup(e), direction, flags, options)

		// the resolved character is only exact if it is only a single character.
		// i.e. /(\w)\1/ here the (\w) will capture exactly any word character, but the \1 can only match
		// one word character and that is the only (\w) matched.
		if resolvedChar.Exact && resolvedChar.Char.Size() > 1 {
			resolvedChar.Exact = false
		}

		if IsStrictBackreference(e) {
			return resolvedChar
		}
		// there is at least one path through which the backreference will (possibly) be replaced with the
		// empty string
		return makeOptional(resolvedChar)
	}
	refa.Throw("unexpected node type %s", element.Type())
	return FirstConsumedChar{}
}

func getFirstConsumedCharAfterImpl(afterThis regex.Node, direction MatchingDirection, flags refa.Flags, options *implOptions) FirstConsumedChar {
	return FollowPaths(
		afterThis,
		"next",
		firstConsumedCharsEmptyConcat(flags),
		FollowOperations[FirstConsumedChar]{
			Join: func(states []FirstConsumedChar, _ MatchingDirection) FirstConsumedChar {
				return firstConsumedCharsUnion(states, flags)
			},
			Enter: func(element regex.Node, state FirstConsumedChar, direction MatchingDirection) FirstConsumedChar {
				first := getFirstConsumedCharImpl(element, direction, flags, options)
				return firstConsumedCharsConcat(sliceIter([]FirstConsumedChar{state, first}), flags)
			},
			ContinueInto: func(regex.Node, FirstConsumedChar, MatchingDirection) bool { return false },
			ContinueAfter: func(_ regex.Node, state FirstConsumedChar, _ MatchingDirection) bool {
				return state.Empty
			},
			ContinueOutside: func(element *regex.Assertion, _ FirstConsumedChar, direction MatchingDirection) bool {
				return GetMatchingDirectionFromAssertionKind(element.Kind) != direction
			},
		},
		direction,
	)
}

// GetFirstCharAfter is `getFirstCharAfter(afterThis, direction, flags)`.
func GetFirstCharAfter(afterThis regex.Node, direction MatchingDirection, flags refa.Flags) FirstLookChar {
	return getFirstCharAfterImpl(afterThis, direction, flags, newImplOptions())
}

func getFirstCharAfterImpl(afterThis regex.Node, direction MatchingDirection, flags refa.Flags, options *implOptions) FirstLookChar {
	return toLook(getFirstConsumedCharAfterImpl(afterThis, direction, flags, options))
}
