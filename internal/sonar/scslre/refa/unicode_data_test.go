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
// Go-only tests for refa/unicode_tables.go: Go's `unicode` package must provide
// exactly the General_Category and Script sets of refa 0.12.1 (Unicode 15.0.0).
//
// Tests ported: none (refa has no test for its generated data; the checksums come
// from generate/gen_unicode.mjs).
//
// refa 0.12.1 is the work of Michael Schmidt (https://github.com/RunDevelopment/refa, tag v0.12.1,
// commit f5f918c1914e4a854ffcccd95f7b718e20de2124) and is distributed under the MIT License:
//
//	MIT License
//
//	Copyright (c) 2020 Michael Schmidt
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

package refa

import (
	"fmt"
	"hash/fnv"
	"testing"
	"unicode"
)

func checksum(ranges []CharRange) uint64 {
	h := fnv.New64a()
	for _, r := range ranges {
		fmt.Fprintf(h, "%d-%d;", r.Min, r.Max)
	}
	return h.Sum64()
}

func TestUnicodeVersion(t *testing.T) {
	if unicode.Version != "15.0.0" {
		t.Fatalf("refa 0.12.1 has Unicode 15.0.0 data, but Go's unicode package is %s", unicode.Version)
	}
}

func TestGeneralCategoryMatchesRefa(t *testing.T) {
	for name, want := range refaGeneralCategoryChecksum {
		got := checksum(generalCategorySets[name]())
		if got != want {
			t.Errorf("General_Category=%s differs from refa: got %x want %x", name, got, want)
		}
	}
}

func TestScriptMatchesRefa(t *testing.T) {
	for name, want := range refaScriptChecksum {
		if unicode.Scripts[name] == nil {
			t.Errorf("Script=%s is missing in Go's unicode.Scripts", name)
			continue
		}
		got := checksum(scriptSets[name]())
		if got != want {
			t.Errorf("Script=%s differs from refa: got %x want %x", name, got, want)
		}
	}
}
