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
// Go port of the parts of regexp-ast-analysis 0.7.1 src/basic.ts that scslre and the
// ported modules need.
//
// Ported symbols: MatchingDirection, GetMatchingDirection, InvertMatchingDirection,
// GetMatchingDirectionFromAssertionKind, HasSomeAncestor, HasSomeDescendant,
// IsZeroLength, IsEmptyBackreference, IsStrictBackreference, LengthRange,
// getLengthRange (unexported), GetClosestAncestor, GetEffectiveMaximumRepetition.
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
//   - The TS overloads taking `Element | Alternative | readonly Alternative[]` are
//     split: functions take one regex.Node, and the Alternatives variants have an
//     `Alternatives` suffix where needed.
//   - An ambiguous backreference (regexpp 4.12: duplicate named groups, `resolved`
//     is an array) makes `getClosestAncestor(backreference, resolved)` throw "The
//     two nodes are not part of the same tree." in TS (the array has no parent);
//     resolvedGroup throws the same error at the same point.
//   - Not ported (not used by scslre): isPotentiallyZeroLength, isEmpty,
//     isPotentiallyEmpty, getCapturingGroupNumber, getPattern, containsCapturingGroup,
//     isLengthRangeMinZero, the string-set branches of characterIsEmpty.

package regexpastanalysis

import (
	"math"

	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
)

// MatchingDirection is `MatchingDirection` ("ltr" or "rtl").
type MatchingDirection string

// Matching directions.
const (
	LTR MatchingDirection = "ltr"
	RTL MatchingDirection = "rtl"
)

// HasSomeAncestor is `hasSomeAncestor(node, condition)` for a function condition.
func HasSomeAncestor(node regex.Node, condition func(ancestor regex.Node) bool) bool {
	for parent := node.NodeParent(); parent != nil; parent = parent.NodeParent() {
		if condition(parent) {
			return true
		}
	}
	return false
}

// HasSomeAncestorNode is `hasSomeAncestor(node, ancestorNode)`.
func HasSomeAncestorNode(node regex.Node, ancestor regex.Node) bool {
	for parent := node.NodeParent(); parent != nil; parent = parent.NodeParent() {
		if parent == ancestor {
			return true
		}
	}
	return false
}

// HasSomeDescendant is `hasSomeDescendant(node, conditionFn)` (no descent condition).
func HasSomeDescendant(node regex.Node, condition func(descendant regex.Node) bool) bool {
	if condition(node) {
		return true
	}
	some := func(nodes ...regex.Node) bool {
		for _, n := range nodes {
			if HasSomeDescendant(n, condition) {
				return true
			}
		}
		return false
	}
	alternatives := func(alts []*regex.Alternative) bool {
		for _, a := range alts {
			if HasSomeDescendant(a, condition) {
				return true
			}
		}
		return false
	}
	switch n := node.(type) {
	case *regex.Alternative:
		return some(n.Elements...)
	case *regex.CharacterClass:
		return some(n.Elements...)
	case *regex.StringAlternative:
		for _, c := range n.Elements {
			if HasSomeDescendant(c, condition) {
				return true
			}
		}
		return false
	case *regex.Assertion:
		if n.Kind == "lookahead" || n.Kind == "lookbehind" {
			return alternatives(n.Alternatives)
		}
		return false
	case *regex.CapturingGroup:
		return alternatives(n.Alternatives)
	case *regex.Group:
		return alternatives(n.Alternatives)
	case *regex.Pattern:
		return alternatives(n.Alternatives)
	case *regex.ClassStringDisjunction:
		for _, a := range n.Alternatives {
			if HasSomeDescendant(a, condition) {
				return true
			}
		}
		return false
	case *regex.ClassIntersection:
		return some(n.Left, n.Right)
	case *regex.ClassSubtraction:
		return some(n.Left, n.Right)
	case *regex.ExpressionCharacterClass:
		return some(n.Expression)
	case *regex.CharacterClassRange:
		return some(n.Min, n.Max)
	case *regex.Quantifier:
		return some(n.Element)
	case *regex.RegExpLiteral:
		return some(n.Pattern, n.Flags)
	case *regex.Backreference, *regex.Character, *regex.CharacterSet, *regex.Flags:
		return false
	}
	refa.Throw("unexpected node type %s", node.Type())
	return false
}

// GetMatchingDirection is `getMatchingDirection(node)`.
func GetMatchingDirection(node regex.Node) MatchingDirection {
	var closestLookaround *regex.Assertion
	HasSomeAncestor(node, func(a regex.Node) bool {
		if assertion, ok := a.(*regex.Assertion); ok {
			closestLookaround = assertion
			return true
		}
		return false
	})

	if closestLookaround == nil {
		// left-to-right matching is assumed
		return LTR
	} else if closestLookaround.Kind == "lookahead" {
		return LTR
	}
	return RTL
}

// InvertMatchingDirection is `invertMatchingDirection(direction)`.
func InvertMatchingDirection(direction MatchingDirection) MatchingDirection {
	if direction == LTR {
		return RTL
	}
	return LTR
}

// GetMatchingDirectionFromAssertionKind is `getMatchingDirectionFromAssertionKind(kind)`.
func GetMatchingDirectionFromAssertionKind(kind string) MatchingDirection {
	if kind == "end" || kind == "lookahead" {
		return LTR
	}
	return RTL
}

func characterIsEmpty(element regex.Node, flags refa.Flags) bool {
	switch e := element.(type) {
	case *regex.Character, *regex.CharacterSet, *regex.CharacterClassRange:
		return false
	case *regex.CharacterClass:
		if !(e.UnicodeSets && !e.Negate && len(e.Elements) > 0) {
			return false
		}
		for _, c := range e.Elements {
			if !characterIsEmpty(c, flags) {
				return false
			}
		}
		return true
	case *regex.ExpressionCharacterClass:
		return !e.Negate && characterIsEmpty(e.Expression, flags)
	case *regex.ClassIntersection, *regex.ClassSubtraction:
		// we actually need to evaluate the operation to implement this correctly
		min, max, ok := ToUnicodeSet(e, flags).GetLengthRange()
		return ok && min == 0 && max == 0
	case *regex.ClassStringDisjunction:
		for _, a := range e.Alternatives {
			if !characterIsEmpty(a, flags) {
				return false
			}
		}
		return true
	case *regex.StringAlternative:
		return len(e.Elements) == 0
	}
	refa.Throw("unexpected node type %s", element.Type())
	return false
}

// IsZeroLength is `isZeroLength(element, flags)` for one element or alternative.
func IsZeroLength(element regex.Node, flags refa.Flags) bool {
	switch e := element.(type) {
	case *regex.Alternative:
		for _, c := range e.Elements {
			if !IsZeroLength(c, flags) {
				return false
			}
		}
		return true
	case *regex.Assertion:
		return true
	case *regex.Character, *regex.CharacterSet, *regex.CharacterClassRange, *regex.CharacterClass,
		*regex.ExpressionCharacterClass, *regex.ClassIntersection, *regex.ClassSubtraction,
		*regex.ClassStringDisjunction, *regex.StringAlternative:
		return characterIsEmpty(element, flags)
	case *regex.Quantifier:
		return e.Max == 0 || IsZeroLength(e.Element, flags)
	case *regex.Backreference:
		return IsEmptyBackreference(e, flags)
	case *regex.CapturingGroup:
		return isZeroLengthAlternatives(e.Alternatives, flags)
	case *regex.Group:
		return isZeroLengthAlternatives(e.Alternatives, flags)
	}
	refa.Throw("unexpected node type %s", element.Type())
	return false
}

func isZeroLengthAlternatives(alternatives []*regex.Alternative, flags refa.Flags) bool {
	if len(alternatives) == 0 {
		return false
	}
	for _, a := range alternatives {
		if !IsZeroLength(a, flags) {
			return false
		}
	}
	return true
}

// resolvedGroup is `backreference.resolved` where TS expects a single group. For an
// ambiguous backreference `resolved` is an array in TS and the first use
// (`getClosestAncestor`) throws.
func resolvedGroup(backreference *regex.Backreference) *regex.CapturingGroup {
	if len(backreference.Resolved) != 1 {
		refa.Throw("The two nodes are not part of the same tree.")
	}
	return backreference.Resolved[0]
}

// ResolvedGroup is `backreference.resolved` for an unambiguous backreference; for an
// ambiguous one it throws like the TS code that uses the array as a node.
func ResolvedGroup(backreference *regex.Backreference) *regex.CapturingGroup {
	return resolvedGroup(backreference)
}

// IsEmptyBackreference is `isEmptyBackreference(backreference, flags)`.
func IsEmptyBackreference(backreference *regex.Backreference, flags refa.Flags) bool {
	group := resolvedGroup(backreference)

	closestAncestor := GetClosestAncestor(backreference, group)

	if closestAncestor == regex.Node(group) {
		// if the backreference is element of the referenced group
		return true
	}

	if _, ok := closestAncestor.(*regex.Alternative); !ok {
		// if the closest common ancestor isn't an alternative => they're disjunctive.
		return true
	}

	backRefAncestors := map[regex.Node]bool{}
	for a := regex.Node(backreference); a != nil; a = a.NodeParent() {
		backRefAncestors[a] = true
	}

	// Now for the hard part:
	// If there exists a path through the regular expression which connect the group and the backreference, then
	// the backreference can capture the group iff we only move up, down, or right relative to the group.

	var findBackreference func(node regex.Node) bool
	findBackreference = func(node regex.Node) bool {
		parent := node.NodeParent()

		switch parent := parent.(type) {
		case *regex.Alternative:
			// if any elements right to the given node contain or are the backreference, we found it.
			index := indexOf(parent.Elements, node)

			// we have to take the current matching direction into account
			var next []regex.Node
			if GetMatchingDirection(node) == LTR {
				// the next elements to match will be right to the given node
				next = sliceFrom(parent.Elements, index+1)
			} else {
				// the next elements to match will be left to the given node
				next = sliceTo(parent.Elements, index)
			}

			for _, e := range next {
				if backRefAncestors[e] {
					return true
				}
			}

			// no luck. let's go up!
			parentParent := parent.NodeParent()
			if _, ok := parentParent.(*regex.Pattern); ok {
				// can't go up.
				return false
			} else if assertion, ok := parentParent.(*regex.Assertion); ok && assertion.Negate {
				// The captured text of a capturing group will be reset after leaving a negated lookaround
				return false
			}
			return findBackreference(parentParent)
		case *regex.Quantifier:
			return findBackreference(parent)
		}
		// TS: falls out of the switch and returns undefined (falsy)
		return false
	}

	return !findBackreference(group) || IsZeroLength(group, flags)
}

// IsStrictBackreference is `isStrictBackreference(backreference)`.
func IsStrictBackreference(backreference *regex.Backreference) bool {
	group := resolvedGroup(backreference)

	closestAncestor := GetClosestAncestor(backreference, group)

	if closestAncestor == regex.Node(group) {
		// if the backreference is element of the referenced group
		return false
	}

	if _, ok := closestAncestor.(*regex.Alternative); !ok {
		// if the closest common ancestor isn't an alternative => they're disjunctive.
		return false
	}

	backRefAncestors := map[regex.Node]bool{}
	for a := regex.Node(backreference); a != nil; a = a.NodeParent() {
		backRefAncestors[a] = true
	}

	var findBackreference func(node regex.Node) bool
	findBackreference = func(node regex.Node) bool {
		parent := node.NodeParent()

		switch parent := parent.(type) {
		case *regex.Alternative:
			// if any elements right to the given node contain or are the backreference, we found it.
			index := indexOf(parent.Elements, node)

			// we have to take the current matching direction into account
			var next []regex.Node
			if GetMatchingDirection(node) == LTR {
				next = sliceFrom(parent.Elements, index+1)
			} else {
				next = sliceTo(parent.Elements, index)
			}

			for _, e := range next {
				if backRefAncestors[e] {
					return true
				}
			}

			// no luck. let's go up!
			parentParent := parent.NodeParent()
			if _, ok := parentParent.(*regex.Pattern); ok {
				// can't go up.
				return false
			} else if assertion, ok := parentParent.(*regex.Assertion); ok && assertion.Negate {
				// The captured text of a capturing group will be reset after leaving a negated lookaround
				return false
			}
			if alt, ok := parentParent.(regex.Alternation); ok && len(alt.GetAlternatives()) > 1 {
				// e.g.: (?:a|(a))+b\1
				return false
			}
			return findBackreference(parentParent)
		case *regex.Quantifier:
			if parent.Min == 0 {
				// e.g.: (a+)?b\1
				return false
			}
			return findBackreference(parent)
		}
		return false
	}

	return findBackreference(group)
}

// indexOf is JS `array.indexOf(node)` (-1 when absent).
func indexOf(nodes []regex.Node, node regex.Node) int {
	for i, n := range nodes {
		if n == node {
			return i
		}
	}
	return -1
}

// sliceFrom is JS `array.slice(from)` and sliceTo is `array.slice(0, to)`.
func sliceFrom(nodes []regex.Node, from int) []regex.Node {
	if from < 0 {
		from = max(len(nodes)+from, 0)
	}
	if from >= len(nodes) {
		return nil
	}
	return nodes[from:]
}

func sliceTo(nodes []regex.Node, to int) []regex.Node {
	if to < 0 {
		to = max(len(nodes)+to, 0)
	}
	if to > len(nodes) {
		to = len(nodes)
	}
	return nodes[:to]
}

// LengthRange is `LengthRange`.
type LengthRange struct {
	Min, Max float64
}

var (
	zeroLengthRange = LengthRange{0, 0}
	oneLengthRange  = LengthRange{1, 1}
)

// getLengthRangeAlternatives is `getLengthRange(alternatives, flags)` for an array.
func getLengthRangeAlternatives(alternatives []*regex.Alternative, flags refa.Flags) LengthRange {
	nodes := make([]regex.Node, len(alternatives))
	for i, a := range alternatives {
		nodes[i] = a
	}
	return getLengthRangeAlternativesImpl(nodes, flags)
}

func getLengthRangeAlternativesImpl(alternatives []regex.Node, flags refa.Flags) LengthRange {
	min := math.Inf(1)
	max := 0.0

	for _, a := range alternatives {
		eRange := getLengthRangeElementImpl(a, flags)
		min = math.Min(min, eRange.Min)
		max = math.Max(max, eRange.Max)
	}

	if min > max {
		refa.Throw("Expected the alternatives array to have at least one alternative.")
	}
	return LengthRange{min, max}
}

func unicodeSetToLengthRange(set *refa.UnicodeSet) LengthRange {
	min, max, ok := set.GetLengthRange()
	if !ok {
		// we define that the empty unicode set has a length of 1
		return oneLengthRange
	}
	return LengthRange{float64(min), float64(max)}
}

func alternativesToNodes(alternatives []*regex.Alternative) []regex.Node {
	nodes := make([]regex.Node, len(alternatives))
	for i, a := range alternatives {
		nodes[i] = a
	}
	return nodes
}

func getLengthRangeElementImpl(element regex.Node, flags refa.Flags) LengthRange {
	switch e := element.(type) {
	case *regex.Assertion:
		return zeroLengthRange
	case *regex.Character, *regex.CharacterClassRange:
		return oneLengthRange
	case *regex.CharacterSet:
		if e.Kind == "property" && e.Strings {
			// we have to evaluate it
			return unicodeSetToLengthRange(ToUnicodeSet(e, flags))
		}
		return oneLengthRange
	case *regex.CharacterClass:
		if !e.UnicodeSets || e.Negate || len(e.Elements) == 0 {
			return oneLengthRange
		}
		return getLengthRangeAlternativesImpl(e.Elements, flags)
	case *regex.ExpressionCharacterClass:
		if e.Negate {
			return oneLengthRange
		}
		return getLengthRangeElementImpl(e.Expression, flags)
	case *regex.ClassIntersection, *regex.ClassSubtraction:
		// we have to evaluate it
		return unicodeSetToLengthRange(ToUnicodeSet(e, flags))
	case *regex.StringAlternative:
		return LengthRange{float64(len(e.Elements)), float64(len(e.Elements))}
	case *regex.Quantifier:
		if e.Max == 0 {
			return zeroLengthRange
		}
		elementRange := getLengthRangeElementImpl(e.Element, flags)
		if elementRange.Max == 0 {
			return zeroLengthRange
		}
		return LengthRange{elementRange.Min * e.Min, elementRange.Max * e.Max}
	case *regex.Alternative:
		min, max := 0.0, 0.0
		for _, c := range e.Elements {
			eRange := getLengthRangeElementImpl(c, flags)
			min += eRange.Min
			max += eRange.Max
		}
		return LengthRange{min, max}
	case *regex.CapturingGroup:
		return getLengthRangeAlternativesImpl(alternativesToNodes(e.Alternatives), flags)
	case *regex.Group:
		return getLengthRangeAlternativesImpl(alternativesToNodes(e.Alternatives), flags)
	case *regex.ClassStringDisjunction:
		nodes := make([]regex.Node, len(e.Alternatives))
		for i, a := range e.Alternatives {
			nodes[i] = a
		}
		return getLengthRangeAlternativesImpl(nodes, flags)
	case *regex.Backreference:
		if IsEmptyBackreference(e, flags) {
			return zeroLengthRange
		}
		resolvedRange := getLengthRangeElementImpl(resolvedGroup(e), flags)
		if resolvedRange.Min > 0 && !IsStrictBackreference(e) {
			return LengthRange{0, resolvedRange.Max}
		}
		return resolvedRange
	}
	refa.Throw("unexpected node type %s", element.Type())
	return LengthRange{}
}

// GetClosestAncestor is `getClosestAncestor(a, b)`.
func GetClosestAncestor(a, b regex.Node) regex.Node {
	if a == b {
		// trivial
		return a
	} else if a.NodeParent() != nil && a.NodeParent() == b.NodeParent() {
		// this case is quite common and doesn't require any memory allocation
		return a.NodeParent()
	}
	aPath := getPathToRoot(a)
	bPath := getPathToRoot(b)

	for {
		if len(aPath) == 0 {
			return a
		} else if len(bPath) == 0 {
			return b
		} else if aPath[len(aPath)-1] == bPath[len(bPath)-1] {
			aPath = aPath[:len(aPath)-1]
			bPath = bPath[:len(bPath)-1]
		} else {
			break
		}
	}

	if p := aPath[len(aPath)-1].NodeParent(); p != nil {
		return p
	}
	refa.Throw("The two nodes are not part of the same tree.")
	return nil
}

func getPathToRoot(a regex.Node) []regex.Node {
	var path []regex.Node
	for an := a; an != nil; an = an.NodeParent() {
		path = append(path, an)
	}
	return path
}

// GetEffectiveMaximumRepetition is `getEffectiveMaximumRepetition(element)`.
func GetEffectiveMaximumRepetition(element regex.Node) float64 {
	max := 1.0
	for n := element.NodeParent(); n != nil; n = n.NodeParent() {
		if q, ok := n.(*regex.Quantifier); ok {
			max *= q.Max
			if max == 0 {
				return 0
			}
		} else if _, ok := n.(*regex.Assertion); ok {
			break
		}
	}
	return max
}
