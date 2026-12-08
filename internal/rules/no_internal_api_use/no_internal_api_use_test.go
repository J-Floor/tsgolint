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
// Go translation of SonarJS rules/S6627/cb.test.ts and rules/S6627/cb.fixture.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - cb.test.ts is a comment-based test: the fixture file is the test code, and its
//     `// Noncompliant` markers and `//^^^` carets are the expectations. The fixture is
//     ported byte-for-byte (comments and the leading blank line included, so line numbers match) as one invalid case.
//   - Line 5 of the fixture has no caret line, so only its line is checked.
//   - The Go test adds valid and invalid cases that are not in the fixture (marked
//     below). They pin which node kinds are visited, and the parenthesized argument.
//     They follow the TS rule's visitors, so they are not divergences in behaviour.
//   - The tester checks message ids only; the message text of the fixture is kept as
//     comments and verified through the snapshot.

package no_internal_api_use

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoInternalApiUse(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoInternalApiUseRule, []rule_tester.ValidTestCase{
		// Go-only: forms the TS visitors do not visit.
		{Code: `import x = require('../node_modules/bar');`},
		{Code: `export { foo } from '../node_modules/bar';`},
		{Code: `export * from '../node_modules/bar';`},
		{Code: `import('../node_modules/bar');`},
		// Go-only: template literal argument is not an ESTree string Literal.
		{Code: "require(`../node_modules/bar`);"},
		// Go-only: a module name without node_modules.
		{Code: `require('./bar'); import foo from 'bar';`},
	}, []rule_tester.InvalidTestCase{
		{
			// cb.fixture.ts, byte-for-byte (line 6 contains a no-break space, U+00A0, as in the fixture).
			Code: `
import foo from 'bar';

  import foo from '../node_modules/bar'; // Noncompliant {{Do not use internal APIs of your dependencies}}
//^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
import { foo } from '../node_modules/bar'; // Noncompliant {{Do not use internal APIs of your dependencies}}

  require('../node_modules/bar'); // Noncompliant {{Do not use internal APIs of your dependencies}}
//^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "default", Line: 4, Column: 3, EndLine: 4, EndColumn: 41},
				{MessageId: "default", Line: 6, Column: 1, EndLine: 6, EndColumn: 43},
				{MessageId: "default", Line: 8, Column: 3, EndLine: 8, EndColumn: 33},
			},
		},
		// Go-only: `import type` and a side-effect import are ESTree ImportDeclarations too.
		{
			Code: `import type { T } from '../node_modules/bar';
import '../node_modules/baz';`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "default", Line: 1, Column: 1, EndLine: 1, EndColumn: 46},
				{MessageId: "default", Line: 2, Column: 1, EndLine: 2, EndColumn: 30},
			},
		},
		// Go-only: parenthesized argument is an ESTree Literal, so it is reported on the call.
		{
			Code: `require(('../node_modules/bar'));`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "default", Line: 1, Column: 1, EndLine: 1, EndColumn: 33},
			},
		},
	})
}
