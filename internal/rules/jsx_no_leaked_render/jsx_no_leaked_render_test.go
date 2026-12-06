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
// Go translation of SonarJS rules/S6439/unit.test.ts and S6439/cb.test.ts + cb.fixture.tsx (master @ 7d097df4).
//
// DIVERGENCES:
//   - The tsgolint rule tester requires the suggestions of every error. Where
//     unit.test.ts only gives an error count, the expected suggestion output is
//     derived from the rule's fix for that error.
//   - The comment-based fixture is one invalid case holding the whole fixture, with
//     one error per issue of each `Noncompliant` marker. The fixture's `edit@qf10` /
//     `edit@qf2` expectations replace the whole line; the Go outputs keep the rest of
//     the line (the trailing marker comment), which is what the fix produces.
//   - The DefaultParserRuleTester case (valid in SonarJS because it has no type
//     information) is an invalid case here: tsgolint always has types.

package jsx_no_leaked_render

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

// Port of the RuleTester (TypeScript, type-checked) block of unit.test.ts and of the
// comment-based fixture cb.fixture.tsx.
func TestJsxNoLeakedRender(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &JsxNoLeakedRenderRule, []rule_tester.ValidTestCase{
		{Code: `
        const Component = (count, collection) => {
          count = 1;
          return (
            <div>
              {count && <List elements={collection} />}
            </div>
          )
        }
      `, Tsx: true},
		{Code: `
        const Component = (count: boolean, collection) => {
          return (
            <div>
              {count && <List elements={collection} />}
            </div>
          )
        }
      `, Tsx: true},
		{Code: `
        const Component = (collection) => {
          let test = '';
          return (
            <div>
              {test && <List elements={collection} />}
            </div>
          )
        }
      `, Tsx: true},
	}, []rule_tester.InvalidTestCase{
		{
			Code: `
        const Component = (count: number, collection) => {
          return (
            <div>
              {count && <List elements={collection} />}
            </div>
          )
        }
      `,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 5, Column: 16, EndLine: 5, EndColumn: 21,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const Component = (count: number, collection) => {
          return (
            <div>
              {!!(count) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
			},
		},
		{
			Code: `
        const Component = (collection) => {
          const count = 0;
          return (
            <div>
              {count && <List elements={collection} />}
            </div>
          )
        }
      `,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 6, Column: 16, EndLine: 6, EndColumn: 21,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const Component = (collection) => {
          const count = 0;
          return (
            <div>
              {!!(count) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
			},
		},
		{
			Code: `
        const Component = (collection: Array<number>) => {
          return (
            <div>
              {collection.length && <List elements={collection} />}
            </div>
          )
        }
      `,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 5, Column: 16, EndLine: 5, EndColumn: 33,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const Component = (collection: Array<number>) => {
          return (
            <div>
              {!!(collection.length) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
			},
		},
		{
			Code: `
        const Component = (test: number, count: number, collection) => {
          return (
            <div>
              {(test || (count)) && <List elements={collection} />}
            </div>
          )
        }
      `,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 5, Column: 17, EndLine: 5, EndColumn: 21,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const Component = (test: number, count: number, collection) => {
          return (
            <div>
              {(!!(test) || (count)) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 5, Column: 26, EndLine: 5, EndColumn: 31,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const Component = (test: number, count: number, collection) => {
          return (
            <div>
              {(test || !!(count)) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
			},
		},
		{
			Code: `
        import react from 'react-native';
        const Component = (collection) => {
          let test = '';
          return (
            <div>
              {test && <List elements={collection} />}
            </div>
          )
        }
      `,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        import react from 'react-native';
        const Component = (collection) => {
          let test = '';
          return (
            <div>
              {!!(test) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
			},
		},
		{
			Code: `
        const react = require('react-native');
        const Component = (collection) => {
          let test = '';
          return (
            <div>
              {test && <List elements={collection} />}
            </div>
          )
        }
      `,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 7,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const react = require('react-native');
        const Component = (collection) => {
          let test = '';
          return (
            <div>
              {!!(test) && <List elements={collection} />}
            </div>
          )
        }
      `}},
				},
			},
		},
		// cb.fixture.tsx: one error per Noncompliant marker, message {{Convert the conditional to a boolean to avoid leaked value}}.
		{
			Code: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`,
			Tsx: true,
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 35, Column: 10, EndLine: 35, EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {!!(count) && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 47, Column: 10, EndLine: 47, EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {!!(count) && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 57, Column: 10, EndLine: 57, EndColumn: 27,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {!!(collection.length) && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 67, Column: 11, EndLine: 67, EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(!!(test) || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 67, Column: 20, EndLine: 67, EndColumn: 25,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || !!(count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 78, Column: 11, EndLine: 78, EndColumn: 15,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(!!(test) || (count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
				{
					MessageId: "nonBooleanMightRender", Line: 78, Column: 20, EndLine: 78, EndColumn: 25,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `function compliant() {

  const Component1 = (count, collection) => {
    count = 1;
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component2 = (count: boolean, collection) => {
    return (
      <div>
        {count && <List elements={collection} />}
      </div>
    )
  }

  const Component3 = (collection) => {
    let test = '';
    return (
      <div>
        {test && <List elements={collection} />}
      </div>
    )
  }
}

function non_compliant() {

  const Component1 = (count: number, collection) => {
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf3]] {{Convert the conditional to a boolean to avoid leaked value}} */}
     {/* ^^^^^ */}
        {/* fix@qf3 {{Convert the conditional to a boolean}} */}
        {/* edit@qf3 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component2 = (collection) => {
    const count = 0;
    return (
      <div>
        {count && <List elements={collection} />} {/* Noncompliant [[qf5]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf5 {{Convert the conditional to a boolean}} */}
        {/* edit@qf5 [[sc=9;ec=14]] {{!!(count)}} */}
      </div>
    )
  }

  const Component3 = (collection: Array<number>) => {
    return (
      <div>
        {collection.length && <List elements={collection} />} {/* Noncompliant [[qf7]] {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf7 {{Convert the conditional to a boolean}} */}
        {/* edit@qf7 [[sc=9;ec=26]] {{!!(collection.length)}} */}
      </div>
    )
  }

  const Component4 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || (count)) && <List elements={collection} />} {/* Noncompliant [[qf9,qf10]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}} */}
        {/* fix@qf9 {{Convert the conditional to a boolean}} */}
        {/* edit@qf9 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf10 {{Convert the conditional to a boolean}} */}
        {/* edit@qf10 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
  const Component5 = (test: number, count: number, collection) => {
    return (
      <div>
        {(test || !!(count)) && <List elements={collection} />} {/* Noncompliant [[qf1,qf2]] {{Convert the conditional to a boolean to avoid leaked value}} {{Convert the conditional to a boolean to avoid leaked value}}*/}
        {/* fix@qf1 {{Convert the conditional to a boolean}} */}
        {/* edit@qf1 [[sc=10;ec=14]] {{!!(test)}} */}
        {/* fix@qf2 {{Convert the conditional to a boolean}} */}
        {/* edit@qf2 {{        {(test || !!(count)) && <List elements={collection} />}}} */}
      </div>
    )
  }
}
`}},
				},
			},
		},
	})
}

// Port of the DefaultParserRuleTester block of unit.test.ts. SonarJS runs it without
// type information, so the rule returns no listener and the case is valid. tsgolint
// always has types: on a JSX file the literal type of `count` is a number and the
// rule reports it (Go-only expectation, see DIVERGENCES).
func TestJsxNoLeakedRenderWithoutTypeInformation(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &JsxNoLeakedRenderRule, []rule_tester.ValidTestCase{}, []rule_tester.InvalidTestCase{
		{
			Code: `
        const Component = (collection) => {
          const count = 0;
          return (
            <div>
              {count && <List elements={collection} />  /*OK, no type information available*/ }
            </div>
          )
        }
        `,
			FileName: "repro.js",
			TSConfig: "./tsconfig.checkJs.json",
			Errors: []rule_tester.InvalidTestCaseError{
				{
					MessageId: "nonBooleanMightRender", Line: 6, Column: 16, EndLine: 6, EndColumn: 21,
					Suggestions: []rule_tester.InvalidTestCaseSuggestion{{MessageId: "suggestConversion", Output: `
        const Component = (collection) => {
          const count = 0;
          return (
            <div>
              {!!(count) && <List elements={collection} />  /*OK, no type information available*/ }
            </div>
          )
        }
        `}},
				},
			},
		},
	})
}
