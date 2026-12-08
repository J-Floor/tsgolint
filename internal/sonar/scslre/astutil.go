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
// Go port of scslre 0.3.0 src/ast-util.ts and the `cachedFn` helper of src/util.ts.
//
// Ported symbols: ConsumedRepeatedChar, concatConsumedRepeatedChars,
// unionConsumedRepeatedChars, assertConsumedRepeatedChar, getConsumedRepeatedChar,
// canReachChild, isStared, cachedFn.
//
// scslre 0.3.0 is the work of Michael Schmidt (https://github.com/RunDevelopment/scslre, tag v0.3.0,
// commit d772d2cb5df4d8d5c435ae39375413ace4d16eab) and is distributed under the MIT License:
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
//   - isCharacterElement / isCharacterQuantifier (unused by analyse()) are not ported.
//   - `unicodeSetToConsumedRepeatedChar` has only the single-character branch: a
//     UnicodeSet never has strings in this port (see refa/unicodeset.go).
//   - concatConsumedRepeatedChars takes a pull function (the TS passes a lazy
//     generator that is only consumed until `assert` and `consume` are both empty).
//   - `charToLiteral` (JS.toLiteral) of util.ts is not ported (report literals are
//     not needed).

package scslre

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
	raa "github.com/typescript-eslint/tsgolint/internal/sonar/scslre/regexpastanalysis"
)

// ConsumedRepeatedChar represents a character `/[char]|(?=[assert])/` (the direction
// of the lookaround may differ).
type ConsumedRepeatedChar struct {
	Consume *refa.CharSet
	Assert  *refa.CharSet
}

func concatConsumedRepeatedChars(next func() (ConsumedRepeatedChar, bool), flags refa.Flags) ConsumedRepeatedChar {
	// Concatenation:
	//
	// The basic idea here is that the concatenation of two characters a and b is their intersection (?=b)a == (?=a)b.
	//
	// (a|(?=c))(b|(?=d)) == ab|a(?=d)|(?=c)b|(?=c)(?=d) == ab|a(?=d)|(?=c)b|(?=(?=d)c)
	//   => (?=b)a|(?=d)a|(?=c)b|(?=(?=d)c) == (?=[bd])a|(?=c)b|(?=(?=d)c)
	consume := raa.CharsEmpty(flags)
	assert := raa.CharsAll(flags)
	for {
		char, ok := next()
		if !ok {
			break
		}
		consume = consume.Intersect(char.Consume.Union(char.Assert)).Union(char.Consume.Intersect(assert))
		assert = assert.Intersect(char.Assert)

		if assert.IsEmpty() && consume.IsEmpty() {
			break
		}
	}
	return ConsumedRepeatedChar{consume, assert}
}

// concatSlice is concatConsumedRepeatedChars over an array (with the TS shortcuts for
// the lengths 0 and 1, which return the same values the loop would).
func concatSlice(chars []ConsumedRepeatedChar, flags refa.Flags) ConsumedRepeatedChar {
	if len(chars) == 0 {
		return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsAll(flags)}
	} else if len(chars) == 1 {
		return chars[0]
	}
	i := 0
	return concatConsumedRepeatedChars(func() (ConsumedRepeatedChar, bool) {
		if i >= len(chars) {
			return ConsumedRepeatedChar{}, false
		}
		i++
		return chars[i-1], true
	}, flags)
}

func unionConsumedRepeatedChars(chars []ConsumedRepeatedChar, flags refa.Flags) ConsumedRepeatedChar {
	return unionConsumedRepeatedCharsWithoutFlags(chars, raa.CharsEmpty(flags))
}

func unionConsumedRepeatedCharsWithoutFlags(chars []ConsumedRepeatedChar, empty *refa.CharSet) ConsumedRepeatedChar {
	if len(chars) == 1 {
		return chars[0]
	}
	// Alternation:
	//
	// (a|(?=c))|(b|(?=d)) == a|b|(?=c)|(?=d) == [ab]|(?=[cd])
	consume := empty
	assert := empty
	for _, other := range chars {
		consume = consume.Union(other.Consume)
		assert = assert.Union(other.Assert)
	}
	return ConsumedRepeatedChar{consume, assert}
}

func assertConsumedRepeatedChar(char ConsumedRepeatedChar) ConsumedRepeatedChar {
	// Assertion:
	//
	// (?=(a|(?=c))) == (?=a|(?=c)) == (?=a|c) == (?=[ac]) == []|(?=[ac])
	return ConsumedRepeatedChar{refa.Empty(char.Consume.Maximum()), char.Consume.Union(char.Assert)}
}

func unicodeSetToConsumedRepeatedChar(unicode *refa.UnicodeSet) ConsumedRepeatedChar {
	empty := refa.Empty(unicode.Chars().Maximum())
	// unicode.accept is always empty in this port: "simple case where we only have to worry about a single char"
	return ConsumedRepeatedChar{unicode.Chars(), empty}
}

func getConsumedRepeatedCharAlternatives(alternatives []*regex.Alternative, flags refa.Flags) ConsumedRepeatedChar {
	chars := make([]ConsumedRepeatedChar, len(alternatives))
	for i, alt := range alternatives {
		chars[i] = getConsumedRepeatedChar(alt, flags)
	}
	return unionConsumedRepeatedChars(chars, flags)
}

func getConsumedRepeatedChar(node regex.Node, flags refa.Flags) ConsumedRepeatedChar {
	switch n := node.(type) {
	case *regex.Alternative:
		i := 0
		return concatConsumedRepeatedChars(func() (ConsumedRepeatedChar, bool) {
			if i >= len(n.Elements) {
				return ConsumedRepeatedChar{}, false
			}
			i++
			return getConsumedRepeatedChar(n.Elements[i-1], flags), true
		}, flags)
	case *regex.Assertion:
		switch n.Kind {
		case "end", "start":
			if flags.Multiline {
				return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsLineTerminator(flags)}
			}
			return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsEmpty(flags)}
		case "word":
			// \b == (?:(?<=\w)(?!\w)|(?<!\w)(?=\w))
			// \B == (?:(?<=\w)(?=\w)|(?<!\w)(?!\w))

			word := raa.CharsWord(flags)
			nonWord := word.Negate()

			for _, direction := range []raa.MatchingDirection{raa.LTR, raa.RTL} {
				after := raa.GetFirstCharAfter(n, direction, flags)
				if !after.Edge {
					if after.Char.IsSubsetOf(word) {
						assert := nonWord
						if n.Negate {
							assert = word
						}
						return ConsumedRepeatedChar{raa.CharsEmpty(flags), assert}
					}
					if after.Char.IsSubsetOf(nonWord) {
						assert := word
						if n.Negate {
							assert = nonWord
						}
						return ConsumedRepeatedChar{raa.CharsEmpty(flags), assert}
					}
				}
			}

			if n.Negate {
				return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsAll(flags)}
			}
			return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsEmpty(flags)}
		case "lookahead", "lookbehind":
			assert := assertConsumedRepeatedChar(getConsumedRepeatedCharAlternatives(n.Alternatives, flags))
			if n.Negate {
				return ConsumedRepeatedChar{raa.CharsEmpty(flags), assert.Assert.Negate()}
			}
			return assert
		}
		refa.Throw("unexpected assertion kind %s", n.Kind)
	case *regex.CapturingGroup:
		return getConsumedRepeatedCharAlternatives(n.Alternatives, flags)
	case *regex.Group:
		return getConsumedRepeatedCharAlternatives(n.Alternatives, flags)
	case *regex.Pattern:
		return getConsumedRepeatedCharAlternatives(n.Alternatives, flags)
	case *regex.Character, *regex.CharacterClass, *regex.CharacterSet, *regex.ExpressionCharacterClass,
		*regex.ClassIntersection, *regex.ClassSubtraction, *regex.ClassStringDisjunction, *regex.StringAlternative:
		return unicodeSetToConsumedRepeatedChar(raa.ToUnicodeSet(node, flags))
	case *regex.Quantifier:
		if n.Max == 0 {
			return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsAll(flags)}
		} else if n.Min == 0 {
			return ConsumedRepeatedChar{getConsumedRepeatedChar(n.Element, flags).Consume, raa.CharsAll(flags)}
		}
		return getConsumedRepeatedChar(n.Element, flags)
	case *regex.RegExpLiteral:
		return getConsumedRepeatedChar(n.Pattern, flags)
	case *regex.Backreference:
		if raa.IsEmptyBackreference(n, flags) {
			return ConsumedRepeatedChar{raa.CharsEmpty(flags), raa.CharsAll(flags)}
		}
		char := getConsumedRepeatedCharAlternativesOfGroup(n, flags)
		if raa.IsStrictBackreference(n) {
			return char
		}
		// potentially empty
		return ConsumedRepeatedChar{char.Consume, raa.CharsAll(flags)}
	case *regex.CharacterClassRange, *regex.Flags:
		refa.Throw("This doesn't make any sense")
	}
	refa.Throw("unexpected node type %s", node.Type())
	return ConsumedRepeatedChar{}
}

// getConsumedRepeatedCharAlternativesOfGroup is `getConsumedRepeatedChar(node.resolved, flags)`.
func getConsumedRepeatedCharAlternativesOfGroup(backreference *regex.Backreference, flags refa.Flags) ConsumedRepeatedChar {
	return getConsumedRepeatedChar(raa.ResolvedGroup(backreference), flags)
}

type reachState int

const (
	reachContinue reachState = iota
	reachFound
	reachStop
)

func canReachChild(parent, child regex.Node, repeatedChar *refa.CharSet, direction raa.MatchingDirection, flags refa.Flags) bool {
	result := raa.FollowPaths(
		parent,
		"enter",
		reachContinue,
		raa.FollowOperations[reachState]{
			Fork: func(s reachState, _ raa.MatchingDirection) reachState { return s },
			Join: func(states []reachState, _ raa.MatchingDirection) reachState {
				every := true
				some := false
				for _, s := range states {
					if s != reachStop {
						every = false
					}
					if s == reachFound {
						some = true
					}
				}
				if every {
					return reachStop
				} else if some {
					return reachFound
				}
				return reachContinue
			},
			Assert: func(s reachState, _ raa.MatchingDirection, a reachState, _ raa.MatchingDirection) reachState {
				if a == reachFound {
					return a
				}
				return s
			},

			ContinueAfter: func(e regex.Node, s reachState, _ raa.MatchingDirection) bool {
				return e != parent && s == reachContinue
			},
			ContinueInto: func(_ regex.Node, s reachState, _ raa.MatchingDirection) bool {
				return s == reachContinue
			},

			Enter: func(element regex.Node, s reachState, _ raa.MatchingDirection) reachState {
				if element == child {
					return reachFound
				}
				return s
			},
			Leave: func(element regex.Node, s reachState, _ raa.MatchingDirection) reachState {
				if s != reachContinue {
					return s
				}

				switch element.(type) {
				case *regex.Assertion, *regex.Backreference, *regex.Character, *regex.CharacterClass,
					*regex.CharacterSet, *regex.ExpressionCharacterClass:
					elementChar := getConsumedRepeatedChar(element, flags)
					combinedChar := elementChar.Consume.Union(elementChar.Assert)
					if repeatedChar.IsSubsetOf(combinedChar) {
						return reachContinue
					}
					return reachStop
				case *regex.CapturingGroup, *regex.Group, *regex.Quantifier:
					return s
				}
				refa.Throw("unexpected element type %s", element.Type())
				return s
			},
		},
		direction,
	)
	return result == reachFound
}

// isStared returns whether the given node is a star quantifier or is under a star
// quantifier.
//
// The search for a star will stop if an assertion or the pattern itself has been
// reached while going up the tree.
func isStared(element regex.Node) bool {
	max := raa.GetEffectiveMaximumRepetition(element)
	if q, ok := element.(*regex.Quantifier); ok {
		max *= q.Max
	}
	return max > 20
}

// cachedFn is scslre's `cachedFn(fn)`.
func cachedFn[I comparable, O any](fn func(I) O) func(I) O {
	cache := map[I]O{}
	return func(input I) O {
		if value, ok := cache[input]; ok {
			return value
		}
		value := fn(input)
		cache[input] = value
		return value
	}
}
