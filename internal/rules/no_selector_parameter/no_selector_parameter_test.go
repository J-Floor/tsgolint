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
// Go translation of SonarJS rules/S2301/unit.test.ts (master @ 7d097df4).
//
// DIVERGENCES:
//   - Secondary locations are not asserted by the Go rule tester (they are written
//     to the snapshot); they are kept as comments in the SonarJS encoding
//     (line:column-endLine:endColumn, 1-based lines, 0-based columns).
//   - The JSX cases run as .tsx files (Tsx: true).
//   - The JavaScript case runs with type information (see the rule's DIVERGENCES).
//   - The cases' explanatory comments are not carried over.

package no_selector_parameter

import (
	"testing"

	"github.com/typescript-eslint/tsgolint/internal/rule_tester"
	"github.com/typescript-eslint/tsgolint/internal/rules/fixtures"
)

func TestNoSelectorParameterRule(t *testing.T) {
	t.Parallel()
	rule_tester.RunRuleTester(fixtures.GetRootDir(), "tsconfig.json", t, &NoSelectorParameterRule, []rule_tester.ValidTestCase{
		// RuleTester: S2301:TypeScript
		{
			Code: `
function transform(value: boolean): string {
    return value ? 'Yes' : 'No';
}`,
		},
		{
			Code: `
const transform = (value: boolean): number => value ? 1 : 0;
`,
		},
		{
			Code: `
function getValue(flag: boolean): number {
    return flag ? 1 + 2 : 3 * 4;
}`,
		},
		{
			Code: `
function getArray(flag: boolean): number[] {
    return flag ? [1, 2, 3] : [4, 5, 6];
}`,
		},
		{
			Code: `
function getObject(flag: boolean): object {
    return flag ? { a: 1 } : { b: 2 };
}`,
		},
		{
			Code: `
function getValue(flag: boolean, obj: { a: number, b: number }): number {
    return flag ? obj.a : obj.b;
}`,
		},
		{
			Code: `
function getNegated(flag: boolean, x: number): number {
    return flag ? -x : +x;
}`,
		},
		{
			Code: `
function getLogical(flag: boolean, a: boolean, b: boolean): boolean {
    return flag ? a && b : a || b;
}`,
		},
		{
			Code: `
function getNestedValue(flag: boolean, other: boolean): string {
    return flag ? (other ? 'a' : 'b') : 'c';
}`,
		},
		{
			Code: `
function foo({ isField }: {isField: boolean}) {
    return isField ? console.log(1) : console.log(2);
}`,
		},
		// name: RSPEC compliant code example
		// settings: {"sonarRuntime":true}
		{
			Code: `function temptAdult(name: string) {
  offerLiquor(name);
}

function temptChild(name: string) {
  offerCandy(name);
}

function tempt1(name: string, ofAge: boolean) {
  const foo = 5;

  ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt2(name: string, ofAge: boolean) {
  const foo = 5;

  ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt3(name: string, ofAge: boolean) {
  ofAge ? offerLiquor(name) : offerCandy(name);

  const foo = 5;
}

function tempt4(name: string, ofAge: boolean) {
  const foo = 5;

  return ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt5(name: string, ofAge: boolean) {
  return ofAge ? offerLiquor(name) : offerCandy(name);

  const foo = 5;
}

function tempt6(name: string, ofAge: boolean) {
  const foo = 5;

  if (ofAge) {
    offerLiquor(name);
  } else {
    offerCandy(name);
  }
}

function tempt7(name: string, ofAge: boolean) {
  if (ofAge) {
    offerLiquor(name);
  } else {
    offerCandy(name);
  }

  const foo = 5;
}

function tempt8(name: string, ofAge: boolean) {
  if (ofAge) {
    offerLiquor(name);
  }
}

[true, false].map((isTrue) => {
  if (isTrue) {
    return 1;  
  } else {
    return 0;
  }
})`,
		},
		{
			Code: `[true, false].map(function(isTrue) {
  if (isTrue) {
    return 1;
  } else {
    return 0;
  }
})`,
		},
		{
			Code: `
<ToggleButton
  onActiveChange={(isActive) => {
    if (isActive) {
      setActiveKey(key);
    } else if (activeKey === key) {
      setActiveKey(null);
    }
  }}
/>`,
			Tsx: true,
		},
		{
			Code: `
<Component
  onChange={function(isEnabled: boolean) {
    if (isEnabled) {
      enable();
    } else {
      disable();
    }
  }}
/>`,
			Tsx: true,
		},
		{
			Code: `
<Container>
  {(isVisible) => {
    return isVisible ? <Content /> : <Placeholder />;
  }}
</Container>`,
			Tsx: true,
		},
		{
			Code: `
const inputConfig = {
  placeholder: 'Enter value',
  onFinish: (value: string, success: boolean) => {
    if (success) {
      save(value);
    } else {
      cancel(value);
    }
  },
};`,
		},
		{
			Code: `
const folderUri = '/home/user/project';
const quickPickItem = {
  label: 'Allow folder',
  checked: true,
  onDidChangeChecked: (checked: boolean) => {
    if (checked) {
      addFolder(folderUri);
    } else {
      removeFolder(folderUri);
    }
  },
};`,
		},
		{
			Code: `
const toggleHandler = {
  onChange: function(isEnabled: boolean) {
    if (isEnabled) {
      activate();
    } else {
      deactivate();
    }
  },
};`,
		},
		// DefaultParserRuleTester: S2301:JavaScript
		// name: RSPEC compliant code example
		// settings: {"sonarRuntime":true}
		// Runs without type information in SonarJS (rule disabled); here it runs with types, and the untyped parameters are `any`, so it stays valid.
		{
			Code: `function temptAdult(name) {
  offerLiquor(name);
}

function temptChild(name) {
  offerCandy(name);
}

function tempt1(name, ofAge) {
  const foo = 5;

  ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt2(name, ofAge) {
  const foo = 5;

  ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt3(name, ofAge) {
  ofAge ? offerLiquor(name) : offerCandy(name);

  const foo = 5;
}

function tempt4(name, ofAge) {
  const foo = 5;

  return ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt5(name, ofAge) {
  return ofAge ? offerLiquor(name) : offerCandy(name);

  const foo = 5;
}

function tempt6(name, ofAge) {
  const foo = 5;

  if (ofAge) {
    offerLiquor(name);
  } else {
    offerCandy(name);
  }
}

function tempt7(name, ofAge) {
  if (ofAge) {
    offerLiquor(name);
  } else {
    offerCandy(name);
  }

  const foo = 5;
}

function tempt8(name, ofAge) {
  if (ofAge) {
    offerLiquor(name);
  } else {
    offerCandy(name);
  }
}

function tempt9(name, ofAge) {
  ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt10(name, ofAge) {
  return ofAge ? offerLiquor(name) : offerCandy(name);
}
`,
		},
	}, []rule_tester.InvalidTestCase{
		// RuleTester: S2301:TypeScript
		{
			Code: `function createInstance(flag: boolean) {
  return flag ? new Foo() : new Bar();
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `function getArray(flag: boolean) {
  return flag ? [doA()] : [doB()];
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `function getObject(flag: boolean) {
  return flag ? { a: doA() } : { b: doB() };
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `function nested(flag: boolean, other: boolean) {
  return flag ? (other ? doA() : doB()) : doC();
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `
const onCopy = (text: string, result: boolean) => {
  if (result) {
    onSuccess(text);
  } else {
    onFailure(text);
  }
};`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `
class Player {
  set playing(playing: boolean) {
    if (playing) {
      this.play();
    } else {
      this.pause();
    }
  }
}`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		{
			Code: `
const onChange = 'someKey';
const handler = {
  [onChange]: (result: boolean) => {
    if (result) {
      onSuccess();
    } else {
      onFailure();
    }
  },
};`,
			Errors: []rule_tester.InvalidTestCaseError{
				{MessageId: "message"},
			},
		},
		// name: RSPEC non-compliant code example
		// settings: {"sonarRuntime":true}
		{
			Code: `function tempt1(name: string, ofAge: boolean) {
  if (ofAge) {
    offerLiquor(name);
  } else {
    offerCandy(name);
  }
}

function tempt2(name: string, ofAge: boolean) {
  ofAge ? offerLiquor(name) : offerCandy(name);
}

function tempt3(name: string, ofAge: boolean) {
  return ofAge ? offerLiquor(name) : offerCandy(name);
}
`,
			Errors: []rule_tester.InvalidTestCaseError{
				// message: "Provide multiple methods instead of using \"ofAge\" to determine which action to take."
				// secondary: 1:30-1:44 "Parameter \"ofAge\" was declared here"
				{MessageId: "message", Line: 2, Column: 7, EndLine: 2, EndColumn: 12},
				// message: "Provide multiple methods instead of using \"ofAge\" to determine which action to take."
				// secondary: 9:30-9:44 "Parameter \"ofAge\" was declared here"
				{MessageId: "message", Line: 10, Column: 3, EndLine: 10, EndColumn: 8},
				// message: "Provide multiple methods instead of using \"ofAge\" to determine which action to take."
				// secondary: 13:30-13:44 "Parameter \"ofAge\" was declared here"
				{MessageId: "message", Line: 14, Column: 10, EndLine: 14, EndColumn: 15},
			},
		},
		// DefaultParserRuleTester: S2301:JavaScript
	})
}
