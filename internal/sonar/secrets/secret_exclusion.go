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
// Go translation of SonarJS rules/helpers/secret-exclusion.ts (master @ 7d097df4).
//
// Third-party data: secret-patterns.json, embedded verbatim, comes from the npm
// package @sonarsource/analyzer-commons-configurations 2.38.0-15747 (the version
// SonarJS pins at 7d097df4 in package.json and package-lock.json; tarball
// integrity sha512-8ykKhR8+zyQ4TmzqNizjsoDy1CeWCMqGuC4YFqMfvkiPy7TYkZ+roosuHC3KDtBSNolKyN/mqnb7BEiyKxqteg==
// verified). Upstream project: SonarSource/sonar-analyzer-commons, git tag
// 2.38.0.15747 (module sonar-analyzer-commons-configurations), license
// LGPL-3.0-only. The license text is in the file LICENSE-sonar-analyzer-commons
// next to this one (copied verbatim from the LICENSE file of that tag). The JSON
// is generated at build time upstream, so it is not in the git tree: the npm
// tarball is the only published copy.
//
// Ported symbols:
//   - isExcludedSecretValue -> IsExcludedSecretValue
//   - compiledPatterns      -> CompiledPatterns
//   - unsupportedPatterns   -> UnsupportedPatterns
//
// DIVERGENCES:
//   - Go RE2 has no backreferences and its `.`, `\S` and (?i) differ from JS, so
//     the patterns are translated by hand (see jsDotClass, jsNotSpaceClass,
//     handWritten and goOverrides below). Every other pattern is compiled
//     unchanged with a (?i) prefix; a test fails if a new upstream pattern uses a
//     construct whose meaning differs between engines. Rewritten patterns:
//       ^.{0,5}$                       hand-written matcher: no JS line
//                                      terminator (LF, CR, U+2028, U+2029) and at
//                                      most 5 UTF-16 code units (JS `.` is a code
//                                      unit and rejects line terminators; Go `.`
//                                      is a code point and rejects only LF).
//       (?<repeated>.)\k<repeated>{3}  hand-written matcher: four consecutive
//                                      equal characters, compared with the ES
//                                      non-unicode ignoreCase Canonicalize
//                                      (toUpperCase, but a character is kept when
//                                      its uppercase is not a single code unit or
//                                      maps non-ASCII to ASCII). Supplementary
//                                      characters are two code units in JS and can
//                                      never repeat four times, so they reset the run.
//       ^\(\(.*\)\)$                   `.` -> jsDotClass
//       ^__.+__$                       `.` -> jsDotClass
//       ^op:\/[\S\ ]+$                 `\S` -> JS non-whitespace (jsSpaceChars)
//       ^[a-zA-Z][a-zA-Z0-9+.-]*://\S+$ `\S` -> JS non-whitespace
//   - JS /i (no u flag) compares with toUpperCase, so U+017F (long s) and U+212A
//     (Kelvin sign) do not match `s` and `k`; Go (?i) folds them. For the
//     regexp-based patterns the input is first mapped U+017F, U+212A -> U+FFFD
//     (same width, same behaviour for `.`, `\S`, negated classes, and not a word
//     character, exactly as for the original characters in JS). These are the only
//     two characters whose Go simple-fold orbit contains an ASCII letter.
//   - `value.toLowerCase()` for the exact-match set: Go maps U+0130 to `i`, JS to
//     `i` + U+0307 (two characters). jsLower keeps U+0130 unchanged so "str\u0130ng"
//     does not equal "string", as in JS. Other mappings agree for the ASCII exact
//     values (the Kelvin sign lowers to `k` in both).
//   - canonicalize uses Go's Unicode 15 case tables (unicode.ToUpper), while newer
//     Node versions use newer tables: 16 case pairs added since (U+019B/U+A7DC,
//     U+0264/U+A7CB, U+1C89/U+1C8A, U+A7CC..U+A7DB pairs) are equal under Node's
//     Canonicalize but not here, for the pattern (?<repeated>.)\k<repeated>{3}
//     only. No practical effect on secrets.
//   - Strings holding lone surrogates cannot exist in Go; they are U+FFFD.
//   - TS exposes `compiledPatterns: RegExp[]` and `unsupportedPatterns: string[]`.
//     Go exposes CompiledPatterns() []Pattern (source plus match func) and
//     UnsupportedPatterns() []string. A pattern is unsupported when it has neither
//     a hand-written matcher nor a Go-compilable translation.
//   - JSON parse failure of the embedded file panics at first use (it is a build
//     time asset, covered by tests), where TS fails at import.

package secrets

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

//go:embed secret-patterns.json
var secretPatternsJSON []byte

// jsDotClass is the JS `.` without the s flag: anything but a line terminator.
const jsDotClass = `[^\n\r\x{2028}\x{2029}]`

// jsSpaceChars lists the JS WhiteSpace and LineTerminator code points other than the
// plain space, as the body of a Go character class. JS `\s` = space + jsSpaceChars.
const jsSpaceChars = `\t\n\v\f\r\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

// jsNotSpaceClass is the JS `\S`.
const jsNotSpaceClass = `[^ ` + jsSpaceChars + `]`

// goOverrides maps an upstream JS pattern to its Go RE2 translation (used with (?i)).
var goOverrides = map[string]string{
	`^\(\(.*\)\)$`:                    `^\(\(` + jsDotClass + `*\)\)$`,
	`^__.+__$`:                        `^__` + jsDotClass + `+__$`,
	`^op:\/[\S\ ]+$`:                  `^op:\/[^` + jsSpaceChars + `]+$`,
	`^[a-zA-Z][a-zA-Z0-9+.-]*://\S+$`: `^[a-zA-Z][a-zA-Z0-9+.-]*://` + jsNotSpaceClass + `+$`,
}

// handWritten maps an upstream JS pattern to a matcher with the JS semantics.
var handWritten = map[string]func(string) bool{
	`^.{0,5}$`:                      matchAtMostFiveChars,
	`(?<repeated>.)\k<repeated>{3}`: matchFourRepeated,
}

// Pattern is an upstream pattern and its Go matcher (find semantics, ignore case).
type Pattern struct {
	Source string
	Match  func(value string) bool
}

type secretPatterns struct {
	PatternGroups []struct {
		Patterns []string `json:"patterns"`
	} `json:"patternGroups"`
	ExactMatchGroups []struct {
		Values []string `json:"values"`
	} `json:"exactMatchGroups"`
}

type loaded struct {
	compiled    []Pattern
	unsupported []string
	exact       map[string]struct{}
}

var load = sync.OnceValue(func() *loaded {
	var sp secretPatterns
	if err := json.Unmarshal(secretPatternsJSON, &sp); err != nil {
		panic("secrets: invalid embedded secret-patterns.json: " + err.Error())
	}
	l := &loaded{exact: map[string]struct{}{}}
	for _, group := range sp.PatternGroups {
		for _, pattern := range group.Patterns {
			if match, ok := handWritten[pattern]; ok {
				l.compiled = append(l.compiled, Pattern{Source: pattern, Match: match})
				continue
			}
			goPattern := pattern
			if override, ok := goOverrides[pattern]; ok {
				goPattern = override
			}
			re, err := regexp.Compile("(?i)" + goPattern)
			if err != nil {
				// Patterns using regex syntax unsupported by the Go engine.
				l.unsupported = append(l.unsupported, pattern)
				continue
			}
			l.compiled = append(l.compiled, Pattern{Source: pattern, Match: func(value string) bool {
				return re.MatchString(unfoldASCIIOrbits(value))
			}})
		}
	}
	for _, group := range sp.ExactMatchGroups {
		for _, value := range group.Values {
			l.exact[jsLower(value)] = struct{}{}
		}
	}
	return l
})

// CompiledPatterns returns the upstream patterns this engine could compile.
// Exported so that tests can check every one of them against the corpus shipped
// alongside the patterns.
func CompiledPatterns() []Pattern { return load().compiled }

// UnsupportedPatterns returns the upstream patterns this engine could not compile,
// and which therefore exclude nothing at analysis time. A non-empty list is a bug
// that tests must catch.
func UnsupportedPatterns() []string { return load().unsupported }

// IsExcludedSecretValue tells whether a candidate secret value looks like a fake,
// placeholder, encrypted or otherwise non-sensitive value, per the SecretClassifier
// patterns shared across SonarSource analyzers.
func IsExcludedSecretValue(value string) bool {
	l := load()
	if _, ok := l.exact[jsLower(value)]; ok {
		return true
	}
	for _, p := range l.compiled {
		if p.Match(value) {
			return true
		}
	}
	return false
}

// jsLower is JS `toLowerCase` for the purpose of comparing with the exact-match
// values: it differs from Go only for U+0130, which JS lowercases to two characters.
func jsLower(s string) string {
	return strings.Map(func(r rune) rune {
		if r == 0x130 {
			return r
		}
		return unicode.ToLower(r)
	}, s)
}

// unfoldASCIIOrbits replaces the two non-ASCII characters that Go (?i) folds onto an
// ASCII letter but JS /i does not (U+017F long s, U+212A Kelvin sign).
func unfoldASCIIOrbits(s string) string {
	if !strings.ContainsAny(s, "\u017f\u212a") {
		return s
	}
	return strings.Map(func(r rune) rune {
		if r == 0x17f || r == 0x212a {
			return 0xFFFD
		}
		return r
	}, s)
}

func isJSLineTerminator(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x2028 || r == 0x2029
}

// matchAtMostFiveChars is JS /^.{0,5}$/i.
func matchAtMostFiveChars(value string) bool {
	units := 0
	for _, r := range value {
		if isJSLineTerminator(r) {
			return false
		}
		units++
		if r > 0xFFFF {
			units++
		}
		if units > 5 {
			return false
		}
	}
	return true
}

// canonicalize is ES2025 Canonicalize(ch) for a non-unicode ignoreCase regexp.
func canonicalize(r rune) rune {
	u := unicode.ToUpper(r)
	if r >= 128 && u < 128 {
		return r
	}
	// toUpperCase is a multi-character mapping for these (iota subscript letters),
	// so Canonicalize keeps the character itself.
	if (r >= 0x1F80 && r <= 0x1FAF) || r == 0x1FB3 || r == 0x1FBC || r == 0x1FC3 ||
		r == 0x1FCC || r == 0x1FF3 || r == 0x1FFC {
		return r
	}
	return u
}

// matchFourRepeated is JS /(?<repeated>.)\k<repeated>{3}/i: four consecutive code
// units that are equal under Canonicalize and none of which is a line terminator.
func matchFourRepeated(value string) bool {
	run := 0
	var prev rune
	for _, r := range value {
		if isJSLineTerminator(r) || r > 0xFFFF {
			run = 0
			continue
		}
		c := canonicalize(r)
		if run > 0 && c == prev {
			run++
		} else {
			run = 1
			prev = c
		}
		if run >= 4 {
			return true
		}
	}
	return false
}
