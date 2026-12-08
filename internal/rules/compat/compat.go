// Package compat ports eslint-plugin-compat's compat/compat rule (MIT, v7.0.2)
// to tsgolint. It reports an API that a browser target does not support, unless
// the build polyfills it. Only the chrome target is supported.
//
// The port follows the plugin's lookup order and its quirks, so the same code
// gets the same reports. The data is in table.go (see tools/gen.ts).
package compat

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	messageID        = "notSupported"
	invalidOptionsID = "invalidOptions"
)

var CompatRule = rule.Rule{
	Name: "compat",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[CompatOptions](options, "compat")
		cfg, err := newConfig(opts)
		if err != nil {
			// One diagnostic at the file start, so the run fails visibly.
			ctx.ReportRange(core.NewTextRange(0, 0), rule.RuleMessage{
				Id:          invalidOptionsID,
				Description: "compat: invalid options: " + err.Error(),
			})
			return rule.RuleListeners{}
		}
		c := &checker{
			ctx:         ctx,
			cfg:         cfg,
			rules:       cachedRuleSet(cfg),
			identifiers: map[string]bool{},
		}
		// tsgolint dispatches no listener for the source file itself, so the file is
		// checked here, before its nodes are visited.
		c.checkFile(ctx.SourceFile.AsNode())
		return rule.RuleListeners{}
	},
}

// config is the options after validation.
type config struct {
	chrome            target
	polyfills         map[string]bool
	lintAllEsApis     bool
	ignoreConditional bool
}

// target is one browser target. version is the text the message shows; added
// is the same version coerced to major.minor.patch.
type target struct {
	version string
	added   [3]int
}

func newConfig(opts CompatOptions) (config, error) {
	version, ok := opts.Targets["chrome"]
	if !ok || len(opts.Targets) != 1 {
		return config{}, errors.New(`targets must be {"chrome": <version>}; no other browser is supported`)
	}
	text, err := chromeVersionText(version)
	if err != nil {
		return config{}, err
	}
	parsed, ok := coerce(text)
	if !ok {
		return config{}, fmt.Errorf("chrome target %q is not a version", text)
	}
	polyfills := map[string]bool{}
	esAll := false
	for _, name := range opts.Polyfills {
		polyfills[name] = true
		if name == "es:all" {
			esAll = true
		}
	}
	lintAll := !esAll
	if opts.LintAllEsApis != nil && *opts.LintAllEsApis {
		lintAll = true
	}
	return config{
		chrome:            target{version: text, added: parsed},
		polyfills:         polyfills,
		lintAllEsApis:     lintAll,
		ignoreConditional: opts.IgnoreConditionalChecks,
	}, nil
}

// chromeVersionText reads the chrome target the way parseFloat does: a number, or a
// string whose leading number is the version ("76.0" is 76). The text is the number
// as JavaScript prints it, so "76.0" and 76 match the same caniuse rows.
func chromeVersionText(version any) (string, error) {
	var number float64
	switch v := version.(type) {
	case float64:
		number = v
	case string:
		prefix := parseFloatPrefix.FindString(v)
		if prefix == "" {
			return "", fmt.Errorf("chrome target %q is not a version", v)
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(prefix), 64)
		if err != nil {
			return "", fmt.Errorf("chrome target %q is not a version", v)
		}
		number = n
	default:
		return "", fmt.Errorf("chrome target must be a version, got %v", version)
	}
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return "", fmt.Errorf("chrome target %v is not a version", version)
	}
	return strconv.FormatFloat(number, 'f', -1, 64), nil
}

// parseFloatPrefix is the decimal literal that JavaScript parseFloat reads from the start of a string.
var parseFloatPrefix = regexp.MustCompile(`^\s*[+-]?(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?`)

var versionPattern = regexp.MustCompile(`(\d+)(?:\.(\d+))?(?:\.(\d+))?`)

// coerce is semver.coerce on the first version in s, padded to major.minor.patch.
func coerce(s string) ([3]int, bool) {
	match := versionPattern.FindStringSubmatch(s)
	if match == nil {
		return [3]int{}, false
	}
	var v [3]int
	for i := 1; i <= 3; i++ {
		if match[i] != "" {
			n, err := strconv.Atoi(match[i])
			if err != nil {
				return [3]int{}, false
			}
			v[i-1] = n
		}
	}
	return v, true
}

func atLeast(current, added [3]int) bool {
	for i := range current {
		if current[i] != added[i] {
			return current[i] > added[i]
		}
	}
	return true
}

// orderedMap is a JavaScript Map: the first key set wins, and iteration keeps
// insertion order.
type orderedMap struct {
	keys []string
	rows map[string]*row
}

func (m *orderedMap) setIfAbsent(key string, r *row) {
	if _, ok := m.rows[key]; ok {
		return
	}
	m.rows[key] = r
	m.keys = append(m.keys, key)
}

func (m *orderedMap) get(key string) *row {
	return m.rows[key]
}

// findCasing finds a browser global's member whose object name differs only in case,
// for example crypto.randomUUID against Crypto.randomUUID.
func (m *orderedMap) findCasing(object, property string) *row {
	for _, key := range m.keys {
		dot := strings.Index(key, ".")
		if dot == -1 {
			continue
		}
		if strings.EqualFold(key[:dot], object) && key[dot+1:] == property {
			return m.rows[key]
		}
	}
	return nil
}

// ruleSet is the lookup tables for one target and ES setting.
type ruleSet struct {
	call, newExpression, expressionStatement, member, literal *orderedMap
}

func buildRuleSet(cfg config) *ruleSet {
	var calls, news, members, literals []*row
	for i := range generatedRows {
		r := &generatedRows[i]
		if r.es && !cfg.lintAllEsApis {
			continue
		}
		if !fails(r, cfg.chrome) {
			continue
		}
		switch r.typ {
		case "Call":
			calls = append(calls, r)
		case "New":
			news = append(news, r)
		case "Member":
			members = append(members, r)
		case "Literal":
			literals = append(literals, r)
		}
	}
	set := func(rows []*row, key func(*row) []string) *orderedMap {
		m := &orderedMap{rows: map[string]*row{}}
		for _, r := range rows {
			for _, k := range key(r) {
				m.setIfAbsent(k, r)
			}
		}
		return m
	}
	objectKey := func(r *row) []string { return []string{r.object} }
	m := &ruleSet{
		call:                set(calls, objectKey),
		newExpression:       set(news, objectKey),
		expressionStatement: set(append(append([]*row{}, members...), calls...), objectKey),
		member: set(append(append(append([]*row{}, members...), calls...), news...), func(r *row) []string {
			key := r.object
			if r.property != "" {
				key = r.object + "." + r.property
			}
			return []string{r.id, key}
		}),
		literal: set(literals, func(r *row) []string { return r.syntaxes }),
	}
	return m
}

// fails reports whether the row's API is unsupported in the target.
func fails(r *row, t target) bool {
	if r.caniuse != nil {
		for _, v := range r.caniuse {
			if v == t.version {
				return true
			}
		}
		return false
	}
	return r.never || !atLeast(t.added, r.added)
}

type cacheKey struct {
	version string
	lintAll bool
}

var (
	cacheMu    sync.Mutex
	ruleSetsBy = map[cacheKey]*ruleSet{}
)

func cachedRuleSet(cfg config) *ruleSet {
	key := cacheKey{cfg.chrome.version, cfg.lintAllEsApis}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	if set, ok := ruleSetsBy[key]; ok {
		return set
	}
	set := buildRuleSet(cfg)
	ruleSetsBy[key] = set
	return set
}

var browserGlobalSet = func() map[string]bool {
	set := make(map[string]bool, len(browserGlobalNames))
	for _, name := range browserGlobalNames {
		set[name] = true
	}
	return set
}()

// pending is a report waiting for the program's declared names, as the plugin defers it.
type pending struct {
	node    *ast.Node
	name    string // the name the plugin checks against the program's identifiers
	message string
}

type checker struct {
	ctx         rule.RuleContext
	cfg         config
	rules       *ruleSet
	identifiers map[string]bool
	errors      []pending
}

// handle records r for node unless the node sits in an if statement and the
// options allow that, as the plugin's member, call and new checks do.
func (c *checker) handle(node *ast.Node, r *row, name string) {
	if !c.cfg.ignoreConditional && insideIf(node) {
		return
	}
	c.record(node, r, name)
}

// record records r for node unless the build polyfills the API.
func (c *checker) record(node *ast.Node, r *row, name string) {
	if c.cfg.polyfills[r.id] || c.cfg.polyfills[r.object] {
		return
	}
	c.errors = append(c.errors, pending{
		node:    node,
		name:    name,
		message: r.name + " is not supported in Chrome " + c.cfg.chrome.version,
	})
}

func (c *checker) onCall(node *ast.Node) {
	name := identText(unparen(node.AsCallExpression().Expression))
	if name == "" {
		return
	}
	if r := c.rules.call.get(name); r != nil {
		c.handle(node, r, name)
	}
}

func (c *checker) onNew(node *ast.Node) {
	name := identText(unparen(node.AsNewExpression().Expression))
	if name == "" {
		return
	}
	if r := c.rules.newExpression.get(name); r != nil {
		c.handle(node, r, name)
	}
}

func (c *checker) onExpressionStatement(node *ast.Node) {
	name := identText(unparen(node.AsExpressionStatement().Expression))
	if name == "" {
		return
	}
	if r := c.rules.expressionStatement.get(name); r != nil {
		c.handle(node, r, name)
	}
}

func (c *checker) onMember(node *ast.Node) {
	object := unparen(objectOf(node))
	objectName := identText(object)
	if objectName == "" || objectName == "window" || objectName == "globalThis" {
		chain := memberChain(node)
		if chain[0] == "window" || chain[0] == "globalThis" {
			chain = chain[1:]
		}
		if r := c.rules.member.get(strings.Join(chain, ".")); r != nil {
			c.handle(node, r, objectName)
		}
		return
	}
	property := memberPropertyName(node)
	if property == "" {
		return
	}
	isBrowserGlobal := browserGlobalSet[objectName]
	r := c.rules.member.get(objectName + "." + property)
	if r == nil {
		r = c.rules.member.get(objectName)
	}
	if r == nil && isBrowserGlobal {
		r = c.rules.member.findCasing(objectName, property)
	}
	if r != nil && !isBrowserGlobal && r.object != objectName {
		r = nil
	}
	if r != nil {
		c.handle(node, r, objectName)
	}
}

func (c *checker) onLiteral(node *ast.Node) {
	isRegExp := node.Kind == ast.KindRegularExpressionLiteral
	if !isRegExp {
		if parent := esParent(node); parent != nil {
			switch parent.Kind {
			case ast.KindCallExpression:
				isRegExp = identText(unparen(parent.AsCallExpression().Expression)) == "RegExp"
			case ast.KindNewExpression:
				isRegExp = identText(unparen(parent.AsNewExpression().Expression)) == "RegExp"
			}
		}
	}
	if !isRegExp {
		return
	}
	text := c.sourceText(node)
	for _, syntax := range c.rules.literal.keys {
		if strings.Contains(text, syntax) {
			// The plugin's literal check has no if-statement exception.
			c.record(node, c.rules.literal.get(syntax), "Literal")
			return
		}
	}
}

// checkFile runs the rule over one file. The plugin collects the file's declared
// names and reports at Program:exit, so the reports are deferred until the names
// are known: two walks, the first for the names.
func (c *checker) checkFile(root *ast.Node) {
	walk(root, func(node *ast.Node) {
		if node.Kind == ast.KindIdentifier && identifierDeclares(node) {
			c.identifiers[node.AsIdentifier().Text] = true
		}
	})
	walk(root, c.visit)
	for _, e := range c.errors {
		if e.name != "" && c.identifiers[e.name] {
			continue
		}
		c.ctx.ReportNode(e.node, rule.RuleMessage{Id: messageID, Description: e.message})
	}
}

func (c *checker) visit(node *ast.Node) {
	switch node.Kind {
	case ast.KindCallExpression:
		c.onCall(node)
	case ast.KindNewExpression:
		c.onNew(node)
	case ast.KindExpressionStatement:
		c.onExpressionStatement(node)
	case ast.KindPropertyAccessExpression, ast.KindElementAccessExpression:
		c.onMember(node)
	case ast.KindStringLiteral, ast.KindRegularExpressionLiteral:
		c.onLiteral(node)
	}
}

// walk calls visit on node and every node under it, parents first.
func walk(node *ast.Node, visit func(*ast.Node)) {
	visit(node)
	node.ForEachChild(func(child *ast.Node) bool {
		walk(child, visit)
		return false
	})
}

func (c *checker) sourceText(node *ast.Node) string {
	r := utils.TrimNodeTextRange(c.ctx.SourceFile, node)
	return c.ctx.SourceFile.Text()[r.Pos():r.End()]
}

// identifierDeclares reports whether the identifier is a declaration the plugin
// counts as a local name. The plugin looks at the identifier's ESTree parent, which
// is Property, FunctionDeclaration, VariableDeclarator, ClassDeclaration or an
// import specifier. The cases below are the TypeScript nodes that map to those.
func identifierDeclares(id *ast.Node) bool {
	parent := esParent(id)
	if parent == nil {
		return false
	}
	switch parent.Kind {
	case ast.KindPropertyAssignment:
		return true
	case ast.KindShorthandPropertyAssignment:
		// The name is also the ESTree key, a Property child, so it always counts. An
		// initializer makes the value an AssignmentPattern, which does not count.
		sp := parent.AsShorthandPropertyAssignment()
		return sp.Name() == id || sp.ObjectAssignmentInitializer == nil
	case ast.KindComputedPropertyName:
		// { [WeakRef]: 1 } and { [WeakRef]: v } keep the computed key a Property.
		owner := parent.Parent
		if owner == nil {
			return false
		}
		switch owner.Kind {
		case ast.KindPropertyAssignment, ast.KindBindingElement:
			return true
		case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
			return owner.Parent != nil && owner.Parent.Kind == ast.KindObjectLiteralExpression
		}
		return false
	case ast.KindBindingElement:
		// Only an object pattern's property is a Property; an array element is not.
		// A rest element is a RestElement.
		be := parent.AsBindingElement()
		if parent.Parent == nil || parent.Parent.Kind != ast.KindObjectBindingPattern || be.DotDotDotToken != nil {
			return false
		}
		if be.PropertyName == id {
			return true
		}
		if be.Initializer == id {
			return false
		}
		// A shorthand's name is also the Property key, so it counts. A renamed binding's
		// name is the value, which is an AssignmentPattern when it has an initializer.
		return be.PropertyName == nil || be.Initializer == nil
	case ast.KindParameter:
		// A plain parameter of a function declaration with a body. A rest or initialized
		// parameter is a RestElement or AssignmentPattern, and a body-less signature is a
		// TSDeclareFunction.
		p := parent.AsParameterDeclaration()
		fn := parent.Parent
		return p.DotDotDotToken == nil && p.Initializer == nil && p.Name() == id &&
			fn != nil && fn.Kind == ast.KindFunctionDeclaration && fn.Body() != nil
	case ast.KindFunctionDeclaration:
		// A declaration with a body; a body-less one is a TSDeclareFunction.
		return parent.Body() != nil
	case ast.KindClassDeclaration:
		return true
	case ast.KindExpressionWithTypeArguments:
		// class A extends WeakRef: the ESTree superClass is a child of the ClassDeclaration.
		heritage := parent.Parent
		return heritage != nil && heritage.Kind == ast.KindHeritageClause &&
			heritage.AsHeritageClause().Token == ast.KindExtendsKeyword &&
			heritage.Parent != nil && heritage.Parent.Kind == ast.KindClassDeclaration
	case ast.KindVariableDeclaration:
		// A catch binding is a CatchClause parameter in ESTree, not a VariableDeclarator.
		return parent.Parent == nil || parent.Parent.Kind != ast.KindCatchClause
	case ast.KindImportClause, ast.KindImportSpecifier:
		return true
	case ast.KindMethodDeclaration, ast.KindGetAccessor, ast.KindSetAccessor:
		// An object literal's method is a Property; a class method is not.
		return parent.Parent != nil && parent.Parent.Kind == ast.KindObjectLiteralExpression
	}
	return false
}

// insideIf reports whether an ancestor is an if statement.
func insideIf(node *ast.Node) bool {
	for p := node.Parent; p != nil; p = p.Parent {
		if p.Kind == ast.KindIfStatement {
			return true
		}
	}
	return false
}

// unparen skips parentheses, which ESTree does not have.
func unparen(node *ast.Node) *ast.Node {
	for node != nil && node.Kind == ast.KindParenthesizedExpression {
		node = node.AsParenthesizedExpression().Expression
	}
	return node
}

// esParent is the parent as ESTree sees it, with parentheses skipped.
func esParent(node *ast.Node) *ast.Node {
	p := node.Parent
	for p != nil && p.Kind == ast.KindParenthesizedExpression {
		p = p.Parent
	}
	return p
}

// identText is the name of an identifier, and "" for any other node.
func identText(node *ast.Node) string {
	if node == nil || node.Kind != ast.KindIdentifier {
		return ""
	}
	return node.AsIdentifier().Text
}

func objectOf(node *ast.Node) *ast.Node {
	if node.Kind == ast.KindPropertyAccessExpression {
		return node.AsPropertyAccessExpression().Expression
	}
	return node.AsElementAccessExpression().Expression
}

// memberPropertyName is the name of the member: the identifier after the dot, or
// the identifier inside brackets. Any other form has no name.
func memberPropertyName(node *ast.Node) string {
	if node.Kind == ast.KindPropertyAccessExpression {
		return identText(node.AsPropertyAccessExpression().Name())
	}
	return identText(unparen(node.AsElementAccessExpression().ArgumentExpression))
}

// memberChain is protoChainFromMemberExpression: the dotted path of a member
// expression, such as ["crypto", "randomUUID"].
func memberChain(node *ast.Node) []string {
	object := unparen(objectOf(node))
	var chain []string
	switch object.Kind {
	case ast.KindCallExpression:
		chain = nodeChain(unparen(object.AsCallExpression().Expression))
	case ast.KindNewExpression:
		chain = nodeChain(unparen(object.AsNewExpression().Expression))
	case ast.KindArrayLiteralExpression:
		chain = []string{"Array"}
	case ast.KindStringLiteral:
		chain = []string{"String"}
	default:
		chain = nodeChain(object)
	}
	return append(chain, memberPropertyName(node))
}

func nodeChain(node *ast.Node) []string {
	if node.Kind == ast.KindPropertyAccessExpression || node.Kind == ast.KindElementAccessExpression {
		return memberChain(node)
	}
	return []string{identText(node)}
}
