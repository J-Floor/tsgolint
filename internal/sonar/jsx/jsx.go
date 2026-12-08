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
// Go translation of SonarJS rules/helpers/jsx.ts (master @ 7d097df4).
//
// Ported symbols: getJsxShortCircuitNodes (GetJsxShortCircuitNodes),
// someRenderedJsxDescendant (SomeRenderedJsxDescendant), getConditionalBranchRoot
// (GetConditionalBranchRoot), isArgumentOfRenderingCall (IsArgumentOfRenderingCall),
// isJsxIdentifierNamed (IsJsxIdentifierNamed), isJsxElementNamed
// (IsJsxElementNamed), getStaticText (GetStaticText); private: flattenJsxShortCircuitNodes,
// renderedChildPositions, exclusiveBranchesOf, renderedLogicalExpressionPositions,
// isArrayElement, isRenderingCallback, isRenderingArrayMappingCall. Consumers among
// S1101, S5256, S5257, S5260: GetConditionalBranchRoot, IsArgumentOfRenderingCall
// and GetStaticText (S1101); the other symbols have no consumer among those four rules.
//
// The file also holds the Go-only adapters between the ESTree JSX nodes and
// typescript-go (OpeningElement, Attributes, Children, ...).
//
// DIVERGENCES:
//   - ESTree JSXElement is KindJsxElement or KindJsxSelfClosingElement; ESTree
//     JSXOpeningElement is KindJsxOpeningElement or KindJsxSelfClosingElement (a
//     self-closing element is both). A JSX tag name that is an ESTree JSXIdentifier is
//     a typescript-go Identifier. See the adapters below.
//   - Nodes are typescript-go nodes, always unparenthesised when compared (ESTree has
//     no parentheses). The ESTree `parent` is sonar.ESTreeParent. ESTree nodes that
//     typescript-go lacks are modelled where they matter: ChainExpression (the
//     `(a?.map)(cb)` callee is a ChainExpression and is not a rendering call, while
//     `a?.map(cb)` is) and the SwitchCase (a TS CaseClause / DefaultClause, whose
//     ESTree parent SwitchStatement is the parent of the CaseBlock).
//   - getStaticText takes the AttributeValue of jsx_ast_utils.go (ESTree
//     JSXAttribute.value) and returns (text, ok) with ok=false for undefined.
//   - SomeRenderedJsxDescendant's `pending` list holds ESTree nodes as `enode`s
//     (ChainExpression is a wrapper there, not a node of its own).
//   - GetJsxShortCircuitNodes returns (nodes, ok); ok=false is TS null.

package jsx

import (
	"slices"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
)

// ---------------------------------------------------------------------------
// Go-only adapters (ESTree JSX nodes on typescript-go nodes)
// ---------------------------------------------------------------------------

// IsJsxElement is ESTree `node.type === 'JSXElement'`.
func IsJsxElement(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindJsxElement || node.Kind == ast.KindJsxSelfClosingElement)
}

// IsJsxOpeningElement is ESTree `node.type === 'JSXOpeningElement'`.
func IsJsxOpeningElement(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindJsxOpeningElement || node.Kind == ast.KindJsxSelfClosingElement)
}

// OpeningElement is ESTree `JSXElement.openingElement` (the self-closing element
// itself for `<a />`).
func OpeningElement(element *ast.Node) *ast.Node {
	if element.Kind == ast.KindJsxElement {
		return element.AsJsxElement().OpeningElement
	}
	return element
}

// ElementOf is the ESTree parent of a JSXOpeningElement: the JSXElement.
func ElementOf(opening *ast.Node) *ast.Node {
	if opening.Kind == ast.KindJsxOpeningElement {
		return opening.Parent
	}
	return opening
}

// Attributes is ESTree `JSXOpeningElement.attributes`: JsxAttribute and
// JsxSpreadAttribute nodes.
func Attributes(opening *ast.Node) []*ast.Node {
	return opening.Attributes().AsJsxAttributes().Properties.Nodes
}

// Children is ESTree `children` of a JSXElement or JSXFragment (JsxText nodes,
// elements, fragments and JsxExpression containers; none for a self-closing element).
func Children(node *ast.Node) []*ast.Node {
	switch node.Kind {
	case ast.KindJsxElement, ast.KindJsxFragment:
		return node.Children().Nodes
	}
	return nil
}

// IsJsxEmptyExpression is ESTree `child.type === 'JSXExpressionContainer' &&
// child.expression.type === 'JSXEmptyExpression'`: `{}` or `{/* comment */}`.
func IsJsxEmptyExpression(node *ast.Node) bool {
	return node.Kind == ast.KindJsxExpression && node.AsJsxExpression().DotDotDotToken == nil && node.Expression() == nil
}

// IsJsxExpressionContainer is ESTree `node.type === 'JSXExpressionContainer'` (the
// spread form `{...x}` is a JSXSpreadChild).
func IsJsxExpressionContainer(node *ast.Node) bool {
	return node.Kind == ast.KindJsxExpression && node.AsJsxExpression().DotDotDotToken == nil
}

// JsxTextValue is ESTree `JSXText.value`: the entity-decoded text.
func JsxTextValue(node *ast.Node) string {
	return UnescapeStringLiteralText(jsxTextRaw(node))
}

// ---------------------------------------------------------------------------
// helpers/jsx.ts
// ---------------------------------------------------------------------------

// GetJsxShortCircuitNodes is `getJsxShortCircuitNodes(logicalExpression)`; ok=false is
// TS null.
func GetJsxShortCircuitNodes(logicalExpression *ast.Node) ([]*ast.Node, bool) {
	parent := sonar.ESTreeParent(logicalExpression)
	for parent != nil && sonar.UnwrapTypeScriptExpression(parent) == logicalExpression {
		parent = sonar.ESTreeParent(parent)
	}
	if parent != nil && IsJsxExpressionContainer(parent) {
		return flattenJsxShortCircuitNodes(logicalExpression, logicalExpression)
	}
	return nil, false
}

func flattenJsxShortCircuitNodes(root *ast.Node, node *ast.Node) ([]*ast.Node, bool) {
	node = sonar.UnwrapTypeScriptExpression(node)
	if node.Kind == ast.KindConditionalExpression ||
		(sonar.IsLogicalExpression(node) && node.AsBinaryExpression().OperatorToken.Kind != root.AsBinaryExpression().OperatorToken.Kind) {
		return nil, false
	}
	if sonar.IsLogicalExpression(node) {
		b := node.AsBinaryExpression()
		leftNodes, leftOk := flattenJsxShortCircuitNodes(root, b.Left)
		rightNodes, rightOk := flattenJsxShortCircuitNodes(root, b.Right)
		if !leftOk || !rightOk {
			return nil, false
		}
		out := append([]*ast.Node{}, leftNodes...)
		out = append(out, node)
		return append(out, rightNodes...), true
	}
	return []*ast.Node{}, true
}

// SomeRenderedJsxDescendant is `someRenderedJsxDescendant(element, predicate,
// shouldPrune)`: whether a JSX element has a matching descendant in a rendered child
// position. element is a JSXElement; shouldPrune may be nil (never prune).
func SomeRenderedJsxDescendant(element *ast.Node, predicate func(element *ast.Node) bool, shouldPrune func(element *ast.Node) bool) bool {
	// Grows while iterating: every visited position appends its own rendered positions.
	pending := renderedChildPositions(viewOf(element))
	for i := 0; i < len(pending); i++ {
		current := pending[i]
		if !current.chain && !current.empty && IsJsxElement(current.n) {
			if predicate(current.n) {
				return true
			}
			if shouldPrune != nil && shouldPrune(current.n) {
				continue
			}
		}
		pending = append(pending, renderedChildPositions(current)...)
	}
	return false
}

func viewsOf(nodes []*ast.Node) []enode {
	out := make([]enode, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, viewOf(n))
	}
	return out
}

func renderedChildPositions(e enode) []enode {
	if e.empty {
		return nil
	}
	if e.chain {
		// case 'ChainExpression': return [node.expression]
		return []enode{{n: e.n}}
	}
	node := e.n
	if unwrapped := sonar.UnwrapTypeScriptExpression(node); unwrapped != node {
		return []enode{viewOf(unwrapped)}
	}

	switch node.Kind {
	case ast.KindJsxElement, ast.KindJsxFragment:
		out := make([]enode, 0)
		for _, child := range Children(node) {
			out = append(out, jsxChildView(child))
		}
		return out
	case ast.KindJsxExpression:
		if node.Expression() == nil || node.AsJsxExpression().DotDotDotToken != nil {
			return nil
		}
		return []enode{viewOf(node.Expression())}
	case ast.KindConditionalExpression, ast.KindIfStatement:
		return exclusiveBranchesOf(e)
	case ast.KindBinaryExpression:
		if sonar.IsLogicalExpression(node) {
			return exclusiveBranchesOf(e)
		}
	case ast.KindSwitchStatement:
		var out []enode
		for _, switchCase := range node.AsSwitchStatement().CaseBlock.AsCaseBlock().Clauses.Nodes {
			out = append(out, viewsOf(switchCase.AsCaseOrDefaultClause().Statements.Nodes)...)
		}
		return out
	case ast.KindArrayLiteralExpression:
		var out []enode
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			if element.Kind != ast.KindOmittedExpression {
				out = append(out, viewOf(element))
			}
		}
		return out
	case ast.KindCallExpression:
		if !isRenderingArrayMappingCall(node) {
			return nil
		}
		var out []enode
		for _, argument := range node.Arguments() {
			if isRenderingCallback(sonar.Unparen(argument)) {
				out = append(out, viewOf(argument))
			}
		}
		return out
	case ast.KindArrowFunction, ast.KindFunctionExpression:
		// Only a function that something invokes renders; a bare `{() => <B />}` does not.
		if IsArgumentOfRenderingCall(node) {
			return []enode{viewOf(node.Body())}
		}
		return nil
	case ast.KindBlock:
		return viewsOf(node.AsBlock().Statements.Nodes)
	case ast.KindReturnStatement:
		if node.Expression() == nil {
			return nil
		}
		return []enode{viewOf(node.Expression())}
	}
	return nil
}

// jsxChildView is an ESTree JSX child as a position: a JsxExpression container
// keeps its kind (its own `expression` is read by renderedChildPositions).
func jsxChildView(child *ast.Node) enode {
	return enode{n: child}
}

// exclusiveBranchesOf is the branch positions of a conditional-rendering expression
// or statement, of which at most one renders at a time (e is a ConditionalExpression,
// LogicalExpression or IfStatement).
func exclusiveBranchesOf(e enode) []enode {
	node := e.n
	switch {
	case node.Kind == ast.KindConditionalExpression:
		c := node.AsConditionalExpression()
		return []enode{viewOf(c.WhenTrue), viewOf(c.WhenFalse)}
	case sonar.IsLogicalExpression(node):
		return renderedLogicalExpressionPositions(node)
	case node.Kind == ast.KindIfStatement:
		s := node.AsIfStatement()
		if s.ElseStatement == nil {
			return []enode{viewOf(s.ThenStatement)}
		}
		return []enode{viewOf(s.ThenStatement), viewOf(s.ElseStatement)}
	}
	return nil
}

func renderedLogicalExpressionPositions(node *ast.Node) []enode {
	b := node.AsBinaryExpression()
	switch b.OperatorToken.Kind {
	case ast.KindAmpersandAmpersandToken:
		return []enode{viewOf(b.Right)}
	case ast.KindBarBarToken, ast.KindQuestionQuestionToken:
		return []enode{viewOf(b.Left), viewOf(b.Right)}
	}
	return nil
}

// GetConditionalBranchRoot is `getConditionalBranchRoot(parent, child)`: the shared
// conditional root when child is one of parent's mutually exclusive branches (a
// ternary/&&/||/?? operand, an `if` branch, or a `switch` case body); nil (TS
// undefined) when parent is not a conditional-rendering construct or child is not
// one of its branches. For a switch case parent (a KindCaseClause or
// KindDefaultClause) the root is the SwitchStatement.
func GetConditionalBranchRoot(parent *ast.Node, child *ast.Node) *ast.Node {
	child = sonar.Unparen(child)
	if parent.Kind == ast.KindConditionalExpression || parent.Kind == ast.KindIfStatement || sonar.IsLogicalExpression(parent) {
		for _, branch := range exclusiveBranchesOf(enode{n: parent}) {
			if branch.n == child {
				return parent
			}
		}
	}
	if parent.Kind == ast.KindCaseClause || parent.Kind == ast.KindDefaultClause {
		for _, statement := range parent.AsCaseOrDefaultClause().Statements.Nodes {
			if statement == child {
				// Every case of the same switch is mutually exclusive with every other, so the whole
				// statement - not the individual case - is the shared root two cases are compared against.
				if caseBlock := parent.Parent; caseBlock != nil && caseBlock.Parent != nil {
					return caseBlock.Parent
				}
				return parent
			}
		}
	}
	return nil
}

func isRenderingCallback(node *ast.Node) bool {
	return node.Kind == ast.KindFunctionExpression || node.Kind == ast.KindArrowFunction
}

// IsArgumentOfRenderingCall is `isArgumentOfRenderingCall(node)`: true when node (a
// FunctionExpression or ArrowFunction) is the callback of a rendered
// `.map()`/`.flatMap()` call, e.g. `items.map(item => <a>...</a>)`.
func IsArgumentOfRenderingCall(node *ast.Node) bool {
	parent := sonar.ESTreeParent(node)
	return parent != nil && parent.Kind == ast.KindCallExpression &&
		slices.ContainsFunc(parent.Arguments(), func(argument *ast.Node) bool { return sonar.Unparen(argument) == node }) &&
		isRenderingArrayMappingCall(parent)
}

func isRenderingArrayMappingCall(node *ast.Node) bool {
	if node.Kind != ast.KindCallExpression || node.Expression().Kind == ast.KindImportKeyword {
		return false
	}
	callee := sonar.Callee(node)
	return sonar.IsMemberExpression(callee) && !sonar.HasChainExpressionParent(callee) &&
		!sonar.IsComputedMember(callee) &&
		sonar.IsIdentifier(sonar.MemberProperty(callee), "map", "flatMap")
}

// IsJsxIdentifierNamed is `isJsxIdentifierNamed(name, ...values)`: a JSX tag name that
// is a plain identifier (a typescript-go Identifier), optionally one of values. A
// member (`<Foo.Bar>`) or namespaced (`<svg:rect>`) name never matches.
func IsJsxIdentifierNamed(name *ast.Node, values ...string) bool {
	return name != nil && name.Kind == ast.KindIdentifier && (len(values) == 0 || slices.Contains(values, name.Text()))
}

// IsJsxElementNamed is `isJsxElementNamed(node, ...tagNames)`: a JSXElement whose tag
// is a plain identifier, optionally one of tagNames.
func IsJsxElementNamed(node *ast.Node, tagNames ...string) bool {
	return IsJsxElement(node) && IsJsxIdentifierNamed(OpeningElement(node).TagName(), tagNames...)
}

// GetStaticText is `getStaticText(value)`: a JSX attribute's static string value,
// treating a non-string literal or boolean shorthand as empty; ok=false (TS
// undefined) when dynamic.
func GetStaticText(value AttributeValue) (string, bool) {
	switch value.Kind {
	case AttributeValueNull:
		return "", true
	case AttributeValueLiteral:
		if value.Node.Kind == ast.KindStringLiteral {
			if v := literalValue(value.Node); v.IsString() {
				return v.Str, true
			}
		}
		return "", true
	case AttributeValueExpression:
		if value.Node == nil {
			return "", true // JSXEmptyExpression
		}
		if sonar.IsIdentifier(value.Node, "undefined") {
			return "", true
		}
		return sonar.GetStaticExpressionValue(value.Node)
	}
	// JSXElement / JSXFragment used as an attribute value: not a usable string.
	return "", true
}
