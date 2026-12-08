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
// Go translation of `RegExpVisitor` / `visitRegExpAST` of
// @eslint-community/regexpp 4.12.4 (src/visitor.ts, tag v4.12.4, commit
// 85e5eb27ed8bc11440a8553a4f51728fd191728f), as used by the SonarJS
// rules/helpers/regex/*.ts helpers (master @ 7d097df4).
// Ported symbols: RegExpVisitor.Handlers, RegExpVisitor, visitRegExpAST.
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
//   - `onXxxEnter` / `onXxxLeave` are fields of RegExpVisitorHandlers named
//     OnXxxEnter / OnXxxLeave; a nil field is an absent handler. All 40 handlers of
//     regexpp are present, and nodes are visited in regexpp's order (modifiers
//     before alternatives in a Group, `add` then `remove` in Modifiers, `min` then
//     `max` in a CharacterClassRange, `pattern` then `flags` in a RegExpLiteral).
//   - Go has no method value that is assignable to several handler fields of
//     different node types. A TS handler shared by several node types
//     (`onPatternEnter: checkAlternation, onGroupEnter: checkAlternation`) is
//     written as one function taking the Alternation interface and a one-line
//     closure per field (see rule_template.go).
//   - regexpp throws `Unknown type` for a node of an unknown type; the Go node set
//     is closed, so VisitRegExpAST panics only on a nil node.

package regex

// RegExpVisitorHandlers is the Go form of `RegExpVisitor.Handlers`.
type RegExpVisitorHandlers struct {
	OnAlternativeEnter              func(node *Alternative)
	OnAlternativeLeave              func(node *Alternative)
	OnAssertionEnter                func(node *Assertion)
	OnAssertionLeave                func(node *Assertion)
	OnBackreferenceEnter            func(node *Backreference)
	OnBackreferenceLeave            func(node *Backreference)
	OnCapturingGroupEnter           func(node *CapturingGroup)
	OnCapturingGroupLeave           func(node *CapturingGroup)
	OnCharacterEnter                func(node *Character)
	OnCharacterLeave                func(node *Character)
	OnCharacterClassEnter           func(node *CharacterClass)
	OnCharacterClassLeave           func(node *CharacterClass)
	OnCharacterClassRangeEnter      func(node *CharacterClassRange)
	OnCharacterClassRangeLeave      func(node *CharacterClassRange)
	OnCharacterSetEnter             func(node *CharacterSet)
	OnCharacterSetLeave             func(node *CharacterSet)
	OnClassIntersectionEnter        func(node *ClassIntersection)
	OnClassIntersectionLeave        func(node *ClassIntersection)
	OnClassStringDisjunctionEnter   func(node *ClassStringDisjunction)
	OnClassStringDisjunctionLeave   func(node *ClassStringDisjunction)
	OnClassSubtractionEnter         func(node *ClassSubtraction)
	OnClassSubtractionLeave         func(node *ClassSubtraction)
	OnExpressionCharacterClassEnter func(node *ExpressionCharacterClass)
	OnExpressionCharacterClassLeave func(node *ExpressionCharacterClass)
	OnFlagsEnter                    func(node *Flags)
	OnFlagsLeave                    func(node *Flags)
	OnGroupEnter                    func(node *Group)
	OnGroupLeave                    func(node *Group)
	OnModifierFlagsEnter            func(node *ModifierFlags)
	OnModifierFlagsLeave            func(node *ModifierFlags)
	OnModifiersEnter                func(node *Modifiers)
	OnModifiersLeave                func(node *Modifiers)
	OnPatternEnter                  func(node *Pattern)
	OnPatternLeave                  func(node *Pattern)
	OnQuantifierEnter               func(node *Quantifier)
	OnQuantifierLeave               func(node *Quantifier)
	OnRegExpLiteralEnter            func(node *RegExpLiteral)
	OnRegExpLiteralLeave            func(node *RegExpLiteral)
	OnStringAlternativeEnter        func(node *StringAlternative)
	OnStringAlternativeLeave        func(node *StringAlternative)
}

// regExpVisitor is `RegExpVisitor`.
type regExpVisitor struct {
	handlers RegExpVisitorHandlers
}

// VisitRegExpAST is the Go form of `visitRegExpAST(node, handlers)`: it visits
// node and its descendants.
func VisitRegExpAST(node Node, handlers RegExpVisitorHandlers) {
	(&regExpVisitor{handlers: handlers}).visit(node)
}

func (v *regExpVisitor) visit(node Node) {
	switch n := node.(type) {
	case *Alternative:
		v.visitAlternative(n)
	case *Assertion:
		v.visitAssertion(n)
	case *Backreference:
		v.visitBackreference(n)
	case *CapturingGroup:
		v.visitCapturingGroup(n)
	case *Character:
		v.visitCharacter(n)
	case *CharacterClass:
		v.visitCharacterClass(n)
	case *CharacterClassRange:
		v.visitCharacterClassRange(n)
	case *CharacterSet:
		v.visitCharacterSet(n)
	case *ClassIntersection:
		v.visitClassIntersection(n)
	case *ClassStringDisjunction:
		v.visitClassStringDisjunction(n)
	case *ClassSubtraction:
		v.visitClassSubtraction(n)
	case *ExpressionCharacterClass:
		v.visitExpressionCharacterClass(n)
	case *Flags:
		v.visitFlags(n)
	case *Group:
		v.visitGroup(n)
	case *ModifierFlags:
		v.visitModifierFlags(n)
	case *Modifiers:
		v.visitModifiers(n)
	case *Pattern:
		v.visitPattern(n)
	case *Quantifier:
		v.visitQuantifier(n)
	case *RegExpLiteral:
		v.visitRegExpLiteral(n)
	case *StringAlternative:
		v.visitStringAlternative(n)
	default:
		panic("Unknown type: " + node.Type())
	}
}

func (v *regExpVisitor) visitAlternatives(alternatives []*Alternative) {
	for _, alternative := range alternatives {
		v.visitAlternative(alternative)
	}
}

func (v *regExpVisitor) visitElements(elements []Node) {
	for _, element := range elements {
		v.visit(element)
	}
}

func (v *regExpVisitor) visitAlternative(node *Alternative) {
	if v.handlers.OnAlternativeEnter != nil {
		v.handlers.OnAlternativeEnter(node)
	}
	v.visitElements(node.Elements)
	if v.handlers.OnAlternativeLeave != nil {
		v.handlers.OnAlternativeLeave(node)
	}
}

func (v *regExpVisitor) visitAssertion(node *Assertion) {
	if v.handlers.OnAssertionEnter != nil {
		v.handlers.OnAssertionEnter(node)
	}
	if node.Kind == "lookahead" || node.Kind == "lookbehind" {
		v.visitAlternatives(node.Alternatives)
	}
	if v.handlers.OnAssertionLeave != nil {
		v.handlers.OnAssertionLeave(node)
	}
}

func (v *regExpVisitor) visitBackreference(node *Backreference) {
	if v.handlers.OnBackreferenceEnter != nil {
		v.handlers.OnBackreferenceEnter(node)
	}
	if v.handlers.OnBackreferenceLeave != nil {
		v.handlers.OnBackreferenceLeave(node)
	}
}

func (v *regExpVisitor) visitCapturingGroup(node *CapturingGroup) {
	if v.handlers.OnCapturingGroupEnter != nil {
		v.handlers.OnCapturingGroupEnter(node)
	}
	v.visitAlternatives(node.Alternatives)
	if v.handlers.OnCapturingGroupLeave != nil {
		v.handlers.OnCapturingGroupLeave(node)
	}
}

func (v *regExpVisitor) visitCharacter(node *Character) {
	if v.handlers.OnCharacterEnter != nil {
		v.handlers.OnCharacterEnter(node)
	}
	if v.handlers.OnCharacterLeave != nil {
		v.handlers.OnCharacterLeave(node)
	}
}

func (v *regExpVisitor) visitCharacterClass(node *CharacterClass) {
	if v.handlers.OnCharacterClassEnter != nil {
		v.handlers.OnCharacterClassEnter(node)
	}
	v.visitElements(node.Elements)
	if v.handlers.OnCharacterClassLeave != nil {
		v.handlers.OnCharacterClassLeave(node)
	}
}

func (v *regExpVisitor) visitCharacterClassRange(node *CharacterClassRange) {
	if v.handlers.OnCharacterClassRangeEnter != nil {
		v.handlers.OnCharacterClassRangeEnter(node)
	}
	v.visitCharacter(node.Min)
	v.visitCharacter(node.Max)
	if v.handlers.OnCharacterClassRangeLeave != nil {
		v.handlers.OnCharacterClassRangeLeave(node)
	}
}

func (v *regExpVisitor) visitCharacterSet(node *CharacterSet) {
	if v.handlers.OnCharacterSetEnter != nil {
		v.handlers.OnCharacterSetEnter(node)
	}
	if v.handlers.OnCharacterSetLeave != nil {
		v.handlers.OnCharacterSetLeave(node)
	}
}

func (v *regExpVisitor) visitClassIntersection(node *ClassIntersection) {
	if v.handlers.OnClassIntersectionEnter != nil {
		v.handlers.OnClassIntersectionEnter(node)
	}
	v.visit(node.Left)
	v.visit(node.Right)
	if v.handlers.OnClassIntersectionLeave != nil {
		v.handlers.OnClassIntersectionLeave(node)
	}
}

func (v *regExpVisitor) visitClassStringDisjunction(node *ClassStringDisjunction) {
	if v.handlers.OnClassStringDisjunctionEnter != nil {
		v.handlers.OnClassStringDisjunctionEnter(node)
	}
	for _, alternative := range node.Alternatives {
		v.visitStringAlternative(alternative)
	}
	if v.handlers.OnClassStringDisjunctionLeave != nil {
		v.handlers.OnClassStringDisjunctionLeave(node)
	}
}

func (v *regExpVisitor) visitClassSubtraction(node *ClassSubtraction) {
	if v.handlers.OnClassSubtractionEnter != nil {
		v.handlers.OnClassSubtractionEnter(node)
	}
	v.visit(node.Left)
	v.visit(node.Right)
	if v.handlers.OnClassSubtractionLeave != nil {
		v.handlers.OnClassSubtractionLeave(node)
	}
}

func (v *regExpVisitor) visitExpressionCharacterClass(node *ExpressionCharacterClass) {
	if v.handlers.OnExpressionCharacterClassEnter != nil {
		v.handlers.OnExpressionCharacterClassEnter(node)
	}
	v.visit(node.Expression)
	if v.handlers.OnExpressionCharacterClassLeave != nil {
		v.handlers.OnExpressionCharacterClassLeave(node)
	}
}

func (v *regExpVisitor) visitFlags(node *Flags) {
	if v.handlers.OnFlagsEnter != nil {
		v.handlers.OnFlagsEnter(node)
	}
	if v.handlers.OnFlagsLeave != nil {
		v.handlers.OnFlagsLeave(node)
	}
}

func (v *regExpVisitor) visitGroup(node *Group) {
	if v.handlers.OnGroupEnter != nil {
		v.handlers.OnGroupEnter(node)
	}
	if node.Modifiers != nil {
		v.visitModifiers(node.Modifiers)
	}
	v.visitAlternatives(node.Alternatives)
	if v.handlers.OnGroupLeave != nil {
		v.handlers.OnGroupLeave(node)
	}
}

func (v *regExpVisitor) visitModifiers(node *Modifiers) {
	if v.handlers.OnModifiersEnter != nil {
		v.handlers.OnModifiersEnter(node)
	}
	if node.Add != nil {
		v.visitModifierFlags(node.Add)
	}
	if node.Remove != nil {
		v.visitModifierFlags(node.Remove)
	}
	if v.handlers.OnModifiersLeave != nil {
		v.handlers.OnModifiersLeave(node)
	}
}

func (v *regExpVisitor) visitModifierFlags(node *ModifierFlags) {
	if v.handlers.OnModifierFlagsEnter != nil {
		v.handlers.OnModifierFlagsEnter(node)
	}
	if v.handlers.OnModifierFlagsLeave != nil {
		v.handlers.OnModifierFlagsLeave(node)
	}
}

func (v *regExpVisitor) visitPattern(node *Pattern) {
	if v.handlers.OnPatternEnter != nil {
		v.handlers.OnPatternEnter(node)
	}
	v.visitAlternatives(node.Alternatives)
	if v.handlers.OnPatternLeave != nil {
		v.handlers.OnPatternLeave(node)
	}
}

func (v *regExpVisitor) visitQuantifier(node *Quantifier) {
	if v.handlers.OnQuantifierEnter != nil {
		v.handlers.OnQuantifierEnter(node)
	}
	v.visit(node.Element)
	if v.handlers.OnQuantifierLeave != nil {
		v.handlers.OnQuantifierLeave(node)
	}
}

func (v *regExpVisitor) visitRegExpLiteral(node *RegExpLiteral) {
	if v.handlers.OnRegExpLiteralEnter != nil {
		v.handlers.OnRegExpLiteralEnter(node)
	}
	v.visitPattern(node.Pattern)
	v.visitFlags(node.Flags)
	if v.handlers.OnRegExpLiteralLeave != nil {
		v.handlers.OnRegExpLiteralLeave(node)
	}
}

func (v *regExpVisitor) visitStringAlternative(node *StringAlternative) {
	if v.handlers.OnStringAlternativeEnter != nil {
		v.handlers.OnStringAlternativeEnter(node)
	}
	for _, element := range node.Elements {
		v.visitCharacter(element)
	}
	if v.handlers.OnStringAlternativeLeave != nil {
		v.handlers.OnStringAlternativeLeave(node)
	}
}
