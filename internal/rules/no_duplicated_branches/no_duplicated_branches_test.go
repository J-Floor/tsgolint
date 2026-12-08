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
// Go translation of SonarJS rules/S1871/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS messageId "sonarRuntime" (cases with settings: { sonarRuntime: true }) is
//     "sameConditionalBlock" in Go; the secondary location is only checked through the
//     snapshot (TS: line 2 column 13 to line 5 column 7 "Original" for the if case; line 3
//     column 8 to line 6 column 16 for the switch case).
//   - The `data` of the TS errors (type, line) is not asserted by the Go rule tester; the
//     message text is checked through the snapshot.
//   - The two RuleTester runs (if, switch) are one Go test; the explanatory comments are
//     not carried over.

package no_duplicated_branches

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoDuplicatedBranchesRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoDuplicatedBranchesRule, []rule_tester.ValidTestCase{
		// no-duplicated-branches if
		{Code: `
      if (a) {
        first('const');
        first('foo');
      } else {
        first('var');
        first('foo');
      }`},
		{Code: `
      if (a) {
        first();
      } else {
        first();
      }`},
		{Code: `
      if (a) {
        first();
        first();
      } else {
        second();
        second();
      }`},
		{Code: `
      if (a) {
        first();
        second();
      } else {
        second();
        first();
      }`},
		{Code: `
      if (a) {
        first();
        second();
      } else {
        first();
        third();
      }`},
		{Code: `
      if (a) {
        first();
        second();
      } else {
        first();
      }`},
		{Code: `
      if(a == 1) {
        doSomething();  //no issue, usually this is done on purpose to increase the readability
      } else if (a == 2) {
        doSomethingElse();
      } else {
        doSomething();
      }`},
		// no-duplicated-branches switch
		{Code: `
      function foo() {
        switch (a) {
          case 1:
            return first();
          default:
            return first();
        }
      }`},
		{Code: `
      switch (a) {
        case 1: {
          // comment
          break;
        }
        case 2: {
          // comment
          break;
        }
      }`},
		{Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        default:
          second();
          first();
      }`},
		{Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 2:
          third();
      }`},
	}, []rule_tester.InvalidTestCase{
		// no-duplicated-branches if
		{
			Code: `
      if (a) {
        first();
        second();
      } else {
        first();
        second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 5, Column: 14, EndLine: 8, EndColumn: 8},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
      if (a) {
        first();
        second();
      } else if (b) {
        first();
        second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 5},
			},
		},
		{
			Code: `
      if (a) {
        first();
        second();
      } else if (b) {
        second();
        third();
      } else {
        first();
        second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 8},
			},
		},
		{
			Code: `
      if(a == 1) {
        doSomething();
      } else if (a == 2) {
        doSomething();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 4},
			},
		},
		{
			Code: `
      if(a == 1) {
        doSomething();
      } else if (a == 2) {
        doSomething();
      } else if (a == 3) {
        doSomething();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 4},
				{MessageId: "sameConditionalBlock", Line: 6},
			},
		},
		// no-duplicated-branches switch
		{
			Code: `
      switch(a) {
        case 2:
        case 1:
          first();
          second();
          break;
        case 3:
          first();
          second();
          break;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 8},
			},
		},
		{
			Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        default:
          first();
          second();
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 7, Column: 9, EndLine: 9, EndColumn: 20},
			},
		},
		// settings: {"sonarRuntime":true}
		{
			Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 2:
          first();
          second();
          break;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 7},
			},
		},
		{
			Code: `
      switch (a) {
        case 1:
          first();
          first();
          break;
        case 2:
          second();
          second();
          break;
        case 3:
          first();
          first();
          break;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 11},
			},
		},
		{
			Code: `
      switch (a) {
        case 1: {
          first();
          second();
          break;
        }
        default: {
          first();
          second();
        }
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 8},
			},
		},
		{
			Code: `
      switch (a) {
        case 1:
          first();
          second();
          break;
        case 2:
          first();
          second();
          break;
        case 3:
          first();
          second();
          break;
        case 4:
          first();
          second();
          break;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 7},
				{MessageId: "sameConditionalBlock", Line: 11},
				{MessageId: "sameConditionalBlock", Line: 15},
			},
		},
		{
			Code: `
      switch(a) {
        case 1:
          doSomething();
          break;
        case 2:
          doSomething();
          break;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 6},
			},
		},
		{
			Code: `
      switch(a) {
        case 0:
          foo();
          bar();
          break;
        case 2:
        case 1:
          first();
          second();
          break;
        case 3:
          first();
          second();
          break;
      }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "sameConditionalBlock", Line: 12},
			},
		},
	})
}
