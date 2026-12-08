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
// Go translation of `RegExpParserState` of @eslint-community/regexpp 4.12.4
// (src/parser.ts, tag v4.12.4, commit 85e5eb27ed8bc11440a8553a4f51728fd191728f),
// the validator callbacks that build the AST (see ast_full.go), as used by the
// SonarJS rules/helpers/regex/*.ts helpers (master @ 7d097df4).
// Ported symbols: RegExpParserState (all on* methods), isClassSetOperand.
//
// regexpp is distributed under the MIT License:
//
//	Copyright (c) 2018 Toru Nagashima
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
// DIVERGENCES:
//   - regexpp's `throw new Error("UnknownError")` (an inconsistent parser state,
//     unreachable for input the validator accepts) is a panic of a
//     *RegExpSyntaxError{Message: "UnknownError"}, recovered by ParseRegExpLiteral
//     like every other syntax error.
//   - The state is embedded in the validator (regexpp passes it as the validator's
//     options object), so `v.onXxx(...)` of the validator are these methods.
//   - `this.source.slice(start, end)` is fromUTF16(source[start:end]).
//   - The temporary `parent as never as ExpressionCharacterClass` of a class
//     intersection or subtraction is the CharacterClass itself (Node-typed Parent).
//   - Backreference callbacks are split in onBackreferenceNumber and
//     onBackreferenceName (the TS `ref: number | string`).
//   - The `_expressionBufferMap` is a Go map used for lookup only.

package regex

type parserState struct {
	source []uint16

	node                Node
	expressionBufferMap map[*CharacterClass]Node // lookup only
	flags               *Flags
	backreferences      []*Backreference
	capturingGroups     []*CapturingGroup
}

func (s *parserState) unknownError() {
	panic(&RegExpSyntaxError{Message: "UnknownError", Index: 0})
}

func (s *parserState) slice(start int, end int) string {
	return fromUTF16(s.source[start:end])
}

// pattern is the `pattern` getter.
func (s *parserState) pattern() *Pattern {
	pattern, ok := s.node.(*Pattern)
	if !ok {
		s.unknownError()
	}
	return pattern
}

// getFlags is the `flags` getter.
func (s *parserState) getFlags() *Flags {
	if s.flags == nil {
		s.unknownError()
	}
	return s.flags
}

func isClassSetOperand(node Node) bool {
	if node == nil {
		return false
	}
	switch node.Type() {
	case "Character", "CharacterSet", "CharacterClass", "ExpressionCharacterClass", "ClassStringDisjunction":
		return true
	}
	return false
}

// popNode is `elements.pop()`: nil when the array is empty.
func popNode(elements *[]Node) Node {
	if len(*elements) == 0 {
		return nil
	}
	last := (*elements)[len(*elements)-1]
	*elements = (*elements)[:len(*elements)-1]
	return last
}

func (s *parserState) onRegExpFlags(start int, end int, flags Flags) {
	flags.Start = start
	flags.End = end
	flags.Raw = s.slice(start, end)
	s.flags = &flags
}

func (s *parserState) onPatternEnter(start int) {
	s.node = &Pattern{Start: start, End: start}
	s.backreferences = s.backreferences[:0]
	s.capturingGroups = s.capturingGroups[:0]
}

func (s *parserState) onPatternLeave(start int, end int) {
	pattern := s.node.(*Pattern)
	pattern.End = end
	pattern.Raw = s.slice(start, end)

	for _, reference := range s.backreferences {
		var groups []*CapturingGroup
		if !reference.RefIsName {
			// regexpp: [this._capturingGroups[ref - 1]]. The validator guarantees
			// ref <= the number of '(' that open a capturing group.
			if reference.RefNumber-1 < len(s.capturingGroups) {
				groups = []*CapturingGroup{s.capturingGroups[reference.RefNumber-1]}
			} else {
				groups = []*CapturingGroup{nil}
			}
		} else {
			for _, g := range s.capturingGroups {
				if g.HasName && g.Name == reference.RefName {
					groups = append(groups, g)
				}
			}
		}
		reference.Ambiguous = len(groups) != 1
		reference.Resolved = groups
		for _, group := range groups {
			if group != nil {
				group.References = append(group.References, reference)
			}
		}
	}
}

func (s *parserState) onAlternativeEnter(start int) {
	alternative := &Alternative{Start: start, End: start}
	switch parent := s.node.(type) {
	case *Assertion:
		alternative.Parent = parent
		parent.Alternatives = append(parent.Alternatives, alternative)
	case *CapturingGroup:
		alternative.Parent = parent
		parent.Alternatives = append(parent.Alternatives, alternative)
	case *Group:
		alternative.Parent = parent
		parent.Alternatives = append(parent.Alternatives, alternative)
	case *Pattern:
		alternative.Parent = parent
		parent.Alternatives = append(parent.Alternatives, alternative)
	default:
		s.unknownError()
	}
	s.node = alternative
}

func (s *parserState) onAlternativeLeave(start int, end int) {
	node, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}

func (s *parserState) onGroupEnter(start int) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	group := &Group{Parent: parent, Start: start, End: start}
	s.node = group
	parent.Elements = append(parent.Elements, group)
}

func (s *parserState) onGroupLeave(start int, end int) {
	node, ok := s.node.(*Group)
	if !ok {
		s.unknownError()
	}
	if _, ok := node.Parent.(*Alternative); !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}

func (s *parserState) onModifiersEnter(start int) {
	parent, ok := s.node.(*Group)
	if !ok {
		s.unknownError()
	}
	modifiers := &Modifiers{Parent: parent, Start: start, End: start}
	s.node = modifiers
	parent.Modifiers = modifiers
}

func (s *parserState) onModifiersLeave(start int, end int) {
	node, ok := s.node.(*Modifiers)
	if !ok {
		s.unknownError()
	}
	if _, ok := node.Parent.(*Group); !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}

func (s *parserState) onAddModifiers(start int, end int, flags modifierFlags) {
	parent, ok := s.node.(*Modifiers)
	if !ok {
		s.unknownError()
	}
	parent.Add = &ModifierFlags{
		Parent: parent, Start: start, End: end, Raw: s.slice(start, end),
		IgnoreCase: flags.ignoreCase, Multiline: flags.multiline, DotAll: flags.dotAll,
	}
}

func (s *parserState) onRemoveModifiers(start int, end int, flags modifierFlags) {
	parent, ok := s.node.(*Modifiers)
	if !ok {
		s.unknownError()
	}
	parent.Remove = &ModifierFlags{
		Parent: parent, Start: start, End: end, Raw: s.slice(start, end),
		IgnoreCase: flags.ignoreCase, Multiline: flags.multiline, DotAll: flags.dotAll,
	}
}

func (s *parserState) onCapturingGroupEnter(start int, name string, hasName bool) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	group := &CapturingGroup{Parent: parent, Start: start, End: start, Name: name, HasName: hasName}
	s.node = group
	parent.Elements = append(parent.Elements, group)
	s.capturingGroups = append(s.capturingGroups, group)
}

func (s *parserState) onCapturingGroupLeave(start int, end int) {
	node, ok := s.node.(*CapturingGroup)
	if !ok {
		s.unknownError()
	}
	if _, ok := node.Parent.(*Alternative); !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}

func (s *parserState) onQuantifier(start int, end int, min float64, max float64, greedy bool) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	// Replace the last element.
	element := popNode(&parent.Elements)
	if element == nil || element.Type() == "Quantifier" {
		s.unknownError()
	}
	if assertion, ok := element.(*Assertion); ok && assertion.Kind != "lookahead" {
		s.unknownError()
	}
	node := &Quantifier{
		Parent:  parent,
		Start:   element.NodeStart(),
		End:     end,
		Raw:     s.slice(element.NodeStart(), end),
		Min:     min,
		Max:     max,
		Greedy:  greedy,
		Element: element,
	}
	parent.Elements = append(parent.Elements, node)
	element.setParent(node)
}

func (s *parserState) onLookaroundAssertionEnter(start int, kind string, negate bool) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	node := &Assertion{Parent: parent, Start: start, End: start, Kind: kind, Negate: negate}
	s.node = node
	parent.Elements = append(parent.Elements, node)
}

func (s *parserState) onLookaroundAssertionLeave(start int, end int) {
	node, ok := s.node.(*Assertion)
	if !ok {
		s.unknownError()
	}
	if _, ok := node.Parent.(*Alternative); !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}

func (s *parserState) onEdgeAssertion(start int, end int, kind string) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	parent.Elements = append(parent.Elements, &Assertion{
		Parent: parent, Start: start, End: end, Raw: s.slice(start, end), Kind: kind,
	})
}

func (s *parserState) onWordBoundaryAssertion(start int, end int, kind string, negate bool) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	parent.Elements = append(parent.Elements, &Assertion{
		Parent: parent, Start: start, End: end, Raw: s.slice(start, end), Kind: kind, Negate: negate,
	})
}

func (s *parserState) onAnyCharacterSet(start int, end int, kind string) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	parent.Elements = append(parent.Elements, &CharacterSet{
		Parent: parent, Start: start, End: end, Raw: s.slice(start, end), Kind: kind,
	})
}

// appendToAlternativeOrClass appends element to the elements of the current
// Alternative or CharacterClass; any other current node is an UnknownError.
func (s *parserState) appendToAlternativeOrClass(element Node) {
	switch parent := s.node.(type) {
	case *Alternative:
		element.setParent(parent)
		parent.Elements = append(parent.Elements, element)
	case *CharacterClass:
		element.setParent(parent)
		parent.Elements = append(parent.Elements, element)
	default:
		s.unknownError()
	}
}

func (s *parserState) onEscapeCharacterSet(start int, end int, kind string, negate bool) {
	s.appendToAlternativeOrClass(&CharacterSet{
		Start: start, End: end, Raw: s.slice(start, end), Kind: kind, Negate: negate,
	})
}

func (s *parserState) onUnicodePropertyCharacterSet(start int, end int, kind string, key string, value string, negate bool, strings bool) {
	if strings {
		if class, ok := s.node.(*CharacterClass); ok && !class.UnicodeSets {
			s.unknownError()
		}
		if negate || value != "" {
			s.unknownError()
		}
	}
	s.appendToAlternativeOrClass(&CharacterSet{
		Start: start, End: end, Raw: s.slice(start, end), Kind: kind,
		Strings: strings, Key: key, Value: value, HasValue: value != "", Negate: negate,
	})
}

func (s *parserState) onCharacter(start int, end int, value int) {
	character := &Character{Start: start, End: end, Raw: s.slice(start, end), Value: value}
	if parent, ok := s.node.(*StringAlternative); ok {
		character.Parent = parent
		parent.Elements = append(parent.Elements, character)
		return
	}
	s.appendToAlternativeOrClass(character)
}

func (s *parserState) onBackreferenceNumber(start int, end int, ref int) {
	node := &Backreference{Start: start, End: end, Raw: s.slice(start, end), RefNumber: ref}
	s.addBackreference(node)
}

func (s *parserState) onBackreferenceName(start int, end int, ref string) {
	node := &Backreference{Start: start, End: end, Raw: s.slice(start, end), RefIsName: true, RefName: ref}
	s.addBackreference(node)
}

func (s *parserState) addBackreference(node *Backreference) {
	parent, ok := s.node.(*Alternative)
	if !ok {
		s.unknownError()
	}
	node.Parent = parent
	parent.Elements = append(parent.Elements, node)
	s.backreferences = append(s.backreferences, node)
}

func (s *parserState) onCharacterClassEnter(start int, negate bool, unicodeSets bool) {
	node := &CharacterClass{Start: start, End: start, UnicodeSets: unicodeSets, Negate: negate}
	switch parent := s.node.(type) {
	case *Alternative:
		node.Parent = parent
		parent.Elements = append(parent.Elements, node)
	case *CharacterClass:
		if !parent.UnicodeSets || !unicodeSets {
			s.unknownError()
		}
		node.Parent = parent
		parent.Elements = append(parent.Elements, node)
	default:
		s.unknownError()
	}
	s.node = node
}

func (s *parserState) onCharacterClassLeave(start int, end int) {
	node, ok := s.node.(*CharacterClass)
	if !ok {
		s.unknownError()
	}
	var parentElements *[]Node
	switch parent := node.Parent.(type) {
	case *Alternative:
		parentElements = &parent.Elements
	case *CharacterClass:
		parentElements = &parent.Elements
	default:
		s.unknownError()
	}
	parent := node.Parent

	node.End = end
	node.Raw = s.slice(start, end)
	s.node = parent

	expression, ok := s.expressionBufferMap[node]
	if !ok {
		return
	}
	if len(node.Elements) > 0 {
		s.unknownError()
	}
	delete(s.expressionBufferMap, node)

	// Replace with ExpressionCharacterClass.
	newNode := &ExpressionCharacterClass{
		Parent:     parent,
		Start:      node.Start,
		End:        node.End,
		Raw:        node.Raw,
		Negate:     node.Negate,
		Expression: expression,
	}
	expression.setParent(newNode)
	if popped := popNode(parentElements); popped != Node(node) {
		s.unknownError()
	}
	*parentElements = append(*parentElements, newNode)
}

func (s *parserState) onCharacterClassRange(start int, end int) {
	parent, ok := s.node.(*CharacterClass)
	if !ok {
		s.unknownError()
	}
	// Replace the last three elements.
	elements := &parent.Elements
	max, ok := popNode(elements).(*Character)
	if !ok {
		s.unknownError()
	}
	if !parent.UnicodeSets {
		hyphen, ok := popNode(elements).(*Character)
		if !ok || hyphen.Value != hyphenMinus {
			s.unknownError()
		}
	}
	min, ok := popNode(elements).(*Character)
	if !ok {
		s.unknownError()
	}
	node := &CharacterClassRange{
		Parent: parent,
		Start:  start,
		End:    end,
		Raw:    s.slice(start, end),
		Min:    min,
		Max:    max,
	}
	min.Parent = node
	max.Parent = node
	*elements = append(*elements, node)
}

// classOperation is the shared body of onClassIntersection and onClassSubtraction.
func (s *parserState) classOperation(start int, end int, intersection bool) {
	parent, ok := s.node.(*CharacterClass)
	if !ok || !parent.UnicodeSets {
		s.unknownError()
	}
	// Replace the last two elements.
	right := popNode(&parent.Elements)
	left, buffered := s.expressionBufferMap[parent]
	if !buffered {
		left = popNode(&parent.Elements)
	}
	if left == nil || right == nil || !isClassSetOperand(right) {
		s.unknownError()
	}
	if intersection {
		if left.Type() == "ClassSubtraction" || (left.Type() != "ClassIntersection" && !isClassSetOperand(left)) {
			s.unknownError()
		}
	} else {
		if left.Type() == "ClassIntersection" || (left.Type() != "ClassSubtraction" && !isClassSetOperand(left)) {
			s.unknownError()
		}
	}
	var node Node
	if intersection {
		node = &ClassIntersection{Parent: parent, Start: start, End: end, Raw: s.slice(start, end), Left: left, Right: right}
	} else {
		node = &ClassSubtraction{Parent: parent, Start: start, End: end, Raw: s.slice(start, end), Left: left, Right: right}
	}
	left.setParent(node)
	right.setParent(node)
	if s.expressionBufferMap == nil {
		s.expressionBufferMap = map[*CharacterClass]Node{}
	}
	s.expressionBufferMap[parent] = node
}

func (s *parserState) onClassIntersection(start int, end int) {
	s.classOperation(start, end, true)
}

func (s *parserState) onClassSubtraction(start int, end int) {
	s.classOperation(start, end, false)
}

func (s *parserState) onClassStringDisjunctionEnter(start int) {
	parent, ok := s.node.(*CharacterClass)
	if !ok || !parent.UnicodeSets {
		s.unknownError()
	}
	node := &ClassStringDisjunction{Parent: parent, Start: start, End: start}
	s.node = node
	parent.Elements = append(parent.Elements, node)
}

func (s *parserState) onClassStringDisjunctionLeave(start int, end int) {
	node, ok := s.node.(*ClassStringDisjunction)
	if !ok {
		s.unknownError()
	}
	if _, ok := node.Parent.(*CharacterClass); !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}

func (s *parserState) onStringAlternativeEnter(start int) {
	parent, ok := s.node.(*ClassStringDisjunction)
	if !ok {
		s.unknownError()
	}
	node := &StringAlternative{Parent: parent, Start: start, End: start}
	s.node = node
	parent.Alternatives = append(parent.Alternatives, node)
}

func (s *parserState) onStringAlternativeLeave(start int, end int) {
	node, ok := s.node.(*StringAlternative)
	if !ok {
		s.unknownError()
	}
	node.End = end
	node.Raw = s.slice(start, end)
	s.node = node.Parent
}
