// ESTree view of the typescript-go tree for the reactivity port.
//
// eslint-plugin-solid's rule reads ESTree: parentheses do not exist, a method
// is a FunctionExpression under a Property or MethodDefinition, and wrappers
// such as JSXAttributes, TemplateSpan and VariableDeclarationList are absent.
// These helpers answer the upstream questions in ESTree terms so the control
// flow of the port reads like the original.
package solid_reactivity

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
)

// unparen skips parentheses, which ESTree does not have.
func unparen(node *ast.Node) *ast.Node { return solid_shared.Unparen(node) }

// esParent is the ESTree parent: parentheses, JsxAttributes, TemplateSpan,
// VariableDeclarationList and ParameterDeclaration are skipped.
func esParent(node *ast.Node) *ast.Node {
	parent := node.Parent
	for parent != nil && isTsOnlyWrapper(parent.Kind) {
		parent = parent.Parent
	}
	return parent
}

func isTsOnlyWrapper(kind ast.Kind) bool {
	switch kind {
	case ast.KindParenthesizedExpression, ast.KindJsxAttributes, ast.KindTemplateSpan,
		ast.KindVariableDeclarationList, ast.KindParameter:
		return true
	}
	return false
}

// unaryOperator is the operator of a prefix or postfix unary expression.
func unaryOperator(node *ast.Node) ast.Kind {
	if node.Kind == ast.KindPostfixUnaryExpression {
		return node.AsPostfixUnaryExpression().Operator
	}
	return node.AsPrefixUnaryExpression().Operator
}

// argumentExpression is the bracketed expression of an element access.
func argumentExpression(member *ast.Node) *ast.Node {
	if member.Kind != ast.KindElementAccessExpression {
		return nil
	}
	return member.AsElementAccessExpression().ArgumentExpression
}

// esType is the ESTree node type name for the kinds the rule inspects. Kinds
// with no ESTree counterpart report their TypeScript kind name.
func esType(node *ast.Node) string {
	if node == nil {
		return ""
	}
	switch node.Kind {
	case ast.KindIdentifier:
		return "Identifier"
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		return "MemberExpression"
	case ast.KindCallExpression:
		return "CallExpression"
	case ast.KindNewExpression:
		return "NewExpression"
	case ast.KindArrowFunction:
		return "ArrowFunctionExpression"
	case ast.KindFunctionExpression, ast.KindMethodDeclaration, ast.KindConstructor,
		ast.KindGetAccessor, ast.KindSetAccessor:
		return "FunctionExpression"
	case ast.KindFunctionDeclaration:
		return "FunctionDeclaration"
	case ast.KindJsxExpression:
		return "JSXExpressionContainer"
	case ast.KindJsxAttribute:
		return "JSXAttribute"
	case ast.KindJsxSpreadAttribute:
		return "JSXSpreadAttribute"
	case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement:
		return "JSXOpeningElement"
	case ast.KindJsxElement:
		return "JSXElement"
	case ast.KindJsxFragment:
		return "JSXFragment"
	case ast.KindJsxNamespacedName:
		return "JSXNamespacedName"
	case ast.KindVariableDeclaration:
		return "VariableDeclarator"
	case ast.KindVariableStatement:
		return "VariableDeclaration"
	case ast.KindBinaryExpression:
		op := node.AsBinaryExpression().OperatorToken.Kind
		switch {
		case ast.IsAssignmentOperator(op):
			return "AssignmentExpression"
		case op == ast.KindAmpersandAmpersandToken || op == ast.KindBarBarToken || op == ast.KindQuestionQuestionToken:
			return "LogicalExpression"
		case op == ast.KindCommaToken:
			return "SequenceExpression"
		}
		return "BinaryExpression"
	case ast.KindPrefixUnaryExpression, ast.KindPostfixUnaryExpression:
		op := unaryOperator(node)
		if op == ast.KindPlusPlusToken || op == ast.KindMinusMinusToken {
			return "UpdateExpression"
		}
		return "UnaryExpression"
	case ast.KindConditionalExpression:
		return "ConditionalExpression"
	case ast.KindTaggedTemplateExpression:
		return "TaggedTemplateExpression"
	case ast.KindTemplateExpression, ast.KindNoSubstitutionTemplateLiteral:
		return "TemplateLiteral"
	case ast.KindObjectLiteralExpression:
		return "ObjectExpression"
	case ast.KindArrayLiteralExpression:
		return "ArrayExpression"
	case ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment:
		return "Property"
	case ast.KindSpreadElement:
		return "SpreadElement"
	case ast.KindSpreadAssignment:
		return "SpreadElement"
	case ast.KindBlock:
		return "BlockStatement"
	case ast.KindReturnStatement:
		return "ReturnStatement"
	case ast.KindForStatement:
		return "ForStatement"
	case ast.KindForInStatement:
		return "ForInStatement"
	case ast.KindForOfStatement:
		return "ForOfStatement"
	case ast.KindWhileStatement:
		return "WhileStatement"
	case ast.KindDoStatement:
		return "DoWhileStatement"
	case ast.KindAwaitExpression:
		return "AwaitExpression"
	case ast.KindYieldExpression:
		return "YieldExpression"
	case ast.KindAsExpression:
		return "TSAsExpression"
	case ast.KindNonNullExpression:
		return "TSNonNullExpression"
	case ast.KindSatisfiesExpression:
		return "TSSatisfiesExpression"
	case ast.KindTemplateSpan:
		return "TemplateElement"
	case ast.KindOmittedExpression:
		return "Hole"
	}
	return node.Kind.String()
}

// esParentOf is the ESTree parent type and node of a node. A method or
// accessor of an object literal is a Property, so its parent is reported as
// "Property" with the object literal as the node to climb from. A class method
// is a MethodDefinition.
func esParentOf(node *ast.Node) (string, *ast.Node) {
	if isFunctionNode(node) && node.Parent != nil {
		switch node.Kind {
		case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
			if node.Parent.Kind == ast.KindObjectLiteralExpression {
				return "Property", node.Parent
			}
			if node.Parent.Kind == ast.KindClassDeclaration || node.Parent.Kind == ast.KindClassExpression {
				return "MethodDefinition", esParent(node)
			}
		}
	}
	if node.Kind == ast.KindPropertyDeclaration {
		return "PropertyDefinition", esParent(node)
	}
	parent := esParent(node)
	return esType(parent), parent
}

// isFunctionNode is an ESTree function: a function-like with a body. Overload
// and abstract signatures have no body and are TSDeclareFunction or
// TSEmptyBodyFunctionExpression in ESTree.
func isFunctionNode(node *ast.Node) bool {
	if node == nil || !solid_shared.IsFunctionLike(node) {
		return false
	}
	switch node.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindFunctionDeclaration,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return node.Body() != nil
	}
	return false
}

// isProgramOrFunctionNode: the ESTree Program or a function.
func isProgramOrFunctionNode(node *ast.Node) bool {
	return node != nil && (node.Kind == ast.KindSourceFile || isFunctionNode(node))
}

// findParent walks up the TypeScript parents, starting at node's parent, and
// returns the first ancestor the predicate accepts.
func findParent(node *ast.Node, predicate func(*ast.Node) bool) *ast.Node {
	for n := node.Parent; n != nil; n = n.Parent {
		if predicate(n) {
			return n
		}
	}
	return nil
}

// findInScope is findInScope from eslint-plugin-solid's utils: the node, or an
// ancestor up to scope, that the predicate accepts, or nil.
func findInScope(node *ast.Node, scope *ast.Node, predicate func(*ast.Node) bool) *ast.Node {
	for n := node; n != nil; n = n.Parent {
		if n == scope || predicate(n) {
			if n == scope && !predicate(node) {
				return nil
			}
			return n
		}
	}
	return nil
}

// ignoreTransparentWrappers skips `as`, `!` and `satisfies`, and climbs to the
// parent of them when up is set.
func ignoreTransparentWrappers(node *ast.Node, up bool) *ast.Node {
	for {
		node = unparen(node)
		if node == nil {
			return nil
		}
		switch node.Kind {
		case ast.KindAsExpression, ast.KindNonNullExpression, ast.KindSatisfiesExpression:
			var next *ast.Node
			if up {
				next = esParent(node)
			} else {
				next = node.Expression()
			}
			if next == nil {
				return node
			}
			node = next
		default:
			return node
		}
	}
}

// esIdentifierParam is the parameter as an ESTree Identifier: a plain name with
// no default value and no rest. Anything else is nil.
func esIdentifierParam(param *ast.Node) *ast.Node {
	decl := param.AsParameterDeclaration()
	if decl.DotDotDotToken != nil || decl.Initializer != nil {
		return nil
	}
	if name := param.Name(); name != nil && name.Kind == ast.KindIdentifier {
		return name
	}
	return nil
}

// params returns the ESTree params of a function, as the plain-identifier
// view used by the rule: nil entries stand for patterns and defaults.
func esParams(fn *ast.Node) []*ast.Node {
	params := fn.Parameters()
	out := make([]*ast.Node, len(params))
	for i, p := range params {
		out[i] = esIdentifierParam(p)
	}
	return out
}

// isAsyncFunction is node.async.
func isAsyncFunction(fn *ast.Node) bool {
	return fn.ModifierFlags()&ast.ModifierFlagsAsync != 0
}

// isGeneratorFunction is node.generator.
func isGeneratorFunction(fn *ast.Node) bool {
	switch fn.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindMethodDeclaration:
		return fn.BodyData().AsteriskToken != nil
	}
	return false
}

// functionName is getFunctionName from eslint-plugin-solid's utils.
func functionName(fn *ast.Node) (string, bool) {
	if (fn.Kind == ast.KindFunctionDeclaration || fn.Kind == ast.KindFunctionExpression) && fn.Name() != nil {
		return fn.Name().AsIdentifier().Text, true
	}
	typ, parent := esParentOf(fn)
	if typ == "VariableDeclarator" && parent.Name() != nil && parent.Name().Kind == ast.KindIdentifier {
		return parent.Name().AsIdentifier().Text, true
	}
	return "", false
}

// getFunctionHeadLocation is ESLint's getFunctionHeadLocation: the `=>` of an
// arrow; otherwise the head from the function (or its property or method)
// start up to the opening parenthesis of its parameters.
func (r *reactivity) functionHeadRange(fn *ast.Node) core.TextRange {
	if fn.Kind == ast.KindArrowFunction {
		arrow := fn.AsArrowFunction().EqualsGreaterThanToken
		return solid_shared.Range(r.file, arrow)
	}
	typ, parent := esParentOf(fn)
	start := solid_shared.Range(r.file, fn).Pos()
	if typ == "Property" || typ == "MethodDefinition" || typ == "PropertyDefinition" {
		if fn.Kind == ast.KindFunctionExpression {
			start = solid_shared.Range(r.file, parent).Pos()
		} else {
			start = solid_shared.Range(r.file, fn).Pos()
		}
	}
	open := r.openParenOfParams(fn)
	return core.NewTextRange(start, open)
}

var (
	domElementRegex = regexp.MustCompile(`^[a-z]`)
	propsRegex      = regexp.MustCompile(`[pP]rops`)
)

// isDOMElementName: a lowercase tag name is a DOM element.
func isDOMElementName(name string) bool { return domElementRegex.MatchString(name) }

// isPropsByName: the name contains "props" in some case.
func isPropsByName(name string) bool { return propsRegex.MatchString(name) }

// createNameMatcher is eslint-plugin-solid's list matcher: exact names, `*`
// wildcards, and /regex/ strings.
func createNameMatcher(patterns []string) func(string) bool {
	type matcher struct {
		exact string
		re    *regexp.Regexp
	}
	matchers := make([]matcher, 0, len(patterns))
	for _, entry := range patterns {
		if len(entry) > 2 && strings.HasPrefix(entry, "/") && strings.HasSuffix(entry, "/") {
			if re, err := regexp.Compile(entry[1 : len(entry)-1]); err == nil {
				matchers = append(matchers, matcher{re: re})
				continue
			}
			matchers = append(matchers, matcher{exact: entry})
			continue
		}
		if strings.Contains(entry, "*") {
			parts := strings.Split(entry, "*")
			for i, part := range parts {
				parts[i] = regexp.QuoteMeta(part)
			}
			matchers = append(matchers, matcher{re: regexp.MustCompile("^" + strings.Join(parts, "[a-zA-Z0-9_$]*") + "$")})
			continue
		}
		matchers = append(matchers, matcher{exact: entry})
	}
	return func(name string) bool {
		for _, m := range matchers {
			if m.re != nil {
				if m.re.MatchString(name) {
					return true
				}
			} else if m.exact == name {
				return true
			}
		}
		return false
	}
}
