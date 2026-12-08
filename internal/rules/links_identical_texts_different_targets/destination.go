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
// Go translation of SonarJS rules/S1101/destination.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S1101/javascript
//
// DIVERGENCES:
//   - The TS code relies on the JavaScript `URL` class (WHATWG URL Standard). Go has no
//     equivalent in the standard library (net/url is not WHATWG), so this file contains a
//     local implementation of the WHATWG basic URL parser (own code written from the
//     standard, not third-party code), reduced to what normalizeDestination reads: scheme,
//     host (with port), pathname, search and hash. Credentials are parsed and dropped.
//     Reference runtime: Node v26.12.1 (a differential against `new URL` is in
//     testdata/gen.js and testdata/destination_cases.json). The path percent-encode set
//     includes `^`, as Node 26 and the current standard do; older Node (before the 2024
//     standard change) leaves `^` unencoded.
//   - Hosts: an ASCII host is fully WHATWG-correct (percent-decoding, forbidden code
//     points, IPv4 and IPv6 parsing and serialisation, an invalid host makes the parse
//     fail), except that labels starting with `xn--` are not checked for valid Punycode.
//     IDNA/UTS46 and Punycode are NOT implemented (no module dependency): a host that
//     contains a non-ASCII character is only lower-cased (so `exämple.com` stays raw
//     instead of `xn--exmple-cua.com`, fullwidth and ideographic-full-stop forms are not
//     mapped, soft hyphens are not dropped, and `ß.de`, `İ.com` and other characters with
//     UTS46 mappings are not mapped). Such a host compares different from its xn-- or
//     ASCII equivalent. A host whose percent-decoding is not valid UTF-8 fails to parse.
package links_identical_texts_different_targets

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Two placeholder bases differing only in host: an href that carries its own scheme or authority
// resolves to the same host against both, while a relative one inherits each base's own host.
const dummyBaseA = "https://sonarjs-placeholder-a.invalid/"
const dummyBaseB = "https://sonarjs-placeholder-b.invalid/"

// ROUTING_FRAGMENT_PATTERN = /^#[!/]/
func isRoutingFragment(hash string) bool {
	return strings.HasPrefix(hash, "#!") || strings.HasPrefix(hash, "#/")
}

func normalizeDestination(href string) string {
	url, ok := parseURL(href, dummyBaseA)
	otherURL, otherOk := parseURL(href, dummyBaseB)
	if !ok || !otherOk {
		return href
	}
	// Asks the URL parser itself, so leading whitespace, `\\host` and the like are handled per WHATWG.
	isBaseIndependent := url.hostWithPort() == otherURL.hostWithPort()
	scheme := ""
	if isBaseIndependent {
		scheme = normalizeScheme(url.protocol())
	}
	authority := ""
	if isBaseIndependent && url.hostWithPort() != "" {
		authority = "//" + url.hostWithPort()
	}
	hash := ""
	if isRoutingFragment(url.hash()) {
		hash = url.hash()
	}
	return scheme + authority + url.pathname() + url.search() + hash
}

func parseURL(href string, base string) (*urlRecord, bool) {
	baseRecord, ok := basicURLParse(base, nil)
	if !ok {
		return nil, false
	}
	return basicURLParse(href, baseRecord)
}

func normalizeScheme(protocol string) string {
	if protocol == "https:" {
		return "http:"
	}
	return protocol
}

// ---------------------------------------------------------------------------
// WHATWG URL record and serialisation (the parts URL's getters expose)
// ---------------------------------------------------------------------------

type urlRecord struct {
	scheme     string
	hasHost    bool
	host       string
	port       int // -1 = null
	opaque     bool
	opaquePath string
	path       []string
	query      *string
	fragment   *string
}

func (u *urlRecord) clone() *urlRecord {
	c := *u
	c.path = append([]string(nil), u.path...)
	return &c
}

func (u *urlRecord) protocol() string { return u.scheme + ":" }

// hostWithPort is `URL.host`.
func (u *urlRecord) hostWithPort() string {
	if !u.hasHost {
		return ""
	}
	if u.port >= 0 {
		return u.host + ":" + strconv.Itoa(u.port)
	}
	return u.host
}

func (u *urlRecord) pathname() string {
	if u.opaque {
		return u.opaquePath
	}
	var b strings.Builder
	for _, segment := range u.path {
		b.WriteByte('/')
		b.WriteString(segment)
	}
	return b.String()
}

func (u *urlRecord) search() string {
	if u.query == nil || *u.query == "" {
		return ""
	}
	return "?" + *u.query
}

func (u *urlRecord) hash() string {
	if u.fragment == nil || *u.fragment == "" {
		return ""
	}
	return "#" + *u.fragment
}

func (u *urlRecord) isSpecial() bool { return defaultPort(u.scheme) != -2 }

// defaultPort returns the default port of a special scheme (-1 for file), or -2 when
// the scheme is not special.
func defaultPort(scheme string) int {
	switch scheme {
	case "ftp":
		return 21
	case "file":
		return -1
	case "http", "ws":
		return 80
	case "https", "wss":
		return 443
	}
	return -2
}

// ---------------------------------------------------------------------------
// Percent-encode sets
// ---------------------------------------------------------------------------

type encodeSet int

const (
	setC0 encodeSet = iota
	setFragment
	setQuery
	setSpecialQuery
	setPath
)

func inEncodeSet(c rune, set encodeSet) bool {
	if c <= 0x1F || c > 0x7E {
		return true
	}
	switch set {
	case setC0:
		return false
	case setFragment:
		return strings.ContainsRune(" \"<>`", c)
	case setQuery:
		return strings.ContainsRune(" \"#<>", c)
	case setSpecialQuery:
		return strings.ContainsRune(" \"#<>'", c)
	case setPath:
		return strings.ContainsRune(" \"#<>?^`{}", c)
	}
	return false
}

func percentEncode(c rune, set encodeSet) string {
	if !inEncodeSet(c, set) {
		return string(c)
	}
	var buf [utf8.UTFMax]byte
	n := utf8.EncodeRune(buf[:], c)
	var b strings.Builder
	for _, x := range buf[:n] {
		fmt.Fprintf(&b, "%%%02X", x)
	}
	return b.String()
}

func percentEncodeString(s string, set encodeSet) string {
	var b strings.Builder
	for _, c := range s {
		b.WriteString(percentEncode(c, set))
	}
	return b.String()
}

func isASCIIAlpha(c rune) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isASCIIDigit(c rune) bool { return c >= '0' && c <= '9' }
func isASCIIHex(c rune) bool {
	return isASCIIDigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func isWindowsDriveLetter(s string) bool {
	return len(s) == 2 && isASCIIAlpha(rune(s[0])) && (s[1] == ':' || s[1] == '|')
}

func isNormalizedWindowsDriveLetter(s string) bool {
	return len(s) == 2 && isASCIIAlpha(rune(s[0])) && s[1] == ':'
}

func startsWithWindowsDriveLetter(runes []rune) bool {
	if len(runes) < 2 || !isASCIIAlpha(runes[0]) || (runes[1] != ':' && runes[1] != '|') {
		return false
	}
	if len(runes) == 2 {
		return true
	}
	switch runes[2] {
	case '/', '\\', '?', '#':
		return true
	}
	return false
}

func isSingleDot(s string) bool {
	switch strings.ToLower(s) {
	case ".", "%2e":
		return true
	}
	return false
}

func isDoubleDot(s string) bool {
	switch strings.ToLower(s) {
	case "..", ".%2e", "%2e.", "%2e%2e":
		return true
	}
	return false
}

func (u *urlRecord) shortenPath() {
	if u.scheme == "file" && len(u.path) == 1 && isNormalizedWindowsDriveLetter(u.path[0]) {
		return
	}
	if len(u.path) > 0 {
		u.path = u.path[:len(u.path)-1]
	}
}

// ---------------------------------------------------------------------------
// Host parsing
// ---------------------------------------------------------------------------

func percentDecode(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) && isASCIIHex(rune(s[i+1])) && isASCIIHex(rune(s[i+2])) {
			v, _ := strconv.ParseUint(s[i+1:i+3], 16, 8)
			b = append(b, byte(v))
			i += 2
			continue
		}
		b = append(b, s[i])
	}
	return string(b)
}

func isForbiddenHostCodePoint(c rune) bool {
	switch c {
	case 0x00, 0x09, 0x0A, 0x0D, ' ', '#', '/', ':', '<', '>', '?', '@', '[', '\\', ']', '^', '|':
		return true
	}
	return false
}

func isForbiddenDomainCodePoint(c rune) bool {
	return isForbiddenHostCodePoint(c) || c <= 0x1F || c == '%' || c == 0x7F
}

// parseHost is the host parser; ok=false is failure.
func parseHost(input string, isOpaque bool) (string, bool) {
	if strings.HasPrefix(input, "[") {
		if !strings.HasSuffix(input, "]") {
			return "", false
		}
		return parseIPv6(input[1 : len(input)-1])
	}
	if isOpaque {
		for _, c := range input {
			if isForbiddenHostCodePoint(c) {
				return "", false
			}
		}
		return percentEncodeString(input, setC0), true
	}
	decoded := percentDecode(input)
	if !utf8.ValidString(decoded) {
		return "", false
	}
	domain := decoded
	if isASCII(domain) {
		domain = strings.ToLower(domain)
	} else {
		domain = jsToLower(domain)
	}
	if domain == "" {
		return "", false
	}
	for _, c := range domain {
		if isForbiddenDomainCodePoint(c) {
			return "", false
		}
	}
	if endsInANumber(domain) {
		return parseIPv4(domain)
	}
	return domain, true
}

func endsInANumber(input string) bool {
	parts := strings.Split(input, ".")
	if parts[len(parts)-1] == "" {
		if len(parts) == 1 {
			return false
		}
		parts = parts[:len(parts)-1]
	}
	last := parts[len(parts)-1]
	if last != "" && strings.Trim(last, "0123456789") == "" {
		return true
	}
	_, ok := parseIPv4Number(last)
	return ok
}

func parseIPv4Number(input string) (uint64, bool) {
	if input == "" {
		return 0, false
	}
	radix := 10
	if len(input) >= 2 && (input[:2] == "0x" || input[:2] == "0X") {
		input = input[2:]
		radix = 16
	} else if len(input) >= 2 && input[0] == '0' {
		input = input[1:]
		radix = 8
	}
	if input == "" {
		return 0, true
	}
	var value uint64
	for _, c := range input {
		var digit int
		switch {
		case c >= '0' && c <= '9':
			digit = int(c - '0')
		case c >= 'a' && c <= 'f':
			digit = int(c-'a') + 10
		case c >= 'A' && c <= 'F':
			digit = int(c-'A') + 10
		default:
			return 0, false
		}
		if digit >= radix {
			return 0, false
		}
		if value < 1<<40 {
			value = value*uint64(radix) + uint64(digit)
		}
	}
	return value, true
}

func parseIPv4(input string) (string, bool) {
	parts := strings.Split(input, ".")
	if parts[len(parts)-1] == "" && len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	if len(parts) > 4 {
		return "", false
	}
	numbers := make([]uint64, 0, len(parts))
	for _, part := range parts {
		n, ok := parseIPv4Number(part)
		if !ok {
			return "", false
		}
		numbers = append(numbers, n)
	}
	for _, n := range numbers[:len(numbers)-1] {
		if n > 255 {
			return "", false
		}
	}
	last := numbers[len(numbers)-1]
	limit := uint64(1) << (8 * uint(5-len(numbers)))
	if last >= limit {
		return "", false
	}
	ipv4 := last
	for i, n := range numbers[:len(numbers)-1] {
		ipv4 += n << (8 * uint(3-i))
	}
	return fmt.Sprintf("%d.%d.%d.%d", ipv4>>24&255, ipv4>>16&255, ipv4>>8&255, ipv4&255), true
}

// ---------------------------------------------------------------------------
// Basic URL parser
// ---------------------------------------------------------------------------

type parserState int

const (
	stSchemeStart parserState = iota
	stScheme
	stNoScheme
	stSpecialRelativeOrAuthority
	stPathOrAuthority
	stRelative
	stRelativeSlash
	stSpecialAuthoritySlashes
	stSpecialAuthorityIgnoreSlashes
	stAuthority
	stHost
	stPort
	stFile
	stFileSlash
	stFileHost
	stPathStart
	stPath
	stOpaquePath
	stQuery
	stFragment
)

const eof rune = -1

func basicURLParse(input string, base *urlRecord) (*urlRecord, bool) {
	input = strings.Trim(input, controlsAndSpace())
	input = strings.NewReplacer("\t", "", "\n", "", "\r", "").Replace(input)
	runes := []rune(input)
	url := &urlRecord{port: -1}
	state := stSchemeStart
	var buffer []rune
	atSignSeen, insideBrackets := false, false
	remainingStartsWith := func(pointer int, s string) bool {
		rest := runes[min(pointer+1, len(runes)):]
		return strings.HasPrefix(string(rest), s)
	}
	for pointer := 0; ; pointer++ {
		c := eof
		if pointer >= 0 && pointer < len(runes) {
			c = runes[pointer]
		}
		special := url.isSpecial()
		switch state {
		case stSchemeStart:
			if isASCIIAlpha(c) {
				buffer = append(buffer, toLowerASCII(c))
				state = stScheme
			} else {
				state = stNoScheme
				pointer--
			}
		case stScheme:
			switch {
			case c != eof && (isASCIIAlpha(c) || isASCIIDigit(c) || c == '+' || c == '-' || c == '.'):
				buffer = append(buffer, toLowerASCII(c))
			case c == ':':
				url.scheme = string(buffer)
				buffer = nil
				switch {
				case url.scheme == "file":
					state = stFile
				case url.isSpecial() && base != nil && base.scheme == url.scheme:
					state = stSpecialRelativeOrAuthority
				case url.isSpecial():
					state = stSpecialAuthoritySlashes
				case remainingStartsWith(pointer, "/"):
					state = stPathOrAuthority
					pointer++
				default:
					url.opaque = true
					state = stOpaquePath
				}
			default:
				buffer = nil
				state = stNoScheme
				pointer = -1
			}
		case stNoScheme:
			switch {
			case base == nil || base.opaque && c != '#':
				return nil, false
			case base.opaque && c == '#':
				url.scheme = base.scheme
				url.opaque, url.opaquePath = true, base.opaquePath
				url.query = base.query
				empty := ""
				url.fragment = &empty
				state = stFragment
			case base.scheme != "file":
				state = stRelative
				pointer--
			default:
				state = stFile
				pointer--
			}
		case stSpecialRelativeOrAuthority:
			if c == '/' && remainingStartsWith(pointer, "/") {
				state = stSpecialAuthorityIgnoreSlashes
				pointer++
			} else {
				state = stRelative
				pointer--
			}
		case stPathOrAuthority:
			if c == '/' {
				state = stAuthority
			} else {
				state = stPath
				pointer--
			}
		case stRelative:
			url.scheme = base.scheme
			special = url.isSpecial()
			switch {
			case c == '/':
				state = stRelativeSlash
			case special && c == '\\':
				state = stRelativeSlash
			default:
				url.hasHost, url.host, url.port = base.hasHost, base.host, base.port
				url.path = append([]string(nil), base.path...)
				url.query = base.query
				switch {
				case c == '?':
					empty := ""
					url.query = &empty
					state = stQuery
				case c == '#':
					empty := ""
					url.fragment = &empty
					state = stFragment
				case c != eof:
					url.query = nil
					url.shortenPath()
					state = stPath
					pointer--
				}
			}
		case stRelativeSlash:
			switch {
			case special && (c == '/' || c == '\\'):
				state = stSpecialAuthorityIgnoreSlashes
			case c == '/':
				state = stAuthority
			default:
				url.hasHost, url.host, url.port = base.hasHost, base.host, base.port
				state = stPath
				pointer--
			}
		case stSpecialAuthoritySlashes:
			if c == '/' && remainingStartsWith(pointer, "/") {
				state = stSpecialAuthorityIgnoreSlashes
				pointer++
			} else {
				state = stSpecialAuthorityIgnoreSlashes
				pointer--
			}
		case stSpecialAuthorityIgnoreSlashes:
			if c != '/' && c != '\\' {
				state = stAuthority
				pointer--
			}
		case stAuthority:
			switch {
			case c == '@':
				atSignSeen = true
				buffer = nil // credentials are parsed and dropped
			case c == eof || c == '/' || c == '?' || c == '#' || special && c == '\\':
				if atSignSeen && len(buffer) == 0 {
					return nil, false
				}
				pointer -= len(buffer) + 1
				buffer = nil
				state = stHost
			default:
				buffer = append(buffer, c)
			}
		case stHost:
			switch {
			case c == ':' && !insideBrackets:
				if len(buffer) == 0 {
					return nil, false
				}
				host, ok := parseHost(string(buffer), !special)
				if !ok {
					return nil, false
				}
				url.hasHost, url.host = true, host
				buffer = nil
				state = stPort
			case c == eof || c == '/' || c == '?' || c == '#' || special && c == '\\':
				pointer--
				if special && len(buffer) == 0 {
					return nil, false
				}
				host, ok := parseHost(string(buffer), !special)
				if !ok {
					return nil, false
				}
				url.hasHost, url.host = true, host
				buffer = nil
				state = stPathStart
			default:
				if c == '[' {
					insideBrackets = true
				}
				if c == ']' {
					insideBrackets = false
				}
				buffer = append(buffer, c)
			}
		case stPort:
			switch {
			case c != eof && isASCIIDigit(c):
				buffer = append(buffer, c)
			case c == eof || c == '/' || c == '?' || c == '#' || special && c == '\\':
				if len(buffer) != 0 {
					port, err := strconv.Atoi(string(buffer))
					if err != nil || port > 65535 {
						return nil, false
					}
					if port == defaultPort(url.scheme) {
						url.port = -1
					} else {
						url.port = port
					}
					buffer = nil
				}
				state = stPathStart
				pointer--
			default:
				return nil, false
			}
		case stFile:
			url.scheme = "file"
			url.hasHost, url.host = true, ""
			switch {
			case c == '/' || c == '\\':
				state = stFileSlash
			case base != nil && base.scheme == "file":
				url.hasHost, url.host = base.hasHost, base.host
				url.path = append([]string(nil), base.path...)
				url.query = base.query
				switch {
				case c == '?':
					empty := ""
					url.query = &empty
					state = stQuery
				case c == '#':
					empty := ""
					url.fragment = &empty
					state = stFragment
				case c != eof:
					url.query = nil
					if !startsWithWindowsDriveLetter(runes[pointer:]) {
						url.shortenPath()
					} else {
						url.path = nil
					}
					state = stPath
					pointer--
				}
			default:
				state = stPath
				pointer--
			}
		case stFileSlash:
			if c == '/' || c == '\\' {
				state = stFileHost
			} else {
				if base != nil && base.scheme == "file" {
					url.hasHost, url.host = base.hasHost, base.host
					if !startsWithWindowsDriveLetter(runes[min(max(pointer, 0), len(runes)):]) &&
						len(base.path) > 0 && isNormalizedWindowsDriveLetter(base.path[0]) {
						url.path = append(url.path, base.path[0])
					}
				}
				state = stPath
				pointer--
			}
		case stFileHost:
			if c == eof || c == '/' || c == '\\' || c == '?' || c == '#' {
				pointer--
				switch {
				case isWindowsDriveLetter(string(buffer)):
					state = stPath
				case len(buffer) == 0:
					url.hasHost, url.host = true, ""
					state = stPathStart
				default:
					host, ok := parseHost(string(buffer), !special)
					if !ok {
						return nil, false
					}
					if host == "localhost" {
						host = ""
					}
					url.hasHost, url.host = true, host
					buffer = nil
					state = stPathStart
				}
			} else {
				buffer = append(buffer, c)
			}
		case stPathStart:
			switch {
			case special:
				state = stPath
				if c != '/' && c != '\\' {
					pointer--
				}
			case c == '?':
				empty := ""
				url.query = &empty
				state = stQuery
			case c == '#':
				empty := ""
				url.fragment = &empty
				state = stFragment
			case c != eof:
				state = stPath
				if c != '/' {
					pointer--
				}
			}
		case stPath:
			if c == eof || c == '/' || special && c == '\\' || c == '?' || c == '#' {
				slashEnd := c == '/' || special && c == '\\'
				switch {
				case isDoubleDot(string(buffer)):
					url.shortenPath()
					if !slashEnd {
						url.path = append(url.path, "")
					}
				case isSingleDot(string(buffer)) && !slashEnd:
					url.path = append(url.path, "")
				case !isSingleDot(string(buffer)):
					segment := string(buffer)
					if url.scheme == "file" && len(url.path) == 0 && isWindowsDriveLetter(segment) {
						segment = segment[:1] + ":"
					}
					url.path = append(url.path, segment)
				}
				buffer = nil
				switch c {
				case '?':
					empty := ""
					url.query = &empty
					state = stQuery
				case '#':
					empty := ""
					url.fragment = &empty
					state = stFragment
				}
			} else {
				buffer = append(buffer, []rune(percentEncode(c, setPath))...)
			}
		case stOpaquePath:
			switch c {
			case '?', '#':
				// A trailing space of the opaque path is kept as %20 before a query or fragment
				// (a trailing space at the end of the input is already trimmed).
				if strings.HasSuffix(url.opaquePath, " ") {
					url.opaquePath = url.opaquePath[:len(url.opaquePath)-1] + "%20"
				}
				empty := ""
				if c == '?' {
					url.query = &empty
					state = stQuery
				} else {
					url.fragment = &empty
					state = stFragment
				}
			case eof:
			default:
				url.opaquePath += percentEncode(c, setC0)
			}
		case stQuery:
			if c == eof || c == '#' {
				set := setQuery
				if special {
					set = setSpecialQuery
				}
				query := *url.query + percentEncodeString(string(buffer), set)
				url.query = &query
				buffer = nil
				if c == '#' {
					empty := ""
					url.fragment = &empty
					state = stFragment
				}
			} else {
				buffer = append(buffer, c)
			}
		case stFragment:
			if c != eof {
				fragment := *url.fragment + percentEncode(c, setFragment)
				url.fragment = &fragment
			}
		}
		if c == eof && pointer >= len(runes) {
			break
		}
	}
	return url, true
}

func controlsAndSpace() string {
	var b strings.Builder
	for c := rune(0); c <= 0x20; c++ {
		b.WriteRune(c)
	}
	return b.String()
}

func toLowerASCII(c rune) rune {
	if c >= 'A' && c <= 'Z' {
		return c + 'a' - 'A'
	}
	return c
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// parseIPv6 is the IPv6 parser and serialiser of the standard; the result is
// bracketed.
func parseIPv6(input string) (string, bool) {
	var address [8]uint16
	pieceIndex, compress, pointer := 0, -1, 0
	in := []rune(input)
	at := func(i int) rune {
		if i < len(in) {
			return in[i]
		}
		return eof
	}
	if at(pointer) == ':' {
		if at(pointer+1) != ':' {
			return "", false
		}
		pointer += 2
		pieceIndex++
		compress = pieceIndex
	}
	for at(pointer) != eof {
		if pieceIndex == 8 {
			return "", false
		}
		if at(pointer) == ':' {
			if compress != -1 {
				return "", false
			}
			pointer++
			pieceIndex++
			compress = pieceIndex
			continue
		}
		value, length := 0, 0
		for length < 4 && at(pointer) != eof && isASCIIHex(at(pointer)) {
			d, _ := strconv.ParseUint(string(at(pointer)), 16, 8)
			value = value*16 + int(d)
			pointer++
			length++
		}
		switch {
		case at(pointer) == '.':
			if length == 0 {
				return "", false
			}
			pointer -= length
			if pieceIndex > 6 {
				return "", false
			}
			numbersSeen := 0
			for at(pointer) != eof {
				ipv4Piece := -1
				if numbersSeen > 0 {
					if at(pointer) == '.' && numbersSeen < 4 {
						pointer++
					} else {
						return "", false
					}
				}
				if at(pointer) == eof || !isASCIIDigit(at(pointer)) {
					return "", false
				}
				for at(pointer) != eof && isASCIIDigit(at(pointer)) {
					number := int(at(pointer) - '0')
					switch {
					case ipv4Piece == -1:
						ipv4Piece = number
					case ipv4Piece == 0:
						return "", false
					default:
						ipv4Piece = ipv4Piece*10 + number
					}
					if ipv4Piece > 255 {
						return "", false
					}
					pointer++
				}
				address[pieceIndex] = address[pieceIndex]*0x100 + uint16(ipv4Piece)
				numbersSeen++
				if numbersSeen == 2 || numbersSeen == 4 {
					pieceIndex++
				}
			}
			if numbersSeen != 4 {
				return "", false
			}
			goto done
		case at(pointer) == ':':
			pointer++
			if at(pointer) == eof {
				return "", false
			}
		case at(pointer) != eof:
			return "", false
		}
		address[pieceIndex] = uint16(value)
		pieceIndex++
	}
done:
	if compress != -1 {
		swaps := pieceIndex - compress
		pieceIndex = 7
		for pieceIndex != 0 && swaps > 0 {
			other := compress + swaps - 1
			address[pieceIndex], address[other] = address[other], address[pieceIndex]
			pieceIndex--
			swaps--
		}
	} else if pieceIndex != 8 {
		return "", false
	}
	// Serialise: compress the first longest run of two or more zero pieces.
	best, bestLen := -1, 1
	for i := 0; i < 8; {
		if address[i] != 0 {
			i++
			continue
		}
		j := i
		for j < 8 && address[j] == 0 {
			j++
		}
		if j-i > bestLen {
			best, bestLen = i, j-i
		}
		i = j
	}
	var b strings.Builder
	b.WriteByte('[')
	ignore0 := false
	for i := 0; i < 8; i++ {
		if ignore0 && address[i] == 0 {
			continue
		}
		ignore0 = false
		if best == i {
			if i == 0 {
				b.WriteString("::")
			} else {
				b.WriteByte(':')
			}
			ignore0 = true
			continue
		}
		b.WriteString(strconv.FormatUint(uint64(address[i]), 16))
		if i != 7 {
			b.WriteByte(':')
		}
	}
	b.WriteByte(']')
	return b.String(), true
}
