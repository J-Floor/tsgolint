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
// Go translation of SonarJS rules/S101/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS test uses NoTypeCheckingRuleTester; the Go tester is the typed
//     RuleTester. The rule does not use types, so the cases run unchanged on the
//     default file.ts.
//   - The TS message text is not asserted per error here (the Go error struct has
//     only MessageId and locations); the message is checked through the snapshot.
//   - The TS `options: [{ format: X }]` form is ported as `Options: {"format": X}`.

package class_name

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

const testDefaultFormat = `^\$?[A-Z][a-zA-Z0-9]*$`
const customFormat = `^[_A-Z][a-zA-Z0-9]*$`

func TestClassName(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &ClassNameRule, []rule_tester.ValidTestCase{
		{
			Code: `
      class MyClass {}
      var x = class y {} // Compliant: expressions not checked
      interface MyInterface {}
      `,
			Options: map[string]any{"format": testDefaultFormat},
		},
		{
			Code: `
      class  MyClass {}
      class _MyClass {}
      interface _MyInterface {}
      `,
			Options: map[string]any{"format": customFormat},
		},
		{
			// Compliant: $ prefix allowed by default
			Code: `
      interface $ZodCheckDef {}
      interface $ZodCheckInternals<T> {}
      interface $ZodCheckLessThanDef extends $ZodCheckDef {}
      interface $ZodCheckLessThanInternals<T extends number> extends $ZodCheckInternals<T> {}
      `,
		},
		{
			// Compliant: $ prefix allowed by default
			Code: `
      class $LocationShimProvider {}
      class $ServiceProvider {}
      `,
		},
	}, []rule_tester.InvalidTestCase{
		{
			Code:    `class my_class {}`,
			Options: map[string]any{"format": testDefaultFormat},
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "renameClass", Line: 1, Column: 7, EndLine: 1, EndColumn: 15},
			},
		},
		{
			Code:    `interface my_interface {}`,
			Options: map[string]any{"format": testDefaultFormat},
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "renameClass"}},
		},
		{
			// $ before snake_case still flagged
			Code:   `interface $my_interface {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "renameClass"}},
		},
		{
			Code:    `class __MyClass {}`,
			Options: map[string]any{"format": customFormat},
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "renameClass"}},
		},
		{
			Code:    `interface __MyInterface {}`,
			Options: map[string]any{"format": customFormat},
			Errors:  []rule_tester.InvalidTestCaseError{{MessageId: "renameClass"}},
		},
	})
}
