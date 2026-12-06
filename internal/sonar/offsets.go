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
// UTF-16 / UTF-8 offset helpers for the Go translations of the SonarJS
// rules/helpers at commit 7d097df4. No TS source: JavaScript string indexes
// (String.prototype.length, regexpp node start/end, `range` arithmetic on string
// values) count UTF-16 code units, while tsgolint ranges and Go string indexes
// count UTF-8 bytes. Use these helpers wherever a TS helper or rule does index
// arithmetic on a string.
//
// DIVERGENCES:
//   - Invalid UTF-8 bytes count as one UTF-16 unit each (Go decodes them as
//     U+FFFD); JS strings cannot contain them.

package sonar

import (
	"unicode/utf8"
)

// UTF16Length is JS `s.length`.
func UTF16Length(s string) int {
	n := 0
	for _, r := range s {
		n += utf16Width(r)
	}
	return n
}

// UTF16IndexToByteOffset converts a JS (UTF-16) index into s to a byte offset.
// An index falling inside a surrogate pair maps to the start of that rune; an
// index past the end maps to len(s).
func UTF16IndexToByteOffset(s string, utf16Index int) int {
	units := 0
	for byteOffset, r := range s {
		if units >= utf16Index {
			return byteOffset
		}
		units += utf16Width(r)
		if units > utf16Index {
			return byteOffset
		}
	}
	return len(s)
}

// ByteOffsetToUTF16Index converts a byte offset into s to a JS (UTF-16) index.
func ByteOffsetToUTF16Index(s string, byteOffset int) int {
	if byteOffset > len(s) {
		byteOffset = len(s)
	}
	units := 0
	for i := 0; i < byteOffset; {
		r, size := utf8.DecodeRuneInString(s[i:])
		units += utf16Width(r)
		i += size
	}
	return units
}

func utf16Width(r rune) int {
	if r >= 0x10000 && r <= utf8.MaxRune {
		return 2
	}
	return 1
}
