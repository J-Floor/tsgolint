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
// Tests for the regexpp port (regexpp.go) and the tokenizer
// (rules/helpers/regex/tokenizer.ts at commit 7d097df4). The expectations were
// generated with Node (V8) and @eslint-community/regexpp 4.12.4: for each case,
// `String(new RegExp(pattern, flags))` (or the flag error), then
// `regexpp.parseRegExpLiteral` of that source and the capturing groups and
// backreferences that `visitRegExpAST` visits. The tokenizer expectations come
// from running tokenizer.ts itself.
//
// DIVERGENCES: none known.

package regex

import (
	"testing"
)

type groupExpect struct {
	name    string
	hasName bool
	start   int
	end     int
	refs    []int // indexes into the backreferences of the case
}

type backrefExpect struct {
	isName    bool
	number    int
	name      string
	start     int
	end       int
	ambiguous bool
	resolved  []int // indexes into the groups of the case
}

type parseCase struct {
	pattern  string
	flags    string
	sourceOk bool // false when `new RegExp(pattern, flags)` throws for the flags
	source   string
	ok       bool // false when regexpp throws
	groups   []groupExpect
	backrefs []backrefExpect
}

// Named groups, backreferences, escapes, character classes (legacy, u and v
// modes), modifiers, quantifiers, flags, V8 source escaping, invalid patterns.
var parseCases = []parseCase{
	{pattern: "(?<foo>\\w)", flags: "", sourceOk: true, source: "/(?<foo>\\w)/", ok: true,
		groups: []groupExpect{{name: "foo", hasName: true, start: 1, end: 11, refs: []int{}}}},
	{pattern: "(?<foo>a)(?<bar>b)", flags: "", sourceOk: true, source: "/(?<foo>a)(?<bar>b)/", ok: true,
		groups: []groupExpect{{name: "foo", hasName: true, start: 1, end: 10, refs: []int{}}, {name: "bar", hasName: true, start: 10, end: 19, refs: []int{}}}},
	{pattern: "(a)(?<b>c)", flags: "", sourceOk: true, source: "/(a)(?<b>c)/", ok: true,
		groups: []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}, {name: "b", hasName: true, start: 4, end: 11, refs: []int{}}}},
	{pattern: "(?<$a_1>x)", flags: "", sourceOk: true, source: "/(?<$a_1>x)/", ok: true,
		groups: []groupExpect{{name: "$a_1", hasName: true, start: 1, end: 11, refs: []int{}}}},
	{pattern: "(?<\\u0061b>x)", flags: "", sourceOk: true, source: "/(?<\\u0061b>x)/", ok: true,
		groups: []groupExpect{{name: "ab", hasName: true, start: 1, end: 14, refs: []int{}}}},
	{pattern: "(?<a>x)|(?<a>y)", flags: "", sourceOk: true, source: "/(?<a>x)|(?<a>y)/", ok: true,
		groups: []groupExpect{{name: "a", hasName: true, start: 1, end: 8, refs: []int{}}, {name: "a", hasName: true, start: 9, end: 16, refs: []int{}}}},
	{pattern: "(?<a>x)(?<a>y)", flags: "", sourceOk: true, source: "/(?<a>x)(?<a>y)/", ok: false},
	{pattern: "(?<a>x)|(?<a>y)\\k<a>", flags: "", sourceOk: true, source: "/(?<a>x)|(?<a>y)\\k<a>/", ok: true,
		groups:   []groupExpect{{name: "a", hasName: true, start: 1, end: 8, refs: []int{0}}, {name: "a", hasName: true, start: 9, end: 16, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: true, number: 0, name: "a", start: 16, end: 21, ambiguous: true, resolved: []int{0, 1}}}},
	{pattern: "(?:(?<a>x)|(?<a>y))\\k<a>", flags: "", sourceOk: true, source: "/(?:(?<a>x)|(?<a>y))\\k<a>/", ok: true,
		groups:   []groupExpect{{name: "a", hasName: true, start: 4, end: 11, refs: []int{0}}, {name: "a", hasName: true, start: 12, end: 19, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: true, number: 0, name: "a", start: 20, end: 25, ambiguous: true, resolved: []int{0, 1}}}},
	{pattern: "(?<π>x)", flags: "", sourceOk: true, source: "/(?<π>x)/", ok: true,
		groups: []groupExpect{{name: "π", hasName: true, start: 1, end: 8, refs: []int{}}}},
	{pattern: "(?<😀>x)", flags: "", sourceOk: true, source: "/(?<😀>x)/", ok: false},
	{pattern: "(?<𝒜>x)", flags: "", sourceOk: true, source: "/(?<𝒜>x)/", ok: true,
		groups: []groupExpect{{name: "𝒜", hasName: true, start: 1, end: 9, refs: []int{}}}},
	{pattern: "(?<𝒜>x)", flags: "u", sourceOk: true, source: "/(?<𝒜>x)/u", ok: true,
		groups: []groupExpect{{name: "𝒜", hasName: true, start: 1, end: 9, refs: []int{}}}},
	{pattern: "(?<a>x)\\k<a>", flags: "u", sourceOk: true, source: "/(?<a>x)\\k<a>/u", ok: true,
		groups:   []groupExpect{{name: "a", hasName: true, start: 1, end: 8, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: true, number: 0, name: "a", start: 8, end: 13, ambiguous: false, resolved: []int{0}}}},
	{pattern: "(?<a>x)\\k<a>", flags: "v", sourceOk: true, source: "/(?<a>x)\\k<a>/v", ok: true,
		groups:   []groupExpect{{name: "a", hasName: true, start: 1, end: 8, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: true, number: 0, name: "a", start: 8, end: 13, ambiguous: false, resolved: []int{0}}}},
	{pattern: "(?<1a>x)", flags: "", sourceOk: true, source: "/(?<1a>x)/", ok: false},
	{pattern: "(?<a", flags: "", sourceOk: true, source: "/(?<a/", ok: false},
	{pattern: "(?<>x)", flags: "", sourceOk: true, source: "/(?<>x)/", ok: false},
	{pattern: "(a)\\1", flags: "", sourceOk: true, source: "/(a)\\1/", ok: true,
		groups:   []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: false, number: 1, name: "", start: 4, end: 6, ambiguous: false, resolved: []int{0}}}},
	{pattern: "(a)\\2", flags: "", sourceOk: true, source: "/(a)\\2/", ok: true,
		groups: []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}}},
	{pattern: "(a)\\2", flags: "u", sourceOk: true, source: "/(a)\\2/u", ok: false},
	{pattern: "\\1(a)", flags: "", sourceOk: true, source: "/\\1(a)/", ok: true,
		groups:   []groupExpect{{name: "", hasName: false, start: 3, end: 6, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: false, number: 1, name: "", start: 1, end: 3, ambiguous: false, resolved: []int{0}}}},
	{pattern: "(?<foo>\\w)\\1(?<bar>\\w)\\k<bar>(?<baz>\\w)", flags: "", sourceOk: true, source: "/(?<foo>\\w)\\1(?<bar>\\w)\\k<bar>(?<baz>\\w)/", ok: true,
		groups:   []groupExpect{{name: "foo", hasName: true, start: 1, end: 11, refs: []int{0}}, {name: "bar", hasName: true, start: 13, end: 23, refs: []int{1}}, {name: "baz", hasName: true, start: 30, end: 40, refs: []int{}}},
		backrefs: []backrefExpect{{isName: false, number: 1, name: "", start: 11, end: 13, ambiguous: false, resolved: []int{0}}, {isName: true, number: 0, name: "bar", start: 23, end: 30, ambiguous: false, resolved: []int{1}}}},
	{pattern: "(?<foo>w)\\1(?<bar>w)\\k<bar>(?<baz>w)", flags: "", sourceOk: true, source: "/(?<foo>w)\\1(?<bar>w)\\k<bar>(?<baz>w)/", ok: true,
		groups:   []groupExpect{{name: "foo", hasName: true, start: 1, end: 10, refs: []int{0}}, {name: "bar", hasName: true, start: 12, end: 21, refs: []int{1}}, {name: "baz", hasName: true, start: 28, end: 37, refs: []int{}}},
		backrefs: []backrefExpect{{isName: false, number: 1, name: "", start: 10, end: 12, ambiguous: false, resolved: []int{0}}, {isName: true, number: 0, name: "bar", start: 21, end: 28, ambiguous: false, resolved: []int{1}}}},
	{pattern: "\\k<a>", flags: "", sourceOk: true, source: "/\\k<a>/", ok: true},
	{pattern: "\\k<a>", flags: "u", sourceOk: true, source: "/\\k<a>/u", ok: false},
	{pattern: "\\k<a>(?<b>x)", flags: "", sourceOk: true, source: "/\\k<a>(?<b>x)/", ok: false},
	{pattern: "(?<a>.)\\k", flags: "", sourceOk: true, source: "/(?<a>.)\\k/", ok: false},
	{pattern: "(?<a>.)\\k<a", flags: "", sourceOk: true, source: "/(?<a>.)\\k<a/", ok: false},
	{pattern: "(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)\\10", flags: "", sourceOk: true, source: "/(a)(b)(c)(d)(e)(f)(g)(h)(i)(j)\\10/", ok: true,
		groups:   []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}, {name: "", hasName: false, start: 4, end: 7, refs: []int{}}, {name: "", hasName: false, start: 7, end: 10, refs: []int{}}, {name: "", hasName: false, start: 10, end: 13, refs: []int{}}, {name: "", hasName: false, start: 13, end: 16, refs: []int{}}, {name: "", hasName: false, start: 16, end: 19, refs: []int{}}, {name: "", hasName: false, start: 19, end: 22, refs: []int{}}, {name: "", hasName: false, start: 22, end: 25, refs: []int{}}, {name: "", hasName: false, start: 25, end: 28, refs: []int{}}, {name: "", hasName: false, start: 28, end: 31, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: false, number: 10, name: "", start: 31, end: 34, ambiguous: false, resolved: []int{9}}}},
	{pattern: "(a)\\11", flags: "", sourceOk: true, source: "/(a)\\11/", ok: true,
		groups: []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}}},
	{pattern: "(a)\\99999999999999999999", flags: "", sourceOk: true, source: "/(a)\\99999999999999999999/", ok: true,
		groups: []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}}},
	{pattern: "((a)|b)\\2\\1", flags: "", sourceOk: true, source: "/((a)|b)\\2\\1/", ok: true,
		groups:   []groupExpect{{name: "", hasName: false, start: 1, end: 8, refs: []int{1}}, {name: "", hasName: false, start: 2, end: 5, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: false, number: 2, name: "", start: 8, end: 10, ambiguous: false, resolved: []int{1}}, {isName: false, number: 1, name: "", start: 10, end: 12, ambiguous: false, resolved: []int{0}}}},
	{pattern: "(?=(a))\\1", flags: "", sourceOk: true, source: "/(?=(a))\\1/", ok: true,
		groups:   []groupExpect{{name: "", hasName: false, start: 4, end: 7, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: false, number: 1, name: "", start: 8, end: 10, ambiguous: false, resolved: []int{0}}}},
	{pattern: "[(]\\1", flags: "", sourceOk: true, source: "/[(]\\1/", ok: true},
	{pattern: "\\(\\1", flags: "", sourceOk: true, source: "/\\(\\1/", ok: true},
	{pattern: "\\d\\w\\s\\b\\B\\D\\W\\S", flags: "", sourceOk: true, source: "/\\d\\w\\s\\b\\B\\D\\W\\S/", ok: true},
	{pattern: "\\x41\\u0041\\u{41}", flags: "", sourceOk: true, source: "/\\x41\\u0041\\u{41}/", ok: true},
	{pattern: "\\u{41}", flags: "u", sourceOk: true, source: "/\\u{41}/u", ok: true},
	{pattern: "\\u{110000}", flags: "u", sourceOk: true, source: "/\\u{110000}/u", ok: false},
	{pattern: "\\u{FFFFFFFFFFFFFFFFFFFFFF}", flags: "u", sourceOk: true, source: "/\\u{FFFFFFFFFFFFFFFFFFFFFF}/u", ok: false},
	{pattern: "\\ud83d\\ude00", flags: "u", sourceOk: true, source: "/\\ud83d\\ude00/u", ok: true},
	{pattern: "\\cA", flags: "", sourceOk: true, source: "/\\cA/", ok: true},
	{pattern: "\\c", flags: "", sourceOk: true, source: "/\\c/", ok: true},
	{pattern: "\\c", flags: "u", sourceOk: true, source: "/\\c/u", ok: false},
	{pattern: "\\c1", flags: "", sourceOk: true, source: "/\\c1/", ok: true},
	{pattern: "\\0", flags: "", sourceOk: true, source: "/\\0/", ok: true},
	{pattern: "\\07", flags: "", sourceOk: true, source: "/\\07/", ok: true},
	{pattern: "\\07", flags: "u", sourceOk: true, source: "/\\07/u", ok: false},
	{pattern: "\\/", flags: "", sourceOk: true, source: "/\\//", ok: true},
	{pattern: "\\-", flags: "", sourceOk: true, source: "/\\-/", ok: true},
	{pattern: "\\-", flags: "u", sourceOk: true, source: "/\\-/u", ok: false},
	{pattern: "\\p{L}", flags: "u", sourceOk: true, source: "/\\p{L}/u", ok: true},
	{pattern: "\\p{Foo}", flags: "u", sourceOk: true, source: "/\\p{Foo}/u", ok: false},
	{pattern: "\\p{Script=Greek}", flags: "u", sourceOk: true, source: "/\\p{Script=Greek}/u", ok: true},
	{pattern: "\\p{sc=Kawi}", flags: "u", sourceOk: true, source: "/\\p{sc=Kawi}/u", ok: true},
	{pattern: "\\p{gc=Foo}", flags: "u", sourceOk: true, source: "/\\p{gc=Foo}/u", ok: false},
	{pattern: "\\P{L}", flags: "u", sourceOk: true, source: "/\\P{L}/u", ok: true},
	{pattern: "\\p{L}", flags: "", sourceOk: true, source: "/\\p{L}/", ok: true},
	{pattern: "\\p{RGI_Emoji}", flags: "v", sourceOk: true, source: "/\\p{RGI_Emoji}/v", ok: true},
	{pattern: "\\p{RGI_Emoji}", flags: "u", sourceOk: true, source: "/\\p{RGI_Emoji}/u", ok: false},
	{pattern: "\\P{RGI_Emoji}", flags: "v", sourceOk: true, source: "/\\P{RGI_Emoji}/v", ok: false},
	{pattern: "\\p", flags: "u", sourceOk: true, source: "/\\p/u", ok: false},
	{pattern: "\\p{", flags: "u", sourceOk: true, source: "/\\p{/u", ok: false},
	{pattern: "\\x4", flags: "", sourceOk: true, source: "/\\x4/", ok: true},
	{pattern: "\\x4", flags: "u", sourceOk: true, source: "/\\x4/u", ok: false},
	{pattern: "\\u12", flags: "", sourceOk: true, source: "/\\u12/", ok: true},
	{pattern: "\\u12", flags: "u", sourceOk: true, source: "/\\u12/u", ok: false},
	{pattern: "\\a", flags: "", sourceOk: true, source: "/\\a/", ok: true},
	{pattern: "\\a", flags: "u", sourceOk: true, source: "/\\a/u", ok: false},
	{pattern: "[a-z]", flags: "", sourceOk: true, source: "/[a-z]/", ok: true},
	{pattern: "[z-a]", flags: "", sourceOk: true, source: "/[z-a]/", ok: false},
	{pattern: "[\\d-z]", flags: "", sourceOk: true, source: "/[\\d-z]/", ok: true},
	{pattern: "[\\d-z]", flags: "u", sourceOk: true, source: "/[\\d-z]/u", ok: false},
	{pattern: "[^]", flags: "", sourceOk: true, source: "/[^]/", ok: true},
	{pattern: "[\\b]", flags: "", sourceOk: true, source: "/[\\b]/", ok: true},
	{pattern: "[", flags: "", sourceOk: true, source: "/[/", ok: false},
	{pattern: "]", flags: "", sourceOk: true, source: "/]/", ok: true},
	{pattern: "]", flags: "u", sourceOk: true, source: "/]/u", ok: false},
	{pattern: "[\\c1]", flags: "", sourceOk: true, source: "/[\\c1]/", ok: true},
	{pattern: "[\\c]", flags: "", sourceOk: true, source: "/[\\c]/", ok: true},
	{pattern: "[\\-]", flags: "u", sourceOk: true, source: "/[\\-]/u", ok: true},
	{pattern: "[\\p{L}--\\p{N}]", flags: "v", sourceOk: true, source: "/[\\p{L}--\\p{N}]/v", ok: true},
	{pattern: "[\\p{RGI_Emoji}]", flags: "v", sourceOk: true, source: "/[\\p{RGI_Emoji}]/v", ok: true},
	{pattern: "[^\\p{RGI_Emoji}]", flags: "v", sourceOk: true, source: "/[^\\p{RGI_Emoji}]/v", ok: false},
	{pattern: "[a&&b]", flags: "v", sourceOk: true, source: "/[a&&b]/v", ok: true},
	{pattern: "[a&&&b]", flags: "v", sourceOk: true, source: "/[a&&&b]/v", ok: false},
	{pattern: "[\\q{abc|d}]", flags: "v", sourceOk: true, source: "/[\\q{abc|d}]/v", ok: true},
	{pattern: "[^\\q{abc}]", flags: "v", sourceOk: true, source: "/[^\\q{abc}]/v", ok: false},
	{pattern: "[^\\q{a|b}]", flags: "v", sourceOk: true, source: "/[^\\q{a|b}]/v", ok: true},
	{pattern: "[(]", flags: "v", sourceOk: true, source: "/[(]/v", ok: false},
	{pattern: "[a-z&&b]", flags: "v", sourceOk: true, source: "/[a-z&&b]/v", ok: false},
	{pattern: "[[a]--[b]]", flags: "v", sourceOk: true, source: "/[[a]--[b]]/v", ok: true},
	{pattern: "[a--]", flags: "v", sourceOk: true, source: "/[a--]/v", ok: false},
	{pattern: "[]", flags: "v", sourceOk: true, source: "/[]/v", ok: true},
	{pattern: "[\\]]", flags: "", sourceOk: true, source: "/[\\]]/", ok: true},
	{pattern: "[a/]", flags: "v", sourceOk: true, source: "/[a/]/v", ok: false},
	{pattern: "(", flags: "", sourceOk: true, source: "/(/", ok: false},
	{pattern: ")", flags: "", sourceOk: true, source: "/)/", ok: false},
	{pattern: "a**", flags: "", sourceOk: true, source: "/a**/", ok: false},
	{pattern: "*", flags: "", sourceOk: true, source: "/*/", ok: false},
	{pattern: "a{2,1}", flags: "", sourceOk: true, source: "/a{2,1}/", ok: false},
	{pattern: "a{2", flags: "", sourceOk: true, source: "/a{2/", ok: true},
	{pattern: "a{2", flags: "u", sourceOk: true, source: "/a{2/u", ok: false},
	{pattern: "a{", flags: "", sourceOk: true, source: "/a{/", ok: true},
	{pattern: "{1}", flags: "", sourceOk: true, source: "/{1}/", ok: false},
	{pattern: "a{1}{2}", flags: "", sourceOk: true, source: "/a{1}{2}/", ok: false},
	{pattern: "(?<a>", flags: "", sourceOk: true, source: "/(?<a>/", ok: false},
	{pattern: "(?:", flags: "", sourceOk: true, source: "/(?:/", ok: false},
	{pattern: "\\", flags: "", sourceOk: true, source: "/\\/", ok: false},
	{pattern: "(?i:a)", flags: "", sourceOk: true, source: "/(?i:a)/", ok: true},
	{pattern: "(?ii:a)", flags: "", sourceOk: true, source: "/(?ii:a)/", ok: false},
	{pattern: "(?i-i:a)", flags: "", sourceOk: true, source: "/(?i-i:a)/", ok: false},
	{pattern: "(?-:a)", flags: "", sourceOk: true, source: "/(?-:a)/", ok: false},
	{pattern: "(?x:a)", flags: "", sourceOk: true, source: "/(?x:a)/", ok: false},
	{pattern: "(?-i:a)", flags: "", sourceOk: true, source: "/(?-i:a)/", ok: true},
	{pattern: "(?im-s:a)", flags: "", sourceOk: true, source: "/(?im-s:a)/", ok: true},
	{pattern: "(?", flags: "", sourceOk: true, source: "/(?/", ok: false},
	{pattern: "(?a)", flags: "", sourceOk: true, source: "/(?a)/", ok: false},
	{pattern: "(?<=a)(?<!b)(?=c)(?!d)", flags: "", sourceOk: true, source: "/(?<=a)(?<!b)(?=c)(?!d)/", ok: true},
	{pattern: "(?=a)*", flags: "", sourceOk: true, source: "/(?=a)*/", ok: true},
	{pattern: "(?=a)*", flags: "u", sourceOk: true, source: "/(?=a)*/u", ok: false},
	{pattern: "(?<=a)*", flags: "", sourceOk: true, source: "/(?<=a)*/", ok: false},
	{pattern: "^*", flags: "", sourceOk: true, source: "/^*/", ok: false},
	{pattern: "a|*", flags: "", sourceOk: true, source: "/a|*/", ok: false},
	{pattern: "a", flags: "gg", sourceOk: false},
	{pattern: "a", flags: "x", sourceOk: false},
	{pattern: "a", flags: "uv", sourceOk: false},
	{pattern: "a", flags: "yg", sourceOk: true, source: "/a/gy", ok: true},
	{pattern: "a", flags: "dgimsvy", sourceOk: true, source: "/a/dgimsvy", ok: true},
	{pattern: "a\nb", flags: "", sourceOk: true, source: "/a\\nb/", ok: true},
	{pattern: "a/b", flags: "", sourceOk: true, source: "/a\\/b/", ok: true},
	{pattern: "[/]", flags: "", sourceOk: true, source: "/[/]/", ok: true},
	{pattern: "", flags: "", sourceOk: true, source: "/(?:)/", ok: true},
	{pattern: "a\\\nb", flags: "", sourceOk: true, source: "/a\\nb/", ok: true},
	{pattern: "a\u2028b", flags: "", sourceOk: true, source: "/a\\u2028b/", ok: true},
	{pattern: "(a)/(?<b>c)", flags: "", sourceOk: true, source: "/(a)\\/(?<b>c)/", ok: true,
		groups: []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}, {name: "b", hasName: true, start: 6, end: 13, refs: []int{}}}},
	{pattern: "\\[/", flags: "", sourceOk: true, source: "/\\[\\//", ok: true},
	{pattern: "[\\]/]/", flags: "", sourceOk: true, source: "/[\\]/]\\//", ok: true},
	{pattern: "😀(?<a>x)", flags: "", sourceOk: true, source: "/😀(?<a>x)/", ok: true,
		groups: []groupExpect{{name: "a", hasName: true, start: 3, end: 10, refs: []int{}}}},
	{pattern: "😀(?<a>x)", flags: "u", sourceOk: true, source: "/😀(?<a>x)/u", ok: true,
		groups: []groupExpect{{name: "a", hasName: true, start: 3, end: 10, refs: []int{}}}},
	{pattern: "(?<a>😀)\\k<a>", flags: "", sourceOk: true, source: "/(?<a>😀)\\k<a>/", ok: true,
		groups:   []groupExpect{{name: "a", hasName: true, start: 1, end: 9, refs: []int{0}}},
		backrefs: []backrefExpect{{isName: true, number: 0, name: "a", start: 9, end: 14, ambiguous: false, resolved: []int{0}}}},
	{pattern: "|", flags: "", sourceOk: true, source: "/|/", ok: true},
	{pattern: "(|)", flags: "", sourceOk: true, source: "/(|)/", ok: true,
		groups: []groupExpect{{name: "", hasName: false, start: 1, end: 4, refs: []int{}}}},
	{pattern: "a{99999999999999999999,1}", flags: "", sourceOk: true, source: "/a{99999999999999999999,1}/", ok: false},
}

func indexOfGroup(groups []*CapturingGroup, g *CapturingGroup) int {
	for i, candidate := range groups {
		if candidate == g {
			return i
		}
	}
	return -1
}

func indexOfBackref(refs []*Backreference, r *Backreference) int {
	for i, candidate := range refs {
		if candidate == r {
			return i
		}
	}
	return -1
}

func sameInts(a []int, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestParseRegExpLiteral(t *testing.T) {
	t.Parallel()
	for i, c := range parseCases {
		source, sourceOk := NewRegExpLiteralSource(c.pattern, c.flags)
		if sourceOk != c.sourceOk {
			t.Errorf("case %d %q /%s: NewRegExpLiteralSource ok = %v, want %v", i, c.pattern, c.flags, sourceOk, c.sourceOk)
			continue
		}
		if !sourceOk {
			continue
		}
		if source != c.source {
			t.Errorf("case %d %q /%s: source = %q, want %q", i, c.pattern, c.flags, source, c.source)
			continue
		}
		literal, err := ParseRegExpLiteral(source)
		if (err == nil) != c.ok {
			t.Errorf("case %d %q: parse ok = %v (err %v), want %v", i, source, err == nil, err, c.ok)
			continue
		}
		if err != nil {
			continue
		}
		var groups []*CapturingGroup
		var refs []*Backreference
		VisitRegExpAST(literal, RegExpVisitorHandlers{
			OnCapturingGroupEnter: func(g *CapturingGroup) { groups = append(groups, g) },
			OnBackreferenceEnter:  func(r *Backreference) { refs = append(refs, r) },
		})
		if len(groups) != len(c.groups) || len(refs) != len(c.backrefs) {
			t.Errorf("case %d %q: %d groups / %d backreferences, want %d / %d", i, source, len(groups), len(refs), len(c.groups), len(c.backrefs))
			continue
		}
		for j, want := range c.groups {
			got := groups[j]
			var gotRefs []int
			for _, r := range got.References {
				gotRefs = append(gotRefs, indexOfBackref(refs, r))
			}
			if got.Name != want.name || got.HasName != want.hasName || got.Start != want.start || got.End != want.end || !sameInts(gotRefs, want.refs) {
				t.Errorf("case %d %q group %d: got {%q %v %d %d %v}, want %+v", i, source, j, got.Name, got.HasName, got.Start, got.End, gotRefs, want)
			}
		}
		for j, want := range c.backrefs {
			got := refs[j]
			var gotResolved []int
			for _, g := range got.Resolved {
				gotResolved = append(gotResolved, indexOfGroup(groups, g))
			}
			if got.RefIsName != want.isName || got.RefNumber != want.number || got.RefName != want.name ||
				got.Start != want.start || got.End != want.end || got.Ambiguous != want.ambiguous || !sameInts(gotResolved, want.resolved) {
				t.Errorf("case %d %q backreference %d: got {%v %d %q %d %d %v %v}, want %+v", i, source, j,
					got.RefIsName, got.RefNumber, got.RefName, got.Start, got.End, got.Ambiguous, gotResolved, want)
			}
		}
	}
}

func TestParseRegExpLiteralRawSources(t *testing.T) {
	t.Parallel()
	// Literal texts given directly to parseRegExpLiteral (regexpp behaviour).
	for _, c := range []struct {
		source string
		ok     bool
	}{
		{"/a/", true},
		{"//", false},     // eatRegExpBody: empty body
		{"/a", false},     // unterminated
		{"/a\nb/", false}, // line terminator in the body
		{"/a/gg", false},  // duplicated flag
		{"/a/uv", false},  // u and v together
		{"/[/]/", true},   // `/` inside a class does not end the body
		{"/(?<a>x)\\k<a>/", true},
		{"", false},
	} {
		_, err := ParseRegExpLiteral(c.source)
		if (err == nil) != c.ok {
			t.Errorf("%q: ok = %v (err %v), want %v", c.source, err == nil, err, c.ok)
		}
	}
}

func TestParseRegExpLiteralFlags(t *testing.T) {
	t.Parallel()
	literal, err := ParseRegExpLiteral("/a/dgimsy")
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}
	f := literal.Flags
	if !(f.HasIndices && f.Global && f.IgnoreCase && f.Multiline && f.DotAll && f.Sticky) || f.Unicode || f.UnicodeSets {
		t.Errorf("unexpected flags %+v", *f)
	}
	if f.Start != 3 || f.End != 9 || f.Raw != "dgimsy" {
		t.Errorf("unexpected flags range %d-%d %q", f.Start, f.End, f.Raw)
	}
	if literal.Pattern.Start != 1 || literal.Pattern.End != 2 || literal.Pattern.Raw != "a" {
		t.Errorf("unexpected pattern %+v", *literal.Pattern)
	}
}

func TestTokenizeString(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		input  string
		ranges [][2]int
		values []string
	}{
		{input: "a/b", ranges: [][2]int{{0, 1}, {1, 2}, {1, 2}, {2, 3}}, values: []string{"a", "/", "/", "b"}},
		{input: "\\n\\x41\\u{1F600}\\u0041", ranges: [][2]int{{0, 2}, {2, 6}, {6, 15}, {15, 21}}, values: []string{"\n", "A", "😀", "A"}},
		{input: "😀a", ranges: [][2]int{{0, 2}, {2, 3}}, values: []string{"😀", "a"}},
		{input: "\\101\\08\\7", ranges: [][2]int{{0, 4}, {4, 6}, {6, 7}, {7, 9}}, values: []string{"A", "\u0000", "8", "\u0007"}},
		{input: "a\\\nb\\\r\nc", ranges: [][2]int{{0, 1}, {3, 4}, {7, 8}}, values: []string{"a", "b", "c"}},
		{input: "(?<foo>\\\\w)\\\\1", ranges: [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 7}, {7, 9}, {9, 10}, {10, 11}, {11, 13}, {13, 14}}, values: []string{"(", "?", "<", "f", "o", "o", ">", "\\", "w", ")", "\\", "1"}},
	} {
		tokens := TokenizeString(c.input)
		if len(tokens) != len(c.ranges) {
			t.Errorf("%q: %d tokens, want %d", c.input, len(tokens), len(c.ranges))
			continue
		}
		for i, token := range tokens {
			if token.Range != c.ranges[i] || token.Value != c.values[i] {
				t.Errorf("%q token %d: got %v %q, want %v %q", c.input, i, token.Range, token.Value, c.ranges[i], c.values[i])
			}
		}
	}
}
