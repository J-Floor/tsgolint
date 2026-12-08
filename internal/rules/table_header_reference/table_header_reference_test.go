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
// Go translation of SonarJS rules/S5260/cb.test.ts + cb.fixture.jsx (master @ 7d097df4).
//
// DIVERGENCES:
//   - cb.fixture.jsx is a .jsx file. Its content is also valid TSX, so it runs as a
//     TSX file (react.tsx, Tsx: true) instead of a JavaScript file.
//   - The comment-based fixture is one invalid case holding the whole fixture, with
//     one error per `Noncompliant` marker (line only, the markers give no carets);
//     compliant lines are covered by the exact error count. The expected messages
//     are checked through the snapshot.
//   - Message ids "referencesOtherHeader" and "noReference" stand for the two inline
//     messages of the TS rule.

package table_header_reference

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestTableHeaderReference(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &TableHeaderReferenceRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Tsx: true,
			Code: `<>

<table>

</table>

<table>
  <tr></tr>
</table>

<table>
  <tr>
    <td></td>
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
  </tr>
  <tr>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" does not reference any <th> header.}} */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
    <th id="foo"></th>
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" does not reference any <th> header.}} */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <th id="bar"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
    <td headers="bar"></td>
  </tr>
</table>


<table>
  <tr>
    <th id="foo"></th>
    <th id="bar"></th>
  </tr>
  <tr>
    <td headers="oof"></td> {/* Noncompliant {{id "oof" in "headers" does not reference any <th> header.}} */}
    <td headers="bar"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <th id="bar"></th>
  </tr>
  <tr>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" references the header of another column/row.}} */}
    <td headers="foo"></td> {/* Noncompliant {{id "foo" in "headers" references the header of another column/row.}} */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
  <tr>
    <th id="bar"></th>
    <td headers="bar"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <td headers="oof"></td> {/* Noncompliant {{id "oof" in "headers" does not reference any <th> header.}} */}
  </tr>
  <tr>
    <th id="bar"></th>
    <td headers="bar"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" references the header of another column/row.}} */}
  </tr>
  <tr>
    <th id="bar"></th>
    <td headers="foo"></td> {/* Noncompliant {{id "foo" in "headers" references the header of another column/row.}} */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
    <td></td>
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" id="foo"></th>
  </tr>
  <tr>
    <td></td>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" does not reference any <th> header.}} */}
    <td></td>
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="foo" colspan="2"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th rowspan="2" id="foo"></th>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
    <th rowspan="2" id="foo"></th>
  </tr>
</table>

<table>
  <tr>
    <th rowspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <td></td>
    <th rowspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" rowspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" rowspan="2" id="foo"></th>
    <td headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" rowspan="2" id="foo"></th>
  </tr>
  <tr>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" does not reference any <th> header.}} */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" rowspan="2" id="foo"></th>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" does not reference any <th> header.}} */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" id="foo"></th>
    <th rowspan="2" id="bar"></th>
  </tr>
  <tr>
    <td colspan="2" headers="foo"></td> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <td></td>
    <th rowspan="2" headers="bar" id="foo"></th> {/* Compliant */}
  </tr>
  <tr>
    <th rowspan="2" headers="foo" id="bar"></th> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <th colspan="2" headers="bar" id="foo"></th> {/* Compliant */}
    <td></td>
  </tr>
  <tr>
    <td></td>
    <th colspan="2" headers="foo" id="bar"></th> {/* Compliant */}
  </tr>
</table>

<table>
  <tr>
    <td></td>
    <th colspan="2" rowspan="2" headers="bar" id="foo"></th> {/* Compliant */}
  </tr>
  <tr>
    <th colspan="2" rowspan="2" headers="foo" id="bar"></th> {/* Compliant */}
    <td></td>
  </tr>
</table>

<table>
  <tr>
    <td rowspan="4" headers="foo"></td> {/* Noncompliant {{id "foo" in "headers" does not reference any <th> header.}} */}
  </tr>
</table>

<table>
  <tr>
    <td colspan="4" headers="foo"></td> {/* Noncompliant {{id "foo" in "headers" does not reference any <th> header.}} */}
  </tr>
</table>

<table>
  <tr>
    <td colspan="foo"></td>
  </tr>
</table>

<table>
  <tr>
    <td rowspan="foo"></td>
  </tr>
</table>

<table>
  <tr>
    <th id="foo" colspan="0"></th>
    <td headers="foo"></td> {/* Compliant - colspan="0" is treated as 1 */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo" colspan="-1"></th>
    <td headers="foo"></td> {/* Compliant - negative colspan is treated as 1 */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo" colspan="10000"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant - colspan is clamped to 1000 */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo" rowspan="-1"></th>
    <td headers="bar"></td> {/* Noncompliant {{id "bar" in "headers" does not reference any <th> header.}} */}
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant - negative rowspan is treated as 1 */}
  </tr>
</table>

<table>
  <tr>
    <th id="foo" rowspan="100000"></th>
  </tr>
  <tr>
    <td headers="foo"></td> {/* Compliant - rowspan is clamped to 65534 */}
  </tr>
</table>

<table>
  <td></td>
</table>

<table>
  <th></th>
</table>

<table>
  <tr>
    <th id=" "></th>
  </tr>
</table>

<table>
  <tr>
    <td headers="   "></td>
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
  </tr>
  <tr>
    <td headers="{foo()}"></td> {/* Noncompliant {{id "{foo()}" in "headers" does not reference any <th> header.}}*/}
  </tr>
</table>

<table>
  <tr>
    <th id="foo"></th>
  </tr>
  <tr>
    <td headers={foo}></td>
  </tr>
</table>

<table>
  <>
    <tr>
      <th id="bar"></th>
    </tr>
    <tr>
      <td headers="foo"></td> {/* Noncompliant {{id "foo" in "headers" does not reference any <th> header.}} */}
    </tr>
  </>
</table>

<table>
  <>
    <tr>
      <th id="bar" colspan={colspanVariable}></th>
    </tr>
    <tr>
      <td headers="foo"></td> {}
      <td headers="bar"></td> {/*Compliant, as we don't know the dynamic value, so we skip the check*/}
    </tr>
  </>
</table>

<tr></tr>

<td></td>

<th></th>

<table>
  <tr>
    <td colspan="2" headers="foo bar"></td>
  </tr>
  <tr>
    {is_true ? <>
      <th id="foo"></th>
      <th id="bar"></th>
    </> : <>
      <th id="bar"></th>
      <th id="foo"></th>
    </>}
  </tr>
</table>

</>
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "noReference", Line: 37},
				{MessageId: "noReference", Line: 58},
				{MessageId: "noReference", Line: 80},
				{MessageId: "referencesOtherHeader", Line: 91},
				{MessageId: "referencesOtherHeader", Line: 92},
				{MessageId: "noReference", Line: 110},
				{MessageId: "referencesOtherHeader", Line: 121},
				{MessageId: "referencesOtherHeader", Line: 125},
				{MessageId: "noReference", Line: 154},
				{MessageId: "noReference", Line: 222},
				{MessageId: "noReference", Line: 229},
				{MessageId: "noReference", Line: 277},
				{MessageId: "noReference", Line: 283},
				{MessageId: "noReference", Line: 325},
				{MessageId: "noReference", Line: 366},
				{MessageId: "noReference", Line: 385},
			},
		},
	})
}
