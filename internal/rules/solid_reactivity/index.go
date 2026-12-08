// Symbol and reference index for the reactivity port. ESLint's scope manager
// gives each variable its references; here the checker's symbols do, and one
// pass over the file collects them. Declaration names are not references
// (ESLint's init references are always filtered out by the rule), JSX tag
// names are not references (ESLint's JSXIdentifier never reaches the
// Identifier branches), and names in type positions are not references.
package solid_reactivity

import (
	"regexp"
	"strconv"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
)

// reference is one read or write of a variable.
type reference struct {
	identifier *ast.Node
	write      bool
	read       bool
}

func (ref reference) isReadOnly() bool { return ref.read && !ref.write }

// index holds the per-file symbol and reference data.
type index struct {
	file    *ast.SourceFile
	checker *checker.Checker
	refs    map[*ast.Symbol][]reference
	imports importTracker
}

// bareNames is the upstream test harness switch: a name with no import before
// the use matches as if it came from solid-js, unless an import of that name
// from another module came before it. Only the tests set it, in init.
var bareNames bool

// importBinding is one named import: its declaration's start, the local name,
// and whether the module is a Solid source.
type importBinding struct {
	pos   int
	local string
	solid bool
}

// importTracker is trackImports from eslint-plugin-solid. ESLint sees only the
// imports that come before the node being checked, so each imported name keeps
// all its bindings in source order, and a lookup takes the last one before the
// node.
type importTracker struct {
	imports map[string][]importBinding
}

// sourceRegex is DEFAULT_SOURCE_REGEX.
var sourceRegex = regexp.MustCompile(`^(?:solid-js(?:/?|\b)|@solidjs/signals(?:/?|\b)|@solidjs/web(?:/?|\b))`)

// solidSourceRegex is getSolidSourceRegex: the default plus settings.solid.moduleSources.
func solidSourceRegex(moduleSources []string) *regexp.Regexp {
	if len(moduleSources) == 0 {
		return sourceRegex
	}
	escaped := make([]string, 0, len(moduleSources))
	for _, source := range moduleSources {
		escaped = append(escaped, regexp.QuoteMeta(source))
	}
	return regexp.MustCompile(sourceRegex.String() + `|^(?:` + joinAlt(escaped) + `)$`)
}

func joinAlt(parts []string) string {
	out := ""
	for i, part := range parts {
		if i > 0 {
			out += "|"
		}
		out += part
	}
	return out
}

// newIndex builds the index for file and reads its imports.
func newIndex(file *ast.SourceFile, c *checker.Checker, moduleSources []string) *index {
	idx := &index{file: file, checker: c, refs: map[*ast.Symbol][]reference{}}
	idx.imports = importTracker{imports: map[string][]importBinding{}}
	fromModule := solidSourceRegex(moduleSources)
	for _, statement := range file.Statements.Nodes {
		if statement.Kind != ast.KindImportDeclaration {
			continue
		}
		decl := statement.AsImportDeclaration()
		matches := fromModule.MatchString(decl.ModuleSpecifier.Text())
		clause := decl.ImportClause
		if clause == nil || clause.AsImportClause().NamedBindings == nil {
			continue
		}
		bindings := clause.AsImportClause().NamedBindings
		if bindings.Kind != ast.KindNamedImports {
			continue
		}
		for _, element := range bindings.AsNamedImports().Elements.Nodes {
			spec := element.AsImportSpecifier()
			local := element.Name().Text()
			imported := local
			if spec.PropertyName != nil {
				imported = spec.PropertyName.Text()
			}
			idx.imports.imports[imported] = append(idx.imports.imports[imported],
				importBinding{pos: statement.Pos(), local: local, solid: matches})
		}
	}
	idx.collect(file.AsNode())
	return idx
}

// importedBefore is the binding of name that ESLint would have seen when it
// checks at: the last Solid import of name before it. found is false when no
// such import exists. blocked is true when a non-Solid import of name comes
// before it and no Solid one does.
func (idx *index) importedBefore(name string, at *ast.Node) (local string, found bool, blocked bool) {
	for _, binding := range idx.imports.imports[name] {
		if binding.pos >= at.Pos() {
			break
		}
		if binding.solid {
			local, found = binding.local, true
		} else {
			blocked = true
		}
	}
	return local, found, blocked && !found
}

// matchImport is matchImport from trackImports: whether one of the imported
// names, as ESLint saw it at the node at, is bound to str.
func (idx *index) matchImport(at *ast.Node, names []string, str string) bool {
	for _, name := range names {
		local, found, blocked := idx.importedBefore(name, at)
		if found {
			if local == str {
				return true
			}
			continue
		}
		if bareNames && !blocked && name == str {
			return true
		}
	}
	return false
}

func (idx *index) matchImportOne(at *ast.Node, name string, str string) bool {
	return idx.matchImport(at, []string{name}, str)
}

// resolve is findVariable: the symbol of an identifier, if it is declared in
// this file. Globals and unresolved names give nil, as they do in ESLint.
func (idx *index) resolve(id *ast.Node) *ast.Symbol {
	if id == nil || id.Kind != ast.KindIdentifier {
		return nil
	}
	var sym *ast.Symbol
	if parent := id.Parent; parent != nil && parent.Kind == ast.KindShorthandPropertyAssignment && parent.Name() == id {
		sym = idx.checker.GetShorthandAssignmentValueSymbol(parent)
	} else {
		sym = idx.checker.GetSymbolAtLocation(id)
	}
	if sym == nil || !idx.declaredInFile(sym) {
		return nil
	}
	return sym
}

func (idx *index) declaredInFile(sym *ast.Symbol) bool {
	for _, decl := range sym.Declarations {
		if ast.GetSourceFileOfNode(decl) == idx.file {
			return true
		}
	}
	return false
}

// refsOf is variable.references.
func (idx *index) refsOf(sym *ast.Symbol) []reference {
	return idx.refs[sym]
}

// collect records the references of every identifier under node, in source order.
func (idx *index) collect(node *ast.Node) {
	if node.Kind == ast.KindIdentifier {
		idx.record(node)
		return
	}
	switch node.Kind {
	case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement:
		// The tag name is JSXIdentifier in ESTree, never a reference here.
		idx.collectAttributes(node)
		return
	case ast.KindJsxClosingElement, ast.KindJsxOpeningFragment, ast.KindJsxClosingFragment:
		return
	case ast.KindJsxAttribute:
		if init := node.Initializer(); init != nil {
			idx.collect(init)
		}
		return
	}
	if isTypeNodeKind(node) {
		return
	}
	node.ForEachChild(func(child *ast.Node) bool {
		idx.collect(child)
		return false
	})
}

func (idx *index) collectAttributes(element *ast.Node) {
	attributes := element.Attributes()
	if attributes == nil {
		return
	}
	for _, attribute := range attributes.Properties() {
		idx.collect(attribute)
	}
}

func isTypeNodeKind(node *ast.Node) bool {
	return ast.IsPartOfTypeNode(node)
}

// record adds an identifier as a reference of its variable, when it is one.
func (idx *index) record(id *ast.Node) {
	if isDeclarationName(id) || isJsxAttributeName(id) || isPropertyName(id) {
		return
	}
	if ast.IsPartOfTypeNode(id) {
		return
	}
	sym := idx.resolve(id)
	if sym == nil {
		return
	}
	write, read := classifyAccess(id)
	idx.refs[sym] = append(idx.refs[sym], reference{identifier: id, write: write, read: read})
}

// isPropertyName reports whether id is a name that never refers to a variable:
// the name of a property access, a property assignment, a class or object
// member, or the right side of a qualified name. Skipping them saves a checker
// lookup per name.
func isPropertyName(id *ast.Node) bool {
	parent := id.Parent
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindPropertyAccessExpression, ast.KindPropertyAssignment,
		ast.KindMethodDeclaration, ast.KindPropertyDeclaration,
		ast.KindGetAccessor, ast.KindSetAccessor:
		return parent.Name() == id
	case ast.KindQualifiedName:
		return parent.AsQualifiedName().Right == id
	}
	return false
}

func isJsxAttributeName(id *ast.Node) bool {
	return id.Parent != nil && id.Parent.Kind == ast.KindJsxAttribute && id.Parent.Name() == id
}

// isDeclarationName reports whether id names a declaration: a binding, a
// function, a class or an import.
func isDeclarationName(id *ast.Node) bool {
	parent := id.Parent
	if parent == nil || parent.Name() != id {
		return false
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration, ast.KindParameter, ast.KindBindingElement,
		ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindClassDeclaration,
		ast.KindClassExpression, ast.KindImportSpecifier, ast.KindImportClause,
		ast.KindNamespaceImport, ast.KindImportEqualsDeclaration:
		return true
	}
	return false
}

// classifyAccess says whether an identifier reads and writes its variable: an
// `=` target writes, a compound assignment and `++`/`--` do both, and a
// destructuring target inside an assignment writes.
func classifyAccess(id *ast.Node) (write bool, read bool) {
	cur := id
	for {
		parent := esParent(cur)
		if parent == nil {
			return false, true
		}
		switch parent.Kind {
		case ast.KindBinaryExpression:
			binary := parent.AsBinaryExpression()
			if !ast.IsAssignmentOperator(binary.OperatorToken.Kind) {
				return false, true
			}
			if unparen(binary.Left) != cur {
				return false, true
			}
			if binary.OperatorToken.Kind == ast.KindEqualsToken {
				return true, false
			}
			return true, true
		case ast.KindPrefixUnaryExpression, ast.KindPostfixUnaryExpression:
			if op := unaryOperator(parent); op == ast.KindPlusPlusToken || op == ast.KindMinusMinusToken {
				return true, true
			}
			return false, true
		case ast.KindForInStatement, ast.KindForOfStatement:
			if unparen(parent.Initializer()) == cur {
				return true, false
			}
			return false, true
		case ast.KindArrayLiteralExpression, ast.KindObjectLiteralExpression,
			ast.KindSpreadElement, ast.KindPropertyAssignment, ast.KindShorthandPropertyAssignment:
			cur = parent
			continue
		}
		return false, true
	}
}

// declaredVariables is getDeclaredVariables: the symbols bound by the names of a
// declaration, in source order.
func (idx *index) declaredVariables(decl *ast.Node) []*ast.Symbol {
	var names []*ast.Node
	switch decl.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindClassDeclaration:
		if decl.Name() != nil {
			names = append(names, decl.Name())
		}
	default:
		collectBindingNames(decl.Name(), &names)
	}
	var out []*ast.Symbol
	for _, name := range names {
		if sym := idx.resolve(name); sym != nil {
			out = append(out, sym)
		}
	}
	return out
}

// collectBindingNames gathers the identifiers a binding name declares.
func collectBindingNames(name *ast.Node, out *[]*ast.Node) {
	if name == nil {
		return
	}
	switch name.Kind {
	case ast.KindIdentifier:
		*out = append(*out, name)
	case ast.KindArrayBindingPattern, ast.KindObjectBindingPattern:
		for _, element := range patternElements(name) {
			if element.Kind == ast.KindBindingElement {
				collectBindingNames(element.Name(), out)
			}
		}
	}
}

// patternElements are the elements of a binding pattern.
func patternElements(pattern *ast.Node) []*ast.Node {
	return pattern.AsBindingPattern().Elements.Nodes
}

// variableDefinition is the first declaration of a symbol: ESLint's defs[0].
func variableDefinition(sym *ast.Symbol) *ast.Node {
	if sym == nil || len(sym.Declarations) == 0 {
		return nil
	}
	return sym.Declarations[0]
}

// nthDestructuredVariable is getNthDestructuredVar: the variable bound to the
// nth element of an array pattern, or to the property keyed by n in an object
// pattern, when that element is a plain identifier.
func (idx *index) nthDestructuredVariable(id *ast.Node, n int) *ast.Symbol {
	if id == nil {
		return nil
	}
	switch id.Kind {
	case ast.KindArrayLiteralExpression:
		// An assignment target such as `[a] = createSignal()` is an array literal.
		return idx.nthArrayVariable(id.AsArrayLiteralExpression().Elements.Nodes, n)
	case ast.KindArrayBindingPattern:
		return idx.nthArrayVariable(patternElements(id), n)
	case ast.KindObjectBindingPattern:
		for _, element := range patternElements(id) {
			if element.Kind != ast.KindBindingElement {
				continue
			}
			key := element.PropertyName()
			if key == nil || !literalKeyIs(key, n) {
				continue
			}
			if element.Initializer() != nil {
				return nil
			}
			return idx.identifierVariable(element.Name())
		}
	case ast.KindObjectLiteralExpression:
		for _, property := range id.AsObjectLiteralExpression().Properties.Nodes {
			if property.Kind != ast.KindPropertyAssignment {
				continue
			}
			if key := property.Name(); key == nil || !literalKeyIs(key, n) {
				continue
			}
			return idx.identifierVariable(unparen(property.Initializer()))
		}
	}
	return nil
}

// nthArrayVariable is the variable of element n of an array pattern or literal,
// when that element is a plain identifier.
func (idx *index) nthArrayVariable(elements []*ast.Node, n int) *ast.Symbol {
	if n < 0 || n >= len(elements) {
		return nil
	}
	element := elements[n]
	if element.Kind == ast.KindBindingElement {
		if element.AsBindingElement().DotDotDotToken != nil || element.Initializer() != nil {
			return nil
		}
		return idx.identifierVariable(element.Name())
	}
	return idx.identifierVariable(element)
}

// literalKeyIs: a literal property key whose value is n, as ESTree compares it.
func literalKeyIs(key *ast.Node, n int) bool {
	if key.Kind != ast.KindNumericLiteral && key.Kind != ast.KindStringLiteral {
		return false
	}
	value, ok := solid_shared.StaticString(key)
	return ok && value == strconv.Itoa(n)
}

// identifierVariable is findVariable on an identifier node, or nil.
func (idx *index) identifierVariable(node *ast.Node) *ast.Symbol {
	if node == nil || node.Kind != ast.KindIdentifier {
		return nil
	}
	return idx.resolve(node)
}

// returnedVariable is getReturnedVar: the variable of a plain identifier target.
func (idx *index) returnedVariable(id *ast.Node) *ast.Symbol {
	return idx.identifierVariable(id)
}
