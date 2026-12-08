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
// Go translation of SonarJS rules/S5332/cleartext-protocol-exclusions.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The corpus (`@sonarsource/analyzer-commons-configurations/cleartext-protocol-corpus.json`)
//     is testdata/cleartext-protocol-corpus.json, the file of the same npm package version.
//   - The `exclusions.match` assertions are the semantics check that loadExclusions panics
//     on; the test asserts them on the embedded JSON as well.
//   - Go-only: TestIsSafeWithoutTlsDifferential compares IsSafeWithoutTls with the TS
//     function (testdata/gen_differential.mjs runs the TS code, minus types, on Node) on
//     8960 inputs: the corpus, its case, whitespace and random mutations (including U+017F,
//     U+212A, U+0130, brackets, `%`, controls) and protocol x host x suffix combinations.
//     Lone-surrogate inputs are not generated (a Go string cannot hold them).
//   - Go-only: the engine-sensitive cases (long s, Kelvin sign, dotted capital I) and the
//     host patterns rewrite.

package no_clear_text_protocols

import (
	_ "embed"
	"encoding/json"
	"testing"
)

//go:embed testdata/cleartext-protocol-corpus.json
var corpusJSON []byte

//go:embed testdata/safe_without_tls_differential.json
var differentialJSON []byte

type corpusData struct {
	SafeUrls   []string `json:"safeUrls"`
	UnsafeUrls []string `json:"unsafeUrls"`
}

func loadCorpus(t *testing.T) corpusData {
	t.Helper()
	var corpus corpusData
	if err := json.Unmarshal(corpusJSON, &corpus); err != nil {
		t.Fatal(err)
	}
	return corpus
}

func TestUsesTheMatchingOperationsDeclaredByCommons(t *testing.T) {
	t.Parallel()
	match := exclusions.data.Match
	if match.HostPatterns.Semantics != "find" {
		t.Errorf("hostPatterns semantics = %q", match.HostPatterns.Semantics)
	}
	if match.SafeUrlPrefixes.Semantics != "prefix" {
		t.Errorf("safeUrlPrefixes semantics = %q", match.SafeUrlPrefixes.Semantics)
	}
	if match.SafeUrlPrefixes.Target != "fullUrl" {
		t.Errorf("safeUrlPrefixes target = %q", match.SafeUrlPrefixes.Target)
	}
}

func TestSharedCorpus(t *testing.T) {
	t.Parallel()
	corpus := loadCorpus(t)
	if len(corpus.SafeUrls) == 0 || len(corpus.UnsafeUrls) == 0 {
		t.Fatal("corpus is empty")
	}
	for _, value := range corpus.SafeUrls {
		if !IsSafeWithoutTls(value) {
			t.Errorf("excludes the shared safe URL %q: got false", value)
		}
	}
	for _, value := range corpus.UnsafeUrls {
		if IsSafeWithoutTls(value) {
			t.Errorf("does not exclude the shared unsafe URL %q: got true", value)
		}
	}
}

func TestIsSafeWithoutTls(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		value string
		want  bool
	}{
		// Local coverage until ACOMMONS-257 is included in the published shared corpus.
		{"empty user information", "http://@localhost/api", true},
		{"empty user information ftp", "ftp://@localhost/file", true},
		{"empty user information public", "http://@public.invalid/api", false},
		// ACOMMONS-288: Commons does not exempt this malformed URL; preserve current SonarJS behavior.
		{"malformed loopback", "http://@127.0.0.1/a[0]", true},
		// brackets in single-label URL paths, queries and fragments
		{"bracket path", "http://my-service/a[0]", true},
		{"bracket path port", "http://my-service:8080/a[0]", true},
		{"bracket path userinfo", "ftp://user@my-service/a[0]", true},
		{"bracket path empty userinfo", "http://@my-service/a[0]", true},
		{"bracket query", "http://my-service/?a[0]=1", true},
		{"bracket fragment", "http://my-service/#a[0]", true},
		// the single-label exception is limited to valid Java URI authorities
		{"port 65536", "http://my-service:65536/api", true},
		{"port above int", "http://my-service:2147483648/api", false},
		{"port placeholder", "http://my-service:<port>/api", false},
		{"underscore", "http://my_service/api", false},
		{"space in authority", "http://my-service evil.com/a[0]", false},
		{"space in path", "http://my-service/a b", true},
		{"bad percent in path", "http://my-service/%xy", true},
		{"brackets in userinfo", "http://user[name]@my-service/api", false},
		{"two fragments", "http://my-service/#a#b", true},
		// Go-only: the engine-sensitive characters (JS /i has no ſ and K folding)
		{"long s in host pattern", "http://\u017fchemas.android.com/x", false},
		{"kelvin sign in host pattern", "http://host.doc\u212aer.internal/x", false},
		{"kelvin sign in single label", "http://\u212aservice/api", false},
		{"long s in protocol", "ht\u017f://x", true},
		{"dotted capital I breaks imap prefix", "\u0130map://acme.com", true},
		{"dotted capital I breaks a safe prefix", "http://snomed.\u0130nfo/sct", false},
		{"upper case prefix", "HTTP://WWW.TOPOGRAFIX.COM/gpx/1/1", true},
		{"very long port", "http://my-service:99999999999999999999999/api", false},
		{"second :// ends the authority", "http://a:80://c", true},
		{"second :// with userinfo", "http://x@a:1://c", true},
		{"second :// after user:pass", "http://u:p@a:80://example.com", true},
		{"percent at end", "http://my-service%", false},
		{"percent escape in authority", "http://my-service%41/x", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			if got := IsSafeWithoutTls(c.value); got != c.want {
				t.Errorf("IsSafeWithoutTls(%q) = %v, want %v", c.value, got, c.want)
			}
		})
	}
}

func TestStripJavaWhitespace(t *testing.T) {
	t.Parallel()
	cases := [][2]string{
		{" \tvalue\n ", "value"},
		{"\u001c\u2003value\u2003\u001c", "value"},
		{"\u00a0value\u00a0", "\u00a0value\u00a0"},
	}
	for _, c := range cases {
		if got := StripJavaWhitespace(c[0]); got != c[1] {
			t.Errorf("StripJavaWhitespace(%q) = %q, want %q", c[0], got, c[1])
		}
	}
}

func TestIsSafeWithoutTlsDifferential(t *testing.T) {
	t.Parallel()
	var reference [][]any
	if err := json.Unmarshal(differentialJSON, &reference); err != nil {
		t.Fatal(err)
	}
	if len(reference) < 1000 {
		t.Fatalf("reference data too small: %d", len(reference))
	}
	for _, entry := range reference {
		value, want := entry[0].(string), entry[1].(bool)
		if got := IsSafeWithoutTls(value); got != want {
			t.Errorf("IsSafeWithoutTls(%q) = %v, Node says %v", value, got, want)
		}
	}
}
