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
// Tests ported from regexp-ast-analysis 0.7.1 tests/basic.ts (isStrictBackreference,
// isEmptyBackreference, getEffectiveMaximumRepetition, getClosestAncestor,
// "hasSomeAncestor and hasSomeDescendant condition") and tests/chars.ts (Chars.*),
// plus Go-only tests of GetMatchingDirection, GetLengthRange and FollowPaths.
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
//   - getCapturingGroupNumber and getPattern are not ported, so their tests are not.
//   - The v-flag pattern of the hasSomeAncestor test uses \q{foo|bar|} (strings); the
//     parse works but only the node relations are checked, which need no string sets.
//   - regexpp 4.12.4 here replaces the regexpp 4.12.x of the TS tests.

package regexpastanalysis

import (
	"math"
	"strings"
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
)

func parse(t *testing.T, literal string) *regex.RegExpLiteral {
	t.Helper()
	ast, err := regex.ParseRegExpLiteral(literal)
	if err != nil {
		t.Fatalf("%s: %v", literal, err)
	}
	return ast
}

// allNodes lists the node and its descendants in DFS order (TS allDescendantNodes / select).
func allNodes(root regex.Node) []regex.Node {
	var nodes []regex.Node
	HasSomeDescendant(root, func(n regex.Node) bool {
		nodes = append(nodes, n)
		return false
	})
	return nodes
}

func backreferences(root regex.Node) []*regex.Backreference {
	var refs []*regex.Backreference
	for _, n := range allNodes(root) {
		if b, ok := n.(*regex.Backreference); ok {
			refs = append(refs, b)
		}
	}
	return refs
}

func TestIsStrictBackreference(t *testing.T) {
	for expected, patterns := range map[bool][]string{
		true: {`/(a)\1/`, `/(a)(?:b|\1)/`, `/(a)\1?/`, `/(?<=\1(a))b/`, `/(?!(a)\1)/`},
		false: {`/(a)|\1/`, `/(a\1)/`, `/(?:(a)|b)\1/`, `/(a)?\1/`, `/(?<=(a)\1)b/`, `/(?=\1(a))/`,
			`/(?!(a))\w\1/`, `/(?!(?!(a)))\w\1/`},
	} {
		for _, p := range patterns {
			for _, ref := range backreferences(parse(t, p)) {
				if got := IsStrictBackreference(ref); got != expected {
					t.Errorf("%s: isStrictBackreference = %v, want %v", p, got, expected)
				}
			}
		}
	}
}

func TestIsEmptyBackreference(t *testing.T) {
	for expected, patterns := range map[bool][]string{
		true: {`/(\b)a\1/`, `/(a)b|\1/`, `/(a\1)/`, `/\1(a)/`, `/(?:\1(a))+/`, `/(?<=(a)\1)b/`,
			`/(?!(a))\w\1/`, `/(?!(?!(a)))\w\1/`, `/(\3)(\1)(\2)/`},
		false: {`/(?:(a)|b)\1/`, `/(a)?\1/`, `/(a)\1/`, `/(?=(a))\w\1/`, `/(?!(a)\1)/`},
	} {
		for _, p := range patterns {
			ast := parse(t, p)
			for _, ref := range backreferences(ast) {
				if got := IsEmptyBackreference(ref, refa.FlagsFromAST(ast.Flags)); got != expected {
					t.Errorf("%s: isEmptyBackreference = %v, want %v", p, got, expected)
				}
			}
		}
	}
}

func selectFirstWithRaw(t *testing.T, root regex.Node, raw string) regex.Node {
	t.Helper()
	for _, n := range allNodes(root) {
		if n.NodeRaw() == raw {
			return n
		}
	}
	t.Fatalf("no node with raw %q", raw)
	return nil
}

func TestGetEffectiveMaximumRepetition(t *testing.T) {
	for _, c := range []struct {
		pattern, raw string
		expected     float64
	}{
		{`/a/`, `a`, 1},
		{`/a?/`, `a`, 1},
		{`/a+/`, `a`, math.Inf(1)},
		{`/a+/`, `a+`, 1},
		{`/((a{0,8}){0,8}){0,8}/`, `a`, 512},
		{`/(ba{0})+/`, `a`, 0},
		{`/(ba{0})+/`, `a{0}`, math.Inf(1)},
		{`/(\w(?!a{3}b))+/`, `a`, 3},
	} {
		ast := parse(t, c.pattern)
		element := selectFirstWithRaw(t, ast.Pattern, c.raw)
		if got := GetEffectiveMaximumRepetition(element); got != c.expected {
			t.Errorf("%s `%s`: %v, want %v", c.pattern, c.raw, got, c.expected)
		}
	}
}

func TestGetClosestAncestor(t *testing.T) {
	for _, c := range []struct {
		pattern, expected, expectedType string
	}{
		{`/a(?<a>)(?<b>)b/`, `a(?<a>)(?<b>)b`, "Alternative"},
		{`/a(?<a>(?<b>))/`, `(?<a>(?<b>))`, "CapturingGroup"},
		{`/(?<a>)|(?<b>)/`, ``, "Pattern"},
		{`/a(?:a(?:a(?<a>))a|a(?<b>))a/`, `(?:a(?:a(?<a>))a|a(?<b>))`, "Group"},
	} {
		ast := parse(t, c.pattern)
		var a, b regex.Node
		for _, n := range allNodes(ast.Pattern) {
			if g, ok := n.(*regex.CapturingGroup); ok {
				if g.Name == "a" {
					a = g
				} else if g.Name == "b" {
					b = g
				}
			}
		}
		actual := GetClosestAncestor(a, b)
		if actual != GetClosestAncestor(b, a) {
			t.Errorf("%s: not symmetric", c.pattern)
		}
		if GetClosestAncestor(a, a) != a || GetClosestAncestor(b, b) != b {
			t.Errorf("%s: not trivial for equal nodes", c.pattern)
		}
		if actual.Type() != c.expectedType {
			t.Errorf("%s: type %s, want %s", c.pattern, actual.Type(), c.expectedType)
		}
		if c.expected != "" && actual != selectFirstWithRaw(t, ast.Pattern.Alternatives[0], c.expected) {
			t.Errorf("%s: wrong ancestor `%s`", c.pattern, actual.NodeRaw())
		}
	}
}

func TestHasSomeAncestorAndDescendantCondition(t *testing.T) {
	for _, p := range []string{
		`/a+|(?!(?:b?|d{1,})c)|(a)(\1b)[a-bc]/g`,
		`/a+|(?!(?:b?|d{1,})c)|(a)(\1b)[a-bc]/gv`,
		`/a[a-b\q{foo|bar|}[a--b][^\w&&\d]]/gv`,
	} {
		nodes := allNodes(parse(t, p))
		for _, a := range nodes {
			for _, b := range nodes {
				if HasSomeAncestorNode(a, b) != HasSomeAncestor(a, func(an regex.Node) bool { return an == b }) {
					t.Fatalf("%s: ancestor node/function forms differ", p)
				}
				inDescendants := false
				for _, d := range allNodes(a) {
					if d == b {
						inDescendants = true
					}
				}
				if HasSomeDescendant(a, func(d regex.Node) bool { return d == b }) != inDescendants {
					t.Fatalf("%s: HasSomeDescendant differs from the descendant list", p)
				}
				if a == b {
					if HasSomeAncestorNode(a, b) || HasSomeAncestorNode(b, a) {
						t.Fatalf("%s: a node is not its own ancestor", p)
					}
				} else if inDescendants != HasSomeAncestorNode(b, a) {
					t.Fatalf("%s: descendant and ancestor relations differ", p)
				}
			}
		}
	}
}

// single returns the only element of the pattern.
func single(t *testing.T, ast *regex.RegExpLiteral) regex.Node {
	t.Helper()
	return ast.Pattern.Alternatives[0].Elements[0]
}

func TestChars(t *testing.T) {
	check := func(name string, patterns []string, want func(refa.Flags) *refa.CharSet) {
		for _, p := range patterns {
			ast := parse(t, p)
			flags := refa.FlagsFromAST(ast.Flags)
			got := ToUnicodeSet(single(t, ast), flags).Chars()
			if !want(flags).Equals(got) {
				t.Errorf("Chars.%s: %s differs", name, p)
			}
		}
	}
	check("empty", []string{`/[]/`, `/[]/u`, `/[^\s\S]/`, `/[^\s\S]/u`}, CharsEmpty)
	check("all", []string{`/[^]/`, `/[^]/u`, `/./s`, `/./su`}, CharsAll)
	check("word", []string{`/\w/`, `/\w/u`, `/\w/i`, `/\w/iu`}, CharsWord)
	check("digit", []string{`/\d/`, `/\d/u`, `/\d/i`, `/\d/iu`}, CharsDigit)
	check("space", []string{`/\s/`, `/\s/u`}, CharsSpace)
	check("lineTerminator", []string{`/./`, `/./u`}, func(f refa.Flags) *refa.CharSet { return CharsLineTerminator(f).Negate() })
	if !CharsEmpty(refa.Flags{}).IsEmpty() || !CharsAll(refa.Flags{Unicode: true}).IsAll() {
		t.Error("Chars.empty/all")
	}
}

func TestGetMatchingDirection(t *testing.T) {
	ast := parse(t, `/a(?<=b(?=c))d/`)
	got := map[string]MatchingDirection{}
	for _, n := range allNodes(ast.Pattern) {
		if c, ok := n.(*regex.Character); ok {
			got[c.Raw] = GetMatchingDirection(c)
		}
	}
	want := map[string]MatchingDirection{"a": LTR, "b": RTL, "c": LTR, "d": LTR}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("direction of %s: %s, want %s", k, got[k], v)
		}
	}
}

func TestGetLengthRange(t *testing.T) {
	for _, c := range []struct {
		pattern  string
		min, max float64
	}{
		{`/a/`, 1, 1},
		{`/a?/`, 0, 1},
		{`/a+b{2,3}/`, 3, math.Inf(1)},
		{`/(?:a|bc)d/`, 2, 3},
		{`/(?=a)/`, 0, 0},
		{`/(a)\1/`, 2, 2},
		{`/(a)?\1/`, 0, 2},
	} {
		ast := parse(t, c.pattern)
		got := getLengthRangeAlternatives(ast.Pattern.Alternatives, refa.FlagsFromAST(ast.Flags))
		if got.Min != c.min || got.Max != c.max {
			t.Errorf("%s: %v, want {%v %v}", c.pattern, got, c.min, c.max)
		}
	}
}

// TestFollowPaths records the order of enter/leave calls, the join sizes and the end
// reasons for a small pattern (Go-only: regexp-ast-analysis has no direct test of
// followPaths; its behaviour is covered through next-char).
func TestFollowPaths(t *testing.T) {
	ast := parse(t, `/a(b|c)d*e/`)
	var trace []string
	first := ast.Pattern.Alternatives[0].Elements[0]
	FollowPaths(first, "enter", 0, FollowOperations[int]{
		Join: func(states []int, _ MatchingDirection) int {
			trace = append(trace, "join"+string(rune('0'+len(states))))
			return len(states)
		},
		Enter: func(e regex.Node, s int, _ MatchingDirection) int {
			trace = append(trace, "enter:"+e.NodeRaw())
			return s
		},
		EndPath: func(s int, _ MatchingDirection, r FollowEndReason) int {
			trace = append(trace, "end:"+string(r))
			return s
		},
	}, "")
	got := strings.Join(trace, " ")
	want := "enter:a enter:(b|c) enter:b enter:c join2 enter:d* enter:d join2 enter:e end:pattern"
	if got != want {
		t.Errorf("trace\n got %s\nwant %s", got, want)
	}
}
