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
// Go translation of SonarJS rules/S5860/unit.test.ts (master @ 7d097df4).
// The TS cases are JS template literals, so their code is the cooked value
// (`\\w` there is `\w` here). Where the TS case only gives an error count, the
// expected MessageIds follow the Go emission order: reports made while the tree
// is traversed come first, the 'Program:exit' reports (unused named groups, then
// indexed backreferences) come last.
//
// DIVERGENCES:
//   - The second TS block ("reports nothing without types", DefaultParserRuleTester
//     without type information) is not ported: tsgolint always has type
//     information, so `isRequiredParserServices` is always true.
//   - Message texts and secondary locations (the TS `sonarRuntime` cases) are
//     checked by the rule tester's snapshots, not by the assertions; they are
//     recorded in comments next to each expected error.

package unused_named_groups

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestUnusedNamedGroups(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &UnusedNamedGroupsRule, []rule_tester.ValidTestCase{
		{Code: `
        const pattern = /(?<foo>\w)/;
        const matched = 'str'.matchAll(pattern);
        if (matched) {
          matched.groups.foo;
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/;
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groups.foo;
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)(?<baz>\w)/;
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groups.foo;
          matched.groups.bar;
          matched.groups.baz;
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/;
        const matched = pattern.exec('str');
        if (matched) {
          matched.indices.groups.foo;
        }
      `},
		{Code: `
        const pattern = 12345;
        const matched = 'str'.matchAll(pattern);
        if (matched) {
          matched.groups.foo;
        }
      `},
		{Code: `
        const matched = 'str'.matchAll(unknownPattern);
        if (matched) {
          matched.groups.foo;
        }
      `},
		{Code: `
        const matched = 'str'.matchAll(/(?<foo>\w)/);
        if (matched) {
          matched.groups!.foo;
        }
      `},
		{Code: `
        function foo(unknownPattern) {
          const matched = 'str'.matchAll(unknownPattern);
          if (matched) {
            matched.groups.foo;
          }
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/;
        const result = 'str'.replace(pattern, '$<foo>');
      `},
		{Code: `
        const result = 'str'.replace(unknownPattern, '$<foo>');
      `},
		{Code: `/(?<foo>\w)/ // unused 'foo': ignored because pattern never matched`},
		{Code: `RegExp('(?<foo>\w)') // unused 'foo': ignored because pattern never matched`},
		{Code: `new RegExp('(?<foo>\w)') // unused 'foo': ignored because pattern never matched`},
		{Code: `
        const pattern = /(?<foo>\w)/; // unused 'foo': ignored because pattern never matched
        const matched = 'str'.matchAll(/* missing pattern */);
        if (matched) {
          matched.groups.foo;
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/; // unused 'foo': ignored because pattern never
        const matched = match(pattern); // not 'String.prototype.match' method call
        if (matched) {
          matched.groups.foo;
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/; // unused 'foo': ignored because pattern never matched
        const found = pattern.test('str'); // using 'RegExp.prototype.test'
        if (found) {
          /* ... */
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/; // unused 'foo': ignored because pattern never matched
        const result = 'str'.replace(pattern, '$<bar> $<baz>');
      `},
		{Code: `
        const pattern = /(?<foo>\w)/; // unused 'foo': ignored because undeclared pattern
        undeclaredMatch = 'str'.match(pattern);
        if (matched) {
          undeclaredMatch[1];
          undeclaredMatch.groups.foo;
        }
      `},
		{Code: `
        let pattern;
        pattern = pattern;
        const matched = 'str'.matchAll(pattern);
      `},
		{Code: `
        let pattern1, pattern2, pattern3;
        pattern1 = pattern3;
        pattern2 = pattern1;
        pattern3 = pattern2;
        const matched = 'str'.matchAll(pattern3);
      `},
		{Code: `
      const pattern = /(?<foo>\w)(?<bar>\w)/;
      const matched = 'str'.match(pattern);
      if (matched) {
        const { foo, bar: b } = matched.groups;
      }
      `},
		{Code: `
      const pattern = /(?<foo>\w)(?<bar>\w)/;
      const matched = 'str'.match(pattern);
      if (matched) {
        ({ foo, bar } = matched.groups);
      }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/;
        const matched = 'str'.matchAll(pattern);
        if (matched) {
          matched.groups['foo'];
        }
      `},
		{Code: `
        const pattern = /(?<foo>\w)/;
        const matched = pattern.exec('str');
        if (matched) {
          matched.indices.groups['foo'];
        }
      `},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        const pattern = /(?<foo>\w)/;
        const matched = 'str'.matchAll(pattern);
        if (matched) {
          matched[1]; // Noncompliant: 'foo' referenced by index
          matched[2]; // ignored as it doesn't exist
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/;
                      // ^^^^^^^^^^^
        const matched = 'str'.match(pattern);
        if (matched) {
          matched[1]; // Noncompliant: 'foo' referenced by index
               // ^
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName", Line: 6, Column: 19, EndLine: 6, EndColumn: 20}, /* secondary: [{"message":"Group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* Directly use 'foo' instead of its group number. */
			},
		},
		{
			Code: `
        const FOO_IDX = 1;
        const pattern = /(?<foo>\w)/;
        const matched = 'str'.match(pattern);
        if (matched) {
          matched[FOO_IDX]; // Noncompliant: 'foo' referenced by index
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
			},
		},
		{
			Code: `
        const pattern = /(abc)(?<foo>\w)/;
        const matched = 'str'.match(pattern);
        if (matched) {
          matched[1]; // unnamed capturing group
          matched[2]; // Noncompliant: 'foo' referenced by index
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/; // Noncompliant: unused 'foo'
                      // ^^^^^^^^^^^
                     // ^^^^^^^^^^^^^^^^^^^^^^^^
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groups.bar;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups", Line: 2, Column: 25, EndLine: 2, EndColumn: 47}, /* secondary: [{"message":"Named group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* Use the named groups of this regex or remove the names. */
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/; // Noncompliant: unused 'foo'
        const matched = 'str'.match(pattern);
        if (matched) {
          matched[UNKNOWN_IDX];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/; // Noncompliant: unused 'foo'
        const matched = 'str'.match(pattern);
        if (matched) {
          matched['non-number index'];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/;
                      // ^^^^^^^^^^^
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groups.foo;
          matched.groups.bar; // Noncompliant: 'bar' doesn't exist
                      // ^^^
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonExistingGroup", Line: 7, Column: 26, EndLine: 7, EndColumn: 29}, /* secondary: [{"message":"Named group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* There is no group named 'bar' in the regular expression. */
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)(?<baz>\w)/; // Noncompliant: unused 'foo', 'baz'
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groups.bar;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/; // Noncompliant: unused 'foo'
        const matched = pattern.exec('str');
        if (matched) {
          matched[groups].foo;
          matched.groups[foo];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/; // Noncompliant: unused 'foo'
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groupz.foo; // Intentional typo 'groupz'
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/; // Noncompliant: unused 'foo'
        const matched = pattern.exec('str');
        if (matched) {
          matched.indices.groupz.foo; // Intentional typo 'groupz'
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/;
        const matched = pattern.exec('str');
        if (matched) {
          matched[1]; // Noncompliant: 'foo' referenced by index
          matched[2];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/;
                      // ^^^^^^^^^^^
        const matched = pattern.exec('str');
        if (matched) {
          matched.indices.groups.foo;
          matched.indices.groups.bar; // Noncompliant: 'bar' doesn't exist
                              // ^^^
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonExistingGroup", Line: 7, Column: 34, EndLine: 7, EndColumn: 37}, /* secondary: [{"message":"Named group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* There is no group named 'bar' in the regular expression. */
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/; // Noncompliant: unused 'foo'
        const matched = pattern.exec('str');
        if (matched) {
          matched[indices].groups.foo;
          matched.indices[groups].foo;
          matched.indices.groups[foo];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/;
        const result = 'str'.replace(pattern, '$2 $3'); // Noncompliant: 'foo' referenced by index
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupNames"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/;
                      // ^^^^^^^^^^
        const result = 'str'.replace(pattern, '$1'); // Noncompliant: 'foo' referenced by index
                                           // ^^^^
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupNames", Line: 4, Column: 47, EndLine: 4, EndColumn: 51}, /* secondary: [{"message":"Group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* Directly use the group names instead of their numbers. */
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)/;
        let declaredMatch;
        declaredMatch = 'str'.match(pattern);
        if (matched) {
          declaredMatch[1]; // Noncompliant: 'foo' referenced by index
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
			},
		},
		{
			Code: `
        const pattern = '(?<foo>\w)(?<bar>\w)(?<baz>\w)'; // Noncompliant: unused 'baz'
        const matched = 'str'.match(pattern);
        if (matched) {
          matched[1]; // Noncompliant: 'foo' referenced by index
          matched.indices.groups.bar;
          matched.indices.groups.qux; // Noncompliant: 'qux' doesn't exist
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
				{MessageId: "nonExistingGroup"},
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        /(?<foo>\w)\1(?<bar>\w)\k<bar>(?<baz>\w)/; // Noncompliant: 'foo' referenced by index
                 // ^^^
      // ^^^^^^^^^^^
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName", Line: 2, Column: 20, EndLine: 2, EndColumn: 22}, /* secondary: [{"message":"Group 'foo'","column":9,"line":2,"endColumn":19,"endLine":2}] */ /* Directly use 'foo' instead of its group number. */
			},
		},
		{
			Code: `'str'.search('(?<foo>\w)\\1(?<bar>\w)\\k<bar>(?<baz>\w)'); // Noncompliant: 'foo' referenced by index`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "useGroupName"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/; // Noncompliant: unused 'foo'
                        // ^^^^^^^^^^^
                     // ^^^^^^^^^^^^^^^^^^^^^^^^
        const matched = 'str'.match(pattern);
        if (matched) {
          const { bar } = matched.groups;
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups", Line: 2, Column: 25, EndLine: 2, EndColumn: 47}, /* secondary: [{"message":"Named group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* Use the named groups of this regex or remove the names. */
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/; // Noncompliant: unused 'foo'
                        // ^^^^^^^^^^^
                     // ^^^^^^^^^^^^^^^^^^^^^^^^
        const matched = 'str'.match(pattern);
        if (matched) {
          ({ bar } = matched.groups);
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups", Line: 2, Column: 25, EndLine: 2, EndColumn: 47}, /* secondary: [{"message":"Named group 'foo'","column":25,"line":2,"endColumn":35,"endLine":2}] */ /* Use the named groups of this regex or remove the names. */
			},
		},
		{
			Code: `
      const pattern = /(?<foo>\w)(?<bar>\w)/; // Noncompliant: unused 'foo', 'bar'
      const matched = 'str'.match(pattern);
      if (matched) {
        ({ [abc]: def, ...hij} = matched.groups);
      }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "nonExistingGroup"},
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/; // Noncompliant: unused 'foo'
        const matched = 'str'.match(pattern);
        if (matched) {
          matched.groups['bar'];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
		{
			Code: `
        const pattern = /(?<foo>\w)(?<bar>\w)/; // Noncompliant: unused 'foo'
        const matched = pattern.exec('str');
        if (matched) {
          matched.indices.groups['bar'];
        }
      `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "unusedNamedGroups"},
			},
		},
	})
}
