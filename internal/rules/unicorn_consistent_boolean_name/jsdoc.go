// Go port of eslint-plugin-unicorn's JSDoc reading for consistent-boolean-name (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
// Reads @type, @param, @arg, @argument and @returns of the comment directly before a
// declaration, parsing the braced type with the upstream grammar.
package unicorn_consistent_boolean_name

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/microsoft/typescript-go/shim/scanner"
	"github.com/typescript-eslint/tsgolint/internal/rules/unicorn_shared"
)

// JSDoc type kinds, as parse-jsdoc-type.js names them.
const (
	jsName         = "name"
	jsNullish      = "nullish"
	jsUnknown      = "unknown"
	jsNonPrimitive = "non-primitive"
	jsUnion        = "union"
	jsIntersection = "intersection"
	jsNullable     = "nullable"
	jsOptional     = "optional"
	jsFunction     = "function"
)

// Classifications of a JSDoc type against the target type names.
const (
	jsTargetMatch    = "target"
	jsNonTargetMatch = "non-target"
	jsNullishMatch   = "nullish"
	jsUnknownMatch   = "unknown"
)

// jsType is a parsed JSDoc type. Unsupported syntax parses to jsUnknown.
type jsType struct {
	kind       string
	name       string
	element    *jsType
	elements   []*jsType
	returnType *jsType
}

// jsAnnotation is a documented type with its parameter metadata.
type jsAnnotation struct {
	typ       *jsType
	optional  bool
	nameRange *core.TextRange
}

type jsdocTag struct {
	name      string
	paramName string
	typ       *jsType
	optional  bool
	nameRange *core.TextRange
}

var (
	jsUnknownType   = &jsType{kind: jsUnknown}
	jsArrayType     = &jsType{kind: jsName, name: "Array"}
	jsNonPrimType   = &jsType{kind: jsNonPrimitive}
	jsAliases       = map[string]string{"Boolean": "boolean", "String": "string", "Number": "number", "Void": "void", "Null": "null", "Undefined": "undefined"}
	jsReservedNames = map[string]bool{"import": true, "typeof": true, "extends": true, "new": true}
	jsUnsupported   = map[string]bool{"import": true, "typeof": true, "extends": true, "new": true, "keyof": true, "infer": true, "asserts": true, "is": true, "readonly": true}
	jsUnknownNames  = map[string]bool{"any": true, "unknown": true, "never": true}
	jsPrimitiveName = map[string]bool{
		"boolean": true, "string": true, "number": true, "bigint": true, "symbol": true, "void": true, "null": true,
		"undefined": true, "true": true, "false": true, "Boolean": true, "String": true, "Number": true, "Void": true,
		"Null": true, "Undefined": true, "any": true, "unknown": true, "never": true,
	}
	jsPrimitiveTypes = buildPrimitiveTypes()
	jsParamTags      = map[string]bool{"param": true, "arg": true, "argument": true}
	jsReturnTags     = map[string]bool{"return": true, "returns": true}
	jsIdentifierRe   = regexp.MustCompile(`^[\p{L}\p{Nl}$_][\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}$\x{200C}\x{200D}]*$`)
	jsParamNameRe    = regexp.MustCompile(`^[\p{L}\p{Nl}$_][\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}$\x{200C}\x{200D}]*`)
	jsTagLineRe      = regexp.MustCompile(`^\s*(?:\*\s*)?(@[\p{L}\d][\p{L}\d\-]*!?)`)
	jsLineDecorRe    = regexp.MustCompile(`\r?\n[^\S\n]*\*?`)
	jsTokenRe        = regexp.MustCompile(`(?s)\s+|=>|\.\.\.|[\p{L}\p{Nl}$_][\p{L}\p{Nl}\p{Mn}\p{Mc}\p{Nd}\p{Pc}$\x{200C}\x{200D}]*|(?:0[Xx][\dA-Fa-f](?:_?[\dA-Fa-f])*|0[Bb][01](?:_?[01])*|0[Oo][0-7](?:_?[0-7])*|(?:0|[1-9](?:_?\d)*)(?:\.(?:\d(?:_?\d)*)?)?(?:[Ee][+\-]?\d(?:_?\d)*)?|\.\d(?:_?\d)*(?:[Ee][+\-]?\d(?:_?\d)*)?)n?|"(?:\\[^\n\r]|[^\n\r"\\])*"|'(?:\\[^\n\r]|[^\n\r'\\])*'|.`)
	jsNumericRe      = regexp.MustCompile(`^(?:\d|\.\d)`)
	jsNumericHexRe   = regexp.MustCompile(`(?i)^0[box]`)
	jsHasDotOrExpRe  = regexp.MustCompile(`(?i)[.e]`)
	jsEscapeRe       = regexp.MustCompile(`\\(.)`)
	jsHexPairRe      = regexp.MustCompile(`(?i)^[\da-f]{2}`)
	jsHexQuadRe      = regexp.MustCompile(`(?i)^[\da-f]{4}`)
	jsCodePointRe    = regexp.MustCompile(`(?i)^\{([\da-f]{1,6})\}`)
)

func buildPrimitiveTypes() map[string]*jsType {
	types := map[string]*jsType{}
	for name := range jsPrimitiveName {
		normalized := name
		if alias, ok := jsAliases[name]; ok {
			normalized = alias
		}
		switch {
		case jsUnknownNames[normalized]:
			types[name] = jsUnknownType
		case normalized == "null" || normalized == "undefined":
			types[name] = &jsType{kind: jsNullish, name: normalized}
		case normalized == "true" || normalized == "false":
			types[name] = &jsType{kind: jsName, name: "boolean"}
		default:
			types[name] = &jsType{kind: jsName, name: normalized}
		}
	}
	return types
}

func isJSSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func isJSHorizontalSpace(c byte) bool {
	return isJSSpace(c) && c != '\n'
}

// charAt returns the byte at index, or 0 past the text.
func charAt(text string, index int) byte {
	if index < 0 || index >= len(text) {
		return 0
	}
	return text[index]
}

func skipHorizontalSpace(text string, start, end int) int {
	for start < end && isJSHorizontalSpace(text[start]) {
		start++
	}
	return start
}

// skipTemplateSpace skips whitespace across lines, including a leading `*` of each line.
func skipTemplateSpace(text string, start, end int) int {
	for start < end {
		start = skipHorizontalSpace(text, start, end)
		if charAt(text, start) != '\n' {
			return start
		}
		start++
		start = skipHorizontalSpace(text, start, end)
		if charAt(text, start) == '*' {
			start++
		}
	}
	return start
}

// delimitedEnd returns the index after the bracket closing the one at start, skipping quoted text.
func delimitedEnd(text string, start, end int, opening byte) (int, bool) {
	closing := map[byte]byte{'{': '}', '[': ']', '(': ')'}[opening]
	depth := 0
	var quote byte
	for index := start; index < end; index++ {
		c := text[index]
		if quote != 0 {
			if c == '\\' {
				index++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		if c == '"' || c == '\'' || c == '`' {
			quote = c
			continue
		}
		if c == opening {
			depth++
		} else if c == closing {
			depth--
			if depth == 0 {
				return index + 1, true
			}
		}
	}
	return 0, false
}

// parseTagType parses the braced type at start, with its end index.
func parseTagType(text string, start, end int) (*jsType, int, bool) {
	if charAt(text, start) != '{' {
		return nil, 0, false
	}
	typeEnd, ok := delimitedEnd(text, start, end, '{')
	if !ok {
		return nil, 0, false
	}
	inner := jsLineDecorRe.ReplaceAllString(text[start+1:typeEnd-1], "\n")
	return parseJSDocType(inner), typeEnd, true
}

// parseJSDocTag reads one tag's type and parameter name. ok is false when the tag is dropped.
func parseJSDocTag(text string, name string, contentStart, end, offset int) (jsdocTag, bool) {
	isParameter := jsParamTags[name]
	if !isParameter && name != "type" && !jsReturnTags[name] {
		return jsdocTag{}, false
	}
	start := skipTemplateSpace(text, contentStart, end)
	var typ *jsType
	if charAt(text, start) == '{' {
		parsed, parsedEnd, ok := parseTagType(text, start, end)
		if !ok {
			return jsdocTag{name: name}, true
		}
		typ = parsed
		start = skipTemplateSpace(text, parsedEnd, end)
	} else if !isParameter {
		return jsdocTag{name: name}, true
	}
	if !isParameter {
		return jsdocTag{name: name, typ: typ}, true
	}

	optional := charAt(text, start) == '['
	nameEnd := end
	if optional {
		var ok bool
		nameEnd, ok = delimitedEnd(text, start, end, '[')
		if !ok {
			return jsdocTag{}, false
		}
	}
	if nameEnd < end && !isJSSpace(text[nameEnd]) {
		return jsdocTag{}, false
	}
	if optional {
		start++
	}
	if start > nameEnd {
		return jsdocTag{}, false
	}
	match := jsParamNameRe.FindString(text[start:nameEnd])
	if match == "" {
		return jsdocTag{}, false
	}
	afterName := start + len(match)
	next := skipTemplateSpace(text, afterName, nameEnd)
	if optional {
		if c := charAt(text, next); c != ']' && c != '=' {
			return jsdocTag{}, false
		}
	} else if afterName < end && !isJSSpace(text[afterName]) {
		return jsdocTag{}, false
	}

	nameRange := core.NewTextRange(offset+start, offset+afterName)
	if typ == nil {
		from := afterName
		if optional {
			from = nameEnd
		}
		if parsed, _, ok := parseTagType(text, skipTemplateSpace(text, from, end), end); ok {
			typ = parsed
		}
	}
	return jsdocTag{name: name, paramName: match, typ: typ, optional: optional, nameRange: &nameRange}, true
}

// jsdocTagLine is a tag starting a line of the comment value.
type jsdocTagLine struct {
	name      string
	lineStart int
	contentAt int
}

// lineTags finds the tag lines of a comment value, as getJSDocumentTags does.
func lineTags(text string) []jsdocTagLine {
	var tags []jsdocTagLine
	lineStart := 0
	for lineStart < len(text) {
		lineEnd := strings.IndexByte(text[lineStart:], '\n')
		if lineEnd == -1 {
			lineEnd = len(text)
		} else {
			lineEnd += lineStart
		}
		if match := jsTagLineRe.FindStringSubmatchIndex(text[lineStart:lineEnd]); match != nil {
			after := lineStart + match[1]
			if after == lineEnd || isJSSpace(text[after]) || text[after] == '{' {
				tags = append(tags, jsdocTagLine{
					name:      strings.TrimSuffix(strings.ToLower(text[lineStart+match[2]+1:lineStart+match[3]]), "!"),
					lineStart: lineStart,
					contentAt: after,
				})
			}
		}
		lineStart = lineEnd + 1
	}
	return tags
}

// parseJSDocComment reads the handled tags of a JSDoc comment value that starts at offset.
func parseJSDocComment(value string, offset int) []jsdocTag {
	tags := lineTags(value)
	for _, tag := range tags {
		if tag.name == "typedef" || tag.name == "callback" || tag.name == "overload" {
			return nil
		}
	}
	var parsed []jsdocTag
	for index, tag := range tags {
		end := len(value)
		if index+1 < len(tags) {
			end = tags[index+1].lineStart
		}
		if result, ok := parseJSDocTag(value, tag.name, tag.contentAt, end, offset); ok {
			parsed = append(parsed, result)
		}
	}
	return parsed
}

var commentNodeFactory = ast.NewNodeFactory(ast.NodeFactoryHooks{})

// commentsBefore returns the comments between the previous token and node, as getCommentsBefore does.
// Trailing comments on the previous token's line come first, then the leading comments of later lines.
func commentsBefore(file *ast.SourceFile, node *ast.Node) []ast.CommentRange {
	var comments []ast.CommentRange
	for comment := range scanner.GetTrailingCommentRanges(commentNodeFactory, file.Text(), node.Pos()) {
		comments = append(comments, comment)
	}
	for comment := range scanner.GetLeadingCommentRanges(commentNodeFactory, file.Text(), node.Pos()) {
		comments = append(comments, comment)
	}
	return comments
}

// isDirectiveComment excludes eslint-disable and eslint-enable comments, which do not document code.
func isDirectiveComment(body string) bool {
	trimmed := strings.TrimSpace(body)
	return strings.HasPrefix(trimmed, "eslint-disable") || strings.HasPrefix(trimmed, "eslint-enable")
}

// documentationTags reads the tags of the last comment before the first node that has one.
func (r *runner) documentationTags(nodes ...*ast.Node) []jsdocTag {
	text := r.file.Text()
	for _, node := range nodes {
		var last ast.CommentRange
		found := false
		for _, comment := range commentsBefore(r.file, node) {
			body := text[comment.Pos():comment.End()]
			if isDirectiveComment(strings.TrimPrefix(strings.TrimPrefix(body, "//"), "/*")) {
				continue
			}
			last = comment
			found = true
		}
		if !found {
			continue
		}
		body := text[last.Pos():last.End()]
		if last.Kind != ast.KindMultiLineCommentTrivia || !strings.HasPrefix(body, "/**") || len(body) < 5 {
			return nil
		}
		return parseJSDocComment(body[2:len(body)-2], last.Pos()+2)
	}
	return nil
}

// tagAnnotation returns the annotation of the only tag that matches, as getAnnotation does.
func tagAnnotation(tags []jsdocTag, match func(jsdocTag) bool) *jsAnnotation {
	var found []jsdocTag
	for _, tag := range tags {
		if match(tag) {
			found = append(found, tag)
		}
	}
	if len(found) != 1 {
		return nil
	}
	return &jsAnnotation{typ: found[0].typ, optional: found[0].optional, nameRange: found[0].nameRange}
}

// isTSExpressionWrapper matches the TypeScript-only expression wrappers.
func isTSExpressionWrapper(node *ast.Node) bool {
	if node == nil {
		return false
	}
	switch node.Kind {
	case ast.KindAsExpression, ast.KindSatisfiesExpression, ast.KindNonNullExpression,
		ast.KindTypeAssertionExpression, ast.KindExpressionWithTypeArguments:
		return true
	}
	return false
}

// functionOwners are the nodes whose comments document a function, as getFunctionOwners does.
func functionOwners(fn *ast.Node) []*ast.Node {
	owners := []*ast.Node{fn}
	node := fn
	for isTSExpressionWrapper(node.Parent) && exprOf(node.Parent) == node {
		node = node.Parent
		owners = append(owners, node)
	}
	parent := node.Parent
	if parent == nil {
		return owners
	}
	switch {
	case parent.Kind == ast.KindVariableDeclaration && initOf(parent) == node:
		return append(owners, variableOwners(parent)...)
	case parent.Kind == ast.KindBinaryExpression && parent.AsBinaryExpression().OperatorToken.Kind == ast.KindEqualsToken &&
		parent.AsBinaryExpression().Right == node && parent.Parent != nil && parent.Parent.Kind == ast.KindExpressionStatement:
		return append(owners, parent, parent.Parent)
	case (parent.Kind == ast.KindPropertyAssignment || parent.Kind == ast.KindPropertyDeclaration) && parent.Initializer() == node:
		return append(owners, parent)
	case parent.Kind == ast.KindExportAssignment && parent.Expression() == node:
		return append(owners, parent)
	}
	return owners
}

// variableOwners are a variable declaration and, when it is the only declaration, its statement.
func variableOwners(declaration *ast.Node) []*ast.Node {
	list := declaration.Parent
	if list == nil || list.Kind != ast.KindVariableDeclarationList || list.AsVariableDeclarationList().Declarations == nil {
		return []*ast.Node{declaration}
	}
	if len(list.AsVariableDeclarationList().Declarations.Nodes) == 1 && list.Parent != nil && list.Parent.Kind == ast.KindVariableStatement {
		return []*ast.Node{declaration, list.Parent}
	}
	return []*ast.Node{declaration}
}

func isFunctionNode(node *ast.Node) bool {
	return unicorn_shared.IsFunction(node)
}

// parameterAnnotation is getParameterAnnotation: an inline @type, or the named @param tag.
func (r *runner) parameterAnnotation(parameter *ast.Node) *jsAnnotation {
	name := parameter.Name()
	if name == nil || name.Kind != ast.KindIdentifier {
		return nil
	}
	fn := parameter.Parent
	if fn == nil || !isFunctionNode(fn) {
		return nil
	}
	inline := tagAnnotation(r.documentationTags(parameter), func(tag jsdocTag) bool { return tag.name == "type" })
	named := tagAnnotation(r.documentationTags(functionOwners(fn)...), func(tag jsdocTag) bool {
		return jsParamTags[tag.name] && tag.paramName == name.Text()
	})
	annotation := named
	if inline != nil && inline.typ != nil {
		annotation = &jsAnnotation{typ: inline.typ, optional: inline.optional}
		if named != nil {
			annotation.nameRange = named.nameRange
		}
	}
	if annotation == nil {
		return nil
	}
	typ := annotation.typ
	if typ != nil && typ.kind == jsOptional {
		typ = typ.element
	}
	optional := parameter.QuestionToken() != nil
	for _, part := range []*jsAnnotation{inline, named} {
		if part != nil && (part.optional || (part.typ != nil && part.typ.kind == jsOptional)) {
			optional = true
		}
	}
	return &jsAnnotation{typ: typ, optional: optional, nameRange: annotation.nameRange}
}

// parameterNameRange is the range of the @param name that documents a parameter.
func (r *runner) parameterNameRange(parameter *ast.Node) *core.TextRange {
	if annotation := r.parameterAnnotation(parameter); annotation != nil {
		return annotation.nameRange
	}
	return nil
}

// maxAliasDepth bounds the chain of aliases followed through documented variables.
const maxAliasDepth = 8

// hasNativeAssertionWrapper reports a native `as` or `<T>` assertion around node, through parentheses.
func hasNativeAssertionWrapper(node *ast.Node) bool {
	for node != nil && (node.Kind == ast.KindParenthesizedExpression || isTSExpressionWrapper(node)) {
		if node.Kind == ast.KindAsExpression || node.Kind == ast.KindTypeAssertionExpression {
			return true
		}
		node = exprOf(node)
	}
	return false
}

// hasNativeTypeAssertion keeps a native `as` or `<T>` assertion authoritative over JSDoc.
func hasNativeTypeAssertion(node *ast.Node) bool {
	for node != nil && (node.Kind == ast.KindParenthesizedExpression || isTSExpressionWrapper(node)) {
		if node.Kind == ast.KindAsExpression || node.Kind == ast.KindTypeAssertionExpression {
			return true
		}
		node = exprOf(node)
	}
	return false
}

// valueAnnotation is getJSDocumentValueTypeAnnotation for a variable or parameter declaration.
func (r *runner) valueAnnotation(declaration *ast.Node, init *ast.Node) *jsAnnotation {
	switch declaration.Kind {
	case ast.KindVariableDeclaration:
		if declaration.Type() != nil || hasNativeTypeAssertion(init) {
			return nil
		}
		annotation := tagAnnotation(r.documentationTags(variableOwners(declaration)...), func(tag jsdocTag) bool { return tag.name == "type" })
		if annotation == nil || annotation.typ == nil {
			return nil
		}
		return annotation
	case ast.KindParameter:
		if declaration.Type() != nil {
			return nil
		}
		annotation := r.parameterAnnotation(declaration)
		if annotation == nil || annotation.typ == nil {
			return nil
		}
		return annotation
	}
	return nil
}

// returnAnnotation is getJSDocumentReturnType for a function.
func (r *runner) returnAnnotation(fn *ast.Node) *jsAnnotation {
	if fn.Type() != nil {
		return nil
	}
	owners := functionOwners(fn)
	for _, owner := range owners {
		if owner.Kind == ast.KindVariableDeclaration && owner.Type() != nil {
			return nil
		}
		if owner.Kind == ast.KindPropertyDeclaration && owner.Type() != nil {
			return nil
		}
	}
	annotation := tagAnnotation(r.documentationTags(owners...), func(tag jsdocTag) bool { return jsReturnTags[tag.name] })
	if annotation == nil || annotation.typ == nil {
		return nil
	}
	return annotation
}
