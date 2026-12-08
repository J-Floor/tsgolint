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
// Go translation of SonarJS rules/S5257/cb.test.ts + cb.fixture.tsx (master @ 7d097df4).
//
// DIVERGENCES:
//   - The comment-based fixture is one invalid case holding the whole fixture, with
//     one error per `Noncompliant` marker (line only, the markers give no carets);
//     its compliant lines are covered by the exact error count. The expected message
//     is checked through the snapshot.
//   - The fixture is a .tsx file: Tsx: true.

package no_table_as_layout

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoTableAsLayout(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoTableAsLayoutRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Tsx: true,
			Code: `
function Foo() {
  return (
    <>
      <table> { /* Compliant */}
        <tr>
          <td></td>
        </tr>
      </table>

      <table role="">
        <tr>
          <td></td>
        </tr>
      </table>

      <table role="dummy">
        <tr>
          <td></td>
        </tr>
      </table>

      <table role="presentation"> { /* Noncompliant {{Replace this layout table with a CSS layout.}} */}
        <tr>
          <td></td>
        </tr>
      </table>

      <table role="none"> { /* Noncompliant {{Replace this layout table with a CSS layout.}} */}
        <tr>
          <td></td>
        </tr>
      </table>

      <table role="None"> { /* Noncompliant {{Replace this layout table with a CSS layout.}} */}
        <tr>
          <td></td>
        </tr>
      </table>

      <table custom:role="none">
        <tr>
          <td></td>
        </tr>
      </table>

    </>
  );
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "noLayoutTable", Line: 23},
				{MessageId: "noLayoutTable", Line: 29},
				{MessageId: "noLayoutTable", Line: 35},
			},
		},
	})
}
