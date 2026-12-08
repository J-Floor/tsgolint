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
// Go translation of SonarJS rules/S9153/cb.test.ts + cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The comment-based fixture is one invalid case holding the whole fixture, with
//     one error per `// Noncompliant` marker (Line, Column and EndColumn are the
//     method identifier). Its compliant lines are covered by the exact error
//     count. The `[[x!]]` mandatory quickfixes are the case Output: the whole file
//     after every autofix. The `edit@` markers replace only the `get` prefix with
//     `query`; the rule's fix replaces the whole method name, giving the same text.
//   - The expected messages are checked through the message ids.

package testing_library_prefer_query_by_disappearance

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestTestingLibraryPreferQueryByDisappearance(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &TestingLibraryPreferQueryByDisappearanceRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: `import {
  screen as tlScreen,
  waitForElementToBeRemoved as wait,
} from '@testing-library/react';
import * as vueTestingLibrary from '@testing-library/vue';
import {
  screen as pureScreen,
  waitForElementToBeRemoved as pureWait,
} from '@testing-library/react/pure';

await wait(() => tlScreen.getByRole('alert')); // Noncompliant [[get_by!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
//                        ^^^^^^^^^
// edit@get_by [[sc=26;ec=29]] {{query}}
await wait(() => {
  return tlScreen.getAllByRole('alert'); // Noncompliant [[get_all_by!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
});
// edit@get_all_by [[sc=18;ec=21]] {{query}}
await wait(function () {
  return tlScreen.getByText('alert'); // Noncompliant [[get_by_text!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
  // edit@get_by_text [[sc=18;ec=21]] {{query}}
});

await wait(tlScreen.findByRole('alert')); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await wait(tlScreen.findAllByRole('alert')); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await wait(() => tlScreen.findByText('alert')); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await wait(function () {
  return tlScreen.findAllByText('alert'); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
});
await wait(() => tlScreen.getByRole('alert')!); // Noncompliant [[get_by_non_null!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
// edit@get_by_non_null [[sc=26;ec=29]] {{query}}
await wait(tlScreen.findByRole('alert') as HTMLElement); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await vueTestingLibrary.waitForElementToBeRemoved(
  () => vueTestingLibrary.screen.findByRole('alert'), // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
);
await pureWait(() => pureScreen.getAllByRole('alert')); // Noncompliant [[pure_get_all_by!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
// edit@pure_get_all_by [[sc=32;ec=35]] {{query}}

await wait(() => tlScreen.queryByRole('alert'));
await wait(() => tlScreen.queryAllByRole('alert'));
await wait(tlScreen.getByRole('alert'));
await wait(tlScreen.getAllByRole('alert'));
await wait(await tlScreen.findByRole('alert'));
await wait(tlScreen.getByRole('alert'), tlScreen.findAllByRole('alert'));
await wait(() => tlScreen['getByRole']('alert'));
await wait(() => tlScreen?.getByRole('alert'));
await wait(async () => tlScreen.getByRole('alert'));
await wait(function* () {
  return tlScreen.getByRole('alert');
});
await wait(() => {
  const alert = tlScreen.getByRole('alert');
  return alert;
});
await wait(() => (ready ? tlScreen.getByRole('alert') : null));

import { screen as customScreen, waitForElementToBeRemoved as customWait } from './test-utils';
await customWait(() => customScreen.getByRole('alert'));

const localScreen = tlScreen;
const localWait = wait;
await localWait(() => localScreen.getByRole('alert'));

import defaultTestingLibrary from '@testing-library/react';
await defaultTestingLibrary.waitForElementToBeRemoved(
  () => defaultTestingLibrary.screen.getByRole('alert'),
);

const { screen: requiredScreen, waitForElementToBeRemoved: requiredWait } = require(
  '@testing-library/react',
);
await requiredWait(() => requiredScreen.getByRole('alert'));

const requiredNamespace = require('@testing-library/react');
await requiredNamespace.waitForElementToBeRemoved(
  () => requiredNamespace.screen.getByRole('alert'),
);

import { screen as preactScreen, waitForElementToBeRemoved as preactWait } from '@testing-library/preact';
await preactWait(() => preactScreen.getByRole('alert'));

import { screen as nativeScreen, waitForElementToBeRemoved as nativeWait } from '@testing-library/react-native';
await nativeWait(() => nativeScreen.getByRole('alert'));

{
  const wait = (): void => {};
  await wait(() => tlScreen.getByRole('alert'));
}
`,
			Output: []string{`import {
  screen as tlScreen,
  waitForElementToBeRemoved as wait,
} from '@testing-library/react';
import * as vueTestingLibrary from '@testing-library/vue';
import {
  screen as pureScreen,
  waitForElementToBeRemoved as pureWait,
} from '@testing-library/react/pure';

await wait(() => tlScreen.queryByRole('alert')); // Noncompliant [[get_by!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
//                        ^^^^^^^^^
// edit@get_by [[sc=26;ec=29]] {{query}}
await wait(() => {
  return tlScreen.queryAllByRole('alert'); // Noncompliant [[get_all_by!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
});
// edit@get_all_by [[sc=18;ec=21]] {{query}}
await wait(function () {
  return tlScreen.queryByText('alert'); // Noncompliant [[get_by_text!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
  // edit@get_by_text [[sc=18;ec=21]] {{query}}
});

await wait(tlScreen.findByRole('alert')); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await wait(tlScreen.findAllByRole('alert')); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await wait(() => tlScreen.findByText('alert')); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await wait(function () {
  return tlScreen.findAllByText('alert'); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
});
await wait(() => tlScreen.queryByRole('alert')!); // Noncompliant [[get_by_non_null!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
// edit@get_by_non_null [[sc=26;ec=29]] {{query}}
await wait(tlScreen.findByRole('alert') as HTMLElement); // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
await vueTestingLibrary.waitForElementToBeRemoved(
  () => vueTestingLibrary.screen.findByRole('alert'), // Noncompliant {{A findBy* query returns a promise, not the element required by this disappearance wait.}}
);
await pureWait(() => pureScreen.queryAllByRole('alert')); // Noncompliant [[pure_get_all_by!]] {{Use a queryBy* callback so waitForElementToBeRemoved can report a clear error when the element is already absent.}}
// edit@pure_get_all_by [[sc=32;ec=35]] {{query}}

await wait(() => tlScreen.queryByRole('alert'));
await wait(() => tlScreen.queryAllByRole('alert'));
await wait(tlScreen.getByRole('alert'));
await wait(tlScreen.getAllByRole('alert'));
await wait(await tlScreen.findByRole('alert'));
await wait(tlScreen.getByRole('alert'), tlScreen.findAllByRole('alert'));
await wait(() => tlScreen['getByRole']('alert'));
await wait(() => tlScreen?.getByRole('alert'));
await wait(async () => tlScreen.getByRole('alert'));
await wait(function* () {
  return tlScreen.getByRole('alert');
});
await wait(() => {
  const alert = tlScreen.getByRole('alert');
  return alert;
});
await wait(() => (ready ? tlScreen.getByRole('alert') : null));

import { screen as customScreen, waitForElementToBeRemoved as customWait } from './test-utils';
await customWait(() => customScreen.getByRole('alert'));

const localScreen = tlScreen;
const localWait = wait;
await localWait(() => localScreen.getByRole('alert'));

import defaultTestingLibrary from '@testing-library/react';
await defaultTestingLibrary.waitForElementToBeRemoved(
  () => defaultTestingLibrary.screen.getByRole('alert'),
);

const { screen: requiredScreen, waitForElementToBeRemoved: requiredWait } = require(
  '@testing-library/react',
);
await requiredWait(() => requiredScreen.getByRole('alert'));

const requiredNamespace = require('@testing-library/react');
await requiredNamespace.waitForElementToBeRemoved(
  () => requiredNamespace.screen.getByRole('alert'),
);

import { screen as preactScreen, waitForElementToBeRemoved as preactWait } from '@testing-library/preact';
await preactWait(() => preactScreen.getByRole('alert'));

import { screen as nativeScreen, waitForElementToBeRemoved as nativeWait } from '@testing-library/react-native';
await nativeWait(() => nativeScreen.getByRole('alert'));

{
  const wait = (): void => {};
  await wait(() => tlScreen.getByRole('alert'));
}
`},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "throwingQuery", Line: 11, EndLine: 11, Column: 27, EndColumn: 36},
				{MessageId: "throwingQuery", Line: 15, EndLine: 15, Column: 19, EndColumn: 31},
				{MessageId: "throwingQuery", Line: 19, EndLine: 19, Column: 19, EndColumn: 28},
				{MessageId: "asyncQuery", Line: 23, EndLine: 23, Column: 21, EndColumn: 31},
				{MessageId: "asyncQuery", Line: 24, EndLine: 24, Column: 21, EndColumn: 34},
				{MessageId: "asyncQuery", Line: 25, EndLine: 25, Column: 27, EndColumn: 37},
				{MessageId: "asyncQuery", Line: 27, EndLine: 27, Column: 19, EndColumn: 32},
				{MessageId: "throwingQuery", Line: 29, EndLine: 29, Column: 27, EndColumn: 36},
				{MessageId: "asyncQuery", Line: 31, EndLine: 31, Column: 21, EndColumn: 31},
				{MessageId: "asyncQuery", Line: 33, EndLine: 33, Column: 34, EndColumn: 44},
				{MessageId: "throwingQuery", Line: 35, EndLine: 35, Column: 33, EndColumn: 45},
			},
		},
	})
}
