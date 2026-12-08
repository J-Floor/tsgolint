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
// Go translation of SonarJS rules/helpers/entropy.ts (master @ 7d097df4).
//
// Ported symbols:
//   - shannonEntropy -> ShannonEntropy
//
// DIVERGENCES:
//   - The TS builds `Record<string, number>` and sums over `Object.values`, whose
//     order is: array-index keys ("0" to "9" here, since every key is one code
//     point) ascending, then the other keys in first-occurrence order. Floating
//     point addition is not associative, so the Go code sums in the same order
//     (a digit table, then an insertion-ordered slice), keeping the result bit-identical
//     for the `> threshold` comparisons the rules make.
//   - `len` is `str.length`, the UTF-16 length, so a supplementary-plane
//     character counts 2 in the divisor but 1 in the occurrence table, exactly as
//     in TS (the frequencies then sum to less than 1). `sonar.UTF16Length` gives it.
//   - `for (const ch of str)` yields lone surrogates as separate characters. A Go
//     string cannot hold a lone surrogate (it decodes to U+FFFD), so such input
//     is counted as U+FFFD.
//   - Every product is wrapped in `float64(...)` so that architectures with fused
//     multiply-add (arm64) cannot change the rounding of `acc + (-freq * log(freq))`.
//   - `Math.log` is V8's fdlibm port, not Go's `math.Log` (1 ulp apart for about 2%
//     of inputs): v8log.go ports V8's `ieee754::log`, and a differential test
//     against Node checks the result. The V8 `Math.log` is deterministic across
//     platforms, so the Go result matches TS bit for bit on the tested Node.

package secrets

import (
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// ShannonEntropy returns the Shannon entropy, in bits per character, of str.
// The empty string has entropy 0.
func ShannonEntropy(str string) float64 {
	if str == "" {
		return 0
	}
	length := float64(sonar.UTF16Length(str))
	// Insertion-ordered occurrence table; digits are summed first (array-index keys).
	var digits [10]int
	var order []rune
	index := map[rune]int{}
	var counts []int
	for _, ch := range str {
		if ch >= '0' && ch <= '9' {
			digits[ch-'0']++
			continue
		}
		i, ok := index[ch]
		if !ok {
			i = len(order)
			index[ch] = i
			order = append(order, ch)
			counts = append(counts, 0)
		}
		counts[i]++
	}
	acc := 0.0
	add := func(count int) {
		freq := float64(count) / length
		e := float64(-freq * v8Log(freq))
		acc = float64(acc + e)
	}
	for _, count := range digits {
		if count > 0 {
			add(count)
		}
	}
	for _, count := range counts {
		add(count)
	}
	return acc / v8Log(2)
}
