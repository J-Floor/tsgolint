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
// Go translation of SonarJS rules/S6351/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S6351/javascript
//
// DIVERGENCES:
//   - The TS rule reports raw messages; the Go rule uses the rule-local message ids
//     globalShadowed, extractRegex and differentInputs.
//   - Secondary locations ("Usage N") are labeled ranges, checked through the
//     snapshot; there is no sonar-runtime JSON message.
//   - 'Literal:exit' becomes the exit listener of KindRegularExpressionLiteral;
//     `regex.flags` is the text after the last `/` of the literal.
//   - 'MemberExpression:exit' only needs KindPropertyAccessExpression, because
//     isDotNotation rejects computed members. A JSX tag name `<re.lastIndex>` is an
//     ESTree JSXMemberExpression, so it is skipped.
//   - `getFlags(node)` is called without a context in TS (no variable lookup); Go
//     passes hasContext=false.
//   - A call such as `RegExp?.('a')` or `(a?.b).c` is wrapped in an ESTree
//     ChainExpression, so it is not matched where TS tests `type` of a child slot
//     (the `exec` receiver in checkWhileConditionRegex).
//   - The ESTree `functionLike` boundary of isWithinWhileCondition includes
//     MethodDefinition; a Go MethodDeclaration, accessor or constructor plays that
//     role, except that an object-literal method (an ESTree Property) only
//     bounds the walk through its body, parameters and decorators, not through its
//     computed key.
//   - The Map of invocations, keyed by variable, keeps insertion order in a slice
//     (TS Map iteration order).
//   - `sourceCode.getText(arg)` is the text of the unparenthesised argument node.
//   - Module-level state of the TS `create` (invocations, regexes, resets) lives in
//     local variables of Run.

package stateful_regex

import (
	"strconv"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/sonar/regex"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

type regexInfo struct {
	node  *ast.Node
	flags string
}

type invocationSet struct {
	variables []*sonar.Variable
	usages    map[*sonar.Variable][]*ast.Node
}

func buildGlobalShadowedMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "globalShadowed",
		Description: `Remove the 'g' flag from this regex as it is shadowed by the 'y' flag.`,
	}
}

func buildExtractRegexMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "extractRegex",
		Description: `Extract this regular expression to avoid infinite loop.`,
	}
}

func buildDifferentInputsMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "differentInputs",
		Description: `Remove the 'g' flag from this regex as it is used on different inputs.`,
	}
}

var StatefulRegexRule = rule.Rule{
	Name: "stateful-regex",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		invocations := invocationSet{usages: map[*sonar.Variable][]*ast.Node{}}
		var regexes []regexInfo
		resets := map[*sonar.Variable]bool{}

		onCallExpression := func(node *ast.Node) {
			callExpr := node
			extractRegex(callExpr, &regexes)
			extractRegexInvocation(callExpr, regexes, &invocations, ctx)
			checkWhileConditionRegex(callExpr, ctx)
		}

		return rule.RuleListeners{
			rule.ListenerOnExit(ast.KindRegularExpressionLiteral): func(node *ast.Node) {
				extractRegex(node, &regexes)
			},
			rule.ListenerOnExit(ast.KindCallExpression): onCallExpression,
			rule.ListenerOnExit(ast.KindPropertyAccessExpression): func(node *ast.Node) {
				if ast.IsJsxTagName(node) {
					return
				}
				extractResetRegex(node, regexes, resets, ctx)
			},
			rule.ListenerOnExit(ast.KindNewExpression): func(node *ast.Node) {
				extractRegex(node, &regexes)
			},
			rule.ListenerOnExit(ast.KindEndOfFile): func(node *ast.Node) {
				for _, r := range regexes {
					checkGlobalStickyRegex(r, ctx)
				}
				for _, variable := range invocations.variables {
					checkMultipleInputsRegex(variable, invocations.usages[variable], resets, ctx)
				}
			},
		}
	},
}

func regexLiteralFlags(node *ast.Node) string {
	text := node.Text()
	return text[strings.LastIndex(text, "/")+1:]
}

func extractRegex(node *ast.Node, acc *[]regexInfo) {
	if sonar.IsRegexLiteral(node) {
		*acc = append(*acc, regexInfo{node: node, flags: regexLiteralFlags(node)})
	} else if regex.IsRegExpConstructor(node) {
		flags, _ := regex.GetFlags(node, rule.RuleContext{}, false)
		*acc = append(*acc, regexInfo{node: node, flags: flags})
	}
}

func extractRegexInvocation(
	callExpr *ast.Node,
	regexes []regexInfo,
	invocations *invocationSet,
	ctx rule.RuleContext,
) {
	if sonar.IsCallingMethod(callExpr, 1, "exec", "test") &&
		sonar.MemberObject(sonar.Callee(callExpr)).Kind == ast.KindIdentifier {
		object := sonar.MemberObject(sonar.Callee(callExpr))
		variable := sonar.GetVariableFromName(ctx, object.Text(), callExpr)
		if variable != nil {
			value := sonar.GetUniqueWriteUsage(ctx, variable.Name, callExpr)
			if r := findRegex(regexes, value); r != nil && strings.Contains(r.flags, "g") {
				if usages, ok := invocations.usages[variable]; ok {
					invocations.usages[variable] = append(usages, callExpr)
				} else {
					invocations.variables = append(invocations.variables, variable)
					invocations.usages[variable] = []*ast.Node{callExpr}
				}
			}
		}
	}
}

func findRegex(regexes []regexInfo, value *ast.Node) *regexInfo {
	if value == nil {
		return nil
	}
	for i := range regexes {
		if regexes[i].node == value {
			return &regexes[i]
		}
	}
	return nil
}

func extractResetRegex(
	node *ast.Node,
	regexes []regexInfo,
	resets map[*sonar.Variable]bool,
	ctx rule.RuleContext,
) {
	/* RegExp.prototype.lastIndex = ... */
	if sonar.IsDotNotation(node) &&
		sonar.MemberObject(node).Kind == ast.KindIdentifier &&
		sonar.MemberProperty(node).Text() == "lastIndex" {
		parent := sonar.GetParent(ctx, node)
		if parent != nil && sonar.IsAssignmentExpression(parent) &&
			sonar.Unparen(parent.AsBinaryExpression().Left) == node {
			name := sonar.MemberObject(node).Text()
			variable := sonar.GetVariableFromName(ctx, name, node)
			if variable != nil {
				value := sonar.GetUniqueWriteUsage(ctx, variable.Name, node)
				if findRegex(regexes, value) != nil {
					resets[variable] = true
				}
			}
		}
	}
}

func checkWhileConditionRegex(callExpr *ast.Node, ctx rule.RuleContext) {
	/* RegExp.prototype.exec() within while conditions */
	if sonar.IsMethodCall(callExpr) {
		callee := sonar.Callee(callExpr)
		object := sonar.MemberObject(callee)
		property := sonar.MemberProperty(callee)
		if (sonar.IsRegexLiteral(object) ||
			(!sonar.HasChainExpressionParent(object) && regex.IsRegExpConstructor(object))) &&
			property.Text() == "exec" {
			var flags string
			var ok bool
			if sonar.IsRegexLiteral(object) {
				flags, ok = regexLiteralFlags(object), true
			} else {
				flags, ok = regex.GetFlags(object, ctx, false)
			}
			if ok && strings.Contains(flags, "g") && isWithinWhileCondition(callExpr, ctx) {
				ctx.ReportNode(object, buildExtractRegexMessage())
			}
		}
	}
}

func checkGlobalStickyRegex(r regexInfo, ctx rule.RuleContext) {
	/* RegExp with `g` and `y` flags */
	if strings.Contains(r.flags, "g") && strings.Contains(r.flags, "y") {
		ctx.ReportNode(r.node, buildGlobalShadowedMessage())
	}
}

func checkMultipleInputsRegex(
	variable *sonar.Variable,
	usages []*ast.Node,
	resets map[*sonar.Variable]bool,
	ctx rule.RuleContext,
) {
	/* RegExp.prototype.exec(input) / RegExp.prototype.test(input) */
	if !resets[variable] {
		var definition *sonar.Definition
		for _, def := range variable.Defs {
			if def.Type == sonar.DefinitionTypeVariable && sonar.Init(def.Node) != nil {
				definition = def
				break
			}
		}
		uniqueInputs := map[string]bool{}
		for _, callExpr := range usages {
			arg := sonar.Unparen(callExpr.Arguments()[0])
			r := utils.TrimNodeTextRange(ctx.SourceFile, arg)
			uniqueInputs[ctx.SourceFile.Text()[r.Pos():r.End()]] = true
		}
		regexReset := uniqueInputs[`''`] || uniqueInputs[`""`]
		if definition != nil && len(uniqueInputs) > 1 && !regexReset {
			pattern := sonar.Init(definition.Node)
			secondaryLocations := make([]sonar.IssueLocation, 0, len(usages))
			for idx, node := range usages {
				secondaryLocations = append(secondaryLocations,
					sonar.ToSecondaryLocation(ctx.SourceFile, node, "Usage "+strconv.Itoa(idx+1)))
			}
			sonar.Report(
				ctx,
				sonar.ReportDescriptor{
					Message: buildDifferentInputsMessage(),
					Node:    pattern,
				},
				secondaryLocations,
			)
		}
	}
}

func isWithinWhileCondition(node *ast.Node, ctx rule.RuleContext) bool {
	child := node
	for parent := sonar.GetParent(ctx, node); parent != nil; parent = sonar.GetParent(ctx, parent) {
		if isFunctionLike(parent, child) {
			break
		}
		if parent.Kind == ast.KindWhileStatement || parent.Kind == ast.KindDoStatement {
			return sonar.Unparen(parent.Expression()) == child
		}
		child = parent
	}
	return false
}

// isFunctionLike is `functionLike.has(parent.type)` for the ESTree ancestor of
// child: FunctionDeclaration, FunctionExpression, ArrowFunctionExpression and
// MethodDefinition.
func isFunctionLike(parent *ast.Node, child *ast.Node) bool {
	switch parent.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction:
		return true
	case ast.KindConstructor:
		return true
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		if parent.Parent != nil && parent.Parent.Kind == ast.KindObjectLiteralExpression {
			// ESTree Property: only the value FunctionExpression is function-like
			return child != parent.Name() && child.Kind != ast.KindDecorator
		}
		return true
	}
	return false
}
