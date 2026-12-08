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
// Go translation of the use of mergeRules (SonarJS rules/helpers/decorators/merger.ts,
// master @ 7d097df4) by rules/S4423/rule.ts and rules/S5332/rule.ts. SonarJS has no unit
// test for mergeRules itself (packages/analysis/tests/jsts/rules/helpers/decorators
// holds interceptor.test.ts only), so every test here is Go-only.
//
// DIVERGENCES:
//   - See merger.go: the TS merges ESLint listener objects; Go merges
//     rule.RuleListeners keyed by ast.Kind.

package aws

import (
	"testing"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

func recorder(log *[]string, name string, kinds ...ast.Kind) rule.Rule {
	return rule.Rule{Name: name, Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		listeners := rule.RuleListeners{}
		for _, kind := range kinds {
			listeners[kind] = func(node *ast.Node) {
				*log = append(*log, name+":"+node.Kind.String())
			}
		}
		return listeners
	}}
}

func TestMergeRulesGoOnly(t *testing.T) {
	var log []string
	merged := MergeRules("merged",
		recorder(&log, "a", ast.KindNewExpression, ast.KindCallExpression),
		recorder(&log, "b", ast.KindNewExpression),
		recorder(&log, "c", ast.KindNewExpression, ast.KindIdentifier),
	)
	if merged.Name != "merged" {
		t.Errorf("name %q", merged.Name)
	}
	runRule(t, "new Foo();\nbar();", merged)
	// Per node, the listeners of a kind run in rule order. `new Foo()` is visited once
	// for NewExpression; the identifiers Foo and bar only reach c; `bar()` only reaches a.
	count := map[string]int{}
	for _, entry := range log {
		count[entry]++
	}
	if count["a:KindNewExpression"] != 1 || count["b:KindNewExpression"] != 1 || count["c:KindNewExpression"] != 1 {
		t.Errorf("NewExpression listeners: %v", log)
	}
	if count["a:KindCallExpression"] != 1 || count["b:KindCallExpression"] != 0 {
		t.Errorf("CallExpression listeners: %v", log)
	}
	if count["c:KindIdentifier"] != 2 {
		t.Errorf("Identifier listeners: %v", log)
	}
	order := []string{}
	for _, entry := range log {
		if entry == "a:KindNewExpression" || entry == "b:KindNewExpression" || entry == "c:KindNewExpression" {
			order = append(order, entry)
		}
	}
	want := []string{"a:KindNewExpression", "b:KindNewExpression", "c:KindNewExpression"}
	for i := range want {
		if i >= len(order) || order[i] != want[i] {
			t.Fatalf("order %v, want %v", order, want)
		}
	}
}

func TestMergeListenersGoOnly(t *testing.T) {
	if got := MergeListeners(); len(got) != 0 {
		t.Errorf("empty merge: %v", got)
	}
	calls := 0
	only := func(*ast.Node) { calls++ }
	got := MergeListeners(rule.RuleListeners{ast.KindIdentifier: only}, nil, rule.RuleListeners{ast.KindIdentifier: nil})
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	got[ast.KindIdentifier](nil)
	if calls != 1 {
		t.Errorf("calls %d", calls)
	}
}

func TestMergeRulesPassesContextAndOptionsGoOnly(t *testing.T) {
	var seen []any
	r := rule.Rule{Name: "r", Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		seen = append(seen, options)
		return nil
	}}
	merged := MergeRules("m", r, r)
	merged.Run(rule.RuleContext{}, "opts")
	if len(seen) != 2 || seen[0] != "opts" || seen[1] != "opts" {
		t.Errorf("options seen: %v", seen)
	}
}

// Two rules that report on the same node: S4423 / S5332 style (a library rule and an AWS
// template rule merged), checking both listeners fire for a shared kind.
func TestMergeRulesWithTemplateGoOnly(t *testing.T) {
	library := rule.Rule{Name: "lib", Run: func(ctx rule.RuleContext, _ any) rule.RuleListeners {
		return rule.RuleListeners{ast.KindNewExpression: func(node *ast.Node) { ctx.ReportNode(node, rule.RuleMessage{Id: "library"}) }}
	}}
	merged := MergeRules("merged", library, foundRule())
	got := runRule(t, "import { Class } from 'aws-cdk-lib/aws-module';\nnew Class();", merged)
	assertResults(t, got, []string{"library@2:new Class()", "found@2:new Class()"})
}
