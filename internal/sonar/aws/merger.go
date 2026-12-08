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
// Go translation of SonarJS rules/helpers/decorators/merger.ts (master @ 7d097df4).
//
// Ported symbols: mergeRules (as MergeListeners), mergeListeners (internal). Go-only
// addition: MergeRules, the rule-level form that the consuming rules (S4423, S5332)
// use in place of `create(context) { return mergeRules(a.create(context), b.create(context)); }`.
//
// Shape: a tsgolint rule.Rule is `Run(ctx, options) rule.RuleListeners`, where the
// listeners are a map from node kind to one callback. MergeRules returns a rule.Rule
// whose Run calls the Run of every merged rule with the same ctx and options, then
// combines the maps with MergeListeners: for each kind, one callback that calls every
// callback registered for that kind, in the order the rules were given. A kind
// registered by one rule only keeps that rule's callback unchanged.
//
// DIVERGENCES:
//   - TS `mergeRules` takes ESLint listener objects (the result of `rule.create(ctx)`);
//     its Go form is MergeListeners. The ESLint selector string keys (`'A, B'`,
//     `'CallExpression:exit'`) are node kinds in Go (rule.ListenerOnExit(kind) for the
//     exit variants), so two rules share a listener exactly when they register the
//     same ast.Kind key.
//   - Rule `meta` does not exist in a Go rule: the TS consumers merge `meta.messages`
//     by hand (`{ ...a.meta.messages, ...b.meta.messages }`), but a Go rule passes the
//     rule.RuleMessage to each report, so there is nothing to merge. The merged rule has
//     the name given by the caller.
//   - Every merged Run is called once per file with the caller's options; a listener
//     map that is nil is skipped.

package aws

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// MergeListeners is the Go form of `mergeRules(...rules)`: it merges listener maps. For
// each node kind, the merged callback calls every callback registered for the kind, in
// argument order.
func MergeListeners(listeners ...rule.RuleListeners) rule.RuleListeners {
	byKind := map[ast.Kind][]func(node *ast.Node){}
	var kinds []ast.Kind
	for _, set := range listeners {
		for kind, listener := range set {
			if listener == nil {
				continue
			}
			if _, ok := byKind[kind]; !ok {
				kinds = append(kinds, kind)
			}
			byKind[kind] = append(byKind[kind], listener)
		}
	}
	merged := make(rule.RuleListeners, len(kinds))
	for _, kind := range kinds {
		merged[kind] = mergeCallbacks(byKind[kind])
	}
	return merged
}

func mergeCallbacks(callbacks []func(node *ast.Node)) func(node *ast.Node) {
	if len(callbacks) == 1 {
		return callbacks[0]
	}
	return func(node *ast.Node) {
		for _, callback := range callbacks {
			callback(node)
		}
	}
}

// MergeRules returns a rule named name that runs all the given rules together on the
// same file: see the file comment for the exact shape.
func MergeRules(name string, rules ...rule.Rule) rule.Rule {
	return rule.Rule{
		Name: name,
		Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
			listeners := make([]rule.RuleListeners, len(rules))
			for i, r := range rules {
				listeners[i] = r.Run(ctx, options)
			}
			return MergeListeners(listeners...)
		},
	}
}
