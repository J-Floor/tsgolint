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
// Go replacement for the eslint-scope / @typescript-eslint/scope-manager
// "Referencer" and "PatternVisitor" that build the scope model consumed by the
// SonarJS helpers at commit 7d097df4. It walks the typescript-go AST once and
// reproduces eslint-scope's scope nesting, definitions and references
// (read / write / read-write, writeExpr, init, partial) and its close-time
// resolution order, so Variable.References are ordered as in ESLint.
//
// DIVERGENCES:
//   - See scope.go for the model-level divergences (module mode, builtin globals,
//     value references only, JSX, `this` parameter, namespaces, parentheses).
//   - Visit order inside a class follows typescript-eslint (decorators, outer
//     class name, class scope, inner class name, heritage, members); the
//     `extends` expression is therefore resolved inside the class scope, so
//     `class A extends A {}` resolves to the inner `A`.
//   - Decorators of parameters are visited inside the function scope.
//   - `import x = A.B` creates a read reference to `A`; `export import` likewise.
//   - JS-only reparsed JSDoc declarations (KindJSTypeAliasDeclaration,
//     KindJSImportDeclaration) and type members are skipped.

package sonar

import (
	"strings"
	"unicode/utf8"
	"weak"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
)

type scopeBuilder struct {
	m       *ScopeManager
	current *Scope
}

func buildScopeManager(file *ast.SourceFile, typeChecker *checker.Checker) *ScopeManager {
	m := &ScopeManager{
		nodeToScope: make(map[*ast.Node][]*Scope),
		file:        file,
		checker:     weak.Make(typeChecker),
	}
	b := &scopeBuilder{m: m}
	root := file.AsNode()
	b.nest(ScopeTypeGlobal, root)
	m.GlobalScope = b.current
	b.nest(ScopeTypeModule, root)
	if file.Statements != nil {
		for _, statement := range file.Statements.Nodes {
			b.visit(statement)
		}
	}
	b.close(root)
	return m
}

func isVariableScopeType(t ScopeType) bool {
	switch t {
	case ScopeTypeGlobal, ScopeTypeModule, ScopeTypeFunction, ScopeTypeClassFieldInitializer,
		ScopeTypeClassStaticBlock, ScopeTypeTSModule:
		return true
	}
	return false
}

func (b *scopeBuilder) nest(t ScopeType, block *ast.Node) *Scope {
	s := &Scope{
		Type:     t,
		Block:    block,
		Upper:    b.current,
		IsStrict: true,
		set:      make(map[string]*Variable),
		manager:  b.m,
	}
	if isVariableScopeType(t) {
		s.VariableScope = s
	} else {
		s.VariableScope = b.current.VariableScope
	}
	if b.current != nil {
		b.current.ChildScopes = append(b.current.ChildScopes, s)
	}
	b.m.Scopes = append(b.m.Scopes, s)
	b.m.nodeToScope[block] = append(b.m.nodeToScope[block], s)
	b.current = s
	return s
}

func (b *scopeBuilder) nestFunction(block *ast.Node) {
	s := b.nest(ScopeTypeFunction, block)
	if block.Kind != ast.KindArrowFunction {
		// eslint-scope FunctionScope.__defineArguments
		v := &Variable{Name: "arguments", Scope: s}
		s.set["arguments"] = v
		s.Variables = append(s.Variables, v)
	}
}

func (b *scopeBuilder) close(block *ast.Node) {
	for b.current != nil && b.current.Block == block {
		b.current = b.current.closeScope()
	}
}

// closeScope mirrors eslint-scope's static `__close`, plus ESLint's
// `addDeclaredGlobals` for the global scope.
func (s *Scope) closeScope() *Scope {
	if s.Type == ScopeTypeGlobal {
		for _, ref := range s.left {
			name := ref.Identifier.Text()
			v := s.set[name]
			if v == nil {
				v = s.manager.materializeBuiltinGlobal(name, ref.Identifier)
			}
			if v != nil {
				ref.Resolved = v
				v.References = append(v.References, ref)
			} else {
				s.Through = append(s.Through, ref)
			}
		}
		s.left = nil
		return s.Upper
	}
	for _, ref := range s.left {
		name := ref.Identifier.Text()
		if v := s.set[name]; v != nil {
			ref.Resolved = v
			v.References = append(v.References, ref)
		} else {
			s.Upper.left = append(s.Upper.left, ref)
			s.Through = append(s.Through, ref)
		}
	}
	s.left = nil
	return s.Upper
}

func (s *Scope) define(nameNode *ast.Node, def *Definition) {
	if nameNode == nil || nameNode.Kind != ast.KindIdentifier {
		return
	}
	name := nameNode.Text()
	v := s.set[name]
	if v == nil {
		v = &Variable{Name: name, Scope: s}
		s.set[name] = v
		s.Variables = append(s.Variables, v)
	}
	v.Defs = append(v.Defs, def)
	v.Identifiers = append(v.Identifiers, nameNode)
}

func (s *Scope) referencing(node *ast.Node, flag referenceFlag, writeExpr *ast.Node, partial bool, init bool) {
	if node == nil || node.Kind != ast.KindIdentifier {
		return
	}
	ref := &Reference{
		Identifier: node,
		From:       s,
		WriteExpr:  writeExpr,
		Init:       init,
		Partial:    partial,
		flag:       flag,
	}
	s.References = append(s.References, ref)
	s.left = append(s.left, ref)
}

func (b *scopeBuilder) referencingDefaultValue(id *ast.Node, assignments []patternAssignment, init bool) {
	for _, assignment := range assignments {
		b.current.referencing(id, referenceWrite, assignment.right, id != assignment.left, init)
	}
}

func (b *scopeBuilder) visitAll(list *ast.NodeList) {
	if list == nil {
		return
	}
	for _, n := range list.Nodes {
		b.visit(n)
	}
}

func (b *scopeBuilder) visitChildren(node *ast.Node) {
	node.ForEachChild(func(child *ast.Node) bool {
		b.visit(child)
		return false
	})
}

// visitType walks a type subtree and only records `typeof x` value references.
func (b *scopeBuilder) visitType(node *ast.Node) {
	if node == nil {
		return
	}
	if node.Kind == ast.KindTypeQuery {
		exprName := node.AsTypeQueryNode().ExprName
		for exprName != nil && exprName.Kind == ast.KindQualifiedName {
			exprName = exprName.AsQualifiedName().Left
		}
		if exprName != nil && exprName.Kind == ast.KindIdentifier {
			b.current.referencing(exprName, referenceRead, nil, false, false)
		}
		node.ForEachChild(func(child *ast.Node) bool {
			if child != node.AsTypeQueryNode().ExprName {
				b.visitType(child)
			}
			return false
		})
		return
	}
	node.ForEachChild(func(child *ast.Node) bool {
		b.visitType(child)
		return false
	})
}

// visitTypeChildren visits the type annotations, return types and type
// parameters that hang directly under node.
func (b *scopeBuilder) visitTypeChildren(node *ast.Node) {
	node.ForEachChild(func(child *ast.Node) bool {
		if ast.IsTypeNodeKind(child.Kind) || child.Kind == ast.KindTypeParameter {
			b.visitType(child)
		}
		return false
	})
}

func (b *scopeBuilder) visitDecorators(node *ast.Node) {
	for _, decorator := range node.Decorators() {
		b.visit(decorator)
	}
}

func (b *scopeBuilder) visit(node *ast.Node) {
	if node == nil {
		return
	}
	switch node.Kind {
	case ast.KindIdentifier:
		b.current.referencing(node, referenceRead, nil, false, false)
	case ast.KindPropertyAccessExpression:
		b.visit(node.Expression())
	case ast.KindQualifiedName:
		b.visit(node.AsQualifiedName().Left)
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction:
		b.visitFunction(node)
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor, ast.KindConstructor:
		b.visitMethod(node)
	case ast.KindClassDeclaration, ast.KindClassExpression:
		b.visitClass(node)
	case ast.KindVariableStatement:
		b.visitDecorators(node)
		b.visit(node.AsVariableStatement().DeclarationList)
	case ast.KindVariableDeclarationList:
		b.visitVariableDeclarationList(node)
	case ast.KindBinaryExpression:
		b.visitBinaryExpression(node)
	case ast.KindPrefixUnaryExpression:
		op := node.AsPrefixUnaryExpression().Operator
		if op == ast.KindPlusPlusToken || op == ast.KindMinusMinusToken {
			b.visitUpdate(node, node.AsPrefixUnaryExpression().Operand)
		} else {
			b.visitChildren(node)
		}
	case ast.KindPostfixUnaryExpression:
		b.visitUpdate(node, node.AsPostfixUnaryExpression().Operand)
	case ast.KindForInStatement, ast.KindForOfStatement:
		b.visitForIn(node)
	case ast.KindForStatement:
		init := node.AsForStatement().Initializer
		if init != nil && init.Kind == ast.KindVariableDeclarationList && variableDeclarationKind(init) != "var" {
			b.nest(ScopeTypeFor, node)
		}
		b.visitChildren(node)
		b.close(node)
	case ast.KindBlock:
		b.nest(ScopeTypeBlock, node)
		b.visitAll(node.AsBlock().Statements)
		b.close(node)
	case ast.KindSwitchStatement:
		b.visit(node.AsSwitchStatement().Expression)
		b.nest(ScopeTypeSwitch, node)
		b.visitChildren(node.AsSwitchStatement().CaseBlock)
		b.close(node)
	case ast.KindCatchClause:
		b.visitCatchClause(node)
	case ast.KindWithStatement:
		b.visit(node.AsWithStatement().Expression)
		b.nest(ScopeTypeWith, node)
		b.visit(node.AsWithStatement().Statement)
		b.close(node)
	case ast.KindImportDeclaration:
		b.visitImportDeclaration(node)
	case ast.KindImportEqualsDeclaration:
		b.visitImportEqualsDeclaration(node)
	case ast.KindExportDeclaration:
		b.visitExportDeclaration(node)
	case ast.KindExportAssignment:
		b.visit(node.AsExportAssignment().Expression)
	case ast.KindPropertyAssignment:
		name := node.Name()
		if name != nil && name.Kind == ast.KindComputedPropertyName {
			b.visit(name.AsComputedPropertyName().Expression)
		}
		b.visit(node.AsPropertyAssignment().Initializer)
	case ast.KindShorthandPropertyAssignment:
		b.visit(node.Name())
		b.visit(node.AsShorthandPropertyAssignment().ObjectAssignmentInitializer)
	case ast.KindLabeledStatement:
		b.visit(node.AsLabeledStatement().Statement)
	case ast.KindBreakStatement, ast.KindContinueStatement, ast.KindMetaProperty:
		return
	case ast.KindModuleDeclaration:
		b.visitModuleDeclaration(node)
	case ast.KindEnumDeclaration:
		b.visitEnumDeclaration(node)
	case ast.KindTypeAliasDeclaration, ast.KindInterfaceDeclaration:
		b.current.define(node.Name(), &Definition{Type: DefinitionTypeType, Name: node.Name(), Node: node})
		name := node.Name()
		node.ForEachChild(func(child *ast.Node) bool {
			if child != name {
				b.visitType(child)
			}
			return false
		})
	case ast.KindTypeParameter, ast.KindIndexSignature, ast.KindPropertySignature, ast.KindMethodSignature,
		ast.KindCallSignature, ast.KindConstructSignature, ast.KindNamespaceExportDeclaration,
		ast.KindImportAttributes, ast.KindMissingDeclaration, ast.KindJSTypeAliasDeclaration,
		ast.KindJSImportDeclaration, ast.KindSemicolonClassElement:
		b.visitType(node)
	case ast.KindHeritageClause:
		b.visitHeritageClause(node)
	case ast.KindExpressionWithTypeArguments:
		b.visit(node.AsExpressionWithTypeArguments().Expression)
		if node.AsExpressionWithTypeArguments().TypeArguments != nil {
			for _, t := range node.AsExpressionWithTypeArguments().TypeArguments.Nodes {
				b.visitType(t)
			}
		}
	case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement:
		b.visitJsxTagName(node.TagName())
		node.ForEachChild(func(child *ast.Node) bool {
			if child == node.TagName() {
				return false
			}
			if ast.IsTypeNodeKind(child.Kind) {
				b.visitType(child)
			} else {
				b.visit(child)
			}
			return false
		})
	case ast.KindJsxClosingElement, ast.KindJsxNamespacedName:
		return
	case ast.KindJsxAttribute:
		b.visit(node.AsJsxAttribute().Initializer)
	default:
		if ast.IsTypeNodeKind(node.Kind) {
			b.visitType(node)
			return
		}
		b.visitChildren(node)
	}
}

func (b *scopeBuilder) visitJsxTagName(tag *ast.Node) {
	if tag == nil {
		return
	}
	switch tag.Kind {
	case ast.KindIdentifier:
		name := tag.Text()
		first, _ := utf8.DecodeRuneInString(name)
		// JS: node.name.name[0].toUpperCase() === node.name.name[0]
		if name != "" && strings.ToUpper(string(first)) == string(first) {
			b.current.referencing(tag, referenceRead, nil, false, false)
		}
	case ast.KindPropertyAccessExpression:
		b.visitJsxMemberObject(tag.Expression())
	}
}

func (b *scopeBuilder) visitJsxMemberObject(object *ast.Node) {
	switch object.Kind {
	case ast.KindIdentifier:
		b.current.referencing(object, referenceRead, nil, false, false)
	case ast.KindPropertyAccessExpression:
		b.visitJsxMemberObject(object.Expression())
	}
}

func (b *scopeBuilder) visitFunction(node *ast.Node) {
	name := node.Name()
	if node.Kind == ast.KindFunctionDeclaration && name != nil {
		b.current.define(name, &Definition{Type: DefinitionTypeFunctionName, Name: name, Node: node})
	}
	if node.Kind == ast.KindFunctionExpression && name != nil {
		s := b.nest(ScopeTypeFunctionExpressionName, node)
		s.FunctionExpressionScope = true
		s.define(name, &Definition{Type: DefinitionTypeFunctionName, Name: name, Node: node})
	}
	b.nestFunction(node)
	b.visitParametersAndBody(node)
	b.close(node)
}

// visitMethod handles the TS node that plays both ESTree roles
// MethodDefinition/Property (key, decorators) and FunctionExpression (scope).
func (b *scopeBuilder) visitMethod(node *ast.Node) {
	b.visitDecorators(node)
	name := node.Name()
	if name != nil && name.Kind == ast.KindComputedPropertyName {
		b.visit(name.AsComputedPropertyName().Expression)
	}
	b.nestFunction(node)
	b.visitParametersAndBody(node)
	b.close(node)
}

func (b *scopeBuilder) visitParametersAndBody(node *ast.Node) {
	for _, param := range node.Parameters() {
		b.visitParameter(node, param)
	}
	node.ForEachChild(func(child *ast.Node) bool {
		if ast.IsTypeNodeKind(child.Kind) || child.Kind == ast.KindTypeParameter {
			b.visitType(child)
		}
		return false
	})
	body := node.Body()
	if body == nil {
		return
	}
	if body.Kind == ast.KindBlock {
		b.visitAll(body.AsBlock().Statements)
	} else {
		b.visit(body)
	}
}

func (b *scopeBuilder) visitParameter(fn *ast.Node, param *ast.Node) {
	b.visitDecorators(param)
	p := param.AsParameterDeclaration()
	name := param.Name()
	if name != nil && name.Kind == ast.KindIdentifier && name.Text() == "this" {
		b.visitTypeChildren(param)
		return
	}
	pv := &patternVisitor{root: param}
	pv.cb = func(id *ast.Node, info patternInfo) {
		b.current.define(id, &Definition{Type: DefinitionTypeParameter, Name: id, Node: fn, Rest: info.rest})
		b.referencingDefaultValue(id, info.assignments, true)
	}
	switch {
	case p.DotDotDotToken != nil:
		pv.visitRest(name)
	case p.Initializer != nil:
		pv.visitAssignmentPattern(name, ast.SkipParentheses(p.Initializer))
	default:
		pv.root = name
		pv.visit(name)
	}
	for _, rightHandNode := range pv.rightHandNodes {
		b.visit(rightHandNode)
	}
	b.visitTypeChildren(param)
}

func variableDeclarationKind(list *ast.Node) string {
	flags := list.Flags & ast.NodeFlagsBlockScoped
	switch flags {
	case ast.NodeFlagsLet:
		return "let"
	case ast.NodeFlagsConst:
		return "const"
	case ast.NodeFlagsUsing:
		return "using"
	case ast.NodeFlagsAwaitUsing:
		return "await using"
	}
	return "var"
}

func (b *scopeBuilder) visitVariableDeclarationList(list *ast.Node) {
	kind := variableDeclarationKind(list)
	variableTargetScope := b.current
	if kind == "var" {
		variableTargetScope = b.current.VariableScope
	}
	declarations := list.AsVariableDeclarationList().Declarations
	if declarations == nil {
		return
	}
	for _, decl := range declarations.Nodes {
		rawInit := decl.AsVariableDeclaration().Initializer
		var init *ast.Node
		if rawInit != nil {
			init = ast.SkipParentheses(rawInit)
		}
		pv := &patternVisitor{root: decl.Name()}
		pv.cb = func(id *ast.Node, info patternInfo) {
			variableTargetScope.define(id, &Definition{Type: DefinitionTypeVariable, Name: id, Node: decl, Parent: list, Kind: kind})
			b.referencingDefaultValue(id, info.assignments, true)
			if init != nil {
				b.current.referencing(id, referenceWrite, init, !info.topLevel, true)
			}
		}
		pv.visit(decl.Name())
		for _, rightHandNode := range pv.rightHandNodes {
			b.visit(rightHandNode)
		}
		b.visitTypeChildren(decl)
		if rawInit != nil {
			b.visit(rawInit)
		}
	}
}

func isAssignmentPatternTarget(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindIdentifier, ast.KindObjectLiteralExpression, ast.KindArrayLiteralExpression:
		return true
	}
	return false
}

func (b *scopeBuilder) visitBinaryExpression(node *ast.Node) {
	expr := node.AsBinaryExpression()
	op := expr.OperatorToken.Kind
	if !ast.IsAssignmentOperator(op) {
		b.visitChildren(node)
		return
	}
	left := ast.SkipParentheses(expr.Left)
	right := ast.SkipParentheses(expr.Right)
	if isAssignmentPatternTarget(left) {
		if op == ast.KindEqualsToken {
			pv := &patternVisitor{root: left}
			pv.cb = func(id *ast.Node, info patternInfo) {
				b.referencingDefaultValue(id, info.assignments, false)
				b.current.referencing(id, referenceWrite, right, !info.topLevel, false)
			}
			pv.visit(left)
			for _, rightHandNode := range pv.rightHandNodes {
				b.visit(rightHandNode)
			}
		} else {
			b.current.referencing(left, referenceReadWrite, right, false, false)
		}
	} else {
		b.visit(expr.Left)
	}
	b.visit(expr.Right)
}

func (b *scopeBuilder) visitUpdate(node *ast.Node, operand *ast.Node) {
	argument := ast.SkipParentheses(operand)
	if isAssignmentPatternTarget(argument) {
		b.current.referencing(argument, referenceReadWrite, nil, false, false)
	} else {
		b.visitChildren(node)
	}
}

func (b *scopeBuilder) visitForIn(node *ast.Node) {
	stmt := node.AsForInOrOfStatement()
	init := stmt.Initializer
	right := ast.SkipParentheses(stmt.Expression)
	if init.Kind == ast.KindVariableDeclarationList && variableDeclarationKind(init) != "var" {
		b.nest(ScopeTypeFor, node)
	}
	if init.Kind == ast.KindVariableDeclarationList {
		b.visit(init)
		var declarations []*ast.Node
		if list := init.AsVariableDeclarationList().Declarations; list != nil {
			declarations = list.Nodes
		}
		if len(declarations) > 0 {
			pv := &patternVisitor{root: declarations[0].Name()}
			pv.cb = func(id *ast.Node, info patternInfo) {
				b.current.referencing(id, referenceWrite, right, true, true)
			}
			pv.visit(declarations[0].Name())
		}
	} else {
		left := ast.SkipParentheses(init)
		pv := &patternVisitor{root: left}
		pv.cb = func(id *ast.Node, info patternInfo) {
			b.referencingDefaultValue(id, info.assignments, false)
			b.current.referencing(id, referenceWrite, right, true, false)
		}
		pv.visit(left)
		for _, rightHandNode := range pv.rightHandNodes {
			b.visit(rightHandNode)
		}
	}
	b.visit(stmt.Expression)
	b.visit(stmt.Statement)
	b.close(node)
}

func (b *scopeBuilder) visitCatchClause(node *ast.Node) {
	clause := node.AsCatchClause()
	b.nest(ScopeTypeCatch, node)
	if clause.VariableDeclaration != nil {
		param := clause.VariableDeclaration.Name()
		pv := &patternVisitor{root: param}
		pv.cb = func(id *ast.Node, info patternInfo) {
			b.current.define(id, &Definition{Type: DefinitionTypeCatchClause, Name: param, Node: node})
			b.referencingDefaultValue(id, info.assignments, true)
		}
		pv.visit(param)
		for _, rightHandNode := range pv.rightHandNodes {
			b.visit(rightHandNode)
		}
		b.visitTypeChildren(clause.VariableDeclaration)
	}
	b.visit(clause.Block)
	b.close(node)
}

func (b *scopeBuilder) visitClass(node *ast.Node) {
	b.visitDecorators(node)
	name := node.Name()
	if node.Kind == ast.KindClassDeclaration && name != nil {
		b.current.define(name, &Definition{Type: DefinitionTypeClassName, Name: name, Node: node})
	}
	b.nest(ScopeTypeClass, node)
	if name != nil {
		b.current.define(name, &Definition{Type: DefinitionTypeClassName, Name: name, Node: node})
	}
	classData := node.ClassLikeData()
	if classData.TypeParameters != nil {
		for _, t := range classData.TypeParameters.Nodes {
			b.visitType(t)
		}
	}
	b.visitAll(classData.HeritageClauses)
	if classData.Members != nil {
		for _, member := range classData.Members.Nodes {
			b.visitClassMember(member)
		}
	}
	b.close(node)
}

func (b *scopeBuilder) visitClassMember(member *ast.Node) {
	switch member.Kind {
	case ast.KindPropertyDeclaration:
		b.visitDecorators(member)
		name := member.Name()
		if name != nil && name.Kind == ast.KindComputedPropertyName {
			b.visit(name.AsComputedPropertyName().Expression)
		}
		b.visitTypeChildren(member)
		if init := member.AsPropertyDeclaration().Initializer; init != nil {
			block := ast.SkipParentheses(init)
			b.nest(ScopeTypeClassFieldInitializer, block)
			b.visit(init)
			b.close(block)
		}
	case ast.KindClassStaticBlockDeclaration:
		b.nest(ScopeTypeClassStaticBlock, member)
		body := member.AsClassStaticBlockDeclaration().Body
		if body != nil {
			b.visitAll(body.AsBlock().Statements)
		}
		b.close(member)
	default:
		b.visit(member)
	}
}

func (b *scopeBuilder) visitHeritageClause(node *ast.Node) {
	clause := node.AsHeritageClause()
	if clause.Types == nil {
		return
	}
	for _, t := range clause.Types.Nodes {
		if clause.Token == ast.KindExtendsKeyword && t.Kind == ast.KindExpressionWithTypeArguments {
			b.visit(t)
		} else {
			b.visitType(t)
		}
	}
}

func (b *scopeBuilder) visitImportDeclaration(node *ast.Node) {
	clause := node.AsImportDeclaration().ImportClause
	if clause == nil {
		return
	}
	if name := clause.Name(); name != nil {
		b.current.define(name, &Definition{Type: DefinitionTypeImportBinding, Name: name, Node: clause, Parent: node})
	}
	namedBindings := clause.AsImportClause().NamedBindings
	if namedBindings == nil {
		return
	}
	switch namedBindings.Kind {
	case ast.KindNamespaceImport:
		name := namedBindings.Name()
		b.current.define(name, &Definition{Type: DefinitionTypeImportBinding, Name: name, Node: namedBindings, Parent: node})
	case ast.KindNamedImports:
		elements := namedBindings.AsNamedImports().Elements
		if elements == nil {
			return
		}
		for _, specifier := range elements.Nodes {
			name := specifier.Name()
			b.current.define(name, &Definition{Type: DefinitionTypeImportBinding, Name: name, Node: specifier, Parent: node})
		}
	}
}

func (b *scopeBuilder) visitImportEqualsDeclaration(node *ast.Node) {
	decl := node.AsImportEqualsDeclaration()
	name := node.Name()
	b.current.define(name, &Definition{Type: DefinitionTypeImportBinding, Name: name, Node: node, Parent: node})
	reference := decl.ModuleReference
	for reference != nil && reference.Kind == ast.KindQualifiedName {
		reference = reference.AsQualifiedName().Left
	}
	if reference != nil && reference.Kind == ast.KindIdentifier {
		b.current.referencing(reference, referenceRead, nil, false, false)
	}
}

func (b *scopeBuilder) visitExportDeclaration(node *ast.Node) {
	decl := node.AsExportDeclaration()
	if decl.ModuleSpecifier != nil {
		return
	}
	if decl.ExportClause == nil || decl.ExportClause.Kind != ast.KindNamedExports {
		return
	}
	elements := decl.ExportClause.AsNamedExports().Elements
	if elements == nil {
		return
	}
	for _, specifier := range elements.Nodes {
		local := specifier.PropertyName()
		if local == nil {
			local = specifier.Name()
		}
		if local != nil && local.Kind == ast.KindIdentifier {
			b.current.referencing(local, referenceRead, nil, false, false)
		}
	}
}

func (b *scopeBuilder) visitModuleDeclaration(node *ast.Node) {
	name := node.Name()
	if name != nil && name.Kind == ast.KindIdentifier && !ast.IsGlobalScopeAugmentation(node) {
		b.current.define(name, &Definition{Type: DefinitionTypeTSModuleName, Name: name, Node: node})
	}
	b.nest(ScopeTypeTSModule, node)
	body := node.Body()
	if body != nil {
		if body.Kind == ast.KindModuleBlock {
			b.visitAll(body.AsModuleBlock().Statements)
		} else {
			b.visit(body)
		}
	}
	b.close(node)
}

func (b *scopeBuilder) visitEnumDeclaration(node *ast.Node) {
	name := node.Name()
	b.current.define(name, &Definition{Type: DefinitionTypeTSEnumName, Name: name, Node: node})
	b.nest(ScopeTypeTSEnum, node)
	members := node.AsEnumDeclaration().Members
	if members != nil {
		for _, member := range members.Nodes {
			memberName := member.Name()
			if memberName != nil && memberName.Kind == ast.KindIdentifier {
				b.current.define(memberName, &Definition{Type: DefinitionTypeTSEnumMember, Name: memberName, Node: member})
			}
			b.visit(member.AsEnumMember().Initializer)
		}
	}
	b.close(node)
}

// ---------------------------------------------------------------------------
// Pattern visitor (eslint-scope PatternVisitor) over TS binding patterns and
// destructuring assignment targets, presented as ESTree patterns.

type patternAssignment struct {
	left  *ast.Node // ESTree AssignmentPattern.left
	right *ast.Node // ESTree AssignmentPattern.right (parentheses skipped)
}

type patternInfo struct {
	topLevel    bool
	rest        bool
	assignments []patternAssignment
}

type patternVisitor struct {
	root           *ast.Node
	assignments    []patternAssignment
	restArguments  []*ast.Node
	rightHandNodes []*ast.Node
	cb             func(id *ast.Node, info patternInfo)
}

func (p *patternVisitor) visit(node *ast.Node) {
	if node == nil {
		return
	}
	switch node.Kind {
	case ast.KindIdentifier:
		rest := len(p.restArguments) > 0 && p.restArguments[len(p.restArguments)-1] == node
		assignments := make([]patternAssignment, len(p.assignments))
		copy(assignments, p.assignments)
		p.cb(node, patternInfo{topLevel: node == p.root, rest: rest, assignments: assignments})
	case ast.KindParenthesizedExpression, ast.KindNonNullExpression, ast.KindAsExpression,
		ast.KindSatisfiesExpression, ast.KindTypeAssertionExpression:
		p.visit(node.Expression())
	case ast.KindObjectBindingPattern:
		for _, element := range node.AsBindingPattern().Elements.Nodes {
			el := element.AsBindingElement()
			if el.DotDotDotToken != nil {
				p.visitRest(element.Name())
				continue
			}
			if el.PropertyName != nil && el.PropertyName.Kind == ast.KindComputedPropertyName {
				p.rightHandNodes = append(p.rightHandNodes, el.PropertyName.AsComputedPropertyName().Expression)
			}
			if el.Initializer != nil {
				p.visitAssignmentPattern(element.Name(), ast.SkipParentheses(el.Initializer))
			} else {
				p.visit(element.Name())
			}
		}
	case ast.KindArrayBindingPattern:
		for _, element := range node.AsBindingPattern().Elements.Nodes {
			if element.Kind != ast.KindBindingElement {
				continue // OmittedExpression: hole
			}
			el := element.AsBindingElement()
			switch {
			case el.DotDotDotToken != nil:
				p.visitRest(element.Name())
			case el.Initializer != nil:
				p.visitAssignmentPattern(element.Name(), ast.SkipParentheses(el.Initializer))
			default:
				p.visit(element.Name())
			}
		}
	case ast.KindObjectLiteralExpression:
		for _, property := range node.AsObjectLiteralExpression().Properties.Nodes {
			switch property.Kind {
			case ast.KindPropertyAssignment:
				name := property.Name()
				if name != nil && name.Kind == ast.KindComputedPropertyName {
					p.rightHandNodes = append(p.rightHandNodes, name.AsComputedPropertyName().Expression)
				}
				p.visitAssignmentTarget(property.AsPropertyAssignment().Initializer)
			case ast.KindShorthandPropertyAssignment:
				init := property.AsShorthandPropertyAssignment().ObjectAssignmentInitializer
				if init != nil {
					p.visitAssignmentPattern(property.Name(), ast.SkipParentheses(init))
				} else {
					p.visit(property.Name())
				}
			case ast.KindSpreadAssignment:
				p.visitRest(ast.SkipParentheses(property.AsSpreadAssignment().Expression))
			}
		}
	case ast.KindArrayLiteralExpression:
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			switch element.Kind {
			case ast.KindOmittedExpression:
				continue
			case ast.KindSpreadElement:
				p.visitRest(ast.SkipParentheses(element.AsSpreadElement().Expression))
			default:
				p.visitAssignmentTarget(element)
			}
		}
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		p.rightHandNodes = append(p.rightHandNodes, node)
	}
}

// visitAssignmentTarget handles one element of a destructuring assignment target,
// where `target = default` is an ESTree AssignmentPattern.
func (p *patternVisitor) visitAssignmentTarget(node *ast.Node) {
	target := ast.SkipParentheses(node)
	if target.Kind == ast.KindBinaryExpression && target.AsBinaryExpression().OperatorToken.Kind == ast.KindEqualsToken {
		expr := target.AsBinaryExpression()
		p.visitAssignmentPattern(ast.SkipParentheses(expr.Left), ast.SkipParentheses(expr.Right))
		return
	}
	p.visit(target)
}

func (p *patternVisitor) visitAssignmentPattern(left *ast.Node, right *ast.Node) {
	p.assignments = append(p.assignments, patternAssignment{left: left, right: right})
	p.visit(left)
	p.rightHandNodes = append(p.rightHandNodes, right)
	p.assignments = p.assignments[:len(p.assignments)-1]
}

func (p *patternVisitor) visitRest(argument *ast.Node) {
	p.restArguments = append(p.restArguments, argument)
	p.visit(argument)
	p.restArguments = p.restArguments[:len(p.restArguments)-1]
}
