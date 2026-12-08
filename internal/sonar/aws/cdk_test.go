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
// Go translation of SonarJS packages/analysis/tests/jsts/rules/helpers/aws/cdk.test.ts
// (master @ 7d097df4) plus Go-only tests of every exported symbol of cdk.go.
//
// DIVERGENCES:
//   - cdk.test.ts uses NoTypeCheckingRuleTester (espree and typescript-eslint parsers
//     without types); the cases run as file.ts through rule_tester, which always has
//     types. The expectations (one report on the `new` expression, none for the valid
//     cases) are unchanged. The TS `message: 'Found it!', line: 3` becomes the id
//     "found" and line 3 in the recorded result; `errors: 1` cases check the count.
//   - The Go-only tests (Test...GoOnly) have no TS counterpart: SonarJS exercises
//     AwsCdkCheckArguments only through the S4423 and S5332 rule tests.

package aws

import (
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

var (
	msgFound   = rule.RuleMessage{Id: "found", Description: "Found it!"}
	msgOmitted = rule.RuleMessage{Id: "omitted"}
	msgInvalid = rule.RuleMessage{Id: "invalid"}
)

func foundRule() rule.Rule {
	return StaticTemplate("aws-test", []ConsumerEntry{{
		FQN: "aws-cdk-lib.aws_module.Class",
		Consumer: NewConsumer(func(ctx rule.RuleContext, node *ast.Node) {
			ctx.ReportNode(node, msgFound)
		}),
	}})
}

func TestAwsCdkTemplate(t *testing.T) {
	valid := []string{
		`new Class()`,
		`new cdk.Class()`,
		`new cdk.aws_module.Class()`,
		`
const { Class } = require('aws-cdk-lib/aws-module');
function b() {
  const Class = {};
  new Class();
}`,
		`
import { Class } from 'aws-cdk-lib/aws-module';
function b() {
  const Class = {};
  new Class();
}`,
		`
import { default as cdk } from 'aws-cdk-lib';
new cdk.aws_module.Class(...args);
      `,
	}
	for _, code := range valid {
		assertResults(t, runRule(t, code, foundRule()), nil)
	}

	invalidFirst := `
const { Class } = require('aws-cdk-lib/aws-module');
new Class();
      `
	assertResults(t, runRule(t, invalidFirst, foundRule()), []string{"found@3:new Class()"})

	invalid := []string{
		`
const { Class: foo } = require('aws-cdk-lib/aws-module');
new foo();
      `,
		`
const { Class: foo } = require('aws-cdk-lib/aws-module');
const bar = foo;
new bar();
      `,
		`
const { Class } = require('aws-cdk-lib').aws_module;
new Class();
      `,
		`
const foo = require('aws-cdk-lib').aws_module?.Class;
new foo();
      `,
		`
const foo = require('aws-cdk-lib').aws_module!.Class;
new foo();
      `,
		`
const foo = require('aws-cdk-lib').aws_module.Class;
new foo();
      `,
		`
const foo = require('aws-cdk-lib')['aws_module']['Class'];
new foo();
      `,
		`
const { Class: foo } = require('aws-cdk-lib').aws_module;
new foo();
      `,
		`
const { aws_module: cdk } = require('aws-cdk-lib');
new cdk.Class();
      `,
		`
const { aws_module: cdk } = require('aws-cdk-lib');
const foo = cdk?.Class;
new foo();
      `,
		`
const { aws_module } = require('aws-cdk-lib');
new aws_module.Class();
      `,
		`
const cdk = require('aws-cdk-lib');
new cdk.aws_module.Class();
      `,
		`
import { Class } from 'aws-cdk-lib/aws-module';
new Class();
      `,
		`
import { Class as foo } from 'aws-cdk-lib/aws-module';
new foo();
      `,
		`
import { aws_module } from 'aws-cdk-lib';
new aws_module.Class();
      `,
		`
import { aws_module as foo } from 'aws-cdk-lib';
new foo.Class();
      `,
		`
import cdk from 'aws-cdk-lib';
new cdk.aws_module.Class();
      `,
		`
import cdk from 'aws-cdk-lib';
new cdk.aws_module!.Class();
      `,
		`
import cdk = require('aws-cdk-lib');
new cdk.aws_module.Class();
      `,
		`
import cdk = require('aws-cdk-lib');
import module = cdk.aws_module;
new module.Class();
      `,
		`
import { default as cdk } from 'aws-cdk-lib';
new cdk.aws_module.Class();
      `,
	}
	for i, code := range invalid {
		got := runRule(t, code, foundRule())
		if len(got) != 1 {
			t.Errorf("invalid case %d: got %d reports %q, want 1\n%s", i, len(got), got, code)
		}
	}
}

// ---- Go-only tests ----

const libImport = "import { Foo, Enum, En_um } from 'lib';\n"

// libRule builds a rule with one `lib.Foo` new-expression consumer.
func libRule(checker Checker) rule.Rule {
	return StaticTemplate("aws-test", []ConsumerEntry{{FQN: "lib.Foo", Consumer: NewConsumer(checker.Consumer())}})
}

func two() []rule.RuleMessage { return []rule.RuleMessage{msgOmitted, msgInvalid} }

func TestCheckArgumentsGoOnly(t *testing.T) {
	primitives := &ValuesByType{Primitives: &PrimitiveValues{Valid: []any{"TLS_1_2"}}}
	cases := []struct {
		name    string
		code    string
		checker Checker
		want    []string
	}{
		{"missing argument reports the callee", `new Foo();`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"omitted@2:Foo"}},
		{"missing argument is fine without needsProps", `new Foo();`,
			CheckArguments(two(), false, []string{"policy"}, primitives), nil},
		{"undefined argument", `new Foo(1, 2, undefined);`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"omitted@2:Foo"}},
		{"missing property reports the argument", `new Foo(1, 2, {});`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"omitted@2:{}"}},
		{"valid value", `new Foo(1, 2, { policy: 'TLS_1_2' });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), nil},
		{"invalid value reports the property value", `new Foo(1, 2, { policy: 'TLS_1_0' });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"invalid@2:'TLS_1_0'"}},
		{"value through a variable reports the use", "const p = 'TLS_1_0';\nnew Foo(1, 2, { policy: p });",
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"invalid@3:p"}},
		{"object through a variable reports the argument", "const o = { policy: 'TLS_1_0' };\nnew Foo(1, 2, o);",
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"invalid@3:o"}},
		{"shorthand property", "const policy = 'TLS_1_0';\nnew Foo(1, 2, { policy });",
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"invalid@3:policy"}},
		{"undefined property value", `new Foo(1, 2, { policy: undefined });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"omitted@2:undefined"}},
		{"empty array value counts as undefined", `new Foo(1, 2, { policy: [] });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"omitted@2:[]"}},
		{"unresolved value is skipped", `new Foo(1, 2, { policy: unknownThing });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), nil},
		{"unresolved argument is skipped", `new Foo(1, 2, unknownThing);`,
			CheckArguments(two(), true, []string{"policy"}, primitives), nil},
		{"unresolved member chain is skipped", `new Foo(1, 2, { policy: unknownThing.a.b });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), nil},
		{"one message serves both cases", `new Foo(1, 2, { policy: 'x' });`,
			CheckArguments([]rule.RuleMessage{msgFound}, true, []string{"policy"}, primitives), []string{"found@2:'x'"}},
		{"position", `new Foo({ policy: 'x' });`,
			CheckArguments(two(), true, []string{"policy"}, primitives, WithPosition(0)), []string{"invalid@2:'x'"}},
		{"nested path", `new Foo(1, 2, { a: { b: 'x' } });`,
			CheckArguments(two(), true, []string{"a", "b"}, primitives), []string{"invalid@2:'x'"}},
		{"nested path missing inner property", `new Foo(1, 2, { a: {} });`,
			CheckArguments(two(), true, []string{"a", "b"}, primitives), []string{"omitted@2:{}"}},
		{"array of objects", `new Foo(1, 2, [{ b: 'TLS_1_2' }, { b: 'x' }]);`,
			CheckArguments(two(), true, []string{"b"}, primitives), []string{"invalid@2:'x'"}},
		{"nested array of objects", `new Foo(1, 2, { a: [{ b: 'x' }, { b: 'TLS_1_2' }] });`,
			CheckArguments(two(), true, []string{"a", "b"}, primitives), []string{"invalid@2:'x'"}},
		{"unresolved spread is skipped", `new Foo(1, 2, { ...unknownThing });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), nil},
		{"invalid list", `new Foo(1, 2, { n: 80 });`,
			CheckArguments(two(), false, []string{"n"}, &ValuesByType{Primitives: &PrimitiveValues{Invalid: []any{80, 8080}}}),
			[]string{"invalid@2:80"}},
		{"invalid list without match", `new Foo(1, 2, { n: 443 });`,
			CheckArguments(two(), false, []string{"n"}, &ValuesByType{Primitives: &PrimitiveValues{Invalid: []any{80, 8080}}}), nil},
		{"booleans and null", `new Foo(1, 2, { a: true, b: null });`,
			CheckArguments(two(), false, []string{"a"}, &ValuesByType{Primitives: &PrimitiveValues{Invalid: []any{true}}}), []string{"invalid@2:true"}},
		{"case insensitive match", `new Foo(1, 2, { policy: 'tls_1_2' });`,
			CheckArguments(two(), true, []string{"policy"}, &ValuesByType{Primitives: &PrimitiveValues{Valid: []any{"TLS_1_2"}, CaseInsensitive: true}}), nil},
		{"case sensitive mismatch", `new Foo(1, 2, { policy: 'tls_1_2' });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"invalid@2:'tls_1_2'"}},
		{"regex literal matches nothing", `new Foo(1, 2, { policy: /x/ });`,
			CheckArguments(two(), true, []string{"policy"}, primitives), []string{"invalid@2:/x/"}},
		{"fqn invalid", "new Foo(1, 2, { e: Enum.BAD });",
			CheckArguments(two(), true, []string{"e"}, &ValuesByType{FQNs: &FQNValues{Invalid: []string{"lib.Enum.BAD"}}}), []string{"invalid@2:Enum.BAD"}},
		{"fqn invalid, not listed", "new Foo(1, 2, { e: Enum.GOOD });",
			CheckArguments(two(), true, []string{"e"}, &ValuesByType{FQNs: &FQNValues{Invalid: []string{"lib.Enum.BAD"}}}), nil},
		{"fqn valid list, dashes normalised", "new Foo(1, 2, { e: En_um.BAD });",
			CheckArguments(two(), true, []string{"e"}, &ValuesByType{FQNs: &FQNValues{Valid: []string{"lib.En-um.GOOD"}}}), []string{"invalid@2:En_um.BAD"}},
		{"fqn valid list matches, dashes normalised", "new Foo(1, 2, { e: En_um.GOOD });",
			CheckArguments(two(), true, []string{"e"}, &ValuesByType{FQNs: &FQNValues{Valid: []string{"lib.En-um.GOOD"}}}), nil},
		{"fqn valid list, value without name", "new Foo(1, 2, { e: 'x' });",
			CheckArguments(two(), true, []string{"e"}, &ValuesByType{FQNs: &FQNValues{Valid: []string{"lib.Enum.GOOD"}}}), []string{"invalid@2:'x'"}},
		{"custom checker", "new Foo(1, 2, { e: 'x' });",
			CheckArguments(two(), true, []string{"e"}, &ValuesByType{CustomChecker: func(_ rule.RuleContext, node *ast.Node) bool {
				return node.Kind == ast.KindStringLiteral
			}}), []string{"invalid@2:'x'"}},
		{"nil values only checks presence", "new Foo(1, 2, { e: 'x' });",
			CheckArguments(two(), true, []string{"e"}, nil), nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// `Foo` and `Enum` come from the lib import on line 1.
			assertResults(t, runRule(t, libImport+c.code, libRule(c.checker)), c.want)
		})
	}
}

func TestCheckArgumentsSilentGoOnly(t *testing.T) {
	primitives := &ValuesByType{Primitives: &PrimitiveValues{Valid: []any{"TLS_1_2"}}}
	var returned []string
	record := func(ctx rule.RuleContext, node *ast.Node, checker Checker) {
		if result := checker(ctx, node); result != nil {
			text := utils.TrimNodeTextRange(ctx.SourceFile, result)
			returned = append(returned, ctx.SourceFile.Text()[text.Pos():text.End()])
		} else {
			returned = append(returned, "<nil>")
		}
	}
	r := StaticTemplate("aws-test", []ConsumerEntry{{FQN: "lib.Foo", Consumer: NewConsumer(func(ctx rule.RuleContext, node *ast.Node) {
		record(ctx, node, CheckArguments(two(), true, []string{"policy"}, primitives, WithSilent()))
	})}})
	code := libImport + "new Foo();\nnew Foo(1, 2, { policy: 'TLS_1_2' });\nnew Foo(1, 2, { policy: 'x' });\nnew Foo(1, 2, {});"
	assertResults(t, runRule(t, code, r), nil)
	want := []string{"Foo", "<nil>", "'x'", "{}"}
	if len(returned) != len(want) {
		t.Fatalf("got %q, want %q", returned, want)
	}
	for i := range want {
		if returned[i] != want[i] {
			t.Errorf("silent result %d: got %q, want %q", i, returned[i], want[i])
		}
	}
}

func TestTemplateCallExpressionsGoOnly(t *testing.T) {
	calls := func(consumer Consumer) rule.Rule {
		consumer.CallExpression = func(ctx rule.RuleContext, node *ast.Node, fqn string) {
			ctx.ReportNode(node, rule.RuleMessage{Id: fqn})
		}
		return StaticTemplate("aws-test", []ConsumerEntry{{FQN: "a-b.Foo", Consumer: consumer}})
	}
	header := "import * as ab from 'a-b';\n"
	cases := []struct {
		name     string
		consumer Consumer
		code     string
		want     []string
	}{
		{"call needs the exact name", Consumer{}, "ab.Foo();\nab.Foo.bar();\nab.Other();",
			[]string{"a_b.Foo@2:ab.Foo()"}},
		{"function name", Consumer{FunctionName: "create"}, "ab.Foo.create();\nab.Foo();\nab.Foo.other();",
			[]string{"a_b.Foo.create@2:ab.Foo.create()"}},
		{"methods", Consumer{Methods: []string{"x", "y"}}, "ab.Foo();\nab.Foo.x();\nab.Foo.x.y();\nab.Foo.z();",
			[]string{"a_b.Foo@2:ab.Foo()", "a_b.Foo.x@3:ab.Foo.x()", "a_b.Foo.x.y@4:ab.Foo.x.y()"}},
		{"spread arguments are skipped", Consumer{}, "ab.Foo(...args);", nil},
		{"dynamic import is skipped", Consumer{}, "import('a-b');", nil},
		{"unresolved callee is skipped", Consumer{}, "unknownThing();", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertResults(t, runRule(t, header+c.code, calls(c.consumer)), c.want)
		})
	}
}

func TestTemplateNewAndCallGoOnly(t *testing.T) {
	r := StaticTemplate("aws-test", []ConsumerEntry{
		{FQN: "lib.Foo", Consumer: Consumer{
			NewExpression: func(ctx rule.RuleContext, node *ast.Node) { ctx.ReportNode(node, rule.RuleMessage{Id: "new1"}) },
			CallExpression: func(ctx rule.RuleContext, node *ast.Node, _ string) {
				ctx.ReportNode(node, rule.RuleMessage{Id: "call1"})
			},
		}},
		{FQN: "lib.Foo", Consumer: NewConsumer(func(ctx rule.RuleContext, node *ast.Node) {
			ctx.ReportNode(node, rule.RuleMessage{Id: "new2"})
		})},
	})
	// Entries run in the order given; a function consumer does not match a call.
	got := runRule(t, libImport+"new Foo();\nFoo();", r)
	assertResults(t, got, []string{"new1@2:new Foo()", "new2@2:new Foo()", "call1@3:Foo()"})
}

func TestTemplateFactoryGoOnly(t *testing.T) {
	runs := 0
	r := Template("aws-test", func(ctx rule.RuleContext) []ConsumerEntry {
		runs++
		return []ConsumerEntry{{FQN: "lib.Foo", Consumer: NewConsumer(func(ctx rule.RuleContext, node *ast.Node) {
			ctx.ReportNode(node, msgFound)
		})}}
	})
	if r.Name != "aws-test" {
		t.Errorf("name: %q", r.Name)
	}
	assertResults(t, runRule(t, libImport+"new Foo();\nnew Foo();", r), []string{"found@2:new Foo()", "found@3:new Foo()"})
	if runs != 1 {
		t.Errorf("factory ran %d times for one file, want 1", runs)
	}
}

func TestGetLiteralValueGoOnly(t *testing.T) {
	r := rule.Rule{Name: "x", Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
		return rule.RuleListeners{ast.KindNewExpression: func(node *ast.Node) {
			arg := node.Arguments()[0]
			if literal := GetLiteralValue(ctx, arg); literal != nil {
				ctx.ReportNode(literal, msgFound)
			}
		}}
	}}
	code := "const a = 'one';\nconst b = a;\nlet c = 1;\nc = 2;\nconst d = d;\n" +
		"new X('lit');\nnew X(b);\nnew X(c);\nnew X(d);\nnew X(('paren'));\nnew X({});\nnew X(unknownThing);"
	assertResults(t, runRule(t, code, r), []string{"found@6:'lit'", "found@1:'one'", "found@10:'paren'"})
}

func TestNormalizeFQNGoOnly(t *testing.T) {
	if got := NormalizeFQN("aws-cdk-lib.aws_sns-x.Topic"); got != "aws_cdk_lib.aws_sns_x.Topic" {
		t.Errorf("got %q", got)
	}
	if got := NormalizeFQN(""); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestIsMethodCallGoOnly(t *testing.T) {
	if !isMethodCall(Consumer{Methods: []string{"a"}}, "x.a.a", "x") {
		t.Error("x.a.a should match methods [a]")
	}
	if isMethodCall(Consumer{Methods: []string{"a"}}, "xy.a", "x") {
		t.Error("xy.a: the part after the prefix is 'y', not a listed method")
	}
	if !isMethodCall(Consumer{}, "x", "x") || isMethodCall(Consumer{}, "x.a", "x") {
		t.Error("no options: exact match only")
	}
}

func TestNewExpressionReachesCallExpressionGoOnly(t *testing.T) {
	r := StaticTemplate("aws-test", []ConsumerEntry{{FQN: "lib.Foo", Consumer: Consumer{
		FunctionName: "add",
		CallExpression: func(ctx rule.RuleContext, node *ast.Node, fqn string) {
			ctx.ReportNode(node, rule.RuleMessage{Id: fqn})
		},
		NewExpression: func(ctx rule.RuleContext, node *ast.Node) { ctx.ReportNode(node, rule.RuleMessage{Id: "new"}) },
	}}})
	got := runRule(t, libImport+"new Foo();\nnew Foo.add();\nFoo.add();\nnew Foo.other();", r)
	assertResults(t, got, []string{"new@2:new Foo()", "lib.Foo.add@3:new Foo.add()", "lib.Foo.add@4:Foo.add()"})
}

func TestCallConsumerGoOnly(t *testing.T) {
	primitives := &ValuesByType{Primitives: &PrimitiveValues{Valid: []any{"ok"}}}
	checker := CheckArguments(two(), true, []string{"p"}, primitives, WithPosition(0))
	r := StaticTemplate("aws-test", []ConsumerEntry{{FQN: "lib.Foo", Consumer: Consumer{
		FunctionName:   "make",
		CallExpression: checker.CallConsumer(),
	}}})
	got := runRule(t, libImport+"Foo.make({ p: 'bad' });\nFoo.make({ p: 'ok' });", r)
	assertResults(t, got, []string{"invalid@2:'bad'"})
}
