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
// Go translation of SonarJS rules/S1313/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - unit.test.ts uses DefaultParserRuleTester (no type information); the rule
//     does not use types, so the cases run unchanged under the typed tester.
//   - The cases with `errors: 1` become one {MessageId: "checkIP"} entry; the
//     message text and range of the first case are given as in the TS.

package no_hardcoded_ip

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoHardcodedIp(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoHardcodedIpRule, []rule_tester.ValidTestCase{
		{Code: `
      address = "127.0.0.0";
      address = "::ffff:0:127.0.0.0";
      address = "127.0.255.0";
      address = "255.255.255.255";
      address = "2.5.1.1";
      address = "0.0.0.0";
      address = "0.00.0.0";
      address = "0.0.0.0:8080";
      address = "1.2.03.4";
      address = "[1.1.1.1]";
      address = "0177.0000.0000.0001";
      address = "7f.00.00.01";
      address = "::1";
      address = "0:0:0:0:0:0:0:1";
      address = "::1/128";
      address = "::";
      address = "0:0:0:0:0:0:0:0";
      address = 42,
      address = "192.0.2.5",
      address = "198.51.100.5",
      address = "::ffff:0:198.51.100.5",
      address = "203.0.113.5",
      address = "2001:db8:acad:1::ff"`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `address = "192.168.12.42";`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "checkIP",
				Line:      1,
				Column:    11,
				EndLine:   1,
				EndColumn: 26,
			}},
		},
		{Code: `address = "2001:0db8:3c4d:0015:0000:0000:1a2f:1a2b";`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "checkIP"}}},
		{Code: `address = "0012.0012.0012.0001";`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "checkIP"}}},
		{Code: `address = "0xa.0xa.0xa.0x1";`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "checkIP"}}},
		{Code: `address = "10.10.10.1/32";`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "checkIP"}}},
		{Code: `address = "::ffff:0:10.10.10.1";`, Errors: []rule_tester.InvalidTestCaseError{{MessageId: "checkIP"}}},
	})
}
