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
// Go replacement for the ESLint scope analysis (eslint-scope as extended by
// @typescript-eslint/scope-manager) that the SonarJS helpers at commit 7d097df4
// consume through `context.sourceCode.getScope`, `scopeManager`, `Scope.Scope`,
// `Scope.Variable`, `Scope.Reference` and `Scope.Definition`. There is no single
// TS source file for this; the model mirrors the ESLint objects field by field.
//
// DIVERGENCES:
//   - The whole file is analysed as an ES module in strict mode (SonarJS parses
//     with sourceType "module" first). There is therefore always a "module" scope
//     under the "global" scope, top-level declarations live in the module scope,
//     and no implicit globals are created by sloppy-mode assignments.
//   - ESLint's configured globals (`languageOptions.globals`) and typescript-eslint's
//     implicit lib variables are replaced by "builtin globals": a name that is not
//     declared in the file but that the checker resolves (checker.ResolveName, value
//     meaning) to a symbol whose declarations all live in other declaration files
//     (.d.ts, including the default lib and @types) or that has no declaration at all
//     (`undefined`, `globalThis`). Such a variable lives in the global scope, has no
//     Defs and `Writeable` = false. Names unknown to the checker (e.g. `describe`
//     without @types/mocha) are NOT globals here, while ESLint with SonarJS's
//     environment list would know them. Globals that ESLint marks writable
//     (`exports`, a few browser handlers) are read-only here.
//   - Builtin globals are created lazily (when a reference or a lookup needs them),
//     so GlobalScope.Variables only lists the ones materialised so far.
//   - Only value references are recorded. Identifiers in type positions do not
//     produce references (typescript-eslint records "type references"); the only
//     exception is `typeof x` in a type query, which typescript-eslint records as
//     a value reference and so do we. Type-only scopes of typescript-eslint
//     (functionType, conditionalType, mappedType, type) are not created.
//   - Type declarations (interface, type alias) still define variables
//     (DefinitionTypeType) in the scope where they appear, as typescript-eslint does,
//     but enum/namespace/interface merging rules beyond "same name, same scope,
//     same Variable" are not modelled.
//   - JSX: a tag name `<Foo>` / `<Foo.bar>` / `<_x>` yields a read reference to the
//     root identifier when its first character equals its upper-case form, as
//     typescript-eslint does. The implicit reference to the JSX pragma (`React`)
//     and references from namespaced tags (`<a:b>`) are not created. The reference
//     identifier is a TS Identifier node (ESTree: JSXIdentifier).
//   - A `this` parameter does not define a variable.
//   - `namespace A.B {}` defines `A` in the enclosing scope and `B` inside A's
//     tsModule scope (typescript-estree uses one TSModuleDeclaration with a
//     qualified name and defines nothing).
//   - Inside destructuring assignment targets, TS wrappers (`x!`, `x as T`) are
//     unwrapped and treated as the inner target.
//   - ESTree has no ParenthesizedExpression. Every WriteExpr, every scope Block of
//     a class field initializer, and every node this model hands out is unwrapped
//     with ast.SkipParentheses; parenthesised assignment targets `(a) = 1` are
//     write references to `a`, as in ESTree.
//   - Scope blocks are TS nodes. A method/accessor/constructor (ESTree
//     MethodDefinition/Property wrapping a FunctionExpression) is a single TS node
//     that owns the function scope; GetScope compensates so that the method's name,
//     computed key and decorators still resolve to the enclosing (class/object)
//     scope, as in ESTree.

package sonar

import (
	"weak"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

// ScopeType mirrors ESLint's `scope.type` strings.
type ScopeType string

const (
	ScopeTypeGlobal                 ScopeType = "global"
	ScopeTypeModule                 ScopeType = "module"
	ScopeTypeFunction               ScopeType = "function"
	ScopeTypeFunctionExpressionName ScopeType = "function-expression-name"
	ScopeTypeBlock                  ScopeType = "block"
	ScopeTypeSwitch                 ScopeType = "switch"
	ScopeTypeCatch                  ScopeType = "catch"
	ScopeTypeWith                   ScopeType = "with"
	ScopeTypeFor                    ScopeType = "for"
	ScopeTypeClass                  ScopeType = "class"
	ScopeTypeClassFieldInitializer  ScopeType = "class-field-initializer"
	ScopeTypeClassStaticBlock       ScopeType = "class-static-block"
	ScopeTypeTSModule               ScopeType = "tsModule"
	ScopeTypeTSEnum                 ScopeType = "tsEnum"
)

// DefinitionType mirrors ESLint's `definition.type` strings.
type DefinitionType string

const (
	DefinitionTypeCatchClause            DefinitionType = "CatchClause"
	DefinitionTypeClassName              DefinitionType = "ClassName"
	DefinitionTypeFunctionName           DefinitionType = "FunctionName"
	DefinitionTypeImplicitGlobalVariable DefinitionType = "ImplicitGlobalVariable"
	DefinitionTypeImportBinding          DefinitionType = "ImportBinding"
	DefinitionTypeParameter              DefinitionType = "Parameter"
	DefinitionTypeVariable               DefinitionType = "Variable"
	DefinitionTypeTSEnumName             DefinitionType = "TSEnumName"
	DefinitionTypeTSEnumMember           DefinitionType = "TSEnumMember"
	DefinitionTypeTSModuleName           DefinitionType = "TSModuleName"
	DefinitionTypeType                   DefinitionType = "Type"
)

// Definition mirrors ESLint's `Scope.Definition`.
//
// ESTree -> TS mapping of Node / Parent per Type:
//   - Variable: Node = VariableDeclaration (ESTree VariableDeclarator),
//     Parent = VariableDeclarationList (ESTree VariableDeclaration), Kind = "var" |
//     "let" | "const" | "using" | "await using".
//   - Parameter: Node = the function-like node owning the parameter (for methods,
//     accessors and constructors: the MethodDeclaration/...); Rest = `...x`.
//   - FunctionName: Node = FunctionDeclaration (also bodiless overloads /
//     `declare function`) or the named FunctionExpression.
//   - ClassName: Node = ClassDeclaration / ClassExpression.
//   - CatchClause: Node = CatchClause; Name = the whole catch parameter (identifier
//     or binding pattern), exactly like ESLint's `def.name = node.param`.
//   - ImportBinding: Node = ImportSpecifier | ImportClause (default import, ESTree
//     ImportDefaultSpecifier) | NamespaceImport (ESTree ImportNamespaceSpecifier) |
//     ImportEqualsDeclaration; Parent = ImportDeclaration | ImportEqualsDeclaration.
//   - TSEnumName: Node = EnumDeclaration. TSEnumMember: Node = EnumMember.
//   - TSModuleName: Node = ModuleDeclaration.
//   - Type: Node = InterfaceDeclaration | TypeAliasDeclaration.
type Definition struct {
	Type   DefinitionType
	Name   *ast.Node
	Node   *ast.Node
	Parent *ast.Node // nil where ESLint has null
	Kind   string    // only for DefinitionTypeVariable
	Rest   bool      // only for DefinitionTypeParameter
}

// Variable mirrors ESLint's `Scope.Variable`.
type Variable struct {
	Name        string
	Identifiers []*ast.Node
	References  []*Reference
	Defs        []*Definition
	Scope       *Scope
	// Writeable mirrors ESLint's hidden `variable.writeable` property: nil means
	// undefined (every variable declared in the file), a pointer to false marks a
	// builtin (configured / lib) global.
	Writeable *bool
}

type referenceFlag uint8

const (
	referenceRead      referenceFlag = 0x1
	referenceWrite     referenceFlag = 0x2
	referenceReadWrite referenceFlag = referenceRead | referenceWrite
)

// Reference mirrors ESLint's `Scope.Reference`.
type Reference struct {
	Identifier *ast.Node // always an ast.KindIdentifier node
	From       *Scope
	Resolved   *Variable // nil when unresolved (ESLint null)
	// WriteExpr is the right-hand side written by this reference (nil for reads and
	// for `x++`). For destructuring it is the whole right-hand side, e.g. `obj` for
	// `const {a} = obj`, exactly like eslint-scope.
	WriteExpr *ast.Node
	Init      bool // true for writes coming from declarations / parameter defaults
	Partial   bool // true when the identifier is nested in a destructuring pattern
	flag      referenceFlag
}

func (r *Reference) IsWrite() bool     { return r.flag&referenceWrite != 0 }
func (r *Reference) IsRead() bool      { return r.flag&referenceRead != 0 }
func (r *Reference) IsWriteOnly() bool { return r.flag == referenceWrite }
func (r *Reference) IsReadOnly() bool  { return r.flag == referenceRead }
func (r *Reference) IsReadWrite() bool { return r.flag == referenceReadWrite }

// Scope mirrors ESLint's `Scope.Scope`.
type Scope struct {
	Type                    ScopeType
	Block                   *ast.Node
	Upper                   *Scope
	ChildScopes             []*Scope
	Variables               []*Variable
	References              []*Reference
	Through                 []*Reference
	VariableScope           *Scope
	FunctionExpressionScope bool
	IsStrict                bool

	set     map[string]*Variable
	left    []*Reference
	manager *ScopeManager
}

// FindVariable is the Go form of `scope.variables.find(v => v.name === name)` and
// of `scope.set.get(name)`: it only looks in this scope. On the global scope it may
// materialise a builtin global (see the package DIVERGENCES).
func (s *Scope) FindVariable(name string) *Variable {
	if s == nil {
		return nil
	}
	if v := s.set[name]; v != nil {
		return v
	}
	if s.Type == ScopeTypeGlobal && s.manager != nil {
		return s.manager.materializeBuiltinGlobal(name, s.manager.file.AsNode())
	}
	return nil
}

// ScopeManager mirrors ESLint's `sourceCode.scopeManager`.
type ScopeManager struct {
	// Scopes lists every scope in creation order (ESLint `scopeManager.scopes`);
	// Scopes[0] is the global scope.
	Scopes      []*Scope
	GlobalScope *Scope

	nodeToScope map[*ast.Node][]*Scope
	file        *ast.SourceFile
	checker     weak.Pointer[checker.Checker] // weak: see cache.go
	notBuiltin  map[string]struct{}           // names known not to be builtin globals
}

// Acquire mirrors ESLint's `scopeManager.acquire(node, inner)`.
func (m *ScopeManager) Acquire(node *ast.Node, inner bool) *Scope {
	predicate := func(testScope *Scope) bool {
		if testScope.Type == ScopeTypeFunction && testScope.FunctionExpressionScope {
			return false
		}
		return true
	}
	scopes := m.nodeToScope[node]
	if len(scopes) == 0 {
		return nil
	}
	if len(scopes) == 1 {
		return scopes[0]
	}
	if inner {
		for i := len(scopes) - 1; i >= 0; i-- {
			if predicate(scopes[i]) {
				return scopes[i]
			}
		}
	} else {
		for i := 0; i < len(scopes); i++ {
			if predicate(scopes[i]) {
				return scopes[i]
			}
		}
	}
	return nil
}

// GetScope mirrors ESLint's `sourceCode.getScope(node)`: the innermost scope
// containing node. Pass ctx.SourceFile.AsNode() for the ESTree `Program` node,
// which yields the global scope.
func (m *ScopeManager) GetScope(currentNode *ast.Node) *Scope {
	inner := currentNode.Kind != ast.KindSourceFile
	var child *ast.Node
	for node := currentNode; node != nil; child, node = node, node.Parent {
		if child != nil && isOutsideMethodFunctionScope(node, child) {
			continue
		}
		scope := m.Acquire(node, inner)
		if scope != nil {
			if scope.Type == ScopeTypeFunctionExpressionName {
				return scope.ChildScopes[0]
			}
			return scope
		}
	}
	return m.Scopes[0]
}

// isOutsideMethodFunctionScope reports whether child, a direct child of the
// method-like node, belongs to the ESTree MethodDefinition/Property wrapper (name,
// computed key, decorators, modifiers) rather than to its FunctionExpression.
func isOutsideMethodFunctionScope(node *ast.Node, child *ast.Node) bool {
	switch node.Kind {
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
	default:
		return false
	}
	if node.Name() == child {
		return true
	}
	return ast.IsDecorator(child) || ast.IsModifier(child)
}

// GetScopeManager returns the scope manager of ctx.SourceFile, building it on
// first use. It is cached per (checker, file); see cache.go for the lifetime.
func GetScopeManager(ctx rule.RuleContext) *ScopeManager {
	c := getFileCache(ctx)
	if c.scopeManager == nil {
		c.scopeManager = buildScopeManager(ctx.SourceFile, ctx.TypeChecker)
	}
	return c.scopeManager
}

// GetScope is the Go form of `context.sourceCode.getScope(node)`.
func GetScope(ctx rule.RuleContext, node *ast.Node) *Scope {
	return GetScopeManager(ctx).GetScope(node)
}

func (m *ScopeManager) materializeBuiltinGlobal(name string, location *ast.Node) *Variable {
	global := m.GlobalScope
	if v := global.set[name]; v != nil {
		return v
	}
	if _, known := m.notBuiltin[name]; known {
		return nil
	}
	if !m.isBuiltinGlobal(name, location) {
		if m.notBuiltin == nil {
			m.notBuiltin = make(map[string]struct{})
		}
		m.notBuiltin[name] = struct{}{}
		return nil
	}
	writeable := false
	v := &Variable{Name: name, Scope: global, Writeable: &writeable}
	global.set[name] = v
	global.Variables = append(global.Variables, v)
	return v
}

func (m *ScopeManager) isBuiltinGlobal(name string, location *ast.Node) bool {
	typeChecker := m.checker.Value()
	if typeChecker == nil || location == nil {
		return false
	}
	symbol := typeChecker.ResolveName(name, location, ast.SymbolFlagsValue, false)
	if symbol == nil {
		return false
	}
	for _, declaration := range symbol.Declarations {
		sourceFile := ast.GetSourceFileOfNode(declaration)
		if sourceFile == nil || sourceFile == m.file || !sourceFile.IsDeclarationFile {
			return false
		}
	}
	return true
}
