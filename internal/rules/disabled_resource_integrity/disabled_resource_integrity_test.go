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
// Go translation of SonarJS rules/S5725/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The "No issues without types" case (DefaultParserRuleTester) is skipped:
//     tsgolint always provides type information.
//   - The cases' explanatory comments are not carried over.

package disabled_resource_integrity

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestDisabledResourceIntegrityRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &DisabledResourceIntegrityRule, []rule_tester.ValidTestCase{
		// DefaultParserRuleTester: No issues without types
		// SKIP: the TS rule returns {} without type information; tsgolint always has it, so this reports missingIntegrity here.
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js"; // Sensitive
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
			Skip: true,
		},
		// RuleTester: Disabling resource integrity features is security-sensitive
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = getSource();
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      if (x) {
        script.src = getSource();
      }
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.other("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      if (x) {
        script.src = getSource();
      }
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = other.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      if (x) {
        script.src = getSource();
      }
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = getScript();
      script.src = getSource();
      var [a, b] = getArray();
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      var other = script.src;
      script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("other");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      function load(crossOrigin) {
        var script = document.createElement("script");
        script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
        script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
        script.crossOrigin = crossOrigin;
        document.head.appendChild(script);
      }
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
      script.crossOrigin = "use-credentials";
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
        if (cond) {
          var script = document.createElement( "script" );
          script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js"; // FN (missing variable)
        }
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://code.jquery.com/jquery-3.4.1.min.js";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://www.googletagmanager.com/gtag/js?id=UA-XXXXX-X";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://js.stripe.com/v3/stripe.js";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.example.com/latest/script.js";
      document.head.appendChild(script);
            `,
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.example.com/script-1.2.3.min.js";
      document.head.appendChild(script);
            `,
		},
	}, []rule_tester.InvalidTestCase{
		// DefaultParserRuleTester: No issues without types
		// RuleTester: Disabling resource integrity features is security-sensitive
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdnjs.cloudflare.com/ajax/libs/jquery/3.4.1/jquery.min.js"; // Sensitive
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add an integrity attribute to this element to enforce integrity checks."
				{MessageId: "missingIntegrity", Line: 2, Column: 11, EndLine: 2, EndColumn: 52},
			},
		},
		// errors: 1 in the TS test; crossOrigin is set, so the message is missingIntegrity.
		{
			Code: `
      var script = document.createElement("script");
      script.src = "//cdnjs.cloudflare.com/ajax/libs/jquery/3.4.1/jquery.min.js"; // Sensitive
      script.crossOrigin = "anonymous";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "missingIntegrity"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js"; // Sensitive
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add a crossorigin=\"anonymous\" attribute to this element to enforce integrity checks."
				{MessageId: "missingCrossOrigin", Line: 2, EndLine: 2},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
      script.crossOrigin = "use-credentials";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add a crossorigin=\"anonymous\" attribute to this element to enforce integrity checks."
				{MessageId: "missingCrossOrigin"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/jquery@3.7.1/dist/jquery.min.js";
      script.integrity = "sha256-CSXorXvZcTkaix6Yvo6HppcZGetbYMGWSFlBw8HfCJo=";
      script.crossOrigin = "anonymous";
      script.crossOrigin = "use-credentials";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add a crossorigin=\"anonymous\" attribute to this element to enforce integrity checks."
				{MessageId: "missingCrossOrigin"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/bootstrap@5/dist/js/bootstrap.min.js";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://example.com/libs/v5.3.0/script.min.js";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.example.com/1.2.3";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/bootstrap@5.3.0";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/react@19.0.0-rc.1/umd/react.production.min.js";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://example.com/libs/3.7.1-beta.3/script.min.js";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.example.com/1.2/script.js";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
		{
			Code: `
      var script = document.createElement("script");
      script.src = "https://cdn.jsdelivr.net/npm/bootstrap@5.3/dist/js/bootstrap.min.js";
      document.head.appendChild(script);
            `,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Add integrity and crossorigin=\"anonymous\" attributes to this element to enforce integrity checks."
				{MessageId: "missingBoth"},
			},
		},
	})
}
