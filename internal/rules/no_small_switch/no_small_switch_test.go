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
// Go translation of SonarJS rules/S1301/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - DefaultParserRuleTester and NoTypeCheckingRuleTester run without type
//     information in TS; tsgolint always has types. Those cases run unchanged on
//     file.ts (the first group is plain JavaScript statements that parse as
//     TypeScript) with the same expectations: none of them depends on a type.
//   - TS invalid cases with `errors: 1` are ported as one error with the message id;
//     the three with column/endColumn use Line 1, Column 1, EndLine 1, EndColumn 7.

package no_small_switch

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoSmallSwitch(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoSmallSwitchRule, []rule_tester.ValidTestCase{
		{Code: `switch (a) { case 1: case 2: break; default: doSomething(); break; }`},
		{Code: `switch (a) { case 1: break; default: doSomething(); break; case 2: }`},
		{Code: `switch (a) { case 1: break; case 2: }`},
		{Code: `
            type Direction = 'north';
            function describeDirection(direction: Direction): string {
              switch (direction) {
                case 'north':
                  return 'heading north';
                default:
                  const _exhaustiveCheck: never = direction;
                  return _exhaustiveCheck;
              }
            }
          `},
		{Code: `
            type Action = { type: 'load' };
            function reduce(action: Action, state: unknown): unknown {
              switch (action.type) {
                case 'load':
                  return state;
                default:
                  const _: never = action.type;
                  return _;
              }
            }
          `},
		{Code: `
            function assertNever(x: never): never {
              throw new Error('Unhandled discriminated union member: ' + x);
            }
            type Status = 'active';
            function handleStatus(status: Status): string {
              switch (status) {
                case 'active':
                  return 'processing active status';
                default:
                  assertNever(status);
              }
            }
          `},
		{Code: `
            function assertNever(x: never): never {
              throw new Error('Unhandled: ' + x);
            }
            type Status = 'active';
            function handleStatus(status: Status): never {
              switch (status) {
                case 'active':
                  throw new Error('active');
                default:
                  return assertNever(status);
              }
            }
          `},
		{Code: `
            function assertNever(x: never): never {
              throw new Error('Unhandled: ' + x);
            }
            type Status = 'active';
            function handleStatus(status: Status): void {
              switch (status) {
                case 'active':
                  console.log('active');
                  break;
                default:
                  throw assertNever(status);
              }
            }
          `},
		{Code: `
            function assertNever(x: never): never {
              throw new Error('Unhandled action: ' + x);
            }
            type Action = { type: 'load' };
            function reduce(action: Action, state: unknown): unknown {
              switch (action.type) {
                case 'load':
                  return state;
                default:
                  assertNever(action.type);
              }
            }
          `},
	}, []rule_tester.InvalidTestCase{
		{
			Code:   `switch (a) { case 1: doSomething(); break; default: doSomething(); }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch", Line: 1, Column: 1, EndLine: 1, EndColumn: 7}},
		},
		{
			Code:   `switch (a) { case 1: break; }`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch", Line: 1, Column: 1, EndLine: 1, EndColumn: 7}},
		},
		{
			Code:   `switch (a) {}`,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch", Line: 1, Column: 1, EndLine: 1, EndColumn: 7}},
		},
		{
			Code: `
            function handle(x: string): void {
              switch (x) {
                case 'a':
                  console.log('a');
                  break;
                default:
                  console.log('other');
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            type Status = 'active';
            function handleStatus(status: Status): string {
              switch (status) {
                case 'active':
                  return 'active';
                default:
                  throw new Error('unreachable');
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            function logValue(x: unknown): void { console.log(x); }
            type Status = 'active';
            function handleStatus(status: Status): void {
              switch (status) {
                case 'active':
                  console.log('active');
                  break;
                default:
                  logValue(status);
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            type Status = 'active';
            function handleStatus(status: Status): void {
              switch (status) {
                case 'active':
                  console.log('active');
                  break;
                default:
                  console.log(status);
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            function failWith(x: unknown): never { throw new Error(String(x)); }
            type Status = 'active';
            function handleStatus(status: Status): void {
              switch (status) {
                case 'active':
                  break;
                default:
                  failWith(status);
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            function handle(x: string): void {
              switch (x) {
                case 'a':
                  break;
                default:
                  const [a] = [x];
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            function fail(): never { throw new Error('boom'); }
            function handle(x: string): void {
              switch (x) {
                case 'a':
                  break;
                default:
                  const _exhaustiveCheck: never = fail();
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
		{
			Code: `
            function fail(): never { throw new Error('boom'); }
            function assertNever(x: never): never { throw new Error(String(x)); }
            function handle(x: string): void {
              switch (x) {
                case 'a':
                  break;
                default:
                  return assertNever(fail());
              }
            }
          `,
			Errors: []rule_tester.InvalidTestCaseError{{MessageId: "replaceSwitch"}},
		},
	})
}
