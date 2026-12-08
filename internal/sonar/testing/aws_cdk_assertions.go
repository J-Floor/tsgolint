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
// Go translation of SonarJS rules/helpers/testing/assertions-aws-cdk.ts (master @ 7d097df4).
//
// Ported symbols: isAssertion (unexported: ASSERTIONS_MODULE,
// TEMPLATE_ASSERTION_METHOD_NAMES, ASSERTION_METHODS_BY_FACTORY, isFQNAssertion).
// Not ported: isTSAssertion, isTSAssertionWithAssignmentFallback (no caller: only
// reachable through isTypeScriptAssertionEvidence).
//
// DIVERGENCES:
//   - Named AwsCdkIsAssertion (flat package namespace).
//   - `fqn.slice(0, lastDot)` with lastDot === -1 (no dot) cannot match a factory key,
//     which always contains a dot, so the Go code returns false there.
//   - `node.type === 'CallExpression'` is isCallNode (the node is a listener node).

package sonartesting

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

var awsCdkTemplateAssertionMethodNames = []string{
	"resourceCountIs",
	"resourcePropertiesCountIs",
	"hasResourceProperties",
	"hasResource",
	"allResources",
	"allResourcesProperties",
	"hasParameter",
	"hasOutput",
	"hasMapping",
	"hasCondition",
	"templateMatches",
}

// awsCdkAssertionMethodsByFactory is read-only.
var awsCdkAssertionMethodsByFactory = map[string][]string{
	"aws-cdk-lib.assertions.Template.fromStack":    awsCdkTemplateAssertionMethodNames,
	"aws-cdk-lib.assertions.Template.fromJSON":     awsCdkTemplateAssertionMethodNames,
	"aws-cdk-lib.assertions.Template.fromString":   awsCdkTemplateAssertionMethodNames,
	"aws-cdk-lib.assertions.Annotations.fromStack": {"hasError", "hasNoError", "hasWarning", "hasNoWarning", "hasInfo", "hasNoInfo"},
	"aws-cdk-lib.assertions.Tags.fromStack":        {"hasValues", "hasNone"},
}

// AwsCdkIsAssertion is the Go form of `isAssertion(context, node)` of
// assertions-aws-cdk.ts.
func AwsCdkIsAssertion(ctx rule.RuleContext, node *ast.Node) bool {
	if !isCallNode(node) {
		return false
	}
	fqn, ok := sonar.GetFullyQualifiedName(ctx, node)
	return ok && isAwsCdkFQNAssertion(fqn)
}

func isAwsCdkFQNAssertion(fqn string) bool {
	normalized := strings.ReplaceAll(fqn, "/", ".")
	lastDot := strings.LastIndex(normalized, ".")
	if lastDot < 0 {
		return false
	}
	factory := normalized[:lastDot]
	method := normalized[lastDot+1:]
	for _, name := range awsCdkAssertionMethodsByFactory[factory] {
		if name == method {
			return true
		}
	}
	return false
}
