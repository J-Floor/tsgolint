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
// Go translation of SonarJS rules/helpers/type-origin.ts (master @ 7d097df4).
// Ported symbols: TypeOrigin, classifyTypesByOrigin, and the internal
// isExternalMember, declarationsOfSymbol, indexedAccessDeclarations,
// indexSignatureDeclarations.
//
// DIVERGENCES:
//   - typescript-estree drops parenthesised types; TS keeps ParenthesizedType. The
//     root type node and every union member are unwrapped with
//     ast.SkipTypeParentheses, and the unwrapped nodes are what TypeOrigin holds.
//   - `program.isSourceFileDefaultLibrary` is tsgolint's
//     utils.IsSourceFileDefaultLibrary (a port of the same TypeScript logic).

package sonar

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

// TypeOrigin is the Go form of `TypeOrigin`: the syntactic members of a type
// annotation split into user-writable (Internal) and node_modules / default lib
// (External). Members are type nodes, in source order.
type TypeOrigin struct {
	Internal []*ast.Node
	External []*ast.Node
}

// ClassifyTypesByOrigin is the Go form of `classifyTypesByOrigin(typeNode, services)`.
func ClassifyTypesByOrigin(ctx rule.RuleContext, typeNode *ast.Node) TypeOrigin {
	typeNode = ast.SkipTypeParentheses(typeNode)
	members := []*ast.Node{typeNode}
	if typeNode.Kind == ast.KindUnionType {
		members = typeNode.AsUnionTypeNode().Types.Nodes
	}
	result := TypeOrigin{Internal: []*ast.Node{}, External: []*ast.Node{}}
	for _, member := range members {
		member = ast.SkipTypeParentheses(member)
		if isExternalMember(ctx, member) {
			result.External = append(result.External, member)
		} else {
			result.Internal = append(result.Internal, member)
		}
	}
	return result
}

func isExternalMember(ctx rule.RuleContext, member *ast.Node) bool {
	typeChecker := ctx.TypeChecker
	var declarations []*ast.Node
	if member.Kind == ast.KindTypeReference {
		declarations = declarationsOfSymbol(typeChecker.GetSymbolAtLocation(member.AsTypeReferenceNode().TypeName), typeChecker)
	} else if member.Kind == ast.KindIndexedAccessType {
		declarations = indexedAccessDeclarations(member, typeChecker)
	} else {
		return false
	}
	if len(declarations) == 0 {
		return false
	}
	program := ctx.Program
	for _, decl := range declarations {
		sourceFile := ast.GetSourceFileOfNode(decl)
		if !(program.IsSourceFileFromExternalLibrary(sourceFile) || utils.IsSourceFileDefaultLibrary(program, sourceFile)) {
			return false
		}
	}
	return true
}

func declarationsOfSymbol(symbol *ast.Symbol, typeChecker *checker.Checker) []*ast.Node {
	// Imported names resolve to a local alias symbol pointing at the import
	// statement; without following the alias, external imports would look local.
	if symbol != nil && symbol.Flags&ast.SymbolFlagsAlias != 0 {
		symbol = typeChecker.GetAliasedSymbol(symbol)
	}
	if symbol == nil {
		return nil
	}
	return symbol.Declarations
}

func indexedAccessDeclarations(node *ast.Node, typeChecker *checker.Checker) []*ast.Node {
	indexedAccess := node.AsIndexedAccessTypeNode()
	if indexedAccess.IndexType.Kind != ast.KindLiteralType {
		return nil
	}
	literal := indexedAccess.IndexType.AsLiteralTypeNode().Literal
	if !ast.IsStringLiteralLike(literal) && literal.Kind != ast.KindNumericLiteral {
		return nil
	}
	objectType := typeChecker.GetTypeAtLocation(indexedAccess.ObjectType)
	property := typeChecker.GetPropertyOfType(objectType, literal.Text())
	if property != nil {
		return declarationsOfSymbol(property, typeChecker)
	}
	return indexSignatureDeclarations(objectType, literal, typeChecker)
}

func indexSignatureDeclarations(objectType *checker.Type, literal *ast.Node, typeChecker *checker.Checker) []*ast.Node {
	keyTypes := []*checker.Type{typeChecker.GetStringType()}
	if literal.Kind == ast.KindNumericLiteral {
		keyTypes = []*checker.Type{typeChecker.GetNumberType(), typeChecker.GetStringType()}
	}
	for _, keyType := range keyTypes {
		indexInfo := typeChecker.GetIndexInfoOfType(objectType, keyType)
		if indexInfo != nil {
			if declaration := indexInfo.Declaration(); declaration != nil {
				return []*ast.Node{declaration}
			}
			symbol := objectType.Alias().Symbol()
			if symbol == nil {
				symbol = objectType.Symbol()
			}
			if symbol == nil {
				return nil
			}
			return symbol.Declarations
		}
	}
	return nil
}
