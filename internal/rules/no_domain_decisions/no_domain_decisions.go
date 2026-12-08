// Port of packages/eslint-plugin-thin-view/rules/noDomainDecisions.js.
// A view that compares a domain value to a string literal
// (`invoice.state === "paid"`, a `switch` over it, or
// `["sent", "paid"].includes(...)`) decides a business rule in the client.
// The backend should return that decision instead.
//
// A value is a domain value when its type is a union of string literals and
// a declaration it comes from sits in a domain source: the type's alias, the
// property's declarations, or the owner object's type (its alias, its symbol,
// and the parts of a union or intersection). Narrowing a discriminated union
// by its tag is presentation, not a decision, so it is allowed; so is a
// property a view file declares. Known limits, as in the JS: a destructured
// or copied value is not traced, and `==` is left to eqeqeq.
package no_domain_decisions

import (
	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/checker"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/thin_view_scope"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	maxOwnerDepth = 3
	minVariants   = 2
)

var NoDomainDecisionsRule = rule.Rule{
	Name: "no-domain-decisions",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[NoDomainDecisionsOptions](options, "no-domain-decisions")
		if err := opts.Validate(); err != nil {
			panic(err.Error())
		}
		scope := thin_view_scope.MustScope(opts.Root)
		if !scope.Matches(ctx.SourceFile.FileName(), opts.ViewFiles) {
			return rule.RuleListeners{}
		}
		c := &domainChecker{ctx: ctx, scope: scope, opts: opts}
		message := rule.RuleMessage{
			Id:          "askTheBackend",
			Description: "This view compares a domain value to a literal, which makes a business decision. Return the decision from the backend (a field or an allowed-actions map), or map the value with a Record<Union, X> lookup.",
		}
		report := func(node *ast.Node) { ctx.ReportNode(node, message) }
		return rule.RuleListeners{
			ast.KindBinaryExpression: func(node *ast.Node) {
				binary := node.AsBinaryExpression()
				if op := binary.OperatorToken.Kind; op != ast.KindEqualsEqualsEqualsToken && op != ast.KindExclamationEqualsEqualsToken {
					return
				}
				if compared := comparedSide(binary); compared != nil && c.isDomainValue(compared) {
					report(node)
				}
			},
			ast.KindSwitchStatement: func(node *ast.Node) {
				sw := node.AsSwitchStatement()
				hasLiteralCase := false
				for _, clause := range sw.CaseBlock.AsCaseBlock().Clauses.Nodes {
					if clause.Kind == ast.KindCaseClause && isStringLiteral(clause.AsCaseOrDefaultClause().Expression) {
						hasLiteralCase = true
					}
				}
				if hasLiteralCase && c.isDomainValue(sw.Expression) {
					report(unparen(sw.Expression))
				}
			},
			ast.KindCallExpression: func(node *ast.Node) {
				if value := includedValue(node); value != nil && c.isDomainValue(value) {
					report(node)
				}
			},
		}
	},
}

// domainChecker answers the type questions for one linted file.
type domainChecker struct {
	ctx   rule.RuleContext
	scope thin_view_scope.Scope
	opts  NoDomainDecisionsOptions
}

func (c *domainChecker) tc() *checker.Checker { return c.ctx.TypeChecker }

// isDomainValue tells whether an expression holds a domain value.
func (c *domainChecker) isDomainValue(node *ast.Node) bool {
	expr := unparen(node)
	return isLiteralUnion(c.tc().GetTypeAtLocation(expr)) &&
		!c.isDiscriminant(expr) &&
		!c.isViewProperty(expr) &&
		c.anyInDomainSources(c.originFiles(expr))
}

func (c *domainChecker) anyInDomainSources(files []string) bool {
	for _, file := range files {
		if c.scope.Matches(file, c.opts.DomainSources) {
			return true
		}
	}
	return false
}

func (c *domainChecker) isViewProperty(expr *ast.Node) bool {
	if expr.Kind != ast.KindPropertyAccessExpression {
		return false
	}
	symbol := c.tc().GetSymbolAtLocation(expr.AsPropertyAccessExpression().Name())
	for _, file := range declarationFiles(symbol) {
		if c.scope.Matches(file, c.opts.ViewFiles) {
			return true
		}
	}
	return false
}

// originFiles are the files a compared value's type comes from. The owner is
// walked both narrowed and declared: narrowing to one member of a
// validator-inferred union drops the union's alias, which only the declared
// owner still carries.
func (c *domainChecker) originFiles(expr *ast.Node) []string {
	aliasFiles := declarationFiles(aliasSymbolOf(c.tc().GetTypeAtLocation(expr)))
	if expr.Kind != ast.KindPropertyAccessExpression {
		return aliasFiles
	}
	access := expr.AsPropertyAccessExpression()
	files := append(aliasFiles, declarationFiles(c.tc().GetSymbolAtLocation(access.Name()))...)
	for _, owner := range []*checker.Type{c.tc().GetTypeAtLocation(unparen(access.Expression)), c.declaredTypeOf(access.Expression)} {
		files = append(files, ownerFiles(owner, 0, map[*checker.Type]bool{})...)
	}
	return files
}

// isDiscriminant tells whether `owner.prop` is the tag of a discriminated
// union: the declared owner is a union of at least two non-nullish members,
// every member has `prop` typed as a string literal or a union of them, and
// the members' literal sets are pairwise disjoint.
func (c *domainChecker) isDiscriminant(expr *ast.Node) bool {
	if expr.Kind != ast.KindPropertyAccessExpression {
		return false
	}
	access := expr.AsPropertyAccessExpression()
	var variants []*checker.Type
	for _, part := range constituents(c.declaredTypeOf(access.Expression)) {
		if !isNullish(part) {
			variants = append(variants, part)
		}
	}
	if len(variants) < minVariants {
		return false
	}
	sets, ok := c.literalSetsOf(variants, access.Name().Text(), expr)
	return ok && pairwiseDisjoint(sets)
}

// literalSetsOf is the literal set each variant gives the property. It reports
// false when a variant lacks the property or gives it a type that is not a
// literal union.
func (c *domainChecker) literalSetsOf(variants []*checker.Type, name string, location *ast.Node) ([]map[string]bool, bool) {
	var sets []map[string]bool
	for _, variant := range variants {
		property := c.tc().GetPropertyOfType(variant, name)
		if property == nil {
			return nil, false
		}
		literals, ok := literalsOf(c.tc().GetTypeOfSymbolAtLocation(property, location))
		if !ok {
			return nil, false
		}
		set := map[string]bool{}
		for _, literal := range literals {
			set[literal] = true
		}
		sets = append(sets, set)
	}
	return sets, true
}

// declaredTypeOf is the owner's type before flow narrowing: `if (x.kind === "a")`
// narrows `x`, but its declared type keeps every variant. An import alias is
// followed to the symbol it names.
func (c *domainChecker) declaredTypeOf(owner *ast.Node) *checker.Type {
	owner = unparen(owner)
	var symbol *ast.Symbol
	switch owner.Kind {
	case ast.KindIdentifier:
		symbol = c.tc().GetSymbolAtLocation(owner)
	case ast.KindPropertyAccessExpression:
		symbol = c.tc().GetSymbolAtLocation(owner.AsPropertyAccessExpression().Name())
	}
	if symbol == nil {
		return c.tc().GetTypeAtLocation(owner)
	}
	if symbol.Flags&ast.SymbolFlagsAlias != 0 {
		symbol = c.tc().GetAliasedSymbol(symbol)
	}
	return c.tc().GetTypeOfSymbol(symbol)
}

// unparen removes parentheses, which ESTree does not have.
func unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

func isStringLiteral(node *ast.Node) bool {
	return node != nil && unparen(node).Kind == ast.KindStringLiteral
}

// comparedSide is the side of a comparison that is not the string literal.
func comparedSide(binary *ast.BinaryExpression) *ast.Node {
	if isStringLiteral(binary.Right) {
		return binary.Left
	}
	if isStringLiteral(binary.Left) {
		return binary.Right
	}
	return nil
}

// includedValue is the value of `["a", "b"].includes(value)`, or nil for any
// other call. A spread argument or a non-literal element gives nil.
func includedValue(node *ast.Node) *ast.Node {
	call := node.AsCallExpression()
	callee := unparen(call.Expression)
	if callee.Kind != ast.KindPropertyAccessExpression {
		return nil
	}
	access := callee.AsPropertyAccessExpression()
	if access.Name().Text() != "includes" {
		return nil
	}
	array := unparen(access.Expression)
	if array.Kind != ast.KindArrayLiteralExpression {
		return nil
	}
	elements := array.AsArrayLiteralExpression().Elements.Nodes
	if len(elements) == 0 {
		return nil
	}
	for _, element := range elements {
		if !isStringLiteral(element) {
			return nil
		}
	}
	if call.Arguments == nil || len(call.Arguments.Nodes) == 0 {
		return nil
	}
	value := call.Arguments.Nodes[0]
	if value.Kind == ast.KindSpreadElement {
		return nil
	}
	return value
}

func constituents(t *checker.Type) []*checker.Type {
	if t.IsUnion() {
		return t.Types()
	}
	return []*checker.Type{t}
}

func isNullish(t *checker.Type) bool {
	return t.Flags()&checker.TypeFlagsNullable != 0
}

// isLiteralUnion: every part is a string literal (or undefined / null), with at least one literal.
func isLiteralUnion(t *checker.Type) bool {
	hasLiteral := false
	for _, part := range constituents(t) {
		switch {
		case part.IsStringLiteral():
			hasLiteral = true
		case isNullish(part):
		default:
			return false
		}
	}
	return hasLiteral
}

// literalsOf gives the string literals a type is: one literal or a union of
// literals. It reports false for any other type.
func literalsOf(t *checker.Type) ([]string, bool) {
	var values []string
	for _, part := range constituents(t) {
		if !part.IsStringLiteral() {
			return nil, false
		}
		value, ok := part.AsLiteralType().Value().(string)
		if !ok {
			return nil, false
		}
		values = append(values, value)
	}
	return values, true
}

func pairwiseDisjoint(sets []map[string]bool) bool {
	for i, set := range sets {
		for _, other := range sets[i+1:] {
			for value := range set {
				if other[value] {
					return false
				}
			}
		}
	}
	return true
}

func aliasSymbolOf(t *checker.Type) *ast.Symbol {
	if alias := t.Alias(); alias != nil {
		return alias.Symbol()
	}
	return nil
}

// declarationFiles are the files a symbol's declarations sit in.
func declarationFiles(symbol *ast.Symbol) []string {
	if symbol == nil {
		return nil
	}
	files := make([]string, 0, len(symbol.Declarations))
	for _, declaration := range symbol.Declarations {
		files = append(files, ast.GetSourceFileOfNode(declaration).FileName())
	}
	return files
}

// ownerFiles are the files that declare an owner type, its alias and its
// parts, walking a union or intersection up to maxOwnerDepth.
func ownerFiles(t *checker.Type, depth int, seen map[*checker.Type]bool) []string {
	if depth > maxOwnerDepth || seen[t] {
		return nil
	}
	seen[t] = true
	var files []string
	files = append(files, declarationFiles(aliasSymbolOf(t))...)
	files = append(files, declarationFiles(t.Symbol())...)
	if t.Flags()&checker.TypeFlagsUnionOrIntersection != 0 {
		for _, part := range t.Types() {
			files = append(files, ownerFiles(part, depth+1, seen)...)
		}
	}
	return files
}
