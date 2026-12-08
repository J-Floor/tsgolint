// Go port of eslint-plugin-unicorn's JSDoc type parser and classification (MIT License, Copyright (c) Sindre Sorhus <sindresorhus@gmail.com> (https://sindresorhus.com)).
package unicorn_consistent_boolean_name

import (
	"strconv"
	"strings"
)

// jsParseError aborts the parser; parseJSDocType turns it into an unknown type.
type jsParseError struct{}

var jsClosingTokens = map[string]string{"(": ")", "[": "]", "{": "}", "<": ">"}

// parseJSDocType reads a JSDoc type. Unsupported or malformed syntax is jsUnknownType.
func parseJSDocType(text string) *jsType {
	trimmed := strings.TrimSpace(text)
	if primitive, ok := jsPrimitiveTypes[trimmed]; ok {
		return primitive
	}
	if jsIdentifierRe.MatchString(trimmed) {
		if jsUnsupported[trimmed] {
			return jsUnknownType
		}
		return &jsType{kind: jsName, name: trimmed}
	}

	tokens, lineBreaks, ok := tokenizeJSDocType(text)
	if !ok {
		return jsUnknownType
	}

	parens := map[int]int{}
	var openings []int
	for index, token := range tokens {
		if _, isOpening := jsClosingTokens[token]; isOpening {
			openings = append(openings, index)
			continue
		}
		if token != ")" && token != "]" && token != "}" && token != ">" {
			continue
		}
		if len(openings) == 0 {
			return jsUnknownType
		}
		opening := openings[len(openings)-1]
		openings = openings[:len(openings)-1]
		if jsClosingTokens[tokens[opening]] != token {
			return jsUnknownType
		}
		if tokens[opening] == "(" {
			parens[opening] = index
		}
	}
	if len(openings) > 0 {
		return jsUnknownType
	}

	parser := &jsParser{tokens: tokens, lineBreaks: lineBreaks, parens: parens}
	return parser.parseAll()
}

// tokenizeJSDocType splits the type text into tokens, recording the token index of each line break.
func tokenizeJSDocType(text string) ([]string, map[int]bool, bool) {
	var tokens []string
	lineBreaks := map[int]bool{}
	for _, token := range jsTokenRe.FindAllString(text, -1) {
		if isQuotedToken(token) && (len(token) == 1 || !hasValidStringEscapes(token)) {
			return nil, nil, false
		}
		if isJSSpace(token[0]) {
			if strings.ContainsAny(token, "\n\r") || strings.Contains(token, "\u2028") || strings.Contains(token, "\u2029") {
				lineBreaks[len(tokens)] = true
			}
			continue
		}
		tokens = append(tokens, token)
	}
	return tokens, lineBreaks, true
}

func isQuotedToken(token string) bool {
	return token != "" && (token[0] == '"' || token[0] == '\'')
}

func hasValidStringEscapes(token string) bool {
	for _, match := range jsEscapeRe.FindAllStringSubmatchIndex(token, -1) {
		escaped := token[match[2]:match[3]]
		start := match[0] + 1 + len(escaped)
		following := ""
		if start < len(token)-1 {
			following = token[start : len(token)-1]
		}
		if escaped == "x" && !jsHexPairRe.MatchString(following) {
			return false
		}
		if escaped == "u" && !jsHexQuadRe.MatchString(following) {
			codePoint := jsCodePointRe.FindStringSubmatch(following)
			if codePoint == nil {
				return false
			}
			if value, err := strconv.ParseInt(codePoint[1], 16, 64); err != nil || value > 0x10FFFF {
				return false
			}
		}
	}
	return true
}

func isNumericLiteralToken(token string) bool {
	if !jsNumericRe.MatchString(token) {
		return false
	}
	return !strings.HasSuffix(token, "n") || jsNumericHexRe.MatchString(token) || !jsHasDotOrExpRe.MatchString(token)
}

// jsParser is the recursive-descent reader of parse-jsdoc-type.js.
type jsParser struct {
	tokens     []string
	lineBreaks map[int]bool
	parens     map[int]int
	index      int
}

func (p *jsParser) at(index int) string {
	if index < 0 || index >= len(p.tokens) {
		return ""
	}
	return p.tokens[index]
}

func (p *jsParser) cur() string {
	return p.at(p.index)
}

func (p *jsParser) consume(token string) bool {
	if p.cur() == token {
		p.index++
		return true
	}
	return false
}

func (p *jsParser) expect(token string) {
	if !p.consume(token) {
		panic(jsParseError{})
	}
}

func (p *jsParser) fail() {
	panic(jsParseError{})
}

func (p *jsParser) parseAll() (result *jsType) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if _, ok := recovered.(jsParseError); !ok {
				panic(recovered)
			}
			result = jsUnknownType
		}
	}()
	typ := p.parseOptional()
	if p.index != len(p.tokens) {
		return jsUnknownType
	}
	return typ
}

func (p *jsParser) parseOptional() *jsType {
	typ := p.parseUnion()
	if p.consume("=") {
		return &jsType{kind: jsOptional, element: typ}
	}
	return typ
}

func (p *jsParser) parseUnion() *jsType {
	p.consume("|")
	return p.parseCombined("|", jsUnion, p.parseIntersection)
}

func (p *jsParser) parseIntersection() *jsType {
	p.consume("&")
	return p.parseCombined("&", jsIntersection, p.parsePostfix)
}

func (p *jsParser) parseCombined(separator string, kind string, member func() *jsType) *jsType {
	elements := []*jsType{member()}
	for p.consume(separator) {
		elements = append(elements, member())
	}
	if len(elements) == 1 {
		return elements[0]
	}
	return &jsType{kind: kind, elements: elements}
}

func (p *jsParser) parsePostfix() *jsType {
	var typ *jsType
	switch {
	case p.consume("?"):
		if p.cur() == "?" || p.cur() == "!" {
			p.fail()
		}
		switch p.cur() {
		case "", ")", ">", "]", "}", ",", ";", "|", "&":
			typ = jsUnknownType
		default:
			typ = &jsType{kind: jsNullable, element: p.parsePostfix()}
		}
	case p.consume("!"):
		if p.cur() == "!" {
			p.fail()
		}
		typ = p.parsePostfix()
	case p.consume("..."):
		p.parsePostfix()
		typ = jsNonPrimType
	case p.consume("readonly"):
		typ = p.parsePostfix()
		if typ.kind != jsName || (typ.name != "Array" && typ.name != "ReadonlyArray") {
			p.fail()
		}
	default:
		typ = p.parsePrimary()
	}

	for p.cur() == "[" && p.at(p.index+1) == "]" {
		p.index += 2
		typ = jsArrayType
	}
	if p.consume("?") {
		return &jsType{kind: jsNullable, element: typ}
	}
	p.consume("!")
	return typ
}

func (p *jsParser) parseList(opening string, closing string, member func()) {
	p.expect(opening)
	if p.consume(closing) {
		return
	}
	for {
		member()
		if p.consume(closing) {
			return
		}
		p.expect(",")
		if p.consume(closing) {
			return
		}
	}
}

func (p *jsParser) parseArrowParameter() {
	p.consume("...")
	token := p.cur()
	if !jsIdentifierRe.MatchString(token) || jsReservedNames[token] {
		p.fail()
	}
	p.index++
	p.consume("?")
	if p.consume(":") {
		p.parseUnion()
	}
}

func (p *jsParser) parseFunctionParameter() {
	if p.consume("this") {
		p.expect(":")
	}
	p.parseOptional()
}

func (p *jsParser) parseTupleMember() {
	nameIndex := p.index
	if p.cur() == "..." {
		nameIndex++
	}
	colonIndex := nameIndex + 1
	if p.at(nameIndex+1) == "?" {
		colonIndex = nameIndex + 2
	}
	if jsIdentifierRe.MatchString(p.at(nameIndex)) && p.at(colonIndex) == ":" {
		p.index = colonIndex + 1
	}
	p.parseOptional()
}

func (p *jsParser) parseRecord() *jsType {
	p.expect("{")
	if p.consume("}") {
		return jsUnknownType
	}

	var signatures []*jsType
	for !p.consume("}") {
		if p.cur() == "readonly" && !isOneOf(p.at(p.index+1), ":", "?", "(", ",", ";", "}") {
			p.index++
		}

		switch {
		case p.cur() == "(":
			p.parseList("(", ")", p.parseArrowParameter)
			p.expect(":")
			signatures = append(signatures, &jsType{kind: jsFunction, returnType: p.parseUnion()})
		case p.consume("["):
			token := p.at(p.index)
			p.index++
			if !jsIdentifierRe.MatchString(token) {
				p.fail()
			}
			p.expect(":")
			p.parseUnion()
			p.expect("]")
			p.expect(":")
			p.parseUnion()
		default:
			key := p.at(p.index)
			p.index++
			if !jsIdentifierRe.MatchString(key) && !isQuotedToken(key) && !isNumericLiteralToken(key) {
				p.fail()
			}
			p.consume("?")
			if p.cur() == "(" {
				p.parseList("(", ")", p.parseArrowParameter)
			}
			if p.consume(":") {
				p.parseUnion()
			}
		}

		if !p.consume(",") && !p.consume(";") && p.cur() != "}" && !p.lineBreaks[p.index] {
			p.fail()
		}
	}

	switch len(signatures) {
	case 0:
		return jsNonPrimType
	case 1:
		return signatures[0]
	}
	return &jsType{kind: jsIntersection, elements: signatures}
}

func isOneOf(token string, options ...string) bool {
	for _, option := range options {
		if token == option {
			return true
		}
	}
	return false
}

func (p *jsParser) parsePrimary() *jsType {
	token := p.cur()
	switch {
	case token == "(":
		if closing, ok := p.parens[p.index]; ok && p.at(closing+1) == "=>" {
			p.parseList("(", ")", p.parseArrowParameter)
			p.expect("=>")
			return &jsType{kind: jsFunction, returnType: p.parseUnion()}
		}
		p.index++
		typ := p.parseOptional()
		p.expect(")")
		return typ
	case token == "[":
		p.parseList("[", "]", p.parseTupleMember)
		return jsArrayType
	case token == "{":
		return p.parseRecord()
	case token == "function" && p.at(p.index+1) == "(":
		p.index++
		p.parseList("(", ")", p.parseFunctionParameter)
		returnType := jsUnknownType
		if p.consume(":") {
			returnType = p.parseUnion()
		}
		return &jsType{kind: jsFunction, returnType: returnType}
	case token == "*":
		p.index++
		return jsUnknownType
	case isQuotedToken(token):
		p.index++
		return &jsType{kind: jsName, name: "string"}
	case token == "-" || jsNumericRe.MatchString(token):
		p.consume("-")
		literal := p.cur()
		p.index++
		if !isNumericLiteralToken(literal) {
			p.fail()
		}
		if strings.HasSuffix(literal, "n") {
			return &jsType{kind: jsName, name: "bigint"}
		}
		return &jsType{kind: jsName, name: "number"}
	}
	return p.parseNamedType()
}

func (p *jsParser) parseNamedType() *jsType {
	token := p.cur()
	if !jsIdentifierRe.MatchString(token) || jsUnsupported[token] {
		p.fail()
	}
	name := token
	p.index++
	for p.consume(".") {
		if p.cur() == "<" {
			break
		}
		if !jsIdentifierRe.MatchString(p.cur()) {
			p.fail()
		}
		name += "." + p.cur()
		p.index++
	}

	if p.cur() == "<" {
		if p.at(p.index+1) == ">" || jsPrimitiveName[name] {
			p.fail()
		}
		p.parseList("<", ">", func() { p.parseUnion() })
		if name == "Object" {
			return jsNonPrimType
		}
	}

	if primitive, ok := jsPrimitiveTypes[name]; ok {
		return primitive
	}
	return &jsType{kind: jsName, name: name}
}

// jsTypeOptions mirror the options of getJSDocumentType in type-helpers.js.
type jsTypeOptions struct {
	targets                  map[string]bool
	nonTargets               map[string]bool
	treatMixedUnionAsTarget  bool
	allowNullishInMixedUnion bool
	isTargetFunction         bool
}

var (
	jsBooleanTargets    = map[string]bool{"boolean": true}
	jsBooleanNonTargets = map[string]bool{"Array": true, "ReadonlyArray": true, "Promise": true, "PromiseLike": true}
	jsPromiseTargets    = map[string]bool{"Promise": true, "PromiseLike": true}
	jsPrimitiveNames    = map[string]bool{"boolean": true, "string": true, "number": true, "bigint": true, "symbol": true, "void": true}
)

// jsMembers flattens nested unions or intersections of the same kind.
func jsMembers(typ *jsType) []*jsType {
	var members []*jsType
	for _, element := range typ.elements {
		if element.kind == typ.kind {
			members = append(members, jsMembers(element)...)
		} else {
			members = append(members, element)
		}
	}
	return members
}

// jsClassify is getJSDocumentTypeNodeType: target, non-target, nullish or unknown.
func jsClassify(typ *jsType, opts jsTypeOptions) string {
	if typ == nil {
		return jsUnknownMatch
	}
	switch typ.kind {
	case jsNullable, jsOptional:
		return jsCombineUnion([]string{jsClassify(typ.element, opts), jsNullishMatch}, opts)
	case jsUnion:
		var classes []string
		for _, member := range jsMembers(typ) {
			classes = append(classes, jsClassify(member, opts))
		}
		return jsCombineUnion(classes, opts)
	case jsIntersection:
		var classes []string
		for _, element := range typ.elements {
			classes = append(classes, jsClassify(element, opts))
		}
		return jsCombineIntersection(classes)
	case jsNullish:
		return jsNullishMatch
	}

	if opts.isTargetFunction && typ.kind == jsFunction {
		return jsTargetMatch
	}
	if typ.kind == jsName {
		if opts.targets[typ.name] {
			return jsTargetMatch
		}
		if opts.nonTargets[typ.name] {
			return jsNonTargetMatch
		}
		if jsPrimitiveNames[typ.name] {
			return jsNonTargetMatch
		}
	}
	if typ.kind == jsNonPrimitive || typ.kind == jsFunction {
		return jsNonTargetMatch
	}
	return jsUnknownMatch
}

func jsCombineUnion(classes []string, opts jsTypeOptions) string {
	var kept []string
	for _, class := range classes {
		switch {
		case class == jsNullishMatch && opts.allowNullishInMixedUnion:
		case class == jsNullishMatch:
			kept = append(kept, jsNonTargetMatch)
		default:
			kept = append(kept, class)
		}
	}
	if len(kept) == 0 {
		return jsNonTargetMatch
	}
	if opts.treatMixedUnionAsTarget {
		if containsString(kept, jsTargetMatch) {
			return jsTargetMatch
		}
	} else if allString(kept, jsTargetMatch) {
		return jsTargetMatch
	}
	if allString(kept, jsNonTargetMatch) {
		return jsNonTargetMatch
	}
	return jsUnknownMatch
}

func jsCombineIntersection(classes []string) string {
	normalized := make([]string, len(classes))
	for i, class := range classes {
		normalized[i] = class
		if class == jsNullishMatch {
			normalized[i] = jsNonTargetMatch
		}
	}
	if containsString(normalized, jsUnknownMatch) {
		return jsUnknownMatch
	}
	if containsString(normalized, jsTargetMatch) {
		return jsTargetMatch
	}
	return jsNonTargetMatch
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func allString(values []string, wanted string) bool {
	for _, value := range values {
		if value != wanted {
			return false
		}
	}
	return true
}

// jsDocumentType is getJSDocumentType: an optional annotation also admits nullish.
func jsDocumentType(annotation *jsAnnotation, opts jsTypeOptions) string {
	if annotation == nil {
		return jsUnknownMatch
	}
	class := jsClassify(annotation.typ, opts)
	if annotation.optional {
		return jsCombineUnion([]string{class, jsNullishMatch}, opts)
	}
	return class
}

// jsTypeBooleanState is getTypeBooleanState for a documented type.
func jsTypeBooleanState(typ *jsType, allowNullish bool, functionTypesAreBoolean bool) string {
	if typ == nil {
		return stateUnknown
	}
	switch typ.kind {
	case jsUnion:
		var states []string
		for _, member := range jsMembers(typ) {
			if allowNullish && member.kind == jsNullish {
				continue
			}
			states = append(states, jsTypeBooleanState(member, allowNullish, functionTypesAreBoolean))
		}
		return combineBooleanStates(states)
	case jsIntersection:
		var states []string
		for _, member := range jsMembers(typ) {
			if member.kind != jsNonPrimitive {
				states = append(states, jsTypeBooleanState(member, allowNullish, functionTypesAreBoolean))
			}
		}
		if len(states) == 0 {
			return stateNonBoolean
		}
		return combineBooleanStates(states)
	case jsNullable, jsOptional:
		if allowNullish {
			return jsTypeBooleanState(typ.element, allowNullish, functionTypesAreBoolean)
		}
		return stateUnknown
	case jsFunction:
		if functionTypesAreBoolean {
			return jsTypeBooleanState(typ.returnType, allowNullish, false)
		}
		return stateNonBoolean
	}
	switch jsClassify(typ, jsTypeOptions{targets: jsBooleanTargets, nonTargets: jsBooleanNonTargets}) {
	case jsTargetMatch:
		return stateBoolean
	case jsNonTargetMatch:
		return stateNonBoolean
	}
	return stateUnknown
}

// jsBooleanState is getJSDocumentBooleanState.
func jsBooleanState(annotation *jsAnnotation, allowNullish bool, functionTypesAreBoolean bool) string {
	if annotation == nil {
		return stateUnknown
	}
	if annotation.optional && !allowNullish {
		return stateUnknown
	}
	return jsTypeBooleanState(annotation.typ, allowNullish, functionTypesAreBoolean)
}

// jsCallableReturnType is getJSDocumentCallableReturnType: the return of a function, or of every callable member.
func jsCallableReturnType(typ *jsType) *jsType {
	if typ == nil {
		return nil
	}
	if typ.kind == jsFunction {
		return typ.returnType
	}
	if typ.kind != jsUnion && typ.kind != jsIntersection {
		return nil
	}
	members := typ.elements
	if typ.kind == jsIntersection {
		members = nil
		for _, member := range jsMembers(typ) {
			if member.kind != jsNonPrimitive {
				members = append(members, member)
			}
		}
	}
	if len(members) == 0 {
		return nil
	}
	var returns []*jsType
	for _, member := range members {
		returned := jsCallableReturnType(member)
		if returned == nil {
			return nil
		}
		returns = append(returns, returned)
	}
	return &jsType{kind: jsUnion, elements: returns}
}
