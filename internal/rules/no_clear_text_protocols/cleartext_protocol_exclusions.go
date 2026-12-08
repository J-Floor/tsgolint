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
// Go translation of SonarJS rules/S5332/cleartext-protocol-exclusions.ts (master @ 7d097df4).
//
// Third-party data: cleartext-protocol-exclusions.json, embedded verbatim, comes from the
// npm package @sonarsource/analyzer-commons-configurations 2.38.0-15747 (the version
// SonarJS pins at 7d097df4 in package.json and package-lock.json; tarball integrity
// sha512-8ykKhR8+zyQ4TmzqNizjsoDy1CeWCMqGuC4YFqMfvkiPy7TYkZ+roosuHC3KDtBSNolKyN/mqnb7BEiyKxqteg==
// verified). Upstream project: SonarSource/sonar-analyzer-commons, git tag 2.38.0.15747
// (module sonar-analyzer-commons-configurations), license LGPL-3.0-only. The license
// text is in the file LICENSE-sonar-analyzer-commons next to this one (copied verbatim
// from the LICENSE file of that tag). The JSON is generated at build time upstream, so
// it is not in the git tree: the npm tarball is the only published copy. The test corpus
// testdata/cleartext-protocol-corpus.json comes from the same tarball (same license).
//
// Ported symbols: CLEARTEXT_PROTOCOLS (CleartextProtocols), isSafeWithoutTls
// (IsSafeWithoutTls), stripJavaWhitespace (StripJavaWhitespace).
//
// DIVERGENCES:
//   - Go RE2 has no lookahead: the host patterns end in `(?=:|$)`, which is rewritten to
//     `(?::|$)`. The patterns are only used with `.test` (a find), so the existence of a
//     match, the only result, is the same. loadExclusions panics if another lookaround
//     is left in a pattern.
//   - JS /i (no u flag) compares with toUpperCase, so U+017F (long s) and U+212A (Kelvin
//     sign) do not match `s` and `k`; Go (?i) folds them. Every case-insensitive regexp
//     (host patterns, CLEARTEXT_AUTHORITY, the single-label regexp) is run on the input
//     with these two characters mapped to U+FFFD (the result only depends on matching, not
//     on positions).
//   - String.prototype.toLowerCase maps U+0130 to "i" + U+0307; Go's maps it to "i". jsLower
//     keeps the JS result. The final-sigma rule is not applied: lower-cased text is only
//     compared with ASCII prefixes and with the ASCII protocol list.
//   - The check `/[\p{Cc}\p{Z}<>"\\^`{|}]|%(?![\da-f]{2})/iu` is hand-written (RE2 has no
//     lookahead). `\p{Cc}` and `\p{Z}` use the Unicode tables of Go's unicode package. A Go
//     string cannot hold a lone surrogate, so none of the JS cases for those exist.
//   - `Number(port) <= 2147483647` parses the digit string with strconv.ParseUint; a digit
//     string too long for uint64 is bigger than the maximum, as in JS.
//   - `stripped.split('://', 2)[1].split(/[/?#]/, 1)[0]` is the text after the first `://`
//     up to the next `://` (JS keeps only the first two pieces), then up to the first of
//     `/`, `?`, `#`. Both cuts are made in that order (`http://a:80://c` has the authority
//     `a:80`, not `a:80:`).
//   - The JSON `match` section is checked for the semantics the code implements
//     (`hostPatterns`: find, `safeUrlPrefixes`: prefix of the full URL) at load time and
//     panics otherwise.

package no_clear_text_protocols

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

//go:embed cleartext-protocol-exclusions.json
var exclusionsJSON []byte

type exclusionsData struct {
	Match struct {
		HostPatterns struct {
			Semantics       string `json:"semantics"`
			CaseInsensitive bool   `json:"caseInsensitive"`
		} `json:"hostPatterns"`
		SafeUrlPrefixes struct {
			Semantics       string `json:"semantics"`
			CaseInsensitive bool   `json:"caseInsensitive"`
			Target          string `json:"target"`
		} `json:"safeUrlPrefixes"`
	} `json:"match"`
	CleartextProtocols []string          `json:"cleartextProtocols"`
	HostPatterns       map[string]string `json:"hostPatterns"`
	SafeUrlPrefixes    []string          `json:"safeUrlPrefixes"`
}

// loaded is read-only after package initialisation.
type loaded struct {
	data               exclusionsData
	hostPatterns       []*regexp.Regexp
	safeUrlPrefixes    []string
	cleartextAuthority *regexp.Regexp
}

var exclusions = loadExclusions()

// CleartextProtocols is CLEARTEXT_PROTOCOLS (read-only, never write).
var CleartextProtocols = exclusions.data.CleartextProtocols

// Single-label authority: a host without dots (an internal service name), optionally
// preceded by user information and followed by a port.
var singleLabelRegex = regexp.MustCompile(`(?i)^(?:[^@]*@)?([a-z0-9](?:[a-z0-9-]*[a-z0-9])?)(?::([0-9]*))?$`)
var digitsOrHexRegex = regexp.MustCompile(`(?i)^(?:[0-9]+|0x[0-9a-f]+)$`)

const javaMaxInteger = 2_147_483_647

// jsCaseFold maps the two characters Go's (?i) folds onto ASCII letters but JS /i does not.
var jsCaseFold = strings.NewReplacer("\u017f", "\ufffd", "\u212a", "\ufffd")

func loadExclusions() loaded {
	var l loaded
	if err := json.Unmarshal(exclusionsJSON, &l.data); err != nil {
		panic("no_clear_text_protocols: invalid embedded cleartext-protocol-exclusions.json: " + err.Error())
	}
	match := l.data.Match
	if match.HostPatterns.Semantics != "find" || match.SafeUrlPrefixes.Semantics != "prefix" || match.SafeUrlPrefixes.Target != "fullUrl" {
		panic("no_clear_text_protocols: unsupported match semantics in cleartext-protocol-exclusions.json")
	}
	names := make([]string, 0, len(l.data.HostPatterns))
	for name := range l.data.HostPatterns {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		pattern := strings.ReplaceAll(l.data.HostPatterns[name], "(?=:|$)", "(?::|$)")
		if strings.Contains(pattern, "(?=") || strings.Contains(pattern, "(?!") || strings.Contains(pattern, "(?<") {
			panic("no_clear_text_protocols: lookaround left in host pattern " + name)
		}
		if match.HostPatterns.CaseInsensitive {
			pattern = "(?i)" + pattern
		}
		l.hostPatterns = append(l.hostPatterns, regexp.MustCompile(pattern))
	}
	for _, prefix := range l.data.SafeUrlPrefixes {
		if match.SafeUrlPrefixes.CaseInsensitive {
			prefix = jsLower(prefix)
		}
		l.safeUrlPrefixes = append(l.safeUrlPrefixes, prefix)
	}
	// Extract the raw authority, skipping user information, even when a URL contains placeholders.
	// The explicit whitespace characters match Java's default \s.
	protocols := make([]string, len(l.data.CleartextProtocols))
	for i, protocol := range l.data.CleartextProtocols {
		protocols[i] = regexp.QuoteMeta(strings.Replace(protocol, "://", "", 1))
	}
	l.cleartextAuthority = regexp.MustCompile(`(?i)^(?:` + strings.Join(protocols, "|") + `)://(?:[^@\t\n\x0B\f\r /?#]*@)?([^\t\n\x0B\f\r /?#]+)`)
	return l
}

// isJavaWhitespace is the JAVA_WHITESPACE class: Commons calls String.strip(), whose
// whitespace definition differs from JavaScript's trim().
func isJavaWhitespace(r rune) bool {
	switch {
	case r >= '\t' && r <= '\r', r >= 0x1c && r <= 0x20:
		return true
	case r == 0x1680, r >= 0x2000 && r <= 0x2006, r >= 0x2008 && r <= 0x200a:
		return true
	case r == 0x2028, r == 0x2029, r == 0x205f, r == 0x3000:
		return true
	}
	return false
}

// jsLower is String.prototype.toLowerCase for the purposes of this file (see DIVERGENCES).
func jsLower(s string) string {
	if strings.ContainsRune(s, '\u0130') {
		s = strings.ReplaceAll(s, "\u0130", "i\u0307")
	}
	return strings.ToLower(s)
}

func startsWithCleartextProtocol(lower string) bool {
	for _, protocol := range exclusions.data.CleartextProtocols {
		if strings.HasPrefix(lower, protocol) {
			return true
		}
	}
	return false
}

// IsSafeWithoutTls applies the Commons exclusions; the npm package supplies data, not its Java matcher.
func IsSafeWithoutTls(value string) bool {
	stripped := StripJavaWhitespace(value)
	lower := jsLower(stripped)
	prefixTarget := stripped
	if exclusions.data.Match.SafeUrlPrefixes.CaseInsensitive {
		prefixTarget = lower
	}
	if !startsWithCleartextProtocol(lower) {
		return true
	}
	for _, prefix := range exclusions.safeUrlPrefixes {
		if strings.HasPrefix(prefixTarget, prefix) {
			return true
		}
	}

	match := exclusions.cleartextAuthority.FindStringSubmatch(jsCaseFold.Replace(stripped))
	if match == nil {
		return false
	}
	authority := match[1]
	for _, pattern := range exclusions.hostPatterns {
		if pattern.MatchString(authority) {
			return true
		}
	}

	// Commons validates the complete authority separately: malformed paths do not disable this exemption.
	rawAuthority := stripped[strings.Index(stripped, "://")+len("://"):]
	// split('://', 2)[1]: the text up to the next `://`.
	if end := strings.Index(rawAuthority, "://"); end >= 0 {
		rawAuthority = rawAuthority[:end]
	}
	if end := strings.IndexAny(rawAuthority, "/?#"); end >= 0 {
		rawAuthority = rawAuthority[:end]
	}
	singleLabel := singleLabelRegex.FindStringSubmatch(jsCaseFold.Replace(rawAuthority))
	return singleLabel != nil &&
		!digitsOrHexRegex.MatchString(singleLabel[1]) &&
		portAtMostJavaMaxInteger(singleLabel[2]) &&
		!hasInvalidAuthorityCharacter(rawAuthority) &&
		!strings.ContainsAny(rawAuthority, "[]")
}

// portAtMostJavaMaxInteger is `Number(port ?? 0) <= JAVA_MAX_INTEGER` for a digit string.
func portAtMostJavaMaxInteger(port string) bool {
	if port == "" {
		return true
	}
	n, err := strconv.ParseUint(port, 10, 64)
	return err == nil && n <= javaMaxInteger
}

// hasInvalidAuthorityCharacter is /[\p{Cc}\p{Z}<>"\\^`{|}]|%(?![\da-f]{2})/iu.test(s).
func hasInvalidAuthorityCharacter(s string) bool {
	for i, r := range s {
		switch {
		case unicode.Is(unicode.Cc, r), unicode.Is(unicode.Z, r):
			return true
		case strings.ContainsRune("<>\"\\^`{|}", r):
			return true
		case r == '%':
			if i+2 >= len(s) || !isHexDigit(s[i+1]) || !isHexDigit(s[i+2]) {
				return true
			}
		}
	}
	return false
}

func isHexDigit(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}

// StripJavaWhitespace strips the surrounding whitespace as Java's String.strip() does.
func StripJavaWhitespace(value string) string {
	return strings.TrimFunc(value, isJavaWhitespace)
}
