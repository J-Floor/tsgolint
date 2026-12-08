// Go port of eslint-plugin-solid's no-destructure (MIT, Copyright (c) 2021 Josh Wilson).
// Destructuring component props breaks Solid's reactivity, so the props must be
// read with property accesses. The rule reports a destructured props parameter
// and, where the rewrite is faithful, fixes it to `props.x` accesses, with
// mergeProps/splitProps (or merge/omit, Solid 2.0) for defaults and rest.
//
// Scope questions use the type checker's symbols where ESLint used its scope
// manager. The Solid version, which ESLint reads from settings.solid.version,
// comes in as the solidVersion option.
package solid_no_destructure

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const noDestructureMessage = "Destructuring component props breaks Solid's reactivity; use property access instead."

var (
	lowerCaseName = regexp.MustCompile(`^[a-z]`)
	pascalCase    = regexp.MustCompile(`^[A-Z]`)
)

// SolidNoDestructureOptions mirrors schema.json.
type SolidNoDestructureOptions struct {
	// SolidVersion is the targeted Solid major version: 2 selects merge/omit.
	// Zero, the default, means 1.x, as settings.solid.version unset does.
	SolidVersion int `json:"solidVersion,omitempty"`
}

// bindingInfo is one destructured property: the key it reads, the local
// name it binds and its default.
type bindingInfo struct {
	key      *ast.Node // Identifier, string or number literal, or the computed expression
	local    *ast.Node // the binding name
	computed bool
	init     *ast.Node
}

var SolidNoDestructureRule = rule.Rule{
	Name: "solid-no-destructure",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[SolidNoDestructureOptions](options, "solid-no-destructure")
		checker := &destructureChecker{ctx: ctx, file: ctx.SourceFile, v2: opts.SolidVersion >= 2}

		var stack []*bool // hasJSX per function being walked
		markJSX := func(node *ast.Node) {
			if len(stack) > 0 {
				*stack[len(stack)-1] = true
			}
		}
		onFunctionEnter := func(fn *ast.Node) {
			stack = append(stack, new(bool))
		}
		onFunctionExit := func(fn *ast.Node) {
			hasJSX := *stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			params := fn.Parameters()
			if len(params) != 1 || !hasJSX || !checker.isComponent(fn) {
				return
			}
			param := params[0]
			if param.Initializer() != nil || param.AsParameterDeclaration().DotDotDotToken != nil || param.Name().Kind != ast.KindObjectBindingPattern {
				return
			}
			pattern := param.Name()
			// The report runs from the pattern to the end of its type annotation, if any.
			textRange := solid_shared.Range(checker.file, pattern)
			if annotation := param.AsParameterDeclaration().Type; annotation != nil {
				textRange = core.NewTextRange(textRange.Pos(), annotation.End())
			}
			message := rule.RuleMessage{Id: "noDestructure", Description: noDestructureMessage}
			if checker.canFix(fn, pattern) {
				ctx.ReportDiagnosticWithFixes(rule.RuleDiagnostic{Range: textRange, Message: message}, func() []rule.RuleFix {
					return []rule.RuleFix{checker.fix(fn, pattern)}
				})
				return
			}
			ctx.ReportRange(textRange, message)
		}

		listeners := rule.RuleListeners{
			ast.KindJsxElement:            markJSX,
			ast.KindJsxSelfClosingElement: markJSX,
			ast.KindJsxFragment:           markJSX,
		}
		for _, kind := range []ast.Kind{ast.KindArrowFunction, ast.KindFunctionExpression,
			ast.KindFunctionDeclaration, ast.KindMethodDeclaration, ast.KindConstructor,
			ast.KindGetAccessor, ast.KindSetAccessor} {
			listeners[kind] = onFunctionEnter
			listeners[rule.ListenerOnExit(kind)] = onFunctionExit
		}
		return listeners
	},
}

// destructureChecker holds one file's state while a destructuring is checked
// and fixed.
type destructureChecker struct {
	ctx  rule.RuleContext
	file *ast.SourceFile
	v2   bool
}

// isComponent is the component test from eslint-plugin-solid: a PascalCase or
// anonymous function, not a render prop, and not a callback of a lowercase callee.
func (c *destructureChecker) isComponent(fn *ast.Node) bool {
	if name, ok := solid_shared.FunctionName(fn); ok && lowerCaseName.MatchString(name) {
		return false
	}
	parent := solid_shared.EsParent(fn)
	if parent == nil {
		return true
	}
	if parent.Kind == ast.KindJsxExpression {
		return false
	}
	if parent.Kind == ast.KindCallExpression && argumentOf(parent, fn) {
		callee := solid_shared.Unparen(parent.AsCallExpression().Expression)
		return callee.Kind == ast.KindIdentifier && pascalCase.MatchString(callee.AsIdentifier().Text)
	}
	return true
}

// argumentOf reports whether node is an argument of call, parentheses removed.
func argumentOf(call *ast.Node, node *ast.Node) bool {
	args := call.AsCallExpression().Arguments
	if args == nil {
		return false
	}
	for _, arg := range args.Nodes {
		if solid_shared.Unparen(arg) == node {
			return true
		}
	}
	return false
}

// elements are the binding elements of a props pattern.
func elements(pattern *ast.Node) []*ast.Node {
	return pattern.AsBindingPattern().Elements.Nodes
}

// isRest: `...name` in a props pattern.
func isRest(element *ast.Node) bool {
	return element.AsBindingElement().DotDotDotToken != nil
}

// infoOf is getPropertyInfo: the key, binding and default of one property, or
// false when the binding is a nested pattern.
func infoOf(element *ast.Node) (bindingInfo, bool) {
	binding := element.AsBindingElement()
	local := binding.Name()
	if local.Kind != ast.KindIdentifier {
		return bindingInfo{}, false
	}
	info := bindingInfo{key: local, local: local, init: binding.Initializer}
	if key := binding.PropertyName; key != nil {
		info.key = key
		if key.Kind == ast.KindComputedPropertyName {
			info.key = key.AsComputedPropertyName().Expression
			info.computed = true
		}
	}
	return info, true
}

// keyText is the key as the fix writes it: an identifier name, or the source text of the key.
func (c *destructureChecker) keyText(info bindingInfo) string {
	return solid_shared.Text(c.file, info.key)
}

// canFix is canFixDestructure: a rewrite is made only when it stays faithful.
func (c *destructureChecker) canFix(fn *ast.Node, pattern *ast.Node) bool {
	destructured := map[string]bool{}
	for _, element := range elements(pattern) {
		if isRest(element) {
			if element.AsBindingElement().Name().Kind != ast.KindIdentifier {
				return false
			}
			destructured[element.AsBindingElement().Name().AsIdentifier().Text] = true
			continue
		}
		info, ok := infoOf(element)
		if !ok {
			return false
		}
		destructured[info.local.AsIdentifier().Text] = true
	}

	// A default that reads another destructured prop overlaps the parameter fix.
	bindings := c.bindingSymbols(pattern)
	conflict := false
	solid_shared.Walk(pattern, func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && !isBindingName(node) {
			if symbol := c.symbolOf(node); symbol != nil && bindings[symbol] {
				conflict = true
			}
		}
	})
	if conflict {
		return false
	}

	// A name the fix introduces must not collide with, or shadow, another.
	for _, name := range []string{"props", "_props"} {
		if c.declaresOrReadsOutside(fn, pattern, name, destructured) {
			return false
		}
	}
	return true
}

// bindingSymbols are the symbols of a props pattern's bindings.
func (c *destructureChecker) bindingSymbols(pattern *ast.Node) map[*ast.Symbol]bool {
	symbols := map[*ast.Symbol]bool{}
	for _, element := range elements(pattern) {
		if name := element.AsBindingElement().Name(); name.Kind == ast.KindIdentifier {
			if symbol := c.symbolOf(name); symbol != nil {
				symbols[symbol] = true
			}
		}
	}
	return symbols
}

// symbolOf resolves an identifier to its symbol, through shorthand properties too.
func (c *destructureChecker) symbolOf(id *ast.Node) *ast.Symbol {
	if parent := id.Parent; parent != nil && parent.Kind == ast.KindShorthandPropertyAssignment && parent.Name() == id {
		return c.ctx.TypeChecker.GetShorthandAssignmentValueSymbol(parent)
	}
	return c.ctx.TypeChecker.GetSymbolAtLocation(id)
}

// isBindingName: the identifier declares a variable, parameter or import, as
// opposed to reading one or naming a property.
func isBindingName(id *ast.Node) bool {
	parent := id.Parent
	if parent == nil || parent.Name() != id {
		return false
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration, ast.KindParameter, ast.KindBindingElement,
		ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindClassDeclaration,
		ast.KindClassExpression, ast.KindImportClause, ast.KindImportSpecifier,
		ast.KindNamespaceImport, ast.KindImportEqualsDeclaration, ast.KindEnumDeclaration:
		return true
	}
	return false
}

// isReadOrWrite: an identifier that refers to a value, rather than naming a
// property or a JSX attribute.
func isValueReference(id *ast.Node) bool {
	parent := id.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindPropertyAccessExpression:
		return parent.Name() != id
	case ast.KindJsxAttribute, ast.KindQualifiedName:
		return false
	}
	return !isBindingName(id) && !ast.IsDeclarationName(id) || parent.Kind == ast.KindShorthandPropertyAssignment
}

// declaresOrReadsOutside reports whether name is declared inside fn, other
// than by the destructured bindings, or read as a value from outside fn.
func (c *destructureChecker) declaresOrReadsOutside(fn *ast.Node, pattern *ast.Node, name string, destructured map[string]bool) bool {
	found := false
	solid_shared.Walk(fn, func(node *ast.Node) {
		if found || node.Kind != ast.KindIdentifier || node.AsIdentifier().Text != name {
			return
		}
		if isBindingName(node) {
			// The destructured binding itself goes away with the fix.
			if destructured[name] && contains(pattern, node) {
				return
			}
			found = true
			return
		}
		if !isValueReference(node) {
			return
		}
		symbol := c.symbolOf(node)
		if symbol == nil || !declaredWithin(symbol, fn) {
			found = true
		}
	})
	return found
}

// declaredWithin reports whether one of symbol's declarations lies inside fn.
func declaredWithin(symbol *ast.Symbol, fn *ast.Node) bool {
	for _, declaration := range symbol.Declarations {
		if declaration.Pos() >= fn.Pos() && declaration.End() <= fn.End() {
			return true
		}
	}
	return false
}

// contains reports whether node lies within the subtree of root.
func contains(root *ast.Node, node *ast.Node) bool {
	return node.Pos() >= root.Pos() && node.End() <= root.End()
}

// fix rewrites the component: the parameter, the default and rest helpers, and
// every read of a destructured name, as one edit set.
func (c *destructureChecker) fix(fn *ast.Node, pattern *ast.Node) rule.RuleFix {
	var infos []bindingInfo
	var rest *ast.Node
	for _, element := range elements(pattern) {
		if isRest(element) {
			rest = element
			continue
		}
		info, _ := infoOf(element)
		infos = append(infos, info)
	}
	hasDefaults := false
	for _, info := range infos {
		if info.init != nil {
			hasDefaults = true
		}
	}

	mergeName, splitName := "mergeProps", "splitProps"
	if c.v2 {
		mergeName, splitName = "merge", "omit"
	}
	var helpers []string
	if hasDefaults {
		helpers = append(helpers, mergeName)
	}
	if rest != nil {
		helpers = append(helpers, splitName)
	}

	origProps := "props"
	if hasDefaults || (rest != nil && !c.v2) {
		origProps = "_props"
	}
	restName := "rest"
	if rest != nil && rest.AsBindingElement().Name().Kind == ast.KindIdentifier {
		restName = rest.AsBindingElement().Name().AsIdentifier().Text
	}

	var edits []solid_shared.Edit
	nameRange := solid_shared.Range(c.file, pattern)
	edits = append(edits, solid_shared.Edit{Start: nameRange.Pos(), End: nameRange.End(), Text: origProps})

	edits = append(edits, c.importEdits(helpers)...)

	defaults := make([]string, 0, len(infos))
	for _, info := range infos {
		if info.init != nil {
			key := c.keyText(info)
			if info.computed {
				key = "[" + key + "]"
			}
			defaults = append(defaults, key+": "+solid_shared.Text(c.file, info.init))
		}
	}
	keys := make([]string, 0, len(infos))
	for _, info := range infos {
		if info.key.Kind == ast.KindIdentifier {
			keys = append(keys, quote(info.key.AsIdentifier().Text))
		} else {
			keys = append(keys, c.keyText(info))
		}
	}
	splitArray := "[" + strings.Join(keys, ", ") + "]"

	var line string
	switch {
	case c.v2:
		if hasDefaults {
			line += fmt.Sprintf("  const props = merge({ %s }, %s);\n", strings.Join(defaults, ", "), origProps)
		}
		if rest != nil {
			omitKeys := ""
			if len(keys) > 0 {
				omitKeys = ", " + strings.Join(keys, ", ")
			}
			line += fmt.Sprintf("  const %s = omit(props%s);\n", restName, omitKeys)
		}
	case hasDefaults && rest != nil:
		line = fmt.Sprintf("  const [props, %s] = splitProps(mergeProps({ %s }, %s), %s);\n", restName, strings.Join(defaults, ", "), origProps, splitArray)
	case hasDefaults:
		line = fmt.Sprintf("  const props = mergeProps({ %s }, %s);\n", strings.Join(defaults, ", "), origProps)
	case rest != nil:
		line = fmt.Sprintf("  const [props, %s] = splitProps(%s, %s);\n", restName, origProps, splitArray)
	}
	if line != "" {
		edits = append(edits, c.helperLineEdits(fn, line)...)
	}

	for _, info := range infos {
		edits = append(edits, c.readEdits(fn, info)...)
	}
	return solid_shared.MergeEdits(c.file, edits)
}

func quote(name string) string {
	encoded, _ := json.Marshal(name)
	return string(encoded)
}

// helperLineEdits puts the helper line before the function's first statement,
// or turns an expression body into a block around it.
func (c *destructureChecker) helperLineEdits(fn *ast.Node, line string) []solid_shared.Edit {
	body := fn.Body()
	if body.Kind == ast.KindBlock {
		statements := body.AsBlock().Statements.Nodes
		if len(statements) == 0 {
			return nil
		}
		start := solid_shared.Range(c.file, statements[0]).Pos()
		return []solid_shared.Edit{{Start: start, End: start, Text: line}}
	}
	var edits []solid_shared.Edit
	inner := body
	if body.Kind == ast.KindParenthesizedExpression {
		// The arrow's own parentheses go; the block returns the expression in parentheses.
		bodyRange := solid_shared.Range(c.file, body)
		edits = append(edits,
			solid_shared.Edit{Start: bodyRange.Pos(), End: bodyRange.Pos() + 1},
			solid_shared.Edit{Start: bodyRange.End() - 1, End: bodyRange.End()})
		inner = body.AsParenthesizedExpression().Expression
	}
	innerRange := solid_shared.Range(c.file, inner)
	edits = append(edits,
		solid_shared.Edit{Start: innerRange.Pos(), End: innerRange.Pos(), Text: "{\n" + line + "  return ("},
		solid_shared.Edit{Start: innerRange.End(), End: innerRange.End(), Text: ");\n}"})
	return edits
}

// readEdits rewrites each read of a destructured binding to its props access.
func (c *destructureChecker) readEdits(fn *ast.Node, info bindingInfo) []solid_shared.Edit {
	access := "[" + c.keyText(info) + "]"
	if info.key.Kind == ast.KindIdentifier && !info.computed {
		access = "." + info.key.AsIdentifier().Text
	}
	symbol := c.symbolOf(info.local)
	var edits []solid_shared.Edit
	solid_shared.Walk(fn.Body(), func(node *ast.Node) {
		if node.Kind != ast.KindIdentifier || isBindingName(node) || !isValueReference(node) || isWrite(node) {
			return
		}
		if symbol == nil || c.symbolOf(node) != symbol {
			return
		}
		r := solid_shared.Range(c.file, node)
		edits = append(edits, solid_shared.Edit{Start: r.Pos(), End: r.End(), Text: "props" + access})
	})
	return edits
}

// isWrite: an identifier that is assigned to, which a read-only rewrite leaves alone.
func isWrite(id *ast.Node) bool {
	parent := solid_shared.EsParent(id)
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindBinaryExpression:
		binary := parent.AsBinaryExpression()
		return solid_shared.Unparen(binary.Left) == id && isAssignmentOperator(binary.OperatorToken.Kind)
	case ast.KindPrefixUnaryExpression:
		operator := parent.AsPrefixUnaryExpression().Operator
		return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken
	case ast.KindPostfixUnaryExpression:
		operator := parent.AsPostfixUnaryExpression().Operator
		return operator == ast.KindPlusPlusToken || operator == ast.KindMinusMinusToken
	}
	return false
}

func isAssignmentOperator(kind ast.Kind) bool {
	return kind >= ast.KindFirstAssignment && kind <= ast.KindLastAssignment
}

// importEdits adds the missing Solid helpers to the "solid-js" import, or adds
// the import, as eslint-plugin-solid does.
func (c *destructureChecker) importEdits(helpers []string) []solid_shared.Edit {
	if len(helpers) == 0 {
		return nil
	}
	program := c.file.Statements.Nodes
	var solidImport *ast.Node
	var lastImport *ast.Node
	for _, statement := range program {
		if statement.Kind != ast.KindImportDeclaration {
			continue
		}
		lastImport = statement
		decl := statement.AsImportDeclaration()
		if solidImport == nil && moduleName(decl.ModuleSpecifier) == "solid-js" && !isTypeOnlyImport(decl) &&
			!hasNamespaceImport(decl) {
			solidImport = statement
		}
	}
	imported := map[string]bool{}
	var named []*ast.Node
	var firstSpecifier *ast.Node
	if solidImport != nil {
		if clause := solidImport.AsImportDeclaration().ImportClause; clause != nil {
			if bindings := clause.AsImportClause().NamedBindings; bindings != nil && bindings.Kind == ast.KindNamedImports {
				named = bindings.AsNamedImports().Elements.Nodes
			}
			if clause.AsImportClause().Name() != nil {
				firstSpecifier = clause.AsImportClause().Name()
			}
		}
		for _, specifier := range named {
			imported[importedName(specifier)] = true
		}
	}
	var missing []string
	for _, helper := range helpers {
		if !imported[helper] {
			missing = append(missing, helper)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	joined := strings.Join(missing, ", ")
	switch {
	case solidImport != nil && len(named) > 0:
		end := solid_shared.Range(c.file, named[len(named)-1]).End()
		return []solid_shared.Edit{{Start: end, End: end, Text: ", " + joined}}
	case solidImport != nil && firstSpecifier != nil:
		end := solid_shared.Range(c.file, firstSpecifier).End()
		return []solid_shared.Edit{{Start: end, End: end, Text: ", { " + joined + " }"}}
	case lastImport != nil:
		end := lastImport.End()
		return []solid_shared.Edit{{Start: end, End: end, Text: "\n" + importLine(joined)}}
	}
	start := 0
	if len(program) > 0 {
		start = solid_shared.Range(c.file, program[0]).Pos()
	}
	return []solid_shared.Edit{{Start: start, End: start, Text: importLine(joined) + "\n"}}
}

func importLine(joined string) string {
	return "import { " + joined + " } from \"solid-js\";"
}

func moduleName(specifier *ast.Node) string {
	return specifier.AsStringLiteral().Text
}

func isTypeOnlyImport(decl *ast.ImportDeclaration) bool {
	return decl.ImportClause != nil && decl.ImportClause.AsImportClause().IsTypeOnly()
}

func hasNamespaceImport(decl *ast.ImportDeclaration) bool {
	clause := decl.ImportClause
	if clause == nil {
		return false
	}
	bindings := clause.AsImportClause().NamedBindings
	return bindings != nil && bindings.Kind == ast.KindNamespaceImport
}

func importedName(specifier *ast.Node) string {
	name := specifier.AsImportSpecifier().PropertyName
	if name == nil {
		name = specifier.Name()
	}
	return name.Text()
}
