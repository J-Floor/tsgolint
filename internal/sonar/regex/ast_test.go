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
// Go translation of the parser tests of @eslint-community/regexpp 4.12.4
// (test/parser.ts and test/fixtures/parser/literal, tag v4.12.4, commit
// 85e5eb27ed8bc11440a8553a4f51728fd191728f) for ParseRegExpLiteral.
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
//   - Only the fixtures whose options have `strict` unset or false are run, and
//     all of them (any ecmaVersion) are parsed at ecmaVersion 2025. Every valid
//     fixture's AST matches exactly. The invalid-pattern files that are only
//     invalid because of a lower ecmaVersion are skipped (version2025Valid).
//   - An invalid fixture only has to fail to parse; the error message and index
//     are not compared (the Go messages omit the `/pattern/flags:` prefix; see
//     regexpp.go DIVERGENCES).
//   - The AST comparison encodes the Go tree with regexpp's cloneWithoutCircular
//     convention (parent / resolved / references become "♻️" + relative path) and
//     compares it with the fixture JSON. A Quantifier `max` of Infinity is
//     "$$Infinity" in the fixtures. A lone surrogate in a string is "�"
//     (U+FFFD) in the fixture files (they were saved as UTF-8), so the Go strings
//     are compared after the same replacement.

package regex

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type regexppFixture struct {
	F   string `json:"f"`
	V   *int   `json:"v"`
	S   string `json:"s"`
	AST any    `json:"ast"`
}

func loadRegexppFixtures(t *testing.T) []regexppFixture {
	t.Helper()
	var fixtures []regexppFixture
	if err := json.Unmarshal(gunzipBase64(t, regexppFixturesGzipBase64), &fixtures); err != nil {
		t.Fatal(err)
	}
	return fixtures
}

// version2025Valid lists the invalid-pattern fixture files whose patterns are
// rejected only because of their (lower) ecmaVersion.
var version2025Valid = map[string]string{
	"duplicate-named-capturing-group-invalid-2024.json": "duplicate named groups are valid since ES2025",
	"modifiers-invalid-2024.json":                       "regular expression modifiers are valid since ES2025",
	"lookbehind-assertion-invalid-2017.json":            "lookbehind assertions are valid since ES2018",
	"named-capturing-group-invalid-2017.json":           "named groups and \\k are valid since ES2018",
	"unicode-property-escape-invalid-2017.json":         "property escapes are valid since ES2018",
}

func TestParseRegExpLiteralFixtures(t *testing.T) {
	fixtures := loadRegexppFixtures(t)
	if len(fixtures) < 5000 {
		t.Fatalf("expected the regexpp fixtures, got %d", len(fixtures))
	}
	valid, invalid, skipped := 0, 0, 0
	for _, fixture := range fixtures {
		key := fixture.F + " " + fixture.S
		literal, err := ParseRegExpLiteral(fixture.S)
		if fixture.AST == nil {
			if reason, ok := version2025Valid[fixture.F]; ok {
				_ = reason
				skipped++
				continue
			}
			invalid++
			if err == nil {
				t.Errorf("%s: should throw a syntax error", key)
			}
			continue
		}
		valid++
		if err != nil {
			t.Errorf("%s: unexpected error %v", key, err)
			continue
		}
		actual := cloneWithoutCircular(literal)
		if !reflect.DeepEqual(actual, fixture.AST) {
			t.Errorf("%s: AST mismatch: %s", key, firstDifference("", actual, fixture.AST))
		}
	}
	t.Logf("valid=%d invalid=%d skipped=%d", valid, invalid, skipped)
}

func firstDifference(path string, actual any, expected any) string {
	switch e := expected.(type) {
	case map[string]any:
		a, ok := actual.(map[string]any)
		if !ok {
			return fmt.Sprintf("%s: got %v, want an object", path, actual)
		}
		for k, ev := range e {
			av, present := a[k]
			if !present {
				return fmt.Sprintf("%s/%s: missing", path, k)
			}
			if d := firstDifference(path+"/"+k, av, ev); d != "" {
				return d
			}
		}
		for k := range a {
			if _, present := e[k]; !present {
				return fmt.Sprintf("%s/%s: unexpected", path, k)
			}
		}
		return ""
	case []any:
		a, ok := actual.([]any)
		if !ok || len(a) != len(e) {
			return fmt.Sprintf("%s: got %v, want %v", path, actual, expected)
		}
		for i := range e {
			if d := firstDifference(path+"/"+strconv.Itoa(i), a[i], e[i]); d != "" {
				return d
			}
		}
		return ""
	}
	if !reflect.DeepEqual(actual, expected) {
		return fmt.Sprintf("%s: got %#v, want %#v", path, actual, expected)
	}
	return ""
}

// --- cloneWithoutCircular (regexpp scripts/clone-without-circular.ts) ---

type jsonField struct {
	key   string
	value any // Node, []Node, []*X, scalar or nil
}

func isRef(key string) bool { return key == "parent" || key == "resolved" || key == "references" }

func nodeList[T Node](list []T) []Node {
	out := make([]Node, len(list))
	for i, n := range list {
		out[i] = n
	}
	return out
}

func parentValue(n Node) any {
	if p := n.NodeParent(); p != nil {
		return p
	}
	return nil
}

func nodeFields(n Node) []jsonField {
	base := []jsonField{
		{"type", n.Type()},
		{"parent", parentValue(n)},
		{"start", float64(n.NodeStart())},
		{"end", float64(n.NodeEnd())},
		{"raw", n.NodeRaw()},
	}
	var extra []jsonField
	switch n := n.(type) {
	case *RegExpLiteral:
		extra = []jsonField{{"pattern", n.Pattern}, {"flags", n.Flags}}
	case *Pattern:
		extra = []jsonField{{"alternatives", nodeList(n.Alternatives)}}
	case *Alternative:
		extra = []jsonField{{"elements", n.Elements}}
	case *Group:
		var modifiers any
		if n.Modifiers != nil {
			modifiers = n.Modifiers
		}
		extra = []jsonField{{"modifiers", modifiers}, {"alternatives", nodeList(n.Alternatives)}}
	case *CapturingGroup:
		var name any
		if n.HasName {
			name = n.Name
		}
		extra = []jsonField{{"name", name}, {"alternatives", nodeList(n.Alternatives)}, {"references", nodeList(n.References)}}
	case *Assertion:
		switch n.Kind {
		case "start", "end":
			extra = []jsonField{{"kind", n.Kind}}
		case "word":
			extra = []jsonField{{"kind", n.Kind}, {"negate", n.Negate}}
		default:
			extra = []jsonField{{"kind", n.Kind}, {"negate", n.Negate}, {"alternatives", nodeList(n.Alternatives)}}
		}
	case *Quantifier:
		var max any = n.Max
		if math.IsInf(n.Max, 1) {
			max = "$$Infinity" // the fixtures' encoding of Infinity
		}
		extra = []jsonField{{"min", n.Min}, {"max", max}, {"greedy", n.Greedy}, {"element", n.Element}}
	case *CharacterClass:
		extra = []jsonField{{"unicodeSets", n.UnicodeSets}, {"negate", n.Negate}, {"elements", n.Elements}}
	case *CharacterClassRange:
		extra = []jsonField{{"min", n.Min}, {"max", n.Max}}
	case *CharacterSet:
		switch n.Kind {
		case "any":
			extra = []jsonField{{"kind", n.Kind}}
		case "property":
			var value any
			if n.HasValue {
				value = n.Value
			}
			extra = []jsonField{{"kind", n.Kind}, {"strings", n.Strings}, {"key", n.Key}, {"value", value}, {"negate", n.Negate}}
		default:
			extra = []jsonField{{"kind", n.Kind}, {"negate", n.Negate}}
		}
	case *ExpressionCharacterClass:
		extra = []jsonField{{"negate", n.Negate}, {"expression", n.Expression}}
	case *ClassIntersection:
		extra = []jsonField{{"left", n.Left}, {"right", n.Right}}
	case *ClassSubtraction:
		extra = []jsonField{{"left", n.Left}, {"right", n.Right}}
	case *ClassStringDisjunction:
		extra = []jsonField{{"alternatives", nodeList(n.Alternatives)}}
	case *StringAlternative:
		extra = []jsonField{{"elements", nodeList(n.Elements)}}
	case *Character:
		extra = []jsonField{{"value", float64(n.Value)}}
	case *Backreference:
		var ref any = float64(n.RefNumber)
		if n.RefIsName {
			ref = n.RefName
		}
		var resolved any
		if n.Ambiguous {
			resolved = nodeList(n.Resolved)
		} else {
			resolved = n.Resolved[0]
		}
		extra = []jsonField{{"ref", ref}, {"ambiguous", n.Ambiguous}, {"resolved", resolved}}
	case *Modifiers:
		var remove any
		if n.Remove != nil {
			remove = n.Remove
		}
		extra = []jsonField{{"add", n.Add}, {"remove", remove}}
	case *ModifierFlags:
		extra = []jsonField{{"dotAll", n.DotAll}, {"ignoreCase", n.IgnoreCase}, {"multiline", n.Multiline}}
	case *Flags:
		extra = []jsonField{
			{"dotAll", n.DotAll}, {"global", n.Global}, {"hasIndices", n.HasIndices}, {"ignoreCase", n.IgnoreCase},
			{"multiline", n.Multiline}, {"sticky", n.Sticky}, {"unicode", n.Unicode}, {"unicodeSets", n.UnicodeSets},
		}
	default:
		panic(fmt.Sprintf("unknown node %T", n))
	}
	return append(base, extra...)
}

func asNodeSlice(v any) ([]Node, bool) {
	switch s := v.(type) {
	case []Node:
		return s, true
	}
	return nil, false
}

func asNode(v any) (Node, bool) {
	switch n := v.(type) {
	case nil:
		return nil, false
	case Node:
		return n, true
	}
	return nil, false
}

func resolveLocation(obj Node, path []string, pathMap map[Node]string) {
	pathMap[obj] = "/" + strings.Join(path, "/")
	for _, f := range nodeFields(obj) {
		if isRef(f.key) {
			continue
		}
		if list, ok := asNodeSlice(f.value); ok {
			for i, el := range list {
				resolveLocation(el, append(append([]string{}, path...), f.key, strconv.Itoa(i)), pathMap)
			}
		} else if el, ok := asNode(f.value); ok {
			resolveLocation(el, append(append([]string{}, path...), f.key), pathMap)
		}
	}
}

func posixRelative(from string, to string) string {
	split := func(p string) []string {
		var out []string
		for _, s := range strings.Split(p, "/") {
			if s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	f, t := split(from), split(to)
	common := 0
	for common < len(f) && common < len(t) && f[common] == t[common] {
		common++
	}
	var parts []string
	for i := common; i < len(f); i++ {
		parts = append(parts, "..")
	}
	parts = append(parts, t[common:]...)
	return strings.Join(parts, "/")
}

func relativePath(from Node, to any, pathMap map[Node]string) any {
	if list, ok := asNodeSlice(to); ok {
		out := make([]any, len(list))
		for i, el := range list {
			out[i] = relativePath(from, el, pathMap)
		}
		return out
	}
	node, ok := asNode(to)
	if !ok {
		return nil
	}
	return "♻️" + posixRelative(pathMap[from], pathMap[node])
}

func cloneNode(x Node, pathMap map[Node]string) map[string]any {
	y := map[string]any{}
	for _, f := range nodeFields(x) {
		switch {
		case isRef(f.key):
			y[f.key] = relativePath(x, f.value, pathMap)
		default:
			y[f.key] = cloneValue(f.value, pathMap)
		}
	}
	return y
}

func cloneValue(v any, pathMap map[Node]string) any {
	if list, ok := asNodeSlice(v); ok {
		out := make([]any, len(list))
		for i, el := range list {
			out[i] = cloneNode(el, pathMap)
		}
		return out
	}
	if n, ok := asNode(v); ok {
		return cloneNode(n, pathMap)
	}
	if str, ok := v.(string); ok {
		return lossyUTF8(str)
	}
	return v
}

// lossyUTF8 replaces every lone surrogate by U+FFFD, as saving the JS string as
// UTF-8 does.
func lossyUTF8(s string) string {
	var b strings.Builder
	units := toUTF16(s)
	for i := 0; i < len(units); i++ {
		c := int(units[i])
		if isLeadSurrogate(c) && i+1 < len(units) && isTrailSurrogate(int(units[i+1])) {
			b.WriteRune(rune(combineSurrogatePair(c, int(units[i+1]))))
			i++
		} else if c >= 0xD800 && c <= 0xDFFF {
			b.WriteRune('\uFFFD')
		} else {
			b.WriteRune(rune(c))
		}
	}
	return b.String()
}

func cloneWithoutCircular(root Node) any {
	pathMap := map[Node]string{}
	resolveLocation(root, nil, pathMap)
	return cloneNode(root, pathMap)
}

func gunzipBase64(t *testing.T, encoded string) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestVisitRegExpAST is test/visitor.ts of regexpp 4.12.4 (fixtures/visitor/full.json,
// options {}): the enter / leave history of every handler.
func TestVisitRegExpAST(t *testing.T) {
	var patterns map[string][]string
	if err := json.Unmarshal(gunzipBase64(t, regexppVisitorFixturesGzipBase64), &patterns); err != nil {
		t.Fatal(err)
	}
	if len(patterns) < 100 {
		t.Fatalf("expected the regexpp visitor fixtures, got %d", len(patterns))
	}
	for source, expected := range patterns {
		literal, err := ParseRegExpLiteral(source)
		if err != nil {
			t.Errorf("%s: %v", source, err)
			continue
		}
		var history []string
		enter := func(typeName string, raw string) { history = append(history, "enter:"+typeName+":"+lossyUTF8(raw)) }
		leave := func(typeName string, raw string) { history = append(history, "leave:"+typeName+":"+lossyUTF8(raw)) }
		VisitRegExpAST(literal, RegExpVisitorHandlers{
			OnAlternativeEnter:              func(n *Alternative) { enter(n.Type(), n.Raw) },
			OnAssertionEnter:                func(n *Assertion) { enter(n.Type(), n.Raw) },
			OnBackreferenceEnter:            func(n *Backreference) { enter(n.Type(), n.Raw) },
			OnCapturingGroupEnter:           func(n *CapturingGroup) { enter(n.Type(), n.Raw) },
			OnCharacterEnter:                func(n *Character) { enter(n.Type(), n.Raw) },
			OnCharacterClassEnter:           func(n *CharacterClass) { enter(n.Type(), n.Raw) },
			OnCharacterClassRangeEnter:      func(n *CharacterClassRange) { enter(n.Type(), n.Raw) },
			OnCharacterSetEnter:             func(n *CharacterSet) { enter(n.Type(), n.Raw) },
			OnClassIntersectionEnter:        func(n *ClassIntersection) { enter(n.Type(), n.Raw) },
			OnClassStringDisjunctionEnter:   func(n *ClassStringDisjunction) { enter(n.Type(), n.Raw) },
			OnClassSubtractionEnter:         func(n *ClassSubtraction) { enter(n.Type(), n.Raw) },
			OnExpressionCharacterClassEnter: func(n *ExpressionCharacterClass) { enter(n.Type(), n.Raw) },
			OnFlagsEnter:                    func(n *Flags) { enter(n.Type(), n.Raw) },
			OnGroupEnter:                    func(n *Group) { enter(n.Type(), n.Raw) },
			OnModifierFlagsEnter:            func(n *ModifierFlags) { enter(n.Type(), n.Raw) },
			OnModifiersEnter:                func(n *Modifiers) { enter(n.Type(), n.Raw) },
			OnPatternEnter:                  func(n *Pattern) { enter(n.Type(), n.Raw) },
			OnQuantifierEnter:               func(n *Quantifier) { enter(n.Type(), n.Raw) },
			OnRegExpLiteralEnter:            func(n *RegExpLiteral) { enter(n.Type(), n.Raw) },
			OnStringAlternativeEnter:        func(n *StringAlternative) { enter(n.Type(), n.Raw) },
			OnAlternativeLeave:              func(n *Alternative) { leave(n.Type(), n.Raw) },
			OnAssertionLeave:                func(n *Assertion) { leave(n.Type(), n.Raw) },
			OnBackreferenceLeave:            func(n *Backreference) { leave(n.Type(), n.Raw) },
			OnCapturingGroupLeave:           func(n *CapturingGroup) { leave(n.Type(), n.Raw) },
			OnCharacterLeave:                func(n *Character) { leave(n.Type(), n.Raw) },
			OnCharacterClassLeave:           func(n *CharacterClass) { leave(n.Type(), n.Raw) },
			OnCharacterClassRangeLeave:      func(n *CharacterClassRange) { leave(n.Type(), n.Raw) },
			OnCharacterSetLeave:             func(n *CharacterSet) { leave(n.Type(), n.Raw) },
			OnClassIntersectionLeave:        func(n *ClassIntersection) { leave(n.Type(), n.Raw) },
			OnClassStringDisjunctionLeave:   func(n *ClassStringDisjunction) { leave(n.Type(), n.Raw) },
			OnClassSubtractionLeave:         func(n *ClassSubtraction) { leave(n.Type(), n.Raw) },
			OnExpressionCharacterClassLeave: func(n *ExpressionCharacterClass) { leave(n.Type(), n.Raw) },
			OnFlagsLeave:                    func(n *Flags) { leave(n.Type(), n.Raw) },
			OnGroupLeave:                    func(n *Group) { leave(n.Type(), n.Raw) },
			OnModifierFlagsLeave:            func(n *ModifierFlags) { leave(n.Type(), n.Raw) },
			OnModifiersLeave:                func(n *Modifiers) { leave(n.Type(), n.Raw) },
			OnPatternLeave:                  func(n *Pattern) { leave(n.Type(), n.Raw) },
			OnQuantifierLeave:               func(n *Quantifier) { leave(n.Type(), n.Raw) },
			OnRegExpLiteralLeave:            func(n *RegExpLiteral) { leave(n.Type(), n.Raw) },
			OnStringAlternativeLeave:        func(n *StringAlternative) { leave(n.Type(), n.Raw) },
		})
		if !reflect.DeepEqual(history, expected) {
			t.Errorf("%s: visit history differs:\n got %q\nwant %q", source, history, expected)
		}
	}
}

// TestParseRegExpLiteralNestedGroups is the regexpp parser.ts test "should parse
// duplicate group names in deeply nested alternatives" (through
// ParseRegExpLiteral).
func TestParseRegExpLiteralNestedGroups(t *testing.T) {
	depth := 16
	pattern := strings.Repeat("(?:", depth) + "(?:(?<x>a))|(?:(?:(?<x>b)))" + strings.Repeat(")", depth)
	if _, err := ParseRegExpLiteral("/" + pattern + "/"); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseRegExpLiteral(`/\/`); err == nil {
		t.Fatal("expected a syntax error on a pattern ending with a backslash")
	}
}
