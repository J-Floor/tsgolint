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
// Go translation of SonarJS rules/helpers/regex/tokenizer.ts (master @ 7d097df4).
// Ported symbols: StringLiteralToken, tokenizeString.
//
// DIVERGENCES:
//   - The input is a Go (UTF-8) string; it is converted to UTF-16 code units first
//     so that token ranges are JS string indexes, as in TS.
//   - `String.fromCodePoint` throws a RangeError for a code point above 0x10FFFF
//     or NaN; such escapes cannot occur in the raw text of a string literal that
//     typescript-go parsed without error, and the Go code writes U+FFFD instead of
//     throwing. Token values are not read by the ported rules.

package regex

import (
	"strconv"
	"strings"
)

// StringLiteralToken is the Go form of `StringLiteralToken`; Range holds UTF-16
// offsets into the tokenized string.
type StringLiteralToken struct {
	Value string
	Range [2]int
}

const (
	unicodeEscapeLength = 4
	hexEscapeLength     = 2
)

// TokenizeString is the Go form of `tokenizeString(s)`: parse s (the raw text of
// a string literal without its quotes) and return its tokens with their ranges.
// s is assumed to be correctly terminated because it was already parsed into an
// AST.
//
// Inspired by https://github.com/ota-meshi/eslint-plugin-regexp/blob/61ae9424e0f3bde62569718b597cdc036fec9f71/lib/utils/string-literal-parser/tokenizer.ts
func TokenizeString(str string) []StringLiteralToken {
	s := toUTF16(str)
	var tokens []StringLiteralToken
	pos := 0

	next := func() int {
		c := codePointAt(s, pos)
		pos = inc(pos, c)
		return c
	}

	readUnicode := func() int {
		var u string
		if pos < len(s) && s[pos] == '{' {
			pos++
			closeIndex := indexOfCodeUnit(s, '}', pos)
			u = substring(s, pos, closeIndex)
			pos = closeIndex + 1
		} else {
			u = substring(s, pos, pos+unicodeEscapeLength)
			pos += unicodeEscapeLength
		}
		return parseIntPrefix(u, 16)
	}

	readHex := func() int {
		x := parseIntPrefix(substring(s, pos, pos+hexEscapeLength), 16)
		pos += hexEscapeLength
		return x
	}

	readOctal := func(firstDigit int) string {
		octal := string(rune(firstDigit))
		i := pos
		for isOctalDigitCP(codePointAt(s, i)) && i-pos < 2 {
			octal += substring(s, i, i+1)
			i++
		}
		res := parseIntPrefix(octal, 8)
		pos = i
		return fromCodePoint(res)
	}

	readEscape := func() string {
		c := next()
		switch c {
		case 'n':
			return "\n"
		case 'r':
			return "\r"
		case 't':
			return "\t"
		case 'b':
			return "\b"
		case 'v':
			return "\v"
		case 'f':
			return "\f"
		case '\\':
			return "\\"
		case '\r':
			if codePointAt(s, pos) == '\n' {
				pos++ // \r\n
			}
			return ""
		case '\n':
			return ""
		case 'u':
			return fromCodePoint(readUnicode())
		case 'x':
			return fromCodePoint(readHex())
		default:
			if isOctalDigitCP(c) {
				return readOctal(c)
			}
			return fromCodePoint(c)
		}
	}

	for pos < len(s) {
		start := pos
		c := next()
		if c == '\\' {
			value := readEscape()
			if value != "" {
				tokens = append(tokens, StringLiteralToken{Value: value, Range: [2]int{start, pos}})
			}
		} else if c == '/' {
			forwardSlash := StringLiteralToken{Value: fromCodePoint(c), Range: [2]int{start, pos}}
			tokens = append(tokens, forwardSlash, forwardSlash)
		} else {
			tokens = append(tokens, StringLiteralToken{Value: fromCodePoint(c), Range: [2]int{start, pos}})
		}
	}
	return tokens
}

// inc accounts for a UTF-16 low surrogate.
func inc(pos int, c int) int {
	if c >= 0x10000 {
		return pos + 2
	}
	return pos + 1
}

// isOctalDigitCP is the tokenizer's `isOctalDigit(c)`; -1 stands for TS
// `undefined`.
func isOctalDigitCP(c int) bool {
	return c != -1 && '0' <= c && c <= '7'
}

// codePointAt is `s.codePointAt(i)`, -1 for `undefined`.
func codePointAt(s []uint16, i int) int {
	if i < 0 || i >= len(s) {
		return -1
	}
	c := int(s[i])
	if isLeadSurrogate(c) && i+1 < len(s) && isTrailSurrogate(int(s[i+1])) {
		return combineSurrogatePair(c, int(s[i+1]))
	}
	return c
}

// substring is `s.substring(start, end)` (bounds clamped, swapped if reversed).
func substring(s []uint16, start int, end int) string {
	clamp := func(i int) int {
		if i < 0 {
			return 0
		}
		if i > len(s) {
			return len(s)
		}
		return i
	}
	start, end = clamp(start), clamp(end)
	if start > end {
		start, end = end, start
	}
	return fromUTF16(s[start:end])
}

// indexOfCodeUnit is `s.indexOf(c, from)`.
func indexOfCodeUnit(s []uint16, c uint16, from int) int {
	if from < 0 {
		from = 0
	}
	for i := from; i < len(s); i++ {
		if s[i] == c {
			return i
		}
	}
	return -1
}

// parseIntPrefix is `Number.parseInt(s, radix)`: the longest valid prefix
// (after leading whitespace), -1 standing for NaN.
func parseIntPrefix(s string, radix int) int {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	end := 0
	for end < len(s) {
		c := s[end]
		var d int
		switch {
		case c >= '0' && c <= '9':
			d = int(c - '0')
		case c >= 'a' && c <= 'z':
			d = int(c-'a') + 10
		case c >= 'A' && c <= 'Z':
			d = int(c-'A') + 10
		default:
			d = radix
		}
		if d >= radix {
			break
		}
		end++
	}
	if end == 0 {
		return -1
	}
	n, err := strconv.ParseInt(s[:end], radix, 64)
	if err != nil || n > maxCodePoint {
		return maxCodePoint + 1
	}
	return int(n)
}

// fromCodePoint is `String.fromCodePoint(c)`; an invalid code point (which
// throws in JS) becomes U+FFFD.
func fromCodePoint(c int) string {
	if c < 0 || c > maxCodePoint {
		return "�"
	}
	if c >= 0xD800 && c <= 0xDFFF {
		return fromUTF16([]uint16{uint16(c)})
	}
	return string(rune(c))
}
