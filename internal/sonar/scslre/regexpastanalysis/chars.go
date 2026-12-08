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
// Go port of regexp-ast-analysis 0.7.1 src/chars.ts, src/flags.ts, src/max-char.ts
// and src/to-char-set.ts (toUnicodeSet only).
//
// Ported symbols: MaxChar, CharsMaxChar, CharsEmpty, CharsAll, CharsLineTerminator,
// CharsWord, CharsDigit, CharsSpace, ToUnicodeSet.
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
//   - The `Chars` namespace becomes package-level functions with a Chars prefix.
//   - `ReadonlyFlags` is refa.Flags (a value); the Cache / CacheInstance feature
//     (`createCache`, `toCache`) is not ported: scslre always passes plain flags,
//     for which every cache lookup of the TS misses and results are recomputed.
//   - toCharSet, matchesAllCharacters, matchesNoCharacters and hasStrings are not
//     ported (scslre does not call them).
//   - The module-level predefined sets are the lazily built, immutable sets of the
//     refa environments.

package regexpastanalysis

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/sonar/scslre/refa"
)

// CharsMaxChar is `Chars.maxChar(flags)`.
func CharsMaxChar(flags refa.Flags) refa.Char {
	if flags.IsUnicodeMode() {
		return refa.MaximumUnicode
	}
	return refa.MaximumUTF16
}

// CharsEmpty is `Chars.empty(flags)`.
func CharsEmpty(flags refa.Flags) *refa.CharSet { return refa.Empty(CharsMaxChar(flags)) }

// CharsAll is `Chars.all(flags)`.
func CharsAll(flags refa.Flags) *refa.CharSet { return refa.All(CharsMaxChar(flags)) }

// CharsLineTerminator is `Chars.lineTerminator(flags)`: the characters the JS RegExp `.` rejects.
func CharsLineTerminator(flags refa.Flags) *refa.CharSet {
	return refa.CreateCharSet([]refa.CharSetItem{refa.SetItem(refa.PredefinedCharacterSet{Kind: "any"})},
		refa.Flags{Unicode: flags.IsUnicodeMode()}).Negate()
}

// CharsWord is `Chars.word(flags)`: `\w` has three values (non-Unicode, Unicode,
// Unicode with ignoreCase).
func CharsWord(flags refa.Flags) *refa.CharSet {
	if flags.IsUnicodeMode() {
		return refa.CreateCharSet([]refa.CharSetItem{refa.SetItem(refa.PredefinedCharacterSet{Kind: "word"})},
			refa.Flags{Unicode: true, IgnoreCase: flags.IgnoreCase})
	}
	return refa.CreateCharSet([]refa.CharSetItem{refa.SetItem(refa.PredefinedCharacterSet{Kind: "word"})},
		refa.Flags{})
}

// CharsDigit is `Chars.digit(flags)`.
func CharsDigit(flags refa.Flags) *refa.CharSet {
	return refa.CreateCharSet([]refa.CharSetItem{refa.SetItem(refa.PredefinedCharacterSet{Kind: "digit"})},
		refa.Flags{Unicode: flags.IsUnicodeMode()})
}

// CharsSpace is `Chars.space(flags)`.
func CharsSpace(flags refa.Flags) *refa.CharSet {
	return refa.CreateCharSet([]refa.CharSetItem{refa.SetItem(refa.PredefinedCharacterSet{Kind: "space"})},
		refa.Flags{Unicode: flags.IsUnicodeMode()})
}

// ToUnicodeSet is `toUnicodeSet(element, flags)` for one element (the TS also accepts
// an array of elements, which scslre never passes).
func ToUnicodeSet(element regex.Node, flags refa.Flags) *refa.UnicodeSet {
	if !refa.IsFlags(flags) {
		refa.Throw("Invalid flags.")
	}
	return refa.ParseUnicodeSet(element, flags)
}
