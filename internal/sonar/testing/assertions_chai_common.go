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
// Go translation of SonarJS rules/helpers/assertions-chai-common.ts at commit 7d097df4.
// Ported symbols (unexported): ChaiPredicate (as AssertionPredicate),
// getChaiPropertyPredicate, getArgumentAtIndex.
//
// DIVERGENCES:
//   - getArgumentAtIndex returns the argument without its parentheses (ESTree has
//     none), so report ranges and identity comparisons match ESTree.

package sonartesting

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// chaiPredicate is a `{ predicate, negated }` pair.
type chaiPredicate struct {
	predicate AssertionPredicate
	negated   bool
}

func getChaiPropertyPredicate(name string) *chaiPredicate {
	switch name {
	case "ok":
		return &chaiPredicate{predicate: PredicateTruthy, negated: false}
	// chai's `.true`/`.false` are strict (`=== true`/`=== false`), unlike `.ok`, which accepts
	// any truthy/falsy value
	case "true":
		return &chaiPredicate{predicate: PredicateTrue, negated: false}
	case "false":
		return &chaiPredicate{predicate: PredicateFalse, negated: false}
	case "null":
		return &chaiPredicate{predicate: PredicateNull, negated: false}
	case "undefined":
		return &chaiPredicate{predicate: PredicateUndefined, negated: false}
	// chai's `.exist` is stricter than "defined": it requires not-null AND not-undefined
	case "exist", "exists":
		return &chaiPredicate{predicate: PredicateExists, negated: false}
	default:
		return nil
	}
}

// getArgumentAtIndex is `node.arguments[index]`, or nil when it is missing or a
// SpreadElement.
func getArgumentAtIndex(node *ast.Node, index int) *ast.Node {
	arguments := node.Arguments()
	if index < 0 || index >= len(arguments) {
		return nil
	}
	argument := arguments[index]
	if argument == nil || argument.Kind == ast.KindSpreadElement {
		return nil
	}
	return sonar.Unparen(argument)
}
