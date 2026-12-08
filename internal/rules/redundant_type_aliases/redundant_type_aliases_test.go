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

// Go translation of SonarJS rules/S6564/cb.test.ts + cb.fixture.ts (master @ 7d097df4).
// There is no unit.test.ts for this rule.
//
// DIVERGENCES:
//   - The comment-based fixture is one invalid case holding the whole file, with one
//     error per `// Noncompliant` marker. The caret line of MyAny gives its columns;
//     the other markers give lines only. Messages are checked by the snapshot.
//   - Go-only cases (not in the TS tests): an exported alias (the report is on the
//     name, so its range is the same), a parenthesised annotation (ESTree drops
//     the parentheses), and valid cases for the non-keyword annotations.

package redundant_type_aliases

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestRedundantTypeAliases(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &RedundantTypeAliasesRule, []rule_tester.ValidTestCase{
		{Code: `type Pair = [string, number];`},
		{Code: `type Maybe = string | undefined;`},
		{Code: `type Callback = () => void;`},
		{Code: `type Unresolved = WhoKnows;`},
		{Code: `type Generic<T> = T;`},
		{Code: `type StringArray = Array<string>;`},
	}, []rule_tester.InvalidTestCase{
		// cb.fixture.ts
		{
			Code: `type Numbers        = number[];
type MaybeString    = string | undefined;
type pi             = 3.14;
type NoIdea         = WhoKnows;
type StringArray    = Array<string>;

type MyAny          = any;          // Noncompliant {{Remove this redundant type alias and replace its occurrences with "any".}}
//   ^^^^^
type MyBigInt       = bigint;       // Noncompliant {{Remove this redundant type alias and replace its occurrences with "bigint".}}
type MyBoolean      = boolean;      // Noncompliant {{Remove this redundant type alias and replace its occurrences with "boolean".}}
type MyNever        = never;        // Noncompliant {{Remove this redundant type alias and replace its occurrences with "never".}}
type MyNull         = null;         // Noncompliant {{Remove this redundant type alias and replace its occurrences with "null".}}
type MyNumber       = number;       // Noncompliant {{Remove this redundant type alias and replace its occurrences with "number".}}
type MyString       = string;       // Noncompliant {{Remove this redundant type alias and replace its occurrences with "string".}}
type MySymbol       = symbol;       // Noncompliant {{Remove this redundant type alias and replace its occurrences with "symbol".}}
type MyUndefined    = undefined;    // Noncompliant {{Remove this redundant type alias and replace its occurrences with "undefined".}}
type MyUnknown      = unknown;      // Noncompliant {{Remove this redundant type alias and replace its occurrences with "unknown".}}
type MyVoid         = void;         // Noncompliant {{Remove this redundant type alias and replace its occurrences with "void".}}
type MyPiAlias      = pi;           // Noncompliant {{Remove this redundant type alias and replace its occurrences with "pi".}}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "redundantTypeAlias", Line: 7, Column: 6, EndLine: 7, EndColumn: 11},
				{MessageId: "redundantTypeAlias", Line: 9},
				{MessageId: "redundantTypeAlias", Line: 10},
				{MessageId: "redundantTypeAlias", Line: 11},
				{MessageId: "redundantTypeAlias", Line: 12},
				{MessageId: "redundantTypeAlias", Line: 13},
				{MessageId: "redundantTypeAlias", Line: 14},
				{MessageId: "redundantTypeAlias", Line: 15},
				{MessageId: "redundantTypeAlias", Line: 16},
				{MessageId: "redundantTypeAlias", Line: 17},
				{MessageId: "redundantTypeAlias", Line: 18},
				{MessageId: "redundantTypeAlias", Line: 19},
			},
		},
		// Go-only
		{
			Code:   `export type MyString = string;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "redundantTypeAlias", Line: 1, Column: 13, EndLine: 1, EndColumn: 21}},
		},
		{
			Code:   `type Parens = (string);`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "redundantTypeAlias", Line: 1, Column: 6, EndLine: 1, EndColumn: 12}},
		},
		{
			Code:   `type Nothing = null; type Ref = Nothing;`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "redundantTypeAlias", Line: 1}, {MessageId: "redundantTypeAlias", Line: 1}},
		},
	})
}
