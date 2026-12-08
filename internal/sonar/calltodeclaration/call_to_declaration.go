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
// Go translation of SonarJS rules/helpers/call-to-declaration.ts (master @ 7d097df4).
//
// Ported symbols: followCallToDeclaration, followReferenceToDeclaration,
// followCallToImplementation, followTypeScriptCallToImplementation, hasBody,
// isFunctionLikeDeclaration (unexported: normalizeToFunctionLikeDeclaration,
// isConstVariableDeclaration, followMemberPropertyToDeclaration,
// followObjectLiteralMemberToDeclaration, getAliasedSymbol,
// followSymbolToDeclaration, followObjectLiteralSymbolMemberToDeclaration,
// followObjectLiteralDeclarationMemberToDeclaration,
// followTypeScriptReferenceToDeclaration,
// followTypeScriptObjectLiteralMemberToDeclaration,
// followTypeScriptCalleeToDeclaration, hasPropertyWrite, isPropertyAccess).
//
// DIVERGENCES:
//   - Node mapping: the TS helper receives ESTree nodes and maps them through
//     esTreeNodeToTSNodeMap; here the arguments are the typescript-go nodes
//     themselves, the "services" argument is rule.RuleContext (Program checker), and
//     the results are typescript-go declaration nodes (nil = TS undefined).
//   - An ESTree call whose callee is a member or identifier is matched on the
//     unparenthesised callee (ESTree has no parentheses); a ChainExpression-wrapped
//     callee `(a?.b)()` is not a MemberExpression, as in ESTree (isMemberExpression).
//   - `property.name?.getText() === propertyName` compares the property name source
//     text, as TS does (so `"check": ...` does not match `check`).
//   - `declaration.getSourceFile()` is ast.GetSourceFileOfNode.

package calltodeclaration

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/sonar"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// isMemberExpression is ESTree `child.type === 'MemberExpression'` for a node
// reached through an ESTree child accessor.
func isMemberExpression(child *ast.Node) bool {
	return sonar.IsMemberExpression(child) && !sonar.HasChainExpressionParent(child)
}

func normalizeToFunctionLikeDeclaration(declaration *ast.Node) *ast.Node {
	if declaration == nil {
		return nil
	}
	if ast.IsFunctionLike(declaration) {
		return declaration
	}
	if declaration.Kind == ast.KindVariableDeclaration && isConstVariableDeclaration(declaration) {
		initializer := declaration.Initializer()
		if initializer != nil && ast.IsFunctionLike(initializer) {
			return initializer
		}
	}
	if declaration.Kind == ast.KindPropertyAssignment {
		initializer := declaration.Initializer()
		if initializer != nil && ast.IsFunctionLike(initializer) {
			return initializer
		}
	}
	return nil
}

func isConstVariableDeclaration(declaration *ast.Node) bool {
	if declaration.Parent != nil && declaration.Parent.Kind == ast.KindVariableDeclarationList {
		return declaration.Parent.Flags&ast.NodeFlagsConst != 0
	}
	return false
}

// HasBody is the Go form of `hasBody(declaration)`.
func HasBody(declaration *ast.Node) bool {
	return declaration != nil && IsFunctionLikeDeclaration(declaration) && declaration.Body() != nil
}

// IsFunctionLikeDeclaration is the Go form of `isFunctionLikeDeclaration(declaration)`.
func IsFunctionLikeDeclaration(declaration *ast.Node) bool {
	switch declaration.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

// FollowCallToDeclaration is the Go form of `followCallToDeclaration(call, services)`.
// Resolves a call expression to the function-like declaration it targets, using the
// type checker's `getResolvedSignature`. nil (TS undefined) when the callee does not
// resolve to a known function declaration (e.g. built-ins, overloads with no single
// declaration, or cross-package symbols without source).
//
// Only one hop is followed: the directly called function. Deeper call chains are not
// resolved.
func FollowCallToDeclaration(ctx rule.RuleContext, call *ast.Node) *ast.Node {
	signature := sonar.GetSignatureFromCallee(ctx, call)
	if signature == nil {
		return nil
	}
	return normalizeToFunctionLikeDeclaration(signature.Declaration())
}

// FollowReferenceToDeclaration is the Go form of
// `followReferenceToDeclaration(node, services)`. Resolves an identifier reference to
// the directly referenced function-like declaration.
//
// Only one indirection is followed: a direct function declaration or a variable whose
// initializer is a function expression / arrow function. Aliases such as
// `const cb = setup; describe(..., cb)` intentionally return nil.
func FollowReferenceToDeclaration(ctx rule.RuleContext, node *ast.Node) *ast.Node {
	return followSymbolToDeclaration(ctx.TypeChecker.GetSymbolAtLocation(node), ctx.TypeChecker)
}

func followMemberPropertyToDeclaration(ctx rule.RuleContext, call *ast.Node) *ast.Node {
	callee := sonar.Callee(call)
	if !isMemberExpression(callee) || sonar.IsComputedMember(callee) ||
		!sonar.IsIdentifier(sonar.MemberProperty(callee)) {
		return nil
	}
	property := sonar.MemberProperty(callee)
	if declaration := followObjectLiteralMemberToDeclaration(ctx, sonar.MemberObject(callee), property.Text()); declaration != nil {
		return declaration
	}
	return FollowReferenceToDeclaration(ctx, property)
}

func followObjectLiteralMemberToDeclaration(ctx rule.RuleContext, object *ast.Node, propertyName string) *ast.Node {
	if !sonar.IsIdentifier(object) {
		return nil
	}
	return followObjectLiteralSymbolMemberToDeclaration(
		ctx.TypeChecker.GetSymbolAtLocation(object), propertyName, ctx.TypeChecker)
}

func getAliasedSymbol(symbol *ast.Symbol, typeChecker *checker.Checker) *ast.Symbol {
	if symbol == nil {
		return nil
	}
	if symbol.Flags&ast.SymbolFlagsAlias != 0 {
		return typeChecker.GetAliasedSymbol(symbol)
	}
	return symbol
}

func followSymbolToDeclaration(symbol *ast.Symbol, typeChecker *checker.Checker) *ast.Node {
	aliasedSymbol := getAliasedSymbol(symbol, typeChecker)
	if aliasedSymbol == nil || len(aliasedSymbol.Declarations) != 1 {
		return nil
	}
	return normalizeToFunctionLikeDeclaration(aliasedSymbol.Declarations[0])
}

func followObjectLiteralSymbolMemberToDeclaration(symbol *ast.Symbol, propertyName string, typeChecker *checker.Checker) *ast.Node {
	aliasedSymbol := getAliasedSymbol(symbol, typeChecker)
	if aliasedSymbol == nil || len(aliasedSymbol.Declarations) != 1 {
		return nil
	}
	return followObjectLiteralDeclarationMemberToDeclaration(aliasedSymbol.Declarations[0], propertyName)
}

func followObjectLiteralDeclarationMemberToDeclaration(declaration *ast.Node, propertyName string) *ast.Node {
	if declaration.Kind != ast.KindVariableDeclaration || !isConstVariableDeclaration(declaration) {
		return nil
	}
	name := declaration.Name()
	initializer := declaration.Initializer()
	if name == nil || name.Kind != ast.KindIdentifier || initializer == nil ||
		initializer.Kind != ast.KindObjectLiteralExpression ||
		hasPropertyWrite(name.Text(), propertyName, ast.GetSourceFileOfNode(declaration)) {
		return nil
	}
	for _, property := range initializer.AsObjectLiteralExpression().Properties.Nodes {
		propertyNameNode := property.Name()
		if propertyNameNode != nil && nodeText(ast.GetSourceFileOfNode(declaration), propertyNameNode) == propertyName {
			// TS: the first property whose name text matches, normalised (the `find`
			// result is normalised even when it is not function-like).
			return normalizeToFunctionLikeDeclaration(property)
		}
	}
	return nil
}

func followTypeScriptReferenceToDeclaration(node *ast.Node, typeChecker *checker.Checker) *ast.Node {
	return followSymbolToDeclaration(typeChecker.GetSymbolAtLocation(node), typeChecker)
}

func followTypeScriptObjectLiteralMemberToDeclaration(expression *ast.Node, propertyName string, typeChecker *checker.Checker) *ast.Node {
	return followObjectLiteralSymbolMemberToDeclaration(typeChecker.GetSymbolAtLocation(expression), propertyName, typeChecker)
}

func followTypeScriptCalleeToDeclaration(call *ast.Node, typeChecker *checker.Checker) *ast.Node {
	expression := call.Expression()
	if expression.Kind == ast.KindIdentifier {
		return followTypeScriptReferenceToDeclaration(expression, typeChecker)
	}
	if expression.Kind == ast.KindPropertyAccessExpression {
		name := expression.Name()
		if declaration := followTypeScriptObjectLiteralMemberToDeclaration(expression.Expression(), name.Text(), typeChecker); declaration != nil {
			return declaration
		}
		return followTypeScriptReferenceToDeclaration(name, typeChecker)
	}
	return nil
}

func hasPropertyWrite(objectName string, propertyName string, sourceFile *ast.SourceFile) bool {
	found := false
	var visit func(node *ast.Node) bool
	visit = func(node *ast.Node) bool {
		if found {
			return false
		}
		if node.Kind == ast.KindBinaryExpression {
			binary := node.AsBinaryExpression()
			if binary.OperatorToken.Kind == ast.KindEqualsToken && isPropertyAccess(binary.Left, objectName, propertyName) {
				found = true
				return false
			}
		}
		node.ForEachChild(visit)
		return false
	}
	sourceFile.AsNode().ForEachChild(visit)
	return found
}

// nodeText is `node.getText()`.
func nodeText(sourceFile *ast.SourceFile, node *ast.Node) string {
	r := utils.TrimNodeTextRange(sourceFile, node)
	return sourceFile.Text()[r.Pos():r.End()]
}

func isPropertyAccess(node *ast.Node, objectName string, propertyName string) bool {
	return node.Kind == ast.KindPropertyAccessExpression &&
		node.Expression().Kind == ast.KindIdentifier &&
		node.Expression().Text() == objectName &&
		node.Name().Text() == propertyName
}

// FollowCallToImplementation is the Go form of `followCallToImplementation(call, services)`.
// Resolves a call expression to executable code when possible. TypeScript may resolve
// a typed function value call to its call signature rather than to the assigned
// implementation. In that case, fall back to the callee's value declaration for
// direct identifiers and object members.
func FollowCallToImplementation(ctx rule.RuleContext, call *ast.Node) *ast.Node {
	declaration := FollowCallToDeclaration(ctx, call)
	if HasBody(declaration) {
		return declaration
	}
	callee := sonar.Callee(call)
	if sonar.IsIdentifier(callee) {
		if followed := FollowReferenceToDeclaration(ctx, callee); followed != nil {
			return followed
		}
		return declaration
	}
	if followed := followMemberPropertyToDeclaration(ctx, call); followed != nil {
		return followed
	}
	return declaration
}

// FollowTypeScriptCallToImplementation is the Go form of
// `followTypeScriptCallToImplementation(call, checker)`. Resolves a call expression
// to executable code without requiring an ESTree mapping. This is used while
// recursively visiting declarations from other files.
func FollowTypeScriptCallToImplementation(call *ast.Node, typeChecker *checker.Checker) *ast.Node {
	var declaration *ast.Node
	if signature := typeChecker.GetResolvedSignature(call); signature != nil {
		declaration = normalizeToFunctionLikeDeclaration(signature.Declaration())
	}
	if HasBody(declaration) {
		return declaration
	}
	if followed := followTypeScriptCalleeToDeclaration(call, typeChecker); followed != nil {
		return followed
	}
	return declaration
}
