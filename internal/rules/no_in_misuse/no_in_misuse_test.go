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
// Go translation of SonarJS rules/S4619/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The tsgolint rule tester requires the suggestions of every error. Where
//     unit.test.ts only gives an error count, the expected suggestion outputs are
//     derived from the rule's fixes (indexOf / includes rewrite of that error).

package no_in_misuse

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoInMisuse(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoInMisuseRule, []rule_tester.ValidTestCase{
		{Code: `const dict = {a: 1, b: 2, c: 3};
            "a" in dict;  // OK on objects`},
		{Code: `function okOnArrayLikeObjects(a: any, b: any) {
                let key = "1";
                if (key in arguments) {
                return "Something";
                }
                return "Something else";
              }`},
		{Code: `
        let x = 'indexOf' in Array.prototype;
      `},
		{Code: `
      var a = [];
      for (var i = 0, l = a.length; i < l; i++) {
        if (i in a) { console.log() }
      }`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `// to check the property of an object do this
                "car" in { "car" : 1};
                // and not this
                "car" in Object.keys({ "car": 1 }); // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "inMisuse", Line: 4, Column: 17, EndLine: 4, EndColumn: 51,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `// to check the property of an object do this
                "car" in { "car" : 1};
                // and not this
                Object.keys({ "car": 1 }).indexOf("car") > -1; // Noncompliant`},
						{MessageId: "suggestIncludes", Output: `// to check the property of an object do this
                "car" in { "car" : 1};
                // and not this
                Object.keys({ "car": 1 }).includes("car"); // Noncompliant`},
					},
				},
			},
		},
		{
			Code: `let arr = ["a", "b", "c"];
            "1" in arr; // Noncompliant
            1 in arr;
            "b" in arr; // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "inMisuse", Line: 2,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `let arr = ["a", "b", "c"];
            arr.indexOf("1") > -1; // Noncompliant
            1 in arr;
            "b" in arr; // Noncompliant`},
						{MessageId: "suggestIncludes", Output: `let arr = ["a", "b", "c"];
            arr.includes("1"); // Noncompliant
            1 in arr;
            "b" in arr; // Noncompliant`},
					},
				},
				{
					MessageId: "inMisuse", Line: 4,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `let arr = ["a", "b", "c"];
            "1" in arr; // Noncompliant
            1 in arr;
            arr.indexOf("b") > -1; // Noncompliant`},
						{MessageId: "suggestIncludes", Output: `let arr = ["a", "b", "c"];
            "1" in arr; // Noncompliant
            1 in arr;
            arr.includes("b"); // Noncompliant`},
					},
				},
			},
		},
		{
			Code: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = "car" in arr ? "something" : "something else"; // Noncompliant
            foo("car" in arr); // Noncompliant
            if ("car" in arr) {} // Noncompliant`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "inMisuse", Line: 3,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = arr.indexOf("car") > -1 ? "something" : "something else"; // Noncompliant
            foo("car" in arr); // Noncompliant
            if ("car" in arr) {} // Noncompliant`},
						{MessageId: "suggestIncludes", Output: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = arr.includes("car") ? "something" : "something else"; // Noncompliant
            foo("car" in arr); // Noncompliant
            if ("car" in arr) {} // Noncompliant`},
					},
				},
				{
					MessageId: "inMisuse", Line: 4,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = "car" in arr ? "something" : "something else"; // Noncompliant
            foo(arr.indexOf("car") > -1); // Noncompliant
            if ("car" in arr) {} // Noncompliant`},
						{MessageId: "suggestIncludes", Output: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = "car" in arr ? "something" : "something else"; // Noncompliant
            foo(arr.includes("car")); // Noncompliant
            if ("car" in arr) {} // Noncompliant`},
					},
				},
				{
					MessageId: "inMisuse", Line: 5,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = "car" in arr ? "something" : "something else"; // Noncompliant
            foo("car" in arr); // Noncompliant
            if (arr.indexOf("car") > -1) {} // Noncompliant`},
						{MessageId: "suggestIncludes", Output: `// in different contexts
            let arr = ["a", "b", "c"];
            const result = "car" in arr ? "something" : "something else"; // Noncompliant
            foo("car" in arr); // Noncompliant
            if (arr.includes("car")) {} // Noncompliant`},
					},
				},
			},
		},
		{
			Code: `function erroneousIncludesES2016(array: any[], elem: any) {
                    return elem in array; // Noncompliant
                }`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "inMisuse",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `function erroneousIncludesES2016(array: any[], elem: any) {
                    return array.indexOf(elem) > -1; // Noncompliant
                }`},
						{MessageId: "suggestIncludes", Output: `function erroneousIncludesES2016(array: any[], elem: any) {
                    return array.includes(elem); // Noncompliant
                }`},
					},
				},
			},
		},
		{
			Code: `if ("bar" in ["foo", "bar", "baz"]) {}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "inMisuse",
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{
						{MessageId: "suggestIndexOf", Output: `if (["foo", "bar", "baz"].indexOf("bar") > -1) {}`},
						{MessageId: "suggestIncludes", Output: `if (["foo", "bar", "baz"].includes("bar")) {}`},
					},
				},
			},
		},
	})
}
