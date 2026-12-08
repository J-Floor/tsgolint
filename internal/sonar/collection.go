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
// Go translation of SonarJS rules/helpers/collection.ts (master @ 7d097df4).
// Ported symbols: last, collectionConstructor, writingMethods.
// Not ported: `flatMap`, `sortLike`, `copyingSortLike` (not reached by the ported
// rules).
//
// DIVERGENCES:
//   - CollectionConstructor and WritingMethods are package-level slices holding the
//     TS arrays in the same order; they are read-only by convention (use
//     slices.Contains).
//   - `last([])` is `undefined` in TS (hidden by the `!`); Last returns the zero
//     value of T (nil for pointers).

package sonar

// Last returns the last element of arr, or the zero value when arr is empty.
func Last[T any](arr []T) T {
	var zero T
	if len(arr) == 0 {
		return zero
	}
	return arr[len(arr)-1]
}

// CollectionConstructor is the Go form of `collectionConstructor`. Do not modify.
var CollectionConstructor = []string{"Array", "Map", "Set", "WeakSet", "WeakMap"}

// WritingMethods is the Go form of `writingMethods`. Do not modify.
var WritingMethods = []string{
	// array methods
	"copyWithin",
	"fill",
	"pop",
	"push",
	"reverse",
	"set",
	"shift",
	"sort",
	"splice",
	"unshift",
	// map, set methods
	"add",
	"clear",
	"delete",
}
