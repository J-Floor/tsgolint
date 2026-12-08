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
// Go port of scslre 0.3.0 src/index.ts: `analyse(literal)`, restricted to what the
// SonarJS rules S5852 (slow-regex) and S8786 (super-linear-regex) read, the `type`
// and `exponential` flag of each report.
//
// Ported symbols: Report, Result, Options (AssumeRejectingSuffix), Analyse.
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
//   - Only the analysis is ported. The report's `character.pick`, `character.literal`
//     (Words.pickMostReadableCharacter, JS.toLiteral), `fix()` (src/fix/*), the
//     `literal` / `parsed` result fields and the maxReports / reportTypes options
//     are not ported. In TS `toReportCharacter` runs inside analyse; if
//     `pickMostReadableCharacter`/`toLiteral` ever threw, the TS would skip the whole
//     regex, which Go does not mirror (never observed).
//   - Input is the regexpp AST literal (the `else` branch of the TS `parse`); parsing
//     a `{source, flags}` literal is the caller's job (regex.ParseRegExpLiteral).
//   - Analyse returns an error where TS throws (every `throw` of scslre, regexp-ast-analysis
//     and refa is a panic of *refa.JSError recovered here; other panics are bugs and
//     propagate). The SonarJS rules wrap the call in try/catch and skip the regex.
//   - Regexes using the v flag with strings (a property of strings such as
//     \p{RGI_Emoji}, or a \q{...} alternative of other than one character) are not
//     analysed: Analyse returns ErrUnsupportedStrings and no reports. TS analyses them
//     with refa's DFA-backed StringSet.
//   - The report keeps the vulnerable character set (`character.set`) for tests.

package scslre

import (
	"errors"
	"math"

	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
	raa "github.com/typescript-eslint/tsgolint/internal/sonar/scslre/regexpastanalysis"
)

// ErrUnsupportedStrings is returned for v-flag patterns with string sets, which this
// port does not analyse.
var ErrUnsupportedStrings = errors.New("scslre: v-flag string sets are not supported")

// Report types.
const (
	TypeTrade = "Trade"
	TypeSelf  = "Self"
	TypeMove  = "Move"
)

// Report is scslre's `Report` (TradeReport, SelfReport or MoveReport).
type Report struct {
	// Type is "Trade", "Self" or "Move".
	Type string
	// Exponential is whether the polynomial backtracking of this report causes exponential backtracking.
	Exponential bool
	// Character is `character.set`: a non-empty set of characters that can be repeated to cause super-linear runtime.
	Character *refa.CharSet
	// StartQuant and EndQuant are set for a Trade report.
	StartQuant, EndQuant *regex.Quantifier
	// Quant is set for a Self and a Move report; ParentQuant for a Self report.
	Quant, ParentQuant *regex.Quantifier
}

// Result is scslre's `AnalysisResult` (reports only).
type Result struct {
	Reports []Report
}

// Options is scslre's `AnalysisOptions` (assumeRejectingSuffix only).
type Options struct {
	// AssumeRejectingSuffix: whether the analyser is allowed to assume that a rejecting suffix can always be found.
	AssumeRejectingSuffix bool
}

// Analyse is `analyse(literal, options)` for an already parsed literal. It returns a
// non-nil error where the TS throws, and ErrUnsupportedStrings for the documented
// v-flag subset limit; the result is nil then.
func Analyse(literal *regex.RegExpLiteral, options Options) (result *Result, err error) {
	defer func() {
		if r := recover(); r != nil {
			if jsErr, ok := r.(*refa.JSError); ok {
				result = nil
				if jsErr.Unsupported {
					err = ErrUnsupportedStrings
				} else {
					err = jsErr
				}
				return
			}
			panic(r)
		}
	}()
	if hasUnsupportedStrings(literal) {
		return nil, ErrUnsupportedStrings
	}
	return analyse(literal.Pattern, literal.Flags, options), nil
}

// hasUnsupportedStrings reports whether the pattern contains v-flag string sets
// (a property of strings or a \q alternative with other than one character).
func hasUnsupportedStrings(literal *regex.RegExpLiteral) bool {
	if !literal.Flags.UnicodeSets {
		return false
	}
	found := false
	regex.VisitRegExpAST(literal.Pattern, regex.RegExpVisitorHandlers{
		OnCharacterSetEnter: func(node *regex.CharacterSet) {
			if node.Kind == "property" && node.Strings {
				found = true
			}
		},
		OnStringAlternativeEnter: func(node *regex.StringAlternative) {
			if len(node.Elements) != 1 {
				found = true
			}
		},
	})
	return found
}

func analyse(pattern *regex.Pattern, astFlags *regex.Flags, options Options) *Result {
	flags := refa.FlagsFromAST(astFlags)
	assumeRejectingSuffix := options.AssumeRejectingSuffix

	result := &Result{}

	addReport := func(report Report) {
		result.Reports = append(result.Reports, report)
	}

	getCRC := cachedFn(func(element regex.Node) ConsumedRepeatedChar {
		return getConsumedRepeatedChar(element, flags)
	})

	sharedOperations := raa.FollowOperations[ConsumedRepeatedChar]{
		Fork: func(s ConsumedRepeatedChar, _ raa.MatchingDirection) ConsumedRepeatedChar { return s },
		Join: func(s []ConsumedRepeatedChar, _ raa.MatchingDirection) ConsumedRepeatedChar {
			return unionConsumedRepeatedChars(s, flags)
		},

		ContinueAfter: func(_ regex.Node, state ConsumedRepeatedChar, _ raa.MatchingDirection) bool {
			return !(state.Assert.IsEmpty() && state.Consume.IsEmpty())
		},
		ContinueInto: func(_ regex.Node, state ConsumedRepeatedChar, _ raa.MatchingDirection) bool {
			return !(state.Assert.IsEmpty() && state.Consume.IsEmpty())
		},

		Leave: func(element regex.Node, state ConsumedRepeatedChar, _ raa.MatchingDirection) ConsumedRepeatedChar {
			switch element.(type) {
			case *regex.Assertion, *regex.Backreference, *regex.Character, *regex.CharacterClass,
				*regex.CharacterSet, *regex.ExpressionCharacterClass:
				return concatSlice([]ConsumedRepeatedChar{state, getCRC(element)}, flags)
			case *regex.CapturingGroup, *regex.Group, *regex.Quantifier:
				return state
			}
			refa.Throw("unexpected element type %s", element.Type())
			return state
		},
	}

	getCRCAfterElement := func(after regex.Node) ConsumedRepeatedChar {
		return raa.FollowPaths(
			after,
			"next",
			ConsumedRepeatedChar{Consume: raa.CharsEmpty(flags), Assert: raa.CharsAll(flags)},
			sharedOperations,
			"",
		)
	}

	selfReports := map[*regex.Quantifier]map[regex.Node]bool{}
	tradeReports := map[*regex.Quantifier]map[regex.Node]bool{}
	alreadyReported := func(reports map[*regex.Quantifier]map[regex.Node]bool, a *regex.Quantifier, b regex.Node) bool {
		value, ok := reports[a]
		if !ok {
			value = map[regex.Node]bool{}
			reports[a] = value
		}
		if !value[b] {
			value[b] = true
			return false
		}
		return true
	}

	getVulnerableChar := func(prefix ConsumedRepeatedChar, quant *regex.Quantifier) *refa.CharSet {
		quantCRC := getCRC(quant)

		vulnerable := quantCRC.Consume.Intersect(prefix.Consume.Union(prefix.Assert))
		if vulnerable.IsEmpty() {
			return vulnerable
		}

		if assumeRejectingSuffix {
			// as described in the docs of the option, we will assume that we can always find a rejecting suffix
			return vulnerable
		}
		// remove all characters that are an accepting suffix if repeated
		accepting := assertConsumedRepeatedChar(getCRCAfterElement(quant)).Assert

		return vulnerable.Without(accepting)
	}

	checkQuantifier := func(start *regex.Quantifier, end *regex.Quantifier, state ConsumedRepeatedChar) {
		if !isInfinite(end.Max) {
			return
		}

		vulnerableChar := getVulnerableChar(state, end)
		if vulnerableChar.IsEmpty() {
			return
		}

		var quant, parent *regex.Quantifier
		if start == end {
			quant = start
			parent = getParentQuant(start)
		} else if isParentOf(end, start) {
			quant = start
			parent = end
		} else if isParentOf(start, end) {
			quant = end
			parent = start
		}

		var assertion *regex.Assertion
		if quant != nil && parent != nil {
			assertion = assertionBetweenParentAndChild(parent, quant)
		}
		if assertion != nil {
			if !alreadyReported(tradeReports, start, assertion) {
				addReport(Report{
					Type:       TypeTrade,
					StartQuant: start,
					EndQuant:   end,
					Character:  vulnerableChar,
					// this type of ambiguity can't cause exponential backtracking because assertions are
					// guaranteed to be atomic by the ES spec
					Exponential: false,
				})
			}
		} else if quant != nil && parent != nil &&
			canReachChild(parent, quant, vulnerableChar, raa.LTR, flags) &&
			canReachChild(parent, quant, vulnerableChar, raa.RTL, flags) {
			if !alreadyReported(selfReports, quant, parent) {
				addReport(Report{
					Type:        TypeSelf,
					Quant:       quant,
					ParentQuant: parent,
					Character:   vulnerableChar,
					Exponential: isStared(parent),
				})
			}
		} else {
			if !alreadyReported(tradeReports, start, end) {
				addReport(Report{
					Type:        TypeTrade,
					StartQuant:  start,
					EndQuant:    end,
					Character:   vulnerableChar,
					Exponential: isStared(raa.GetClosestAncestor(start, end)),
				})
			}
		}
	}

	regex.VisitRegExpAST(pattern, regex.RegExpVisitorHandlers{
		OnQuantifierLeave: func(node *regex.Quantifier) {
			if !isInfinite(node.Max) {
				return
			}

			startChar := getCRC(node.Element)
			if startChar.Consume.IsEmpty() {
				return
			}

			next := sharedOperations
			next.Enter = func(element regex.Node, state ConsumedRepeatedChar, _ raa.MatchingDirection) ConsumedRepeatedChar {
				if q, ok := element.(*regex.Quantifier); ok {
					checkQuantifier(node, q, state)
				}
				return state
			}
			raa.FollowPaths(regex.Node(node), "next", startChar, next, "")

			// this searches specifically for quantifiers inside the current one
			enter := sharedOperations
			enter.Enter = func(element regex.Node, state ConsumedRepeatedChar, _ raa.MatchingDirection) ConsumedRepeatedChar {
				if q, ok := element.(*regex.Quantifier); ok && element != regex.Node(node) {
					checkQuantifier(node, q, state)
				}
				return state
			}
			enter.ContinueAfter = func(element regex.Node, state ConsumedRepeatedChar, d raa.MatchingDirection) bool {
				return sharedOperations.ContinueAfter(element, state, d) && element != regex.Node(node)
			}
			raa.FollowPaths(regex.Node(node), "enter", startChar, enter, "")
		},
	})

	if !astFlags.Sticky {
		// move

		checkMoveQuantifier := func(quant *regex.Quantifier, state ConsumedRepeatedChar) {
			if !isInfinite(quant.Max) {
				return
			}

			vulnerableChar := getVulnerableChar(state, quant)
			if vulnerableChar.IsEmpty() {
				return
			}

			// found it
			addReport(Report{
				Type:        TypeMove,
				Quant:       quant,
				Character:   vulnerableChar,
				Exponential: false,
			})
		}

		startChar := ConsumedRepeatedChar{
			Consume: raa.CharsAll(flags),
			Assert:  raa.CharsEmpty(flags),
		}

		for _, alt := range pattern.Alternatives {
			if len(alt.Elements) == 0 {
				continue
			}
			ops := sharedOperations
			ops.Enter = func(element regex.Node, state ConsumedRepeatedChar, _ raa.MatchingDirection) ConsumedRepeatedChar {
				if q, ok := element.(*regex.Quantifier); ok {
					checkMoveQuantifier(q, state)
				}
				return state
			}
			raa.FollowPaths(alt.Elements[0], "enter", startChar, ops, "")
		}
	}

	return result
}

func isInfinite(max float64) bool { return math.IsInf(max, 1) }

func getParentQuant(element regex.Node) *regex.Quantifier {
	for node := element.NodeParent(); node != nil; node = node.NodeParent() {
		if q, ok := node.(*regex.Quantifier); ok {
			return q
		}
	}
	refa.Throw("Cannot get parent quant of `%s`", element.NodeRaw())
	return nil
}

func isParentOf(parent, child regex.Node) bool {
	return raa.HasSomeAncestor(child, func(a regex.Node) bool { return a == parent })
}

// assertionBetweenParentAndChild returns the assertion closest to the parent from all
// assertions between the given parent and child node.
func assertionBetweenParentAndChild(parent, child regex.Node) *regex.Assertion {
	p := child.NodeParent()
	var assertion *regex.Assertion
	for p != nil {
		if p == parent {
			return assertion
		}
		if a, ok := p.(*regex.Assertion); ok {
			assertion = a
		}
		p = p.NodeParent()
	}
	refa.Throw("The given nodes are not parent and child.")
	return nil
}
