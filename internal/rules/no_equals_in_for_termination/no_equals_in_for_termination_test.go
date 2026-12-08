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
// Go translation of SonarJS rules/S888/cb.test.ts and cb.fixture.js (master @ 7d097df4).
//
// DIVERGENCES:
//   - SonarJS runs the comment-based fixture cb.fixture.js through the comment-based
//     checker. Go ports it as one invalid case holding the whole file, run as
//     repro.js with tsconfig.checkJs.json, with one error per `// Noncompliant`
//     marker. Where a `^^^` line gives a primary range, Column/EndColumn carry it
//     (1-based columns, end exclusive); the other markers give the line only.
//   - The expected messages ({{...}}) are kept in the fixture comments and recorded
//     in the snapshot; the rule tester checks message ids and positions only.

package no_equals_in_for_termination

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoEqualsInForTerminationRule(t *testing.T) {
	t.Parallel()
	valid := []rule_tester.ValidTestCase{}
	invalid := []rule_tester.InvalidTestCase{
		{
			Code: `function compliant() {

  for (var i=0; i>10; i+=1){ } // Compliant, not an equality in condition
  for (var i=0; i!=10; i*=1){ } // Compliant, not an inc/dec update

  for (var i=0; i!=10; i++){ } // Compliant, trivial update operation increasing from 0 to 10
  for (var i=10; i!=0; i--){ } // Compliant, trivial update operation decreasing from 10 to 0
  for (var i=0; i!=10; i+=1){ } // Compliant, trivial update operation
  for (var i=10; i!=0; i-=1){ } // Compliant, trivial update operation
  for (var i=10; i!==0; i-=1){ } // Compliant, trivial update operation

  var j = 20;
  for (j=0; j!=10; j++){ } // Compliant, trivial update operation

  //Compliant tests: non trivial condition exception
  for (i = 0; checkSet[i] != null; i++){ }
  for (i = 0, k = 0; j != null; i++, k--){ } // Non trivial, j is not updated
  for (; checkSet[i] != null; i++ ){ }
  for (i = 0; foo(i) == 42; i++){ }
  for ( cur = event.target; cur != this; cur = cur.parentNode || this ){ }

  for (var i=0;; i+=1){ } // Compliant, no condition
  for (var i=0; i!=10;){ } // Compliant, no update
  for (var i=0; i>=10;){ } // Compliant, no update

}

function non_compliant() {
  for (var i=0; i!=2; i+=2){ } // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
//              ^^^^
  for (i=0; i==2; i+=2){ }  // Noncompliant {{Replace '==' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
//          ^^^^
  for (i=10; i==0; i--){ } // Noncompliant  {{Replace '==' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
  for (var i=0; i===10; i++){ } // Noncompliant {{Replace '===' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
//              ^^^^^^

  for(i=from, j=0; i!=to; i+=dir, j++){} // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}

  //even if trivial update operation, we have equality in condition

  //not a trivial update
  for (var i=0; i!==2; i+=2){ } // Noncompliant {{Replace '!==' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
//              ^^^^^

  //trivial update, but init is higher than stop and update is increasing
  for (var i=10; i!=0; i++){ } // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}

  //trivial update, but init is lower than stop and update is decreasing
  for (var i=0; i!=10; i-=1){ } // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}

  //trivial update operation with wrong init
  for (var i="a"; i!=0; i-=1){ } // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}

  //trivial update, but init is lower than stop
  var j = 20;
  for (j=0; j!=10; j--){ } // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}

  //not a non-trivial condition exception, updated counter is not in the condition
  for (i = 0, k = 0; k != null; i++, k--){ } // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}

  for (var i=0; i!=10; i+=1){ // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
    i++ // changes to counter -> no exception
  }

  var iii = 0;
  for (var i=0; iii!=10; iii+=1){ // Noncompliant {{Replace '!=' operator with one of '<=', '>=', '<', or '>' comparison operators.}}
    iii++ // changes to counter -> no exception
  }
}
`,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "replaceOperator", Line: 29, Column: 17, EndLine: 29, EndColumn: 21},
				{MessageId: "replaceOperator", Line: 31, Column: 13, EndLine: 31, EndColumn: 17},
				{MessageId: "replaceOperator", Line: 33},
				{MessageId: "replaceOperator", Line: 34, Column: 17, EndLine: 34, EndColumn: 23},
				{MessageId: "replaceOperator", Line: 37},
				{MessageId: "replaceOperator", Line: 42, Column: 17, EndLine: 42, EndColumn: 22},
				{MessageId: "replaceOperator", Line: 46},
				{MessageId: "replaceOperator", Line: 49},
				{MessageId: "replaceOperator", Line: 52},
				{MessageId: "replaceOperator", Line: 56},
				{MessageId: "replaceOperator", Line: 59},
				{MessageId: "replaceOperator", Line: 61},
				{MessageId: "replaceOperator", Line: 66},
			},
		},
	}
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoEqualsInForTerminationRule, valid, invalid)
}
