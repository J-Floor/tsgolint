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
// Go translation of SonarJS rules/S5148/rule.ts (master @ 7d097df4).
// https://sonarsource.github.io/rspec/#/rspec/S5148/javascript
//
// DIVERGENCES:
//   - Type information is always available under tsgolint; the TS rule has no
//     parser-services guard, so none is written here.
//   - ESTree has no ParenthesizedExpression. The callee object, the property and
//     the arguments are read through sonar.MemberObject / sonar.MemberProperty /
//     sonar.GetValueOfExpression, which unparenthesise them.
//   - `window?.open(url)` is still a CallExpression in ESTree (the ChainExpression
//     wraps it), so it is checked. `(window?.open)(url)` is a callee ChainExpression
//     in ESTree, so sonar.IsMethodCall rejects it, as in the TS.
//   - `import(...)` is an ESTree ImportExpression, not a CallExpression: skipped.
//   - As in the TS, isThisWindow and the window identifier test do not check
//     `computed`: `this[window]` matches the same way `this.window` does.
//   - The report is on the `open` property node, as in the TS (`node: property`).
//   - The TS `extractString` returns `undefined` for a non-string or unresolved
//     value. That is modelled as (string, false); `stringOrNothing?.includes(...)`
//     yielding undefined is treated as "no required option", as in `!undefined`.

package link_with_target_blank

import (
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

const (
	requiredOption      = "noopener"
	requiredOptionIndex = 2
	urlIndex            = 0
)

func buildMissingNoopenerMessage() rule.RuleMessage {
	return rule.RuleMessage{
		Id:          "missingNoopener",
		Description: "Make sure not using \"noopener\" is safe here.",
	}
}

var LinkWithTargetBlankRule = rule.Rule{
	Name: "link-with-target-blank",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		return rule.RuleListeners{
			ast.KindCallExpression: func(node *ast.Node) {
				if node.Expression().Kind == ast.KindImportKeyword {
					// ESTree ImportExpression, not a CallExpression
					return
				}
				if !sonar.IsMethodCall(node) {
					return
				}
				callee := sonar.Callee(node)
				object := sonar.MemberObject(callee)
				property := sonar.MemberProperty(callee)

				isWindowOpen := sonar.IsIdentifier(property, "open") &&
					(sonar.IsIdentifier(object, "window") || isThisWindow(object))

				if !isWindowOpen {
					return
				}

				args := node.Arguments()
				hasHttpUrl := urlIndex < len(args) && isHttpUrl(ctx, args[urlIndex])
				if !hasHttpUrl {
					return
				}

				if len(args) <= requiredOptionIndex || !hasRequiredOption(ctx, args[requiredOptionIndex]) {
					ctx.ReportNode(property, buildMissingNoopenerMessage())
				}
			},
		}
	},
}

// isThisWindow is `node.type === 'MemberExpression' && node.object.type === 'ThisExpression'
// && isIdentifier(node.property, 'window')`.
func isThisWindow(node *ast.Node) bool {
	return sonar.IsMemberExpression(node) &&
		sonar.MemberObject(node).Kind == ast.KindThisKeyword &&
		sonar.IsIdentifier(sonar.MemberProperty(node), "window")
}

// hasRequiredOption is `extractString(...)?.includes(REQUIRED_OPTION)`; an
// undefined string gives no required option.
func hasRequiredOption(ctx rule.RuleContext, argument *ast.Node) bool {
	stringOrNothing, ok := extractString(ctx, argument)
	return ok && strings.Contains(stringOrNothing, requiredOption)
}

func isHttpUrl(ctx rule.RuleContext, argument *ast.Node) bool {
	stringOrNothing, ok := extractString(ctx, argument)
	return ok &&
		(strings.HasPrefix(stringOrNothing, "http://") || strings.HasPrefix(stringOrNothing, "https://"))
}

// extractString is `getValueOfExpression(context, node, 'Literal')` narrowed to a
// string literal; ok is false where the TS returns undefined.
func extractString(ctx rule.RuleContext, node *ast.Node) (string, bool) {
	literalNodeOrNothing := sonar.GetValueOfExpression(ctx, node, sonar.IsLiteral, false)
	if literalNodeOrNothing == nil || !sonar.IsStringLiteral(literalNodeOrNothing) {
		return "", false
	}
	return literalNodeOrNothing.Text(), true
}
