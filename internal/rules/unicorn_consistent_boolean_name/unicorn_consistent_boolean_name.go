// Go port of eslint-plugin-unicorn's consistent-boolean-name (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Enforce consistent naming for boolean names.
//
// Gap: the upstream reads type annotations through aliases and interfaces, Vue and
// Svelte references, and wrapper types. This port decides boolean-ness from the type
// checker, the initializer's expression shape and JSDoc (variables, parameters and
// function returns). Fields, methods, object properties and wrappers are not ported yet.
package unicorn_consistent_boolean_name

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
)

const (
	messageID           = "consistent-boolean-name"
	messageIDNonBoolean = "non-boolean-prefix"
	messageIDRename     = "rename"

	modeAlways   = "always"
	modeProhibit = "prohibit"
	modeNever    = "never"

	stateBoolean    = "boolean"
	stateNonBoolean = "non-boolean"
	stateUnknown    = "unknown"
)

var defaultPrefixes = []string{"is", "are", "has", "have", "can", "should", "was", "were", "does", "did", "will", "requires"}

// Options mirrors schema.json. Modes are "always", "prohibit" or "never".
type Options struct {
	CheckVariables string
	CheckArguments string
	CheckFunctions string
	CheckMethods   string
	CheckFields    string
	Prefixes       []string
	Ignore         []*regexp.Regexp
}

type rawOptions struct {
	CheckVariables *string         `json:"checkVariables"`
	CheckArguments *string         `json:"checkArguments"`
	CheckFunctions *string         `json:"checkFunctions"`
	CheckMethods   *string         `json:"checkMethods"`
	CheckFields    *string         `json:"checkFields"`
	Prefixes       json.RawMessage `json:"prefixes"`
	Ignore         []string        `json:"ignore"`
}

func orDefault(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

// enabledPrefixes merges the user's prefixes over the defaults, keeping JS object key order.
// Production decodes options into maps (cmd/tsgolint/payload.go), so custom prefix order is lost there.
// J-OS sets no custom prefixes, so the default order is what runs.
func enabledPrefixes(raw json.RawMessage) []string {
	order := append([]string{}, defaultPrefixes...)
	values := map[string]bool{}
	for _, name := range defaultPrefixes {
		values[name] = true
	}
	if len(raw) > 0 && string(raw) != "null" {
		decoder := json.NewDecoder(strings.NewReader(string(raw)))
		if _, err := decoder.Token(); err == nil {
			for decoder.More() {
				key, err := decoder.Token()
				if err != nil {
					break
				}
				name, _ := key.(string)
				var enabled bool
				if err := decoder.Decode(&enabled); err != nil {
					break
				}
				if _, known := values[name]; !known {
					order = append(order, name)
				}
				values[name] = enabled
			}
		}
	}
	var result []string
	for _, name := range order {
		if values[name] {
			result = append(result, name)
		}
	}
	return result
}

func parseOptions(options any) Options {
	raw, _ := json.Marshal(options)
	var list []json.RawMessage
	if json.Unmarshal(raw, &list) == nil {
		if len(list) == 0 {
			raw = []byte("{}")
		} else {
			raw = list[0]
		}
	}
	var parsed rawOptions
	_ = json.Unmarshal(raw, &parsed)
	result := Options{
		CheckVariables: orDefault(parsed.CheckVariables, modeAlways),
		CheckArguments: orDefault(parsed.CheckArguments, modeAlways),
		CheckFunctions: orDefault(parsed.CheckFunctions, modeAlways),
		CheckMethods:   orDefault(parsed.CheckMethods, modeNever),
		CheckFields:    orDefault(parsed.CheckFields, modeNever),
		Prefixes:       enabledPrefixes(parsed.Prefixes),
	}
	for _, pattern := range parsed.Ignore {
		if compiled, err := regexp.Compile(pattern); err == nil {
			result.Ignore = append(result.Ignore, compiled)
		}
	}
	return result
}

func stripLeadingUnderscores(name string) string {
	return strings.TrimLeft(name, "_")
}

func isUpperCase(text string) bool {
	return text == strings.ToUpper(text)
}

func upperFirst(text string) string {
	if text == "" {
		return text
	}
	runes := []rune(text)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func lowerFirst(text string) string {
	if text == "" {
		return text
	}
	runes := []rune(text)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

var screamingCase = regexp.MustCompile(`^[A-Z][\dA-Z_]*$`)

func isScreamingCase(name string) bool {
	return screamingCase.MatchString(stripLeadingUnderscores(name))
}

var reactHookName = regexp.MustCompile(`^use[\dA-Z]`)

// booleanPrefix returns the first enabled prefix that the name starts with.
func booleanPrefix(name string, prefixes []string) (string, bool) {
	name = stripLeadingUnderscores(name)
	for _, prefix := range prefixes {
		if strings.HasPrefix(name, strings.ToUpper(prefix)+"_") {
			return prefix, true
		}
		if strings.HasPrefix(name, prefix) && len(name) > len(prefix) {
			next := rune(name[len(prefix)])
			if unicode.IsDigit(next) || unicode.IsUpper(next) || next == '_' {
				return prefix, true
			}
		}
	}
	return "", false
}

func replacementName(name string, prefix string) string {
	leading := name[:len(name)-len(strings.TrimLeft(name, "_"))]
	stripped := stripLeadingUnderscores(name)
	if isUpperCase(stripped) {
		return leading + strings.ToUpper(prefix) + "_" + stripped
	}
	return leading + prefix + upperFirst(stripped)
}

func reactHookReplacementName(name string, nameForPrefixCheck string, prefix string) string {
	if name == nameForPrefixCheck {
		return replacementName(name, prefix)
	}
	var hookName string
	if isScreamingCase(nameForPrefixCheck) {
		hookName = replacementName(nameForPrefixCheck, prefix)
	} else {
		hookName = prefix + upperFirst(nameForPrefixCheck)
	}
	return "use" + upperFirst(hookName)
}

func formatPrefixes(prefixes []string) string {
	quoted := make([]string, len(prefixes))
	for i, prefix := range prefixes {
		quoted[i] = "`" + prefix + "`"
	}
	return strings.Join(quoted, ", ")
}

func isFunctionLike(node *ast.Node) bool {
	if node == nil {
		return false
	}
	for node.Kind == ast.KindParenthesizedExpression {
		node = exprOf(node)
	}
	return node.Kind == ast.KindArrowFunction || node.Kind == ast.KindFunctionExpression
}

type runner struct {
	ctx    rule.RuleContext
	file   *ast.SourceFile
	c      *checker.Checker
	opts   Options
	byName map[string][]*ast.Node
	// refIndex and variables are per-file caches: the reference index and the variables built from it.
	refIndex  *referenceIndex
	variables map[variableKey]*scopeVariable
}

func (r *runner) typeOf(node *ast.Node) *checker.Type {
	return r.c.GetTypeAtLocation(node)
}

// reservedWords are the names TypeScript refuses as identifiers, from get-available-variable-name.js.
var reservedWords = map[string]bool{}

func init() {
	for _, word := range strings.Fields(`break case catch class const continue debugger default delete do else enum export extends
false finally for function if import in instanceof new null return super switch this throw true try typeof var void while with
as implements interface let package private protected public static yield any boolean constructor declare get module require
number set string symbol type from of`) {
		reservedWords[word] = true
	}
}

var identifierPattern = regexp.MustCompile(`^[\p{L}_$][\p{L}\p{Nl}\p{Nd}\p{Mn}\p{Mc}\p{Pc}$]*$`)

func isValidIdentifier(name string) bool {
	return identifierPattern.MatchString(name) && !reservedWords[name]
}

// scopeOf is the nearest enclosing scope node of a node, as in the name-replacements port.
func scopeOf(node *ast.Node) *ast.Node {
	for ancestor := node.Parent; ancestor != nil; ancestor = ancestor.Parent {
		switch ancestor.Kind {
		case ast.KindSourceFile, ast.KindBlock, ast.KindCaseBlock, ast.KindModuleBlock,
			ast.KindForStatement, ast.KindForInStatement, ast.KindForOfStatement, ast.KindCatchClause:
			return ancestor
		}
		if unicorn_shared.IsFunction(ancestor) || ancestor.Kind == ast.KindFunctionDeclaration {
			return ancestor
		}
	}
	return node
}

func declarationScope(identifier *ast.Node) *ast.Node {
	parent := identifier.Parent
	if (parent.Kind == ast.KindFunctionDeclaration || parent.Kind == ast.KindClassDeclaration) && parent.Name() == identifier && parent.Parent != nil {
		return scopeOf(parent)
	}
	return scopeOf(identifier)
}

func isDeclaredBy(symbol *ast.Symbol, identifier *ast.Node) bool {
	for _, declaration := range symbol.Declarations {
		if declaration.Name() == identifier {
			return true
		}
	}
	return false
}

func isAncestorOrSelf(scope *ast.Node, node *ast.Node) bool {
	for current := node; current != nil; current = current.Parent {
		if current == scope {
			return true
		}
	}
	return false
}

// availableName is getAvailableVariableName: append "_" until no binding visible from the anchors takes the name.
func (r *runner) availableName(candidate string, anchors []*ast.Node, identifiersByName map[string][]*ast.Node) string {
	name := candidate
	if !isValidIdentifier(name) {
		name += "_"
		if !isValidIdentifier(name) {
			return ""
		}
	}
	for r.unsafeName(name, anchors, identifiersByName) {
		name += "_"
	}
	return name
}

func (r *runner) unsafeName(candidate string, anchors []*ast.Node, identifiersByName map[string][]*ast.Node) bool {
	if candidate == "arguments" {
		for _, visible := range anchors {
			for ancestor := visible; ancestor != nil; ancestor = ancestor.Parent {
				switch ancestor.Kind {
				case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindMethodDeclaration,
					ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
					return true
				}
			}
		}
	}
	for _, identifier := range identifiersByName[candidate] {
		symbol := unicorn_shared.SymbolOfIdentifier(r.c, identifier)
		var scope *ast.Node
		if symbol != nil && isDeclaredBy(symbol, identifier) {
			scope = declarationScope(identifier)
		} else if symbol == nil {
			scope = scopeOf(identifier)
		} else {
			continue
		}
		for _, visible := range anchors {
			if isAncestorOrSelf(scope, visible) {
				return true
			}
		}
	}
	return false
}

// identifiersByName indexes every identifier of the file that is not a property name.
func identifiersByName(file *ast.SourceFile) map[string][]*ast.Node {
	found := map[string][]*ast.Node{}
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier {
			parent := node.Parent
			isProperty := (parent.Kind == ast.KindPropertyAccessExpression && parent.Name() == node) ||
				(parent.Kind == ast.KindPropertyAssignment && parent.Name() == node) ||
				(parent.Kind == ast.KindBindingElement && parent.PropertyName() == node) ||
				(parent.Kind == ast.KindPropertySignature && parent.Name() == node) ||
				(parent.Kind == ast.KindExportSpecifier && parent.PropertyName() != nil && parent.Name() == node)
			if !isProperty {
				found[node.Text()] = append(found[node.Text()], node)
			}
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(file.AsNode())
	return found
}

// references lists the identifiers that resolve to the symbol, the declaration included. A JSX tag
// name counts too, so JSX use blocks the rename; a JSX attribute name never does. Answers come from
// the per-file reference index, built by one walk of the file on first use.
func (r *runner) references(symbol *ast.Symbol) []*ast.Node {
	if symbol == nil {
		return r.referencesByWalk(symbol)
	}
	index := r.referenceIndexOf()
	var found []*ast.Node
	seen := map[*ast.Node]bool{}
	for _, candidates := range [][]*ast.Node{index.bySymbol[symbol], index.jsxTagsByName[symbol.Name]} {
		for _, candidate := range candidates {
			if !seen[candidate] {
				seen[candidate] = true
				found = append(found, candidate)
			}
		}
	}
	sort.Slice(found, func(i, j int) bool { return index.order[found[i]] < index.order[found[j]] })
	return found
}

// referencesByWalk is the uncached walk behind references, kept for the symbol-less case.
func (r *runner) referencesByWalk(symbol *ast.Symbol) []*ast.Node {
	var found []*ast.Node
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && r.identifierIsReference(node, symbol) {
			found = append(found, node)
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(r.file.AsNode())
	return found
}

// referenceIndex maps each identifier of the file to the symbol it resolves to. order is the
// source order of the walk, so merged answers keep the order a file walk gives.
type referenceIndex struct {
	order         map[*ast.Node]int
	bySymbol      map[*ast.Symbol][]*ast.Node
	jsxTagsByName map[string][]*ast.Node
}

func (r *runner) referenceIndexOf() *referenceIndex {
	if r.refIndex != nil {
		return r.refIndex
	}
	index := &referenceIndex{order: map[*ast.Node]int{}, bySymbol: map[*ast.Symbol][]*ast.Node{}, jsxTagsByName: map[string][]*ast.Node{}}
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && !isJSXAttributeName(node) {
			index.order[node] = len(index.order)
			if resolved := r.resolvedSymbol(node); resolved != nil {
				index.bySymbol[resolved] = append(index.bySymbol[resolved], node)
			}
			if isJSXTagName(node) {
				index.jsxTagsByName[node.Text()] = append(index.jsxTagsByName[node.Text()], node)
			}
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(r.file.AsNode())
	r.refIndex = index
	return index
}

// resolvedSymbol is the symbol an identifier resolves to, following local export specifiers.
func (r *runner) resolvedSymbol(node *ast.Node) *ast.Symbol {
	resolved := unicorn_shared.SymbolOfIdentifier(r.c, node)
	if parent := node.Parent; parent != nil && parent.Kind == ast.KindExportSpecifier && parent.PropertyName() == nil {
		resolved = r.c.GetExportSpecifierLocalTargetSymbol(parent)
	}
	return resolved
}

// identifierIsReference: the identifier names the symbol. An unresolved JSX tag with the same name
// still counts, since the checker may not resolve JSX tags to the local binding.
func (r *runner) identifierIsReference(node *ast.Node, symbol *ast.Symbol) bool {
	if isJSXAttributeName(node) {
		return false
	}
	resolved := r.resolvedSymbol(node)
	if isJSXTagName(node) {
		return resolved == symbol || node.Text() == symbol.Name
	}
	return resolved == symbol
}

func isJSXAttributeName(node *ast.Node) bool {
	return node.Parent != nil && node.Parent.Kind == ast.KindJsxAttribute && node.Parent.Name() == node
}

func isJSXTagName(node *ast.Node) bool {
	if node.Parent == nil {
		return false
	}
	switch node.Parent.Kind {
	case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement, ast.KindJsxClosingElement:
		return true
	}
	return false
}

func renameFixes(file *ast.SourceFile, identifiers []*ast.Node, name string) []rule.RuleFix {
	var fixes []rule.RuleFix
	for _, identifier := range identifiers {
		text := name
		parent := identifier.Parent
		if parent.Kind == ast.KindExportSpecifier && parent.PropertyName() == nil {
			text = name + " as " + identifier.Text()
		} else if parent.Kind == ast.KindShorthandPropertyAssignment ||
			(parent.Kind == ast.KindBindingElement && parent.AsBindingElement().PropertyName == nil && parent.Parent.Kind == ast.KindObjectBindingPattern) {
			text = identifier.Text() + ": " + name
		}
		fixes = append(fixes, rule.RuleFixReplaceRange(unicorn_shared.TrimmedRange(file, identifier), text))
	}
	return fixes
}

// isExportedDeclaration: the declared name is exported, so a rename would break importers.
func isExportedDeclaration(declaration *ast.Node) bool {
	if declaration == nil {
		return false
	}
	if declaration.Kind == ast.KindVariableDeclaration {
		list := declaration.Parent
		if list == nil || list.Parent == nil {
			return false
		}
		return hasExportModifier(list.Parent)
	}
	return hasExportModifier(declaration)
}

// shouldSuggestRename: an exported, re-exported or JSX-used name gets no suggestion.
func (r *runner) shouldSuggestRename(declaration *ast.Node, identifiers []*ast.Node) bool {
	if isExportedDeclaration(declaration) {
		return false
	}
	for _, identifier := range identifiers {
		parent := identifier.Parent
		if parent == nil {
			continue
		}
		switch parent.Kind {
		case ast.KindJsxOpeningElement, ast.KindJsxSelfClosingElement, ast.KindJsxClosingElement:
			return false
		}
	}
	return true
}

// nameRange is the identifier's range, extended over its type annotation as typescript-estree does.
func nameRange(file *ast.SourceFile, identifier *ast.Node) core.TextRange {
	textRange := unicorn_shared.TrimmedRange(file, identifier)
	parent := identifier.Parent
	if parent != nil && (parent.Kind == ast.KindParameter || parent.Kind == ast.KindVariableDeclaration) && parent.Name() == identifier {
		if annotation := parent.Type(); annotation != nil {
			textRange = core.NewTextRange(textRange.Pos(), unicorn_shared.TrimmedRange(file, annotation).End())
		} else if question := parent.QuestionToken(); question != nil {
			textRange = core.NewTextRange(textRange.Pos(), unicorn_shared.TrimmedRange(file, question).End())
		}
	}
	return textRange
}

// reportRename emits the consistent-boolean-name diagnostic for a name: one suggestion per
// enabled prefix, and a fix when the name is safe to rename.
func (r *runner) reportRename(identifier *ast.Node, name string, nameForPrefixCheck string, declaration *ast.Node, init *ast.Node) {
	symbol := unicorn_shared.SymbolOfIdentifier(r.c, identifier)
	identifiers := []*ast.Node{identifier}
	if symbol != nil {
		identifiers = r.references(symbol)
	}
	anchors := append([]*ast.Node{identifier}, identifiers...)
	byName := r.identifiersByNameIndex()
	message := rule.RuleMessage{Id: messageID, Description: "Boolean name `" + nameForPrefixCheck + "` should start with " + formatPrefixes(r.opts.Prefixes) + "."}
	diagnostic := rule.RuleDiagnostic{
		Range:      nameRange(r.file, identifier),
		RuleName:   ruleName,
		Message:    message,
		SourceFile: r.file,
	}
	if !r.shouldSuggestRename(declaration, identifiers) || isParameterProperty(declaration) {
		r.ctx.ReportDiagnostic(diagnostic)
		return
	}
	var suggestions []rule.RuleSuggestion
	var autofix []rule.RuleFix
	var documentedName *core.TextRange
	if declaration.Kind == ast.KindParameter {
		documentedName = r.parameterNameRange(declaration)
	}
	for index, prefix := range r.opts.Prefixes {
		replacement := r.availableName(reactHookReplacementName(name, nameForPrefixCheck, prefix), anchors, byName)
		fixes := renameFixes(r.file, identifiers, replacement)
		if documentedName != nil {
			fixes = append(fixes, rule.RuleFixReplaceRange(*documentedName, replacement))
		}
		suggestions = append(suggestions, rule.RuleSuggestion{
			Message:  rule.RuleMessage{Id: messageIDRename, Description: "Rename to `" + replacement + "`."},
			FixesArr: fixes,
		})
		// The autofix needs the plain prefixed name to be free; a conflicting name gets only suggestions.
		plain := reactHookReplacementName(name, nameForPrefixCheck, r.opts.Prefixes[0])
		if index == 0 && replacement == plain && r.isAutofixable(declaration, init) {
			autofix = fixes
		}
	}
	diagnostic.Suggestions = &suggestions
	if autofix != nil {
		diagnostic.FixesPtr = &autofix
	}
	r.ctx.ReportDiagnostic(diagnostic)
}

const ruleName = "unicorn-consistent-boolean-name"

// isUnderscoreCheckedParameter: a parameter whose underscore-only name is checked. Parameters of type
// signatures are not, so `(_: boolean) => void` stays valid while `function run(_: boolean) {}` is reported.
func isUnderscoreCheckedParameter(declaration *ast.Node) bool {
	if declaration == nil || declaration.Kind != ast.KindParameter {
		return false
	}
	switch declaration.Parent.Kind {
	case ast.KindFunctionType, ast.KindConstructorType, ast.KindCallSignature, ast.KindConstructSignature, ast.KindMethodSignature:
		return false
	}
	return true
}

func isParameterProperty(declaration *ast.Node) bool {
	return declaration != nil && declaration.Kind == ast.KindParameter && ast.HasSyntacticModifier(declaration, ast.ModifierFlagsParameterPropertyModifier)
}

// isExportSpecifierLocal: the identifier is the local side of an export specifier, shorthand included.
func isExportSpecifierLocal(identifier *ast.Node) bool {
	parent := identifier.Parent
	if parent == nil || parent.Kind != ast.KindExportSpecifier {
		return false
	}
	propertyName := parent.PropertyName()
	return propertyName == nil || propertyName == identifier
}

func (r *runner) identifiersByNameIndex() map[string][]*ast.Node {
	if r.byName == nil {
		r.byName = identifiersByName(r.file)
	}
	return r.byName
}

func (r *runner) ignoredName(name string) bool {
	for _, pattern := range r.opts.Ignore {
		if pattern.MatchString(name) {
			return true
		}
	}
	return false
}

// isFirstDeclaration: a name declared more than once (redeclared variables, overloads) is checked once, at its first declaration.
func (r *runner) isFirstDeclaration(node *ast.Node) bool {
	symbol := unicorn_shared.SymbolOfIdentifier(r.c, node.Name())
	return symbol == nil || len(symbol.Declarations) == 0 || symbol.Declarations[0] == node
}

var UnicornConsistentBooleanNameRule = rule.Rule{
	Name: ruleName,
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := parseOptions(options)
		if len(opts.Prefixes) == 0 {
			return rule.RuleListeners{}
		}
		r := &runner{ctx: ctx, file: ctx.SourceFile, c: ctx.TypeChecker, opts: opts}
		checkDeclaration := func(node *ast.Node) {
			if node.Name() == nil || node.Name().Kind != ast.KindIdentifier || !r.isFirstDeclaration(node) {
				return
			}
			r.checkVariable(node.Name(), node)
		}
		return rule.RuleListeners{
			ast.KindVariableDeclaration: func(node *ast.Node) {
				checkDeclaration(node)
			},
			ast.KindParameter: func(node *ast.Node) {
				if node.Name() == nil || node.Name().Kind != ast.KindIdentifier || node.Parent.Kind == ast.KindSetAccessor {
					return
				}
				r.checkVariable(node.Name(), node)
			},
			ast.KindFunctionDeclaration: func(node *ast.Node) {
				checkDeclaration(node)
			},
		}
	},
}

// hasExportModifier: the declaration carries the `export` keyword.
func hasExportModifier(node *ast.Node) bool {
	for _, modifier := range modifierNodes(node) {
		if modifier.Kind == ast.KindExportKeyword {
			return true
		}
	}
	return false
}
