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
// Go port of regexp-ast-analysis 0.7.1 src/follow.ts: `followPaths`, which goes to
// all elements reachable from a start element, threading a state through them.
//
// Ported symbols: FollowEndReason, FollowOperations, FollowPaths.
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
//   - TS optional operations (`fork?`, `enter?`, ...) are nil function fields with
//     the TS defaults; the generic state type S replaces the TS type parameter.
//   - `direction?: MatchingDirection` is "" for "not given" (use the natural
//     direction of the start element).
//   - The TS `NextElement` union (`false | Element | FollowEndReason | [Quantifier,
//     NextElement]`) is the nextElement struct: the chain of quantifiers to loop
//     into plus the final result.
//   - JS reads past the end of `alternative.elements` / `parent.elements` give
//     `undefined`; the Go code bounds-checks the same reads.

package regexpastanalysis

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
)

// FollowEndReason is `FollowEndReason`: "pattern" or "assertion".
type FollowEndReason string

// End reasons.
const (
	EndPattern   FollowEndReason = "pattern"
	EndAssertion FollowEndReason = "assertion"
)

// FollowOperations is `FollowOperations<S>`. Join is required, every other
// operation may be nil (the TS defaults then apply).
type FollowOperations[S any] struct {
	Fork            func(state S, direction MatchingDirection) S
	Join            func(states []S, direction MatchingDirection) S
	Assert          func(state S, direction MatchingDirection, assertion S, assertionDirection MatchingDirection) S
	Enter           func(element regex.Node, state S, direction MatchingDirection) S
	Leave           func(element regex.Node, state S, direction MatchingDirection) S
	EndPath         func(state S, direction MatchingDirection, reason FollowEndReason) S
	ContinueInto    func(element regex.Node, state S, direction MatchingDirection) bool
	ContinueAfter   func(element regex.Node, state S, direction MatchingDirection) bool
	ContinueOutside func(element *regex.Assertion, state S, direction MatchingDirection) bool
}

type nextKind int

const (
	nextNone nextKind = iota // TS `false`
	nextElementKind
	nextPattern
	nextAssertion
)

// nextElement is the TS `NextElement`: first the quantifiers the path can loop back
// into (each is `[quant, other]` in TS), then the final value.
type nextElement struct {
	quants  []*regex.Quantifier
	kind    nextKind
	element regex.Node
}

// FollowPaths is `followPaths(start, startMode, initialState, operations, direction)`.
// startMode is "enter" or "next". direction is "" for the natural direction.
func FollowPaths[S any](
	start regex.Node,
	startMode string,
	initialState S,
	operations FollowOperations[S],
	direction MatchingDirection,
) S {
	var opEnter func(element regex.Node, state S, direction MatchingDirection) S
	var enterAlternative func(alternative *regex.Alternative, state S, direction MatchingDirection) S
	var opNext func(element regex.Node, state S, direction MatchingDirection) S
	var getNextElement func(element regex.Node, state S, direction MatchingDirection) nextElement

	doFork := func(state S, direction MatchingDirection) S {
		if operations.Fork != nil {
			return operations.Fork(state, direction)
		}
		return state
	}
	continueOutside := func(assertion *regex.Assertion, state S, direction MatchingDirection) bool {
		if operations.ContinueOutside != nil {
			return operations.ContinueOutside(assertion, state, direction)
		}
		return false
	}
	endPath := func(state S, direction MatchingDirection, reason FollowEndReason) S {
		if operations.EndPath != nil {
			return operations.EndPath(state, direction, reason)
		}
		return state
	}
	joinAlternatives := func(alternatives []*regex.Alternative, state S, direction, altDirection MatchingDirection) S {
		states := make([]S, len(alternatives))
		for i, a := range alternatives {
			states[i] = enterAlternative(a, doFork(state, direction), altDirection)
		}
		return operations.Join(states, altDirection)
	}

	opEnter = func(element regex.Node, state S, direction MatchingDirection) S {
		if operations.Enter != nil {
			state = operations.Enter(element, state, direction)
		}

		continueInto := true
		if operations.ContinueInto != nil {
			continueInto = operations.ContinueInto(element, state, direction)
		}
		if continueInto {
			switch element := element.(type) {
			case *regex.Assertion:
				if element.Kind == "lookahead" || element.Kind == "lookbehind" {
					assertionDirection := GetMatchingDirectionFromAssertionKind(element.Kind)
					assertion := joinAlternatives(element.Alternatives, state, direction, assertionDirection)
					state = endPath(state, assertionDirection, EndAssertion)
					if operations.Assert != nil {
						state = operations.Assert(state, direction, assertion, assertionDirection)
					}
				}
			case *regex.Group:
				state = joinAlternatives(element.Alternatives, state, direction, direction)
			case *regex.CapturingGroup:
				state = joinAlternatives(element.Alternatives, state, direction, direction)
			case *regex.Quantifier:
				if element.Max == 0 {
					// do nothing
				} else if element.Min == 0 {
					state = operations.Join([]S{state, opEnter(element.Element, doFork(state, direction), direction)}, direction)
				} else {
					state = opEnter(element.Element, state, direction)
				}
			}
		}

		if operations.Leave != nil {
			state = operations.Leave(element, state, direction)
		}
		return state
	}

	enterAlternative = func(alternative *regex.Alternative, state S, direction MatchingDirection) S {
		i := 0
		increment := +1
		if direction != LTR {
			i = len(alternative.Elements) - 1
			increment = -1
		}
		for ; i >= 0 && i < len(alternative.Elements); i += increment {
			element := alternative.Elements[i]
			state = opEnter(element, state, direction)

			continueAfter := true
			if operations.ContinueAfter != nil {
				continueAfter = operations.ContinueAfter(element, state, direction)
			}
			if !continueAfter {
				break
			}
		}
		return state
	}

	opNext = func(element regex.Node, state S, direction MatchingDirection) S {
		for {
			after := getNextElement(element, state, direction)
			for _, quant := range after.quants {
				state = operations.Join([]S{state, opEnter(quant, doFork(state, direction), direction)}, direction)
			}

			switch after.kind {
			case nextNone:
				return state
			case nextAssertion:
				return endPath(state, direction, EndAssertion)
			case nextPattern:
				return endPath(state, direction, EndPattern)
			default:
				state = opEnter(after.element, state, direction)
				element = after.element
			}
		}
	}

	getNextElement = func(element regex.Node, state S, direction MatchingDirection) nextElement {
		parent := element.NodeParent()
		switch parent.(type) {
		case *regex.CharacterClass, *regex.CharacterClassRange, *regex.ClassIntersection, *regex.ClassSubtraction,
			*regex.ExpressionCharacterClass, *regex.StringAlternative:
			refa.Throw("The given element cannot be part of a character class.")
		}

		continuePath := true
		if operations.ContinueAfter != nil {
			continuePath = operations.ContinueAfter(element, state, direction)
		}
		if !continuePath {
			return nextElement{kind: nextNone}
		}

		switch parent := parent.(type) {
		case *regex.Quantifier:
			// This is difficult.
			// The main problem is that paths coming out of the quantifier might loop back into itself. This means that
			// we have to consider the path that leaves the quantifier and the path that goes back into the quantifier.
			if parent.Max <= 1 {
				// Can't loop, so we only have to consider the path going out of the quantifier.
				return getNextElement(parent, state, direction)
			}
			inner := getNextElement(parent, state, direction)
			inner.quants = append([]*regex.Quantifier{parent}, inner.quants...)
			return inner
		case *regex.Alternative:
			delta := +1
			if direction != LTR {
				delta = -1
			}
			nextIndex := indexOf(parent.Elements, element) + delta
			if nextIndex >= 0 && nextIndex < len(parent.Elements) {
				return nextElement{kind: nextElementKind, element: parent.Elements[nextIndex]}
			}

			switch parentParent := parent.NodeParent().(type) {
			case *regex.Pattern:
				return nextElement{kind: nextPattern}
			case *regex.Assertion:
				if continueOutside(parentParent, state, direction) {
					return getNextElement(parentParent, state, direction)
				}
				return nextElement{kind: nextAssertion}
			case *regex.CapturingGroup:
				return getNextElement(parentParent, state, direction)
			case *regex.Group:
				return getNextElement(parentParent, state, direction)
			default:
				refa.Throw("unexpected parent type %s", parentParent.Type())
			}
		}
		refa.Throw("unexpected parent type %s", parent.Type())
		return nextElement{}
	}

	if direction == "" {
		direction = GetMatchingDirection(start)
	}

	if alternative, ok := start.(*regex.Alternative); ok {
		// Alternatives are a little tricky.
		// The basic ideas are the following:
		//  1) If we want to *enter* an alternative, we can just enter its first element instead.
		//  2) If we want to *leave* an alternative, we can leave its parent element instead.
		//     This gets more complex because the parent might be an assertion or the pattern.

		if len(alternative.Elements) == 0 {
			// For empty alternatives, entering is the same as leaving
			startMode = "next"
		}

		if startMode == "enter" {
			start = getFirstElement(alternative, direction)
		} else {
			switch parent := alternative.NodeParent().(type) {
			case *regex.Pattern:
				return endPath(initialState, direction, EndPattern)
			case *regex.Assertion:
				if !continueOutside(parent, initialState, direction) {
					return endPath(initialState, direction, EndAssertion)
				}
				start = parent
			default:
				start = parent
			}
		}
	}

	if startMode == "enter" {
		initialState = opEnter(start, initialState, direction)
	}
	return opNext(start, initialState, direction)
}

func getFirstElement(a *regex.Alternative, dir MatchingDirection) regex.Node {
	if dir == LTR {
		return a.Elements[0]
	}
	return a.Elements[len(a.Elements)-1]
}
