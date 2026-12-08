// Package estree_shape answers the questions J-OS's ESLint selectors ask of
// the ESTree tree, on typescript-go's AST. ESTree drops parentheses, has no
// ParenthesizedExpression node, and wraps a whole optional chain in one
// ChainExpression, so the helpers here read the tree the way ESTree does.
package estree_shape

import "github.com/microsoft/typescript-go/shim/ast"

// Unparen skips parentheses, which ESTree does not have.
func Unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// IsLogical reports whether node is an ESTree LogicalExpression: a binary
// `&&`, `||` or `??`. The assignment forms are AssignmentExpressions there.
func IsLogical(node *ast.Node) bool {
	if node == nil || node.Kind != ast.KindBinaryExpression {
		return false
	}
	switch node.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindAmpersandAmpersandToken, ast.KindBarBarToken, ast.KindQuestionQuestionToken:
		return true
	}
	return false
}

// IsOptionalChainLink reports whether a member or call sits in an optional
// chain. ESTree wraps the chain's outermost node in a ChainExpression, which is
// neither a MemberExpression nor a CallExpression.
func IsOptionalChainLink(node *ast.Node) bool {
	return node.Flags&ast.NodeFlagsOptionalChain != 0
}

// IsIdentifierNamed reports whether node is an Identifier with that text.
func IsIdentifierNamed(node *ast.Node, name string) bool {
	return node != nil && node.Kind == ast.KindIdentifier && node.AsIdentifier().Text == name
}

// MemberPropertyName is the `property.name` an ESTree MemberExpression carries:
// the name of a dot access (a private `#x` gives `x`), or the identifier
// between the brackets of a computed access. Other computed keys have no name.
func MemberPropertyName(node *ast.Node) (string, bool) {
	switch node.Kind {
	case ast.KindPropertyAccessExpression:
		name := node.AsPropertyAccessExpression().Name()
		switch name.Kind {
		case ast.KindIdentifier:
			return name.AsIdentifier().Text, true
		case ast.KindPrivateIdentifier:
			return name.AsPrivateIdentifier().Text[1:], true
		}
	case ast.KindElementAccessExpression:
		arg := Unparen(node.AsElementAccessExpression().ArgumentExpression)
		if arg != nil && arg.Kind == ast.KindIdentifier {
			return arg.AsIdentifier().Text, true
		}
	}
	return "", false
}

// MemberObject is the `object` of an ESTree MemberExpression, parentheses skipped.
func MemberObject(node *ast.Node) *ast.Node {
	switch node.Kind {
	case ast.KindPropertyAccessExpression:
		return Unparen(node.AsPropertyAccessExpression().Expression)
	case ast.KindElementAccessExpression:
		return Unparen(node.AsElementAccessExpression().Expression)
	}
	return nil
}
