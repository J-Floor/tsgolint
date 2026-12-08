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
// Go translation of SonarJS rules/S5148/cb.test.ts and rules/S5148/cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The comment-based fixture is ported as one invalid case holding the whole
//     file verbatim, so every `// Noncompliant` line and every valid line is
//     checked together. The comments stay in the code.
//   - `// Noncompliant {{...}}` lines become one InvalidTestCaseError each, with
//     MessageId "missingNoopener" (the message is the one in the rule).
//   - Only the first issue has a caret line (`// ^^^^`), so only it gives
//     Column/EndColumn. The other issues only give their Line.
//   - tsgolint always provides type information. The fixture has no
//     "without types" variant.

package link_with_target_blank

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestLinkWithTargetBlankRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &LinkWithTargetBlankRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: `window.open('https://example.com/dangerous1'); // Noncompliant {{Make sure not using "noopener" is safe here.}}
    // ^^^^
window.open('http://example.com/dangerous2'); // Noncompliant {{Make sure not using "noopener" is safe here.}}

window.open('https://example.com/dangerous3', 'windowname', 'resizable'); // Noncompliant {{Make sure not using "noopener" is safe here.}}

window.open('https://example.com/dangerous4', 'windowname', 123); // Noncompliant {{Make sure not using "noopener" is safe here.}}

window.open('test.html');

window.open(123);

window.open('https://example.com/dangerous5', 'windowname', 'noopener');

window.open('https://example.com/dangerous6', 'windowname', 'resizable,scrollbars,status,noopener');

window.open('http-protocol-explained.pdf');

function open() {
  console.log('hello');
}
open('https://example.com/dangerous7', 'windowname', 'resizable');

window.notOpen('https://example.com/dangerous8', 'windowname', 'resizable');

const httpUrl = 'https://example.com/dangerous9';
const otherUrl = 'file://whatever';
const requiredOption = 'noopener';
const missingRequiredOption = 'resizable';
const nullVar = null;

window.open(httpUrl, 'windowname', missingRequiredOption); // Noncompliant {{Make sure not using "noopener" is safe here.}}

window.open(otherUrl, 'windowname', missingRequiredOption);

window.open(httpUrl, 'windowname', requiredOption);

window.open(nullVar, 'windowname', nullVar);

this.window.open('https://example.com/dangerous10', 'windowname', 'resizable'); // Noncompliant {{Make sure not using "noopener" is safe here.}}

window.open();
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "missingNoopener", Line: 1, Column: 8, EndLine: 1, EndColumn: 12},
				{MessageId: "missingNoopener", Line: 3},
				{MessageId: "missingNoopener", Line: 5},
				{MessageId: "missingNoopener", Line: 7},
				{MessageId: "missingNoopener", Line: 32},
				{MessageId: "missingNoopener", Line: 40},
			},
		},
	})
}
