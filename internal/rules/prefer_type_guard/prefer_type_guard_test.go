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
// Go translation of SonarJS rules/S4322/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - The TS tests run with NoTypeCheckingRuleTester (default file .tsx). The Go
//     tester uses file.ts, which the TS cases with `filename: 'file.ts'` also use
//     (the type assertion `<Fish>animal` needs a .ts file); no other case depends on
//     the file kind.
//   - Messages are asserted by message id (the Go tester has no message text check);
//     the text is visible in the snapshot. Suggestions are checked by message id
//     (suggestTypePredicate, "Use type predicate") and output.
//   - The TS `message:` expectations are all the same shape "Declare this function
//     return type using type predicate \"<expr> is <type>\"."; the snapshot audit
//     checks them.

package prefer_type_guard

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestPreferTypeGuardRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &PreferTypeGuardRule, []rule_tester.ValidTestCase{
		{Code: `function isFish(animal: Animal): animal is Fish {
              return (animal as Fish).swim !== undefined;
            }`},
		{Code: `function isFish(animal: Animal) {
              return (animal as Fish).swim !== null;
            }`},
		{Code: `function isFish(animal: Animal) {
              console.log((animal as Fish).swim !== null);
            }`},
		{Code: `// "any" type is excluded
            function isFish(animal: Animal) {
              return (animal as any).swim != undefined;
            }`},
		{Code: `function isNotFish(animal: Animal) {
              return !((animal as Fish).swim);
            }`},
		{Code: `// OK, not a member expression
            function isFish(animal: Animal) {
              return !!(animal as Fish);
            }`},
		{Code: `// OK, more than one statement
            function isFish(animal: Animal) {
              console.log("FOO");
              return !!((animal as Fish).swim);
            }`},
		{Code: `// OK, more than one argument
            function isFish(animal: Animal, foo: String) {
              return !!((animal as Fish).swim);
            }`},
		{Code: `// OK, no type casting
            function isFish(animal: Animal) {
              return !!animal.name;
            }`},
		{Code: `// Arrow functions are ignored
              let typePredicate = (animal: Animal) => !!(animal as Fish).swim;
              let typePredicateOK = (animal: Animal): animal is Fish => !!(animal as Fish).swim;
              let animals : Animal[] = [];
              let fishes = animals.filter((animal: Animal) => !!(animal as Fish).swim);
              let fishes = animals.filter((animal: Animal) => !!(<Fish>animal).swim);
              let fishesOK = animals.filter((animal: Animal): animal is Fish => !!(animal as Fish).swim);`},
		{Code: `// Function Expressions are ignored
            let isFish = function (animal: Animal) {
                return (animal as Fish).swim !== undefined;
            }
            let isFishOK = function (animal: Animal) : animal is Fish {
                return (animal as Fish).swim !== undefined;
            }`},
		{Code: `declare function isFishNoBody(): boolean`},
		{Code: `// Disjoint union types
            type A1 = {
                common: 1,
                a1: string
            };
            
            type A2 = {
                common: 2,
                a2: number
            };
            
            // FN
            function isA1(param: A1 | A2) {
                return param.common === 1;
            }
            
            // FN
            function isSomeA1(param: A1 | A2) {
                return param.common === 1 && param.a1 === "Hello";
            }`},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `function isFish(animal: Animal) {
                return (animal as Fish).swim !== undefined;
            }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Line: 1, Column: 10, EndLine: 1, EndColumn: 16, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isFish(animal: Animal): animal is Fish {
                return (animal as Fish).swim !== undefined;
            }`}},
			}},
		},
		{
			Code: `// With explicit return type
        function isFish(animal: Animal) : boolean { // Noncompliant
            return (animal as Fish).swim !== undefined;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `// With explicit return type
        function isFish(animal: Animal) : animal is Fish { // Noncompliant
            return (animal as Fish).swim !== undefined;
        }`}},
			}},
		},
		{
			Code: `function isFish(animal: Animal) { // Noncompliant
            return undefined !== (animal as Fish).swim;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isFish(animal: Animal): animal is Fish { // Noncompliant
            return undefined !== (animal as Fish).swim;
        }`}},
			}},
		},
		{
			Code: `// With loose inequality
        function isFish(animal: Animal) { // Noncompliant
            return (animal as Fish).swim != undefined;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `// With loose inequality
        function isFish(animal: Animal): animal is Fish { // Noncompliant
            return (animal as Fish).swim != undefined;
        }`}},
			}},
		},
		{
			Code: `function isFish(animal: Animal) { // Noncompliant
            return (<Fish> animal).swim !== undefined;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isFish(animal: Animal): animal is Fish { // Noncompliant
            return (<Fish> animal).swim !== undefined;
        }`}},
			}},
		},
		{
			Code: `function isFish(animal: Animal) { // Noncompliant
            return Boolean((animal as Fish).swim);
          }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isFish(animal: Animal): animal is Fish { // Noncompliant
            return Boolean((animal as Fish).swim);
          }`}},
			}},
		},
		{
			Code: `function isFish(animal: Animal) { // Noncompliant
            return !!((animal as Fish).swim);
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isFish(animal: Animal): animal is Fish { // Noncompliant
            return !!((animal as Fish).swim);
        }`}},
			}},
		},
		{
			Code: `function isFish(animal: Animal) { // Noncompliant
            return (<Fish>animal).swim !== undefined;
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isFish(animal: Animal): animal is Fish { // Noncompliant
            return (<Fish>animal).swim !== undefined;
        }`}},
			}},
		},
		{
			Code: `// Type predicate on "this"
        class Animal {
            swim?: Function;
            isFish(): boolean { // Noncompliant
                return !!(this as Fish).swim;
            }
        
            isFishOK() : this is Fish {
                return !!(this as Fish).swim;
            }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Line: 4, Column: 13, EndLine: 4, EndColumn: 19, Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `// Type predicate on "this"
        class Animal {
            swim?: Function;
            isFish(): this is Fish { // Noncompliant
                return !!(this as Fish).swim;
            }
        
            isFishOK() : this is Fish {
                return !!(this as Fish).swim;
            }
        }`}},
			}},
		},
		{
			Code: `// Method declarations
        class Farm {
            isFish(animal: Animal) { // Noncompliant
                return !!((animal as Fish).swim);
            }
        
            isFishOK(animal: Animal): animal is Fish {
                return !!((animal as Fish).swim);
            }

            get getIsFish(animal: Animal) { //OK, getter
              return !!((animal as Fish).swim);
            }
        }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `// Method declarations
        class Farm {
            isFish(animal: Animal): animal is Fish { // Noncompliant
                return !!((animal as Fish).swim);
            }
        
            isFishOK(animal: Animal): animal is Fish {
                return !!((animal as Fish).swim);
            }

            get getIsFish(animal: Animal) { //OK, getter
              return !!((animal as Fish).swim);
            }
        }`}},
			}},
		},
		{
			Code: `function isAnimal(animal: Animal) { return Boolean((animal as Fish).swim); }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isAnimal(animal: Animal): animal is Fish { return Boolean((animal as Fish).swim); }`}},
			}},
		},
		{
			Code: `function isAnimal(animal: Animal): boolean { return Boolean((animal as Fish).swim); }`,
			Errors: []rule_tester.InvalidTestCaseError{{
				MessageId: "useTypePredicate", Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestTypePredicate", Output: `function isAnimal(animal: Animal): animal is Fish { return Boolean((animal as Fish).swim); }`}},
			}},
		},
	})
}
