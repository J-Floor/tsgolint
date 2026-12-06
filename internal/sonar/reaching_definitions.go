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
// Go translation of SonarJS rules/helpers/reaching-definitions.ts (master @ 7d097df4).
// Ported symbols: getVariableFromIdentifier. The reaching-definitions dataflow
// (ReachingDefinitions, reachingDefinitions, resolveAssignedValues, Values) is not
// reached by the ported rules and is not ported.
//
// DIVERGENCES:
//   - getVariableFromIdentifier returns nil for a nil scope (the TS code throws)
//     and for a node that is not an Identifier (TS: `identifier.name` is
//     undefined and matches no variable; a PrivateIdentifier's ESTree name
//     without `#` is not looked up). Scope-model differences are listed in
//     scope.go.

package sonar

import (
	"github.com/microsoft/typescript-go/shim/ast"
)

// GetVariableFromIdentifier is the Go form of
// `getVariableFromIdentifier(identifier, scope)`: looks in scope, then only in
// scope.Upper (not the whole chain).
func GetVariableFromIdentifier(identifier *ast.Node, scope *Scope) *Variable {
	// TS reads `identifier.name`: undefined for a node that is not an Identifier,
	// which matches no variable. Node.Text would panic or return a literal's value.
	if identifier == nil || identifier.Kind != ast.KindIdentifier || scope == nil {
		return nil
	}
	name := identifier.Text()
	variable := scope.FindVariable(name)
	if variable == nil && scope.Upper != nil {
		variable = scope.Upper.FindVariable(name)
	}
	return variable
}
