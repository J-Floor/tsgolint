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
// Go translation of SonarJS rules/S9027/cb.test.ts + cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The comment-based fixture is one invalid case holding the whole fixture (the
//     license header comment is dropped), with one error per `Noncompliant` marker
//     (line and message id). Every issue has a mandatory fix (`[[name!]]`), so the
//     `edit@` expectations together form the case Output (one pass of fixes).
//   - The fixture has no caret lines, so no columns are given; the report range
//     (the query method identifier) is checked in the snapshot.
//   - The fixture has no valid-only case in TS (its compliant lines are part of the
//     same file); they stay inside the invalid case.

package testing_library_query_assertion

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestTestingLibraryQueryAssertion(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &TestingLibraryQueryAssertionRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: `import { screen, waitFor } from '@testing-library/react';

expect(screen.queryByRole('dialog')).toBeInTheDocument(); // Noncompliant [[presence!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@presence [[sc=14;ec=19]] {{get}}

expect(screen.getByRole('dialog')).not.toBeInTheDocument(); // Noncompliant [[absence!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@absence [[sc=14;ec=17]] {{query}}

expect(screen.getAllByText('item')[0]).not.toBeDefined(); // Noncompliant [[all!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@all [[sc=14;ec=17]] {{query}}

const itemIndex = 0;
expect(screen.getAllByText('item')[itemIndex]).not.toBeDefined(); // Noncompliant [[variable_index!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@variable_index [[sc=14;ec=17]] {{query}}

expect(screen.queryByRole('dialog')!).toBeInTheDocument(); // Noncompliant [[non_null!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@non_null [[sc=14;ec=19]] {{get}}

expect(screen.queryByRole('dialog') as HTMLElement).toBeInTheDocument(); // Noncompliant [[as_assertion!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@as_assertion [[sc=14;ec=19]] {{get}}

expect(screen.queryByRole('dialog') satisfies HTMLElement).toBeInTheDocument(); // Noncompliant [[satisfies!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@satisfies [[sc=14;ec=19]] {{get}}

expect(screen.queryAllByRole('dialog').length).toBeTruthy(); // Noncompliant [[length!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@length [[sc=14;ec=19]] {{get}}

expect(screen.queryByRole('dialog')).toBeDefined(); // Noncompliant [[defined!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@defined [[sc=14;ec=19]] {{get}}

expect(screen.queryByRole('dialog')).not.toBeNull(); // Noncompliant [[null!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@null [[sc=14;ec=19]] {{get}}

expect(screen.getByRole('dialog')).toBeFalsy(); // Noncompliant [[falsy!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@falsy [[sc=14;ec=17]] {{query}}

expect(screen.getByRole('dialog')).toBeInTheDocument();
expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
await waitFor(() => expect(screen.queryByRole('dialog')).toBeInTheDocument());
expect(screen.getByRole('checkbox').checked).toBeFalsy();

import { screen as tlScreen } from '@testing-library/vue';
expect(tlScreen.queryByText('ready')).toBeTruthy(); // Noncompliant [[alias!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@alias [[sc=16;ec=21]] {{get}}

import * as testingLibrary from '@testing-library/react';
expect(testingLibrary.screen.queryByText('ready')).toBeInTheDocument();

const localScreen = screen;
expect(localScreen.queryByText('ready')).toBeInTheDocument();

function render(screen: { queryByText(text: string): Element | null }) {
  expect(screen.queryByText('ready')).toBeInTheDocument();
}

import { screen as userEventScreen } from '@testing-library/user-event';
expect(userEventScreen.queryByText('ready')).toBeInTheDocument();
`,
			Output: []string{`import { screen, waitFor } from '@testing-library/react';

expect(screen.getByRole('dialog')).toBeInTheDocument(); // Noncompliant [[presence!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@presence [[sc=14;ec=19]] {{get}}

expect(screen.queryByRole('dialog')).not.toBeInTheDocument(); // Noncompliant [[absence!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@absence [[sc=14;ec=17]] {{query}}

expect(screen.queryAllByText('item')[0]).not.toBeDefined(); // Noncompliant [[all!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@all [[sc=14;ec=17]] {{query}}

const itemIndex = 0;
expect(screen.queryAllByText('item')[itemIndex]).not.toBeDefined(); // Noncompliant [[variable_index!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@variable_index [[sc=14;ec=17]] {{query}}

expect(screen.getByRole('dialog')!).toBeInTheDocument(); // Noncompliant [[non_null!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@non_null [[sc=14;ec=19]] {{get}}

expect(screen.getByRole('dialog') as HTMLElement).toBeInTheDocument(); // Noncompliant [[as_assertion!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@as_assertion [[sc=14;ec=19]] {{get}}

expect(screen.getByRole('dialog') satisfies HTMLElement).toBeInTheDocument(); // Noncompliant [[satisfies!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@satisfies [[sc=14;ec=19]] {{get}}

expect(screen.getAllByRole('dialog').length).toBeTruthy(); // Noncompliant [[length!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@length [[sc=14;ec=19]] {{get}}

expect(screen.getByRole('dialog')).toBeDefined(); // Noncompliant [[defined!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@defined [[sc=14;ec=19]] {{get}}

expect(screen.getByRole('dialog')).not.toBeNull(); // Noncompliant [[null!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@null [[sc=14;ec=19]] {{get}}

expect(screen.queryByRole('dialog')).toBeFalsy(); // Noncompliant [[falsy!]] {{An absence assertion should use a ` + "`" + `queryBy*` + "`" + ` so it can observe a missing element.}}
// edit@falsy [[sc=14;ec=17]] {{query}}

expect(screen.getByRole('dialog')).toBeInTheDocument();
expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
await waitFor(() => expect(screen.queryByRole('dialog')).toBeInTheDocument());
expect(screen.getByRole('checkbox').checked).toBeFalsy();

import { screen as tlScreen } from '@testing-library/vue';
expect(tlScreen.getByText('ready')).toBeTruthy(); // Noncompliant [[alias!]] {{A presence assertion should use a ` + "`" + `getBy*` + "`" + ` query so a missing element produces Testing Library diagnostics.}}
// edit@alias [[sc=16;ec=21]] {{get}}

import * as testingLibrary from '@testing-library/react';
expect(testingLibrary.screen.queryByText('ready')).toBeInTheDocument();

const localScreen = screen;
expect(localScreen.queryByText('ready')).toBeInTheDocument();

function render(screen: { queryByText(text: string): Element | null }) {
  expect(screen.queryByText('ready')).toBeInTheDocument();
}

import { screen as userEventScreen } from '@testing-library/user-event';
expect(userEventScreen.queryByText('ready')).toBeInTheDocument();
`},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "presence", Line: 3},
				{MessageId: "absence", Line: 6},
				{MessageId: "absence", Line: 9},
				{MessageId: "absence", Line: 13},
				{MessageId: "presence", Line: 16},
				{MessageId: "presence", Line: 19},
				{MessageId: "presence", Line: 22},
				{MessageId: "presence", Line: 25},
				{MessageId: "presence", Line: 28},
				{MessageId: "presence", Line: 31},
				{MessageId: "absence", Line: 34},
				{MessageId: "presence", Line: 43},
			},
		},
	},
	)
}
