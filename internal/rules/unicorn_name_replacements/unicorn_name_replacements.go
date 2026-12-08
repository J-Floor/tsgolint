// Go port of eslint-plugin-unicorn's name-replacements (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Disallow abbreviated or discouraged identifier names, and rename them when the replacement is unambiguous.
//
// Gaps, all covered by the tests that are skipped: checkProperties (property
// names), checkFilenames, the CSS, HTML and data-file identifiers, and the Vue
// template case. A shorthand object value (`{err}`) is not linked to its
// variable by the checker, so a rename does not rewrite it.
package unicorn_name_replacements

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	messageReplace    = "replace"
	messageSuggestion = "suggestion"
	messageRename     = "rename"
	anotherName       = "A more descriptive name will do too."
)

// ImportCheck is checkDefaultAndNamespaceImports or checkShorthandImports:
// false, true, or "internal" (the default, only for modules inside the project).
type ImportCheck int

const (
	importCheckInternal ImportCheck = iota
	importCheckOff
	importCheckOn
)

// MarshalJSON writes the option back in its schema form: false, true or "internal".
func (c ImportCheck) MarshalJSON() ([]byte, error) {
	switch c {
	case importCheckOff:
		return []byte("false"), nil
	case importCheckOn:
		return []byte("true"), nil
	}
	return []byte(`"internal"`), nil
}

// UnmarshalJSON accepts a boolean or "internal".
func (c *ImportCheck) UnmarshalJSON(value []byte) error {
	var flag bool
	if err := json.Unmarshal(value, &flag); err == nil {
		if flag {
			*c = importCheckOn
		} else {
			*c = importCheckOff
		}
		return nil
	}
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return err
	}
	if text != "internal" {
		return fmt.Errorf("unexpected import check %q", text)
	}
	*c = importCheckInternal
	return nil
}

// UnicornNameReplacementsOptions mirrors schema.json.
type UnicornNameReplacementsOptions struct {
	CheckProperties                 bool                       `json:"checkProperties,omitempty"`
	CheckVariables                  *bool                      `json:"checkVariables,omitempty"`
	CheckDefaultAndNamespaceImports *ImportCheck               `json:"checkDefaultAndNamespaceImports,omitempty"`
	CheckShorthandImports           *ImportCheck               `json:"checkShorthandImports,omitempty"`
	CheckShorthandProperties        bool                       `json:"checkShorthandProperties,omitempty"`
	CheckFilenames                  *bool                      `json:"checkFilenames,omitempty"`
	ExtendDefaultReplacements       *bool                      `json:"extendDefaultReplacements,omitempty"`
	Replacements                    map[string]json.RawMessage `json:"replacements,omitempty"`
	ExtendDefaultAllowList          *bool                      `json:"extendDefaultAllowList,omitempty"`
	AllowList                       map[string]bool            `json:"allowList,omitempty"`
	Ignore                          []string                   `json:"ignore,omitempty"`
}

// preparedOptions is prepareOptions: the dictionary, allow list and ignore patterns in effect.
type preparedOptions struct {
	replacements        map[string]map[string]bool
	allowList           map[string]bool
	ignore              []*regexp.Regexp
	variables           bool
	filenames           bool
	shorthandProperties bool
	defaults            ImportCheck
	shorthands          ImportCheck
}

var validIdentifier = regexp.MustCompile(`^[\p{L}\p{Nl}$_][\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}$\x{200c}\x{200d}]*$`)

func prepare(options UnicornNameReplacementsOptions) preparedOptions {
	prepared := preparedOptions{
		variables:           options.CheckVariables == nil || *options.CheckVariables,
		filenames:           options.CheckFilenames == nil || *options.CheckFilenames,
		shorthandProperties: options.CheckShorthandProperties,
	}
	prepared.defaults = importCheckInternal
	if options.CheckDefaultAndNamespaceImports != nil {
		prepared.defaults = *options.CheckDefaultAndNamespaceImports
	}
	prepared.shorthands = importCheckInternal
	if options.CheckShorthandImports != nil {
		prepared.shorthands = *options.CheckShorthandImports
	}

	extend := options.ExtendDefaultReplacements == nil || *options.ExtendDefaultReplacements
	replacements := map[string]map[string]bool{}
	if extend {
		for name, values := range defaultReplacements {
			replacements[name] = values
		}
	}
	for name, raw := range options.Replacements {
		if string(raw) == "false" {
			replacements[name] = map[string]bool{}
			continue
		}
		var values map[string]bool
		_ = json.Unmarshal(raw, &values)
		merged := map[string]bool{}
		if extend {
			for key, value := range defaultReplacements[name] {
				merged[key] = value
			}
		}
		for key, value := range values {
			merged[key] = value
		}
		replacements[name] = merged
	}
	prepared.replacements = replacements

	prepared.allowList = map[string]bool{}
	if options.ExtendDefaultAllowList == nil || *options.ExtendDefaultAllowList {
		for name, value := range defaultAllowList {
			prepared.allowList[name] = value
		}
	}
	for name, value := range options.AllowList {
		prepared.allowList[name] = value
	}

	for _, pattern := range append(append([]string{}, defaultIgnore...), options.Ignore...) {
		prepared.ignore = append(prepared.ignore, regexp.MustCompile(pattern))
	}
	return prepared
}

func isUpperCase(text string) bool {
	return text == strings.ToUpper(text)
}

func lowerFirst(text string) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return text
	}
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func upperFirst(text string) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return text
	}
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func isUpperFirst(text string) bool {
	runes := []rune(text)
	return len(runes) > 0 && isUpperCase(string(runes[0]))
}

// wordReplacements is getWordReplacements: the replacements of one word, in its case.
func wordReplacements(word string, options preparedOptions) []string {
	replacement, ok := options.replacements[lowerFirst(word)]
	if !ok {
		replacement, ok = options.replacements[word]
	}
	if !ok {
		replacement, ok = options.replacements[upperFirst(word)]
	}
	if !ok || isUpperCase(word) || options.allowList[word] {
		return nil
	}
	transform := lowerFirst
	if isUpperFirst(word) {
		transform = upperFirst
	}
	var names []string
	for name, enabled := range replacement {
		if enabled {
			names = append(names, transform(name))
		}
	}
	sort.SliceStable(names, func(i, j int) bool {
		return localeLess(names[i], names[j])
	})
	return names
}

// localeLess approximates localeCompare: case-insensitive first, lower case before upper case.
func localeLess(a, b string) bool {
	la, lb := strings.ToLower(a), strings.ToLower(b)
	if la != lb {
		return la < lb
	}
	return a > b
}

// splitWords splits at each character that is not a lowercase letter, and after each non-letter.
func splitWords(name string) []string {
	runes := []rune(name)
	var words []string
	start := 0
	for index := 1; index <= len(runes); index++ {
		if index == len(runes) {
			words = append(words, string(runes[start:index]))
			break
		}
		boundary := !unicode.IsLower(runes[index]) || !unicode.IsLetter(runes[index-1])
		if boundary {
			words = append(words, string(runes[start:index]))
			start = index
		}
	}
	var filtered []string
	for _, word := range words {
		if word != "" {
			filtered = append(filtered, word)
		}
	}
	return filtered
}

type replacements struct {
	total   int
	samples []string
}

var lowerASCII = regexp.MustCompile(`^[a-z]+$`)
var lowerASCIIInsensitive = regexp.MustCompile(`(?i)^[a-z]+$`)

// nameReplacements is getNameReplacements, with the limit of three samples.
func nameReplacements(name string, options preparedOptions) replacements {
	if isUpperCase(name) || options.allowList[name] || matchesIgnore(name, options) {
		return replacements{}
	}
	if exact := wordReplacements(name, options); len(exact) > 0 {
		return replacements{total: len(exact), samples: head(exact, 3)}
	}
	if lowerASCII.MatchString(name) {
		return replacements{}
	}
	words := splitWords(name)
	hasReplacements := false
	var combinations [][]string
	for _, word := range words {
		if found := wordReplacements(word, options); len(found) > 0 {
			hasReplacements = true
			combinations = append(combinations, found)
			continue
		}
		combinations = append(combinations, []string{word})
	}
	if !hasReplacements {
		return replacements{}
	}
	total, samples := cartesianSamples(combinations, 3)
	joined := make([]string, 0, len(samples))
	for _, parts := range samples {
		// `retVal` -> `returnValue` + `Value` -> `returnValue`: drop a word that ends the word before it.
		kept := []string{}
		for index, word := range parts {
			if index > 0 && lowerASCIIInsensitive.MatchString(word) && strings.HasSuffix(parts[index-1], word) {
				continue
			}
			kept = append(kept, word)
		}
		joined = append(joined, strings.Join(kept, ""))
	}
	return replacements{total: total, samples: joined}
}

func head(list []string, count int) []string {
	if len(list) > count {
		return list[:count]
	}
	return list
}

func matchesIgnore(name string, options preparedOptions) bool {
	for _, pattern := range options.ignore {
		if pattern.MatchString(name) {
			return true
		}
	}
	return false
}

// cartesianSamples is cartesianProductSamples: the total and the first length combinations.
func cartesianSamples(combinations [][]string, length int) (int, [][]string) {
	total := 1
	for _, items := range combinations {
		total *= len(items)
	}
	count := total
	if length < count {
		count = length
	}
	samples := make([][]string, 0, count)
	for sampleIndex := 0; sampleIndex < count; sampleIndex++ {
		remaining := sampleIndex
		combination := make([]string, len(combinations))
		for combinationIndex := len(combinations) - 1; combinationIndex >= 0; combinationIndex-- {
			items := combinations[combinationIndex]
			index := remaining % len(items)
			remaining = (remaining - index) / len(items)
			combination[combinationIndex] = items[index]
		}
		samples = append(samples, combination)
	}
	return total, samples
}

// message is getMessage.
func message(discouraged string, reps replacements, nameType string) rule.RuleMessage {
	if reps.total == 1 {
		return rule.RuleMessage{Id: messageReplace, Description: fmt.Sprintf("The %s `%s` should be named `%s`. %s", nameType, discouraged, reps.samples[0], anotherName)}
	}
	quoted := make([]string, 0, len(reps.samples))
	for _, sample := range reps.samples {
		quoted = append(quoted, "`"+sample+"`")
	}
	replacementsText := strings.Join(quoted, ", ")
	if omitted := reps.total - len(reps.samples); omitted > 0 {
		count := fmt.Sprint(omitted)
		if omitted > 99 {
			count = "99+"
		}
		replacementsText += ", ... (" + count + " more omitted)"
	}
	return rule.RuleMessage{Id: messageSuggestion, Description: fmt.Sprintf("Please rename the %s `%s`. Suggested names are: %s. %s", nameType, discouraged, replacementsText, anotherName)}
}

func isValidIdentifier(name string) bool {
	return validIdentifier.MatchString(name) && !typescriptReservedWords[name]
}

// variable is one declared name: its identifier and the symbol it declares.
type variable struct {
	identifier *ast.Node
	symbol     *ast.Symbol
	exported   bool
	parameter  bool
}

// bindingIdentifiers lists the identifiers a binding name declares, with whether each is a shorthand pattern element.
func bindingIdentifiers(name *ast.Node, out *[]*ast.Node) {
	if name == nil {
		return
	}
	switch name.Kind {
	case ast.KindIdentifier:
		*out = append(*out, name)
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		for _, element := range name.Elements() {
			if element.Kind == ast.KindBindingElement {
				bindingIdentifiers(element.Name(), out)
			}
		}
	}
}

func hasExportModifier(node *ast.Node) bool {
	return ast.HasSyntacticModifier(node, ast.ModifierFlagsExport)
}

// collectVariables lists every declared name of the file, in source order.
func collectVariables(c *checker.Checker, file *ast.SourceFile) []variable {
	var found []*variable
	add := func(identifier *ast.Node, exported bool, parameter bool) {
		if identifier == nil || identifier.Kind != ast.KindIdentifier {
			return
		}
		symbol := c.GetSymbolAtLocation(identifier)
		found = append(found, &variable{identifier: identifier, symbol: symbol, exported: exported, parameter: parameter})
	}
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		switch node.Kind {
		case ast.KindVariableDeclaration:
			// A catch parameter is a VariableDeclaration too, collected by the CatchClause case.
			if node.Parent == nil || node.Parent.Kind != ast.KindCatchClause {
				var names []*ast.Node
				bindingIdentifiers(node.Name(), &names)
				exported := node.Parent != nil && node.Parent.Parent != nil && hasExportModifier(node.Parent.Parent)
				for _, name := range names {
					add(name, exported, false)
				}
			}
		case ast.KindParameter:
			// An index signature parameter (`[key: string]: T`) declares no variable.
			if node.Parent == nil || node.Parent.Kind != ast.KindIndexSignature {
				var names []*ast.Node
				bindingIdentifiers(node.Name(), &names)
				for _, name := range names {
					add(name, false, true)
				}
			}
		case ast.KindTypeParameter:
			// Generic parameters, `infer` and mapped type keys all declare a type parameter.
			add(node.Name(), false, false)
		case ast.KindModuleDeclaration:
			// `namespace Str {}` and `declare module Utils {}`; string-literal module names are skipped by add.
			add(node.Name(), hasExportModifier(node), false)
		case ast.KindFunctionDeclaration, ast.KindClassDeclaration, ast.KindInterfaceDeclaration,
			ast.KindTypeAliasDeclaration, ast.KindEnumDeclaration:
			if name := node.Name(); name != nil {
				add(name, hasExportModifier(node), false)
			}
		case ast.KindFunctionExpression, ast.KindClassExpression:
			if name := node.Name(); name != nil {
				add(name, false, false)
			}
		case ast.KindCatchClause:
			if declaration := node.AsCatchClause().VariableDeclaration; declaration != nil {
				var names []*ast.Node
				bindingIdentifiers(declaration.Name(), &names)
				for _, name := range names {
					add(name, false, false)
				}
			}
		case ast.KindImportClause:
			if name := node.Name(); name != nil {
				add(name, false, false)
			}
		case ast.KindNamespaceImport, ast.KindImportSpecifier, ast.KindImportEqualsDeclaration:
			add(node.Name(), false, false)
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(file.AsNode())
	sort.SliceStable(found, func(i, j int) bool {
		return found[i].identifier.Pos() < found[j].identifier.Pos()
	})
	out := make([]variable, 0, len(found))
	for _, v := range found {
		out = append(out, *v)
	}
	return out
}

// references lists the identifiers that resolve to the symbol, the declaration included.
func references(c *checker.Checker, file *ast.SourceFile, symbol *ast.Symbol) []*ast.Node {
	var found []*ast.Node
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && unicorn_shared.SymbolOfIdentifier(c, node) == symbol {
			found = append(found, node)
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(file.AsNode())
	return found
}

// isInternalImport: the module is a relative or absolute path, not a package.
func isInternalImport(source string) bool {
	return !strings.Contains(source, "node_modules") && (strings.HasPrefix(source, ".") || strings.HasPrefix(source, "/"))
}

// importSource is the module a binding comes from, or false when it is not an import.
func importSource(identifier *ast.Node) (string, bool) {
	parent := identifier.Parent
	for parent != nil && parent.Kind != ast.KindImportDeclaration && parent.Kind != ast.KindVariableDeclaration && parent.Kind != ast.KindImportEqualsDeclaration {
		parent = parent.Parent
	}
	if parent == nil {
		return "", false
	}
	if parent.Kind == ast.KindImportDeclaration {
		text, _ := unicorn_shared.StaticStringValue(parent.AsImportDeclaration().ModuleSpecifier)
		return text, true
	}
	return "", false
}

// requireSource is the module of a static `require('…')` call.
func requireSource(node *ast.Node) (string, bool) {
	if node.Kind != ast.KindCallExpression || node.QuestionDotToken() != nil {
		return "", false
	}
	callee := node.AsCallExpression().Expression
	args := node.Arguments()
	if callee.Kind != ast.KindIdentifier || callee.AsIdentifier().Text != "require" || len(args) != 1 {
		return "", false
	}
	return unicorn_shared.StaticStringValue(args[0])
}

// commentAttachmentParent is the node a comment can sit in front of, with a variable statement standing in for its declarator list.
func commentAttachmentParent(node *ast.Node) *ast.Node {
	parent := node.Parent
	if parent != nil && parent.Kind == ast.KindVariableDeclarationList {
		parent = parent.Parent
	}
	return parent
}

// canHaveAttachedComment mirrors the declaration kinds upstream climbs through to find a leading comment.
func canHaveAttachedComment(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindBinaryExpression:
		return ast.IsAssignmentOperator(node.AsBinaryExpression().OperatorToken.Kind)
	case ast.KindExportAssignment, ast.KindExpressionStatement, ast.KindMethodDeclaration, ast.KindPropertyAssignment,
		ast.KindShorthandPropertyAssignment, ast.KindPropertyDeclaration, ast.KindPropertySignature,
		ast.KindTypeAliasDeclaration, ast.KindVariableDeclaration, ast.KindVariableStatement:
		return true
	}
	return false
}

// attachedComment is the comment directly in front of the node, or of the declaration it belongs to, with at most one blank line between.
func attachedComment(file *ast.SourceFile, node *ast.Node) *unicorn_shared.Token {
	commentable := node
	previous := lastTokenBefore(file, commentable)
	for (previous == nil || !previous.IsComment()) && canHaveAttachedComment(commentAttachmentParent(commentable)) {
		commentable = commentAttachmentParent(commentable)
		previous = lastTokenBefore(file, commentable)
	}
	if previous == nil || !previous.IsComment() {
		return nil
	}
	start := unicorn_shared.TrimmedRange(file, commentable).Pos()
	if strings.Count(file.Text()[previous.End:start], "\n") > 1 {
		return nil
	}
	return previous
}

func lastTokenBefore(file *ast.SourceFile, node *ast.Node) *unicorn_shared.Token {
	tokens := unicorn_shared.Tokens(file, 0, unicorn_shared.TrimmedRange(file, node).Pos())
	if len(tokens) == 0 {
		return nil
	}
	return &tokens[len(tokens)-1]
}

// hasJSDocParamComment: the function has an attached JSDoc block comment with @param.
func hasJSDocParamComment(file *ast.SourceFile, function *ast.Node) bool {
	if function == nil {
		return false
	}
	comment := attachedComment(file, function)
	if comment == nil || comment.Kind != ast.KindMultiLineCommentTrivia {
		return false
	}
	body := strings.TrimPrefix(strings.TrimSuffix(file.Text()[comment.Pos:comment.End], "*/"), "/*")
	return strings.HasPrefix(strings.TrimLeft(body, " \t\r\n"), "*") && regexp.MustCompile(`@param\b`).MatchString(body)
}

// shouldCheckImportName is shouldCheckDefaultOrNamespaceImportName and the shorthand check.
func shouldCheckImportName(v variable, options preparedOptions) bool {
	identifier := v.identifier
	parent := identifier.Parent
	isDefaultOrNamespace := false
	shorthand := false
	switch parent.Kind {
	case ast.KindImportClause, ast.KindNamespaceImport:
		isDefaultOrNamespace = true
	case ast.KindImportSpecifier:
		shorthand = parent.AsImportSpecifier().PropertyName == nil
		if parent.AsImportSpecifier().PropertyName != nil && parent.AsImportSpecifier().PropertyName.Kind == ast.KindIdentifier &&
			parent.AsImportSpecifier().PropertyName.AsIdentifier().Text == "default" {
			isDefaultOrNamespace = true
		}
	}
	source, isImport := importSource(identifier)
	if parent.Kind == ast.KindVariableDeclaration && parent.Name() == identifier && parent.Initializer() != nil {
		// `const foo = require('…')` binds a module like a default import.
		if required, ok := requireSource(parent.Initializer()); ok {
			isDefaultOrNamespace = true
			source, isImport = required, true
		}
	}
	internal := isImport && isInternalImport(source)
	if isDefaultOrNamespace {
		if options.defaults == importCheckOff {
			return false
		}
		if options.defaults == importCheckInternal && !internal {
			return false
		}
	}
	if shorthand {
		if options.shorthands == importCheckOff {
			return false
		}
		if options.shorthands == importCheckInternal && !internal {
			return false
		}
	}
	return true
}

// renameFixes replaces every identifier of the variable with the new name.
func renameFixes(file *ast.SourceFile, identifiers []*ast.Node, name string) []rule.RuleFix {
	var fixes []rule.RuleFix
	for _, identifier := range identifiers {
		text := name
		parent := identifier.Parent
		if parent.Kind == ast.KindImportSpecifier && parent.AsImportSpecifier().PropertyName == nil {
			text = identifier.AsIdentifier().Text + " as " + name
		} else if parent.Kind == ast.KindShorthandPropertyAssignment ||
			(parent.Kind == ast.KindBindingElement && parent.AsBindingElement().PropertyName == nil && parent.Parent.Kind == ast.KindObjectBindingPattern) {
			text = identifier.AsIdentifier().Text + ": " + name
		}
		fixes = append(fixes, rule.RuleFixReplaceRange(unicorn_shared.TrimmedRange(file, identifier), text))
	}
	return fixes
}

// isShorthandPattern reports a shorthand destructuring element, which the default options leave alone.
func isShorthandPattern(identifier *ast.Node) bool {
	parent := identifier.Parent
	return parent.Kind == ast.KindBindingElement && parent.AsBindingElement().PropertyName == nil &&
		parent.AsBindingElement().Initializer == nil && parent.Parent.Kind == ast.KindObjectBindingPattern
}

// identifierNamesInFile are the names a variable could collide with: every identifier
// except property names, which live in their own namespace.
func identifierNamesInFile(file *ast.SourceFile) map[string]bool {
	names := map[string]bool{}
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier {
			parent := node.Parent
			isProperty := (parent.Kind == ast.KindPropertyAccessExpression && parent.Name() == node) ||
				(parent.Kind == ast.KindPropertyAssignment && parent.Name() == node)
			if !isProperty {
				names[node.AsIdentifier().Text] = true
			}
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(file.AsNode())
	return names
}

// reportFilename is the filename check, reported on the whole program.
func reportFilename(ctx rule.RuleContext, file *ast.SourceFile, options preparedOptions) {
	filename := filepathBase(file.FileName())
	extension := filepathExt(filename)
	reps := nameReplacements(strings.TrimSuffix(filename, extension), options)
	if reps.total == 0 {
		return
	}
	for index, sample := range reps.samples {
		reps.samples[index] = sample + extension
	}
	start := scanner.SkipTrivia(file.Text(), 0)
	ctx.ReportRange(core.NewTextRange(start, len(file.Text())), message(filename, reps, "filename"))
}

func filepathBase(path string) string {
	if index := strings.LastIndexAny(path, "/\\"); index >= 0 {
		return path[index+1:]
	}
	return path
}

func filepathExt(name string) string {
	if index := strings.LastIndex(name, "."); index > 0 {
		return name[index:]
	}
	return ""
}

// processFile reports the variables of the whole file.
func processFile(ctx rule.RuleContext, file *ast.SourceFile, options preparedOptions, unsafeNames map[string]bool) {
	unsafeNames = identifierNamesInFile(file)
	if options.filenames {
		reportFilename(ctx, file, options)
	}
	if !options.variables {
		return
	}
	variables := collectVariables(ctx.TypeChecker, file)
	fixerNames := fixerNameTracker{}
	collisions := nameIndex{file: file}
	type problem struct {
		node        *ast.Node
		message     rule.RuleMessage
		fixes       []rule.RuleFix
		suggestions []rule.RuleSuggestion
	}
	var problems []problem
	for index := range variables {
		v := variables[index]
		name := v.identifier.AsIdentifier().Text
		if !shouldCheckImportName(v, options) {
			continue
		}
		if !options.shorthandProperties && isShorthandPattern(v.identifier) {
			continue
		}
		reps := nameReplacements(name, options)
		if reps.total == 0 {
			continue
		}
		var identifiers []*ast.Node
		if v.symbol != nil {
			identifiers = references(ctx.TypeChecker, file, v.symbol)
		} else {
			identifiers = []*ast.Node{v.identifier}
		}
		scopes := []*ast.Node{scopeOfNode(v.identifier)}
		for _, identifier := range identifiers {
			scopes = append(scopes, scopeOfNode(identifier))
		}
		var available []string
		for _, sample := range reps.samples {
			candidate := sample
			if !isValidIdentifier(candidate) {
				candidate += "_"
				if !isValidIdentifier(candidate) {
					continue
				}
			}
			for collisions.unsafe(candidate, scopes, ctx.TypeChecker) || fixerNames.used(candidate, scopes) {
				candidate += "_"
			}
			available = append(available, candidate)
		}
		if len(available) == 0 {
			continue
		}
		reps.samples = available
		current := problem{node: v.identifier, message: message(name, reps, "variable")}
		canRename := !v.exported && !(v.parameter && hasAccessibilityModifier(v.identifier.Parent)) &&
			!(v.parameter && hasJSDocParamComment(file, parameterFunction(v.identifier)))
		if reps.total == 1 && canRename {
			replacement := reps.samples[0]
			fixerNames.add(replacement, scopes)
			current.fixes = renameFixes(file, identifiers, replacement)
		} else if canRename && reps.total > 1 {
			var suggestions []rule.RuleSuggestion
			for _, sample := range reps.samples {
				if !isIdentifierName(sample) {
					continue
				}
				suggestions = append(suggestions, rule.RuleSuggestion{
					Message:  rule.RuleMessage{Id: messageRename, Description: "Rename to `" + sample + "`."},
					FixesArr: renameFixes(file, identifiers, sample),
				})
			}
			current.suggestions = suggestions
		}
		problems = append(problems, current)
	}
	for _, p := range problems {
		diagnostic := rule.RuleDiagnostic{Range: reportRange(file, p.node), Message: p.message, SourceFile: file, RuleName: "unicorn-name-replacements"}
		if len(p.fixes) > 0 {
			fixes := p.fixes
			diagnostic.FixesPtr = &fixes
		}
		if len(p.suggestions) > 0 {
			suggestions := p.suggestions
			diagnostic.Suggestions = &suggestions
		}
		ctx.ReportDiagnostic(diagnostic)
	}
}

// reportRange is the identifier's range. A declared name with a type annotation spans the annotation too, as ESTree's loc does.
func reportRange(file *ast.SourceFile, identifier *ast.Node) core.TextRange {
	rng := unicorn_shared.TrimmedRange(file, identifier)
	parent := identifier.Parent
	if parent != nil && (parent.Kind == ast.KindParameter || parent.Kind == ast.KindVariableDeclaration) && parent.Name() == identifier && parent.Type() != nil {
		return core.NewTextRange(rng.Pos(), unicorn_shared.TrimmedRange(file, parent.Type()).End())
	}
	return rng
}

// hasAccessibilityModifier: a TypeScript parameter property (`constructor(private foo)`), which is never renamed.
// parameterFunction is the nearest function-like node above a parameter, as upstream's getParentFunctionLikeNode.
func parameterFunction(identifier *ast.Node) *ast.Node {
	for node := identifier.Parent; node != nil; node = node.Parent {
		if ast.IsFunctionLike(node) {
			return node
		}
	}
	return nil
}

func hasAccessibilityModifier(parameter *ast.Node) bool {
	return ast.HasSyntacticModifier(parameter, ast.ModifierFlagsParameterPropertyModifier)
}

func isIdentifierName(name string) bool {
	return scanner.IsIdentifierText(name, core.LanguageVariantStandard)
}

var UnicornNameReplacementsRule = rule.Rule{
	Name: "unicorn-name-replacements",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[UnicornNameReplacementsOptions](options, "unicorn-name-replacements")
		prepared := prepare(opts)
		file := ctx.SourceFile
		done := false
		run := func(*ast.Node) {
			if done {
				return
			}
			done = true
			processFile(ctx, file, prepared, map[string]bool{})
		}
		// Any statement or declaration starts the one pass over the file; a file
		// with none has no declared names.
		listeners := rule.RuleListeners{}
		for kind := ast.KindFirstStatement; kind <= ast.KindLastStatement; kind++ {
			listeners[kind] = run
		}
		for _, kind := range []ast.Kind{
			ast.KindFunctionDeclaration, ast.KindClassDeclaration, ast.KindInterfaceDeclaration,
			ast.KindTypeAliasDeclaration, ast.KindEnumDeclaration, ast.KindModuleDeclaration,
			ast.KindImportDeclaration, ast.KindImportEqualsDeclaration, ast.KindExportDeclaration,
			ast.KindExportAssignment,
		} {
			listeners[kind] = run
		}
		return listeners
	},
}

// scopeOfNode is the nearest scope that holds the node's bindings.
func scopeOfNode(node *ast.Node) *ast.Node {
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

// declarationScope is the scope a declared name lives in: the enclosing scope
// of a function or class declaration, not the function or class itself.
func declarationScope(identifier *ast.Node) *ast.Node {
	parent := identifier.Parent
	if (parent.Kind == ast.KindFunctionDeclaration || parent.Kind == ast.KindClassDeclaration) && parent.Name() == identifier && parent.Parent != nil {
		return scopeOfNode(parent)
	}
	return scopeOfNode(identifier)
}

// isDeclaredBy: the identifier is the name of one of the symbol's declarations.
func isDeclaredBy(symbol *ast.Symbol, identifier *ast.Node) bool {
	for _, declaration := range symbol.Declarations {
		if declaration.Name() == identifier {
			return true
		}
	}
	return false
}

// isAncestorOrSelf reports whether scope contains node.
func isAncestorOrSelf(scope *ast.Node, node *ast.Node) bool {
	for current := node; current != nil; current = current.Parent {
		if current == scope {
			return true
		}
	}
	return false
}

// fixerNameTracker records the names fixes gave to variables, per scope.
type fixerNameTracker map[*ast.Node]map[string]bool

func (t fixerNameTracker) used(name string, scopes []*ast.Node) bool {
	for _, scope := range scopes {
		if t[scope][name] {
			return true
		}
	}
	return false
}

func (t fixerNameTracker) add(name string, scopes []*ast.Node) {
	for _, scope := range scopes {
		if t[scope] == nil {
			t[scope] = map[string]bool{}
		}
		t[scope][name] = true
	}
}

// nameIndex finds the identifiers that could collide with a candidate name.
type nameIndex struct {
	file    *ast.SourceFile
	byName  map[string][]*ast.Node
	checked bool
}

// unsafe: a name a variable could not take, because a binding of that name is
// visible from one of the scopes, or the name is read there without a binding.
func (n *nameIndex) unsafe(candidate string, scopes []*ast.Node, c *checker.Checker) bool {
	if candidate == "arguments" {
		// Every non-arrow function binds `arguments`, so a name in one cannot take it.
		for _, visible := range scopes {
			for ancestor := visible; ancestor != nil; ancestor = ancestor.Parent {
				switch ancestor.Kind {
				case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindMethodDeclaration,
					ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
					return true
				}
			}
		}
	}
	// A name the checker resolves from a visible scope is taken, lib globals included (ESLint's findVariable).
	for _, visible := range scopes {
		if visible != nil && c.ResolveName(candidate, visible, ast.SymbolFlagsValue|ast.SymbolFlagsType|ast.SymbolFlagsNamespace, false) != nil {
			return true
		}
	}
	if !n.checked {
		n.checked = true
		n.byName = map[string][]*ast.Node{}
		var visit func(*ast.Node)
		visit = func(node *ast.Node) {
			if node.Kind == ast.KindIdentifier {
				parent := node.Parent
				isProperty := (parent.Kind == ast.KindPropertyAccessExpression && parent.Name() == node) ||
					(parent.Kind == ast.KindPropertyAssignment && parent.Name() == node)
				if !isProperty {
					n.byName[node.AsIdentifier().Text] = append(n.byName[node.AsIdentifier().Text], node)
				}
			}
			node.ForEachChild(func(child *ast.Node) bool {
				visit(child)
				return false
			})
		}
		visit(n.file.AsNode())
	}
	for _, identifier := range n.byName[candidate] {
		symbol := unicorn_shared.SymbolOfIdentifier(c, identifier)
		var scope *ast.Node
		if symbol != nil && isDeclaredBy(symbol, identifier) {
			scope = declarationScope(identifier)
		} else if symbol == nil {
			scope = scopeOfNode(identifier)
		} else {
			continue
		}
		for _, visible := range scopes {
			if isAncestorOrSelf(scope, visible) {
				return true
			}
		}
	}
	return false
}
