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
// Go translation of SonarJS rules/S3981/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The first TS block uses DefaultParserRuleTester (no type information), where
//     the rule reports every `length` / `size` member compared with 0. tsgolint
//     always has types, and the identifiers in those cases are undeclared (no type
//     symbol), so the typed rule reports nothing: the three invalid cases of that
//     block are valid cases here. Go-only invalid cases with the same code and a
//     declared collection (one line added before, so lines are shifted by one) keep
//     the expectations (message, range, suggestion) of the TS cases.
//   - The TS suggestions give either data or `desc`; the Go tester checks the message
//     id and the output.
//   - Go-only cases: parentheses, optional chain, hexadecimal zero, non-collection
//     type with a `size` property.

package no_collection_size_mischeck

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoCollectionSizeMischeck(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoCollectionSizeMischeckRule, []rule_tester.ValidTestCase{
		// DefaultParserRuleTester block
		{Code: `
      if (collections.length < 1)    {}
      if (collections.length > 0)    {}
      if (collections.length <= 1)   {}
      if (collections.length >= 1)   {}
      if (collections.length < 50)   {}
      if (collections.length < 5 + 0){}
      if (collections.size() >= 0)   {}
      `},
		// DefaultParserRuleTester invalid cases, valid here (no type symbol, see DIVERGENCES)
		{Code: `if (collection.size < 0) {}`},
		{Code: `if (collection.length < 0) {}`},
		{Code: `if (collection.length >= 0) {}`},
		// RuleTester (typed) block
		{Code: `
      const arr = [];
      if (arr.length < 1)  {}
      if (arr.length > 0)  {}
      if (arr.length <= 1) {}
      if (arr.length >= 1) {}
      if (arr.length < 50) {}
      if (arr.length < 5 + 0) {}
      `},
		{Code: `
      const obj = {length: -4, size: -5, foobar: 42};
      if (obj.foobar >= 0) {}
      if (obj.size >= 0)   {}
      if (obj.length >= 0) {}
      if (obj.length < 0)  {}
      if (obj.length < 53) {}
      if (obj.length > 0)  {}
      `},
		// Go-only: an optional chain is an ESTree ChainExpression, and a 0n BigInt is not 0.
		{Code: `declare const xs: string[] | undefined; if (xs?.length < 0) {}`},
		{Code: `declare const xs: string[]; if (xs.length < 0n) {}`},
	}, []rule_tester.InvalidTestCase{
		// Go-only counterparts of the DefaultParserRuleTester invalid cases (declared collection).
		{
			Code: "declare const collection: Map<string, string>;\nif (collection.size < 0) {}",
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 2, EndLine: 2, Column: 5, EndColumn: 24,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck",
					Output: "declare const collection: Map<string, string>;\nif (collection.size == 0) {}"}},
			}},
		},
		{
			Code: "declare const collection: string[];\nif (collection.length < 0) {}",
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 2, EndLine: 2, Column: 5, EndColumn: 26,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck",
					Output: "declare const collection: string[];\nif (collection.length == 0) {}"}},
			}},
		},
		{
			Code: "declare const collection: string[];\nif (collection.length >= 0) {}",
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 2, EndLine: 2, Column: 5, EndColumn: 27,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck",
					Output: "declare const collection: string[];\nif (collection.length > 0) {}"}},
			}},
		},
		// RuleTester (typed) block
		{
			Code: `
      const arr = [];
      if (arr.length < 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 25,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const arr = [];
      if (arr.length == 0) {}
      `}},
			}},
		},
		{
			Code: `
      const arr = [];
      if (arr.length >= 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 26,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const arr = [];
      if (arr.length > 0) {}
      `}},
			}},
		},
		{
			Code: `
      const arr = new Array();
      if (arr.length >= 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 26,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const arr = new Array();
      if (arr.length > 0) {}
      `}},
			}},
		},
		{
			Code: `
      const set = new Set();
      if (set.length < 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 25,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const set = new Set();
      if (set.length == 0) {}
      `}},
			}},
		},
		{
			Code: `
      const map = new Map();
      if (map.length < 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 25,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const map = new Map();
      if (map.length == 0) {}
      `}},
			}},
		},
		{
			Code: `
      const set = new WeakSet();
      if (set.length < 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 25,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const set = new WeakSet();
      if (set.length == 0) {}
      `}},
			}},
		},
		{
			Code: `
      const map = new WeakMap();
      if (map.length < 0) {}
      `,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 3, EndLine: 3, Column: 11, EndColumn: 25,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck", Output: `
      const map = new WeakMap();
      if (map.length == 0) {}
      `}},
			}},
		},
		// Go-only: parentheses and a hexadecimal zero.
		{
			Code: "declare const xs: string[];\nif ((xs).length < (0x0)) {}",
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "fixCollectionSizeCheck", Line: 2, EndLine: 2, Column: 5, EndColumn: 24,
				Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestFixedSizeCheck",
					Output: "declare const xs: string[];\nif ((xs).length == (0x0)) {}"}},
			}},
		},
	})
}
