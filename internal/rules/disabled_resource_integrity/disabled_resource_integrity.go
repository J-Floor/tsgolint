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
// Go translation of SonarJS rules/S5725/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5725/javascript
//
// DIVERGENCES:
//   - SEMVER_PATH_REGEX and ALIAS_PATH_REGEX end with the lookahead
//     `(?=[/?#]|$)`, which RE2 does not support. The rule only calls `.test()`,
//     so the lookahead is replaced by the consuming group `(?:[/?#]|$)`: a match
//     exists with one form exactly when it exists with the other. `\d` is ASCII
//     in both engines (no `u` flag), and `[^/@]` matches line terminators in both.
//   - tsgolint always has type information. The SonarJS case "No issues without
//     types" (DefaultParserRuleTester) is kept as a skipped case in the Go test.
//   - ESTree ChainExpression has no TS node. The init `a?.b()`, the callee of
//     `(document?.createElement)(x)` and the parent of `s?.src` / `s?.crossOrigin`
//     are ChainExpressions in ESTree; the Go code detects them with
//     sonar.HasChainExpressionParent so that the type checks give the TS result.
//   - The scope of a top-level declaration is the module scope (the sonar scope
//     model treats every file as a module); ESLint uses the global scope for a
//     script. Both contain the declared variable, so the result is the same.

package disabled_resource_integrity

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// Matches a path segment with a semantic version (e.g. /3.7.1/, /v5.3.0/, /1.2/, /3.7.1-rc.1/)
// or a package@version alias (e.g. /jquery@3.7.1/, /bootstrap@5.3.0, /react@19.0.0-rc.1/).
// Prerelease identifiers (e.g. -rc.1, -beta.3) are included.
// The lookahead allows the version to be the last path segment (no trailing slash required).
// (Go: the lookahead `(?=[/?#]|$)` is written as the consuming group `(?:[/?#]|$)`;
// equivalent for a match-anywhere test.)
var semverPathRegex = regexp.MustCompile(`/v?\d+\.\d+(?:\.\d+)?(?:-[a-zA-Z0-9][a-zA-Z0-9.-]*)?(?:[/?#]|$)`)
var aliasPathRegex = regexp.MustCompile(`/[^/@]*@[\d.]+(?:-[a-zA-Z0-9][a-zA-Z0-9.-]*)?(?:[/?#]|$)`)

func buildMissingBothMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingBoth",
		Description: `Add integrity and crossorigin="anonymous" attributes to this element to enforce integrity checks.`,
	}
}

func buildMissingIntegrityMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingIntegrity",
		Description: "Add an integrity attribute to this element to enforce integrity checks.",
	}
}

func buildMissingCrossOriginMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingCrossOrigin",
		Description: `Add a crossorigin="anonymous" attribute to this element to enforce integrity checks.`,
	}
}

var DisabledResourceIntegrityRule = rule.Rule{
	Name: "disabled-resource-integrity",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		if !sonar.IsRequiredParserServices(ctx) {
			return rule.RuleListeners{}
		}

		return rule.RuleListeners{
			// 'VariableDeclarator[init.type="CallExpression"]'
			ast.KindVariableDeclaration: func(node *ast.Node) {
				callExpression := sonar.Init(node)
				// ESTree: `import(x)` is an ImportExpression and `a?.b()` a ChainExpression.
				if callExpression == nil || callExpression.Kind != ast.KindCallExpression ||
					callExpression.Expression().Kind == ast.KindImportKeyword ||
					sonar.HasChainExpressionParent(callExpression) {
					return
				}
				variableDeclarator := node
				left := variableDeclarator.Name()
				callee := sonar.Callee(callExpression)
				if left == nil || left.Kind != ast.KindIdentifier {
					return
				}
				// ESTree: the callee of `(document?.createElement)(x)` is a ChainExpression.
				if !sonar.IsMemberExpression(callee) || sonar.HasChainExpressionParent(callee) {
					return
				}
				typeName := sonar.GetTypeAsString(ctx, left)
				if !sonar.IsIdentifier(sonar.MemberObject(callee), "document") ||
					!sonar.IsIdentifier(sonar.MemberProperty(callee), "createElement") ||
					typeName != "HTMLScriptElement" {
					return
				}
				scope := sonar.GetScope(ctx, node)
				assignedVariable := scope.FindVariable(left.Text())
				if assignedVariable == nil {
					return
				}
				if message, ok := shouldReport(assignedVariable); ok {
					ctx.ReportNode(variableDeclarator, message)
				}
			},
		}
	},
}

// memberPropertyIsIdentifier is `memberExpression.property.type === 'Identifier' &&
// memberExpression.property.name === name`.
func memberPropertyIsIdentifier(memberExpression *ast.Node, name string) bool {
	return sonar.IsIdentifier(sonar.MemberProperty(memberExpression), name)
}

// assignmentRight is `(memberExpression.parent as AssignmentExpression).right`.
func assignmentRight(memberExpression *ast.Node) *ast.Node {
	return sonar.Unparen(sonar.ESTreeParent(memberExpression).AsBinaryExpression().Right)
}

func isIntegrityAssignment(memberExpression *ast.Node) bool {
	if !sonar.IsMemberExpression(memberExpression) {
		return false
	}
	return memberPropertyIsIdentifier(memberExpression, "integrity")
}

func isCrossOriginAssignment(memberExpression *ast.Node) bool {
	if !sonar.IsMemberExpression(memberExpression) {
		return false
	}
	if !memberPropertyIsIdentifier(memberExpression, "crossOrigin") {
		return false
	}
	// ESTree: the parent of `s?.crossOrigin` (as in `x = s?.crossOrigin`) is a ChainExpression.
	return !sonar.HasChainExpressionParent(memberExpression) &&
		sonar.IsAssignmentExpression(sonar.ESTreeParent(memberExpression))
}

func isCrossOriginAnonymousAssignment(memberExpression *ast.Node) bool {
	if !isCrossOriginAssignment(memberExpression) {
		return false
	}
	right := assignmentRight(memberExpression)
	return sonar.IsLiteral(right) && right.Kind == ast.KindStringLiteral && right.Text() == "anonymous"
}

// Returns true when crossOrigin is assigned a non-literal value that cannot be statically
// resolved — we treat this conservatively as potentially "anonymous" to avoid false positives.
func isCrossOriginUnresolvedAssignment(memberExpression *ast.Node) bool {
	if !isCrossOriginAssignment(memberExpression) {
		return false
	}
	right := assignmentRight(memberExpression)
	return !sonar.IsLiteral(right)
}

func isSrcAssignment(memberExpression *ast.Node) bool {
	if !sonar.IsMemberExpression(memberExpression) {
		return false
	}
	if !memberPropertyIsIdentifier(memberExpression, "src") {
		return false
	}
	// ESTree: the parent of `s?.src` (as in `x = s?.src`) is a ChainExpression.
	if sonar.HasChainExpressionParent(memberExpression) {
		return false
	}
	assignmentExpression := sonar.ESTreeParent(memberExpression)
	return sonar.IsAssignmentExpression(assignmentExpression)
}

func isVersionedRemoteUrl(memberExpression *ast.Node) bool {
	if !isSrcAssignment(memberExpression) {
		return false
	}
	right := assignmentRight(memberExpression)
	if !sonar.IsLiteral(right) || right.Kind != ast.KindStringLiteral {
		return false
	}
	url := right.Text()
	return (strings.HasPrefix(url, "http") || strings.HasPrefix(url, "//")) &&
		(semverPathRegex.MatchString(url) || aliasPathRegex.MatchString(url))
}

func shouldReport(assignedVariable *sonar.Variable) (rule.RuleMessage, bool) {
	nbSrcAssignment := 0
	hasVersionedRemoteUrl := false
	hasIntegrityAssignment := false
	hasCrossOriginAnonymous := false
	hasCrossOriginUnresolved := false
	for _, ref := range assignedVariable.References {
		parentNode := sonar.ESTreeParent(ref.Identifier)
		if parentNode == nil {
			continue
		}
		if isSrcAssignment(parentNode) {
			nbSrcAssignment++
		}
		hasVersionedRemoteUrl = hasVersionedRemoteUrl || isVersionedRemoteUrl(parentNode)
		hasIntegrityAssignment = hasIntegrityAssignment || isIntegrityAssignment(parentNode)
		// Overwrite on each crossOrigin assignment so the last assignment wins.
		// Using || would make an earlier "anonymous" mask a later "use-credentials".
		if isCrossOriginAnonymousAssignment(parentNode) {
			hasCrossOriginAnonymous = true
			hasCrossOriginUnresolved = false
		} else if isCrossOriginUnresolvedAssignment(parentNode) {
			hasCrossOriginAnonymous = false
			hasCrossOriginUnresolved = true
		} else if isCrossOriginAssignment(parentNode) {
			hasCrossOriginAnonymous = false
			hasCrossOriginUnresolved = false
		}
	}
	if nbSrcAssignment != 1 || !hasVersionedRemoteUrl {
		return rule.RuleMessage{}, false
	}
	crossOriginOk := hasCrossOriginAnonymous || hasCrossOriginUnresolved
	if !hasIntegrityAssignment && !crossOriginOk {
		return buildMissingBothMessage(), true
	}
	if !hasIntegrityAssignment {
		return buildMissingIntegrityMessage(), true
	}
	if !crossOriginOk {
		return buildMissingCrossOriginMessage(), true
	}
	return rule.RuleMessage{}, false
}
