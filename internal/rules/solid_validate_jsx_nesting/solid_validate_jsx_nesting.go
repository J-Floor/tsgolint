// Go port of eslint-plugin-solid's validate-jsx-nesting (MIT License, Copyright (c) 2021 Josh Wilson).
// Disallow HTML nesting the browser refuses to keep, like `<p><div /></p>`,
// which silently renders a different DOM than the JSX describes. The nesting
// tables and the parser model are in html_nesting.go.
package solid_validate_jsx_nesting

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/typescript-eslint/tsgolint/internal/rule"
)

const (
	invalidNestingFormat         = "Invalid HTML nesting: `<%s>` cannot be a child of `<%s>`. The HTML parser restructures this, so the rendered DOM won't match this markup."
	invalidNestingInsertedFormat = "Invalid HTML nesting: `<%s>` cannot be a child of `<%s>`. The client inserts it as written, but the HTML parser restructures it in server-rendered HTML, so hydration won't match this markup."
)

// domElementName is isDOMElementName: a name starting with a lowercase letter.
var domElementName = regexp.MustCompile(`^[a-z]`)

// svgIntegrationPoints are the SVG elements whose children the parser reads as HTML again, by lowercase name.
var svgIntegrationPoints = set("foreignobject", "desc", "title")

// mathIntegrationPoints are the MathML elements whose children the parser reads as HTML again.
var mathIntegrationPoints = set("mi", "mo", "mn", "ms", "mtext")

// mathTextLeaves are the MathML tags that stay MathML right inside those, children included.
var mathTextLeaves = set("mglyph", "malignmark")

// fontExitAttributes make <font> leave foreign content.
var fontExitAttributes = set("color", "face", "size")

// htmlAnnotationEncodings hand the children of <annotation-xml> back to HTML.
var htmlAnnotationEncodings = set("text/html", "application/xhtml+xml")

var SolidValidateJsxNestingRule = rule.Rule{
	Name: "solid-validate-jsx-nesting",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		visit := func(node *ast.Node) {
			child := domTagName(node)
			if child == "" {
				return
			}
			if parent := domParent(node); parent != nil {
				check(ctx, node, child, parent)
			}
		}
		return rule.RuleListeners{
			ast.KindJsxElement:            visit,
			ast.KindJsxSelfClosingElement: visit,
		}
	},
}

// check reports a child element the parser would not keep under its parent.
func check(ctx rule.RuleContext, node *ast.Node, child string, parentNode *ast.Node) {
	parent := domTagName(parentNode)
	if parent == "" || isValidHTMLNesting(parent, child) {
		return
	}
	ns := parsingNamespace(parentNode)
	parentLower := strings.ToLower(parent)
	childrenHTML := ns != nsHTML && switchesToHTML(parentNode, parentLower, ns)
	if !parserRewrites(parentLower, strings.ToLower(child), ns, childrenHTML) {
		return
	}
	format, id := invalidNestingFormat, "invalidNesting"
	if isInserted(node, parentNode) {
		format, id = invalidNestingInsertedFormat, "invalidNestingInserted"
	}
	ctx.ReportNode(tagNameOf(node), rule.RuleMessage{Id: id, Description: fmt.Sprintf(format, child, parent)})
}

// tagNameOf is the tag name node of a JSX element, the report's location.
func tagNameOf(element *ast.Node) *ast.Node {
	if element.Kind == ast.KindJsxSelfClosingElement {
		return element.AsJsxSelfClosingElement().TagName
	}
	return element.AsJsxElement().OpeningElement.AsJsxOpeningElement().TagName
}

// attributesOf is the attribute list of a JSX element, or nil.
func attributesOf(element *ast.Node) []*ast.Node {
	var attributes *ast.Node
	if element.Kind == ast.KindJsxSelfClosingElement {
		attributes = element.AsJsxSelfClosingElement().Attributes
	} else {
		attributes = element.AsJsxElement().OpeningElement.AsJsxOpeningElement().Attributes
	}
	return attributes.AsJsxAttributes().Properties.Nodes
}

// domTagName is the DOM tag name of a JSX element, or "" when the element is
// a component, a member expression or a namespaced name: those carry unknown
// markup and cannot be validated statically.
func domTagName(element *ast.Node) string {
	if element.Kind != ast.KindJsxElement && element.Kind != ast.KindJsxSelfClosingElement {
		return ""
	}
	name := tagNameOf(element)
	if name.Kind != ast.KindIdentifier || !domElementName.MatchString(name.Text()) {
		return ""
	}
	return name.Text()
}

// propName is jsxPropName: the attribute name, with a namespace as "ns:name".
func propName(attr *ast.Node) string {
	name := attr.AsJsxAttribute().Name()
	if name.Kind == ast.KindJsxNamespacedName {
		namespaced := name.AsJsxNamespacedName()
		return namespaced.Namespace.Text() + ":" + namespaced.Name().Text()
	}
	return name.Text()
}

// domParent walks up to the JSX element that will be this element's DOM parent.
// Everything passed on the way compiles to the same parent and child pair:
// fragments flatten, an expression container is an insert() into the same
// element, and `&&`, ternaries and array literals only decide whether the
// child renders, never where. A `children` prop is the same insert as writing
// the element between the tags. It returns nil when the chain leaves known
// ground, such as a .map() callback or a call argument.
func domParent(node *ast.Node) *ast.Node {
	current := node
	parent := current.Parent
	for parent != nil {
		switch parent.Kind {
		case ast.KindJsxElement:
			return parent
		case ast.KindJsxAttribute:
			// Only `children` names a child position; every other prop is data.
			attribute := parent.AsJsxAttribute()
			if name := attribute.Name(); name.Kind != ast.KindIdentifier || name.Text() != "children" {
				return nil
			}
			owner := parent.Parent.Parent
			switch {
			case owner.Kind == ast.KindJsxSelfClosingElement:
				return owner
			case owner.Kind == ast.KindJsxOpeningElement && owner.Parent.Kind == ast.KindJsxElement:
				return owner.Parent
			}
			return nil
		case ast.KindJsxFragment, ast.KindJsxExpression, ast.KindArrayLiteralExpression, ast.KindParenthesizedExpression:
			current, parent = parent, parent.Parent
		case ast.KindBinaryExpression:
			// `cond && <hr />` renders the right side in place; `<hr /> && cond` doesn't render it.
			if !isLogical(parent) || parent.AsBinaryExpression().Right != current {
				return nil
			}
			current, parent = parent, parent.Parent
		case ast.KindConditionalExpression:
			if parent.AsConditionalExpression().Condition == current {
				return nil
			}
			current, parent = parent, parent.Parent
		default:
			if !isTransparent(parent) {
				return nil
			}
			current, parent = parent, parent.Parent
		}
	}
	return nil
}

// isLogical is ESTree's LogicalExpression: `&&`, `||` and `??`.
func isLogical(node *ast.Node) bool {
	switch node.AsBinaryExpression().OperatorToken.Kind {
	case ast.KindAmpersandAmpersandToken, ast.KindBarBarToken, ast.KindQuestionQuestionToken:
		return true
	}
	return false
}

// isTransparent is a wrapper that compiles away, leaving the element where it was.
func isTransparent(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindAsExpression, ast.KindNonNullExpression, ast.KindSatisfiesExpression:
		return true
	}
	return false
}

// isInserted reports whether the child reaches its parent through an expression
// container or a children prop: the client performs those inserts as written.
func isInserted(node *ast.Node, parent *ast.Node) bool {
	for current := node.Parent; current != nil && current != parent; current = current.Parent {
		if current.Kind == ast.KindJsxExpression || current.Kind == ast.KindJsxAttribute {
			return true
		}
	}
	return false
}

// parsingNamespace is the namespace the parser is in when it reaches this
// element's start tag: SVG or MathML below an <svg> or <math> that starts it,
// HTML again below an integration point or a tag that leaves foreign content.
// The walk crosses expressions and components alike, although the compiler
// starts a new template there. A wrong guess here can only hide a report.
func parsingNamespace(node *ast.Node) namespace {
	type element struct {
		node *ast.Node
		tag  string
		own  namespace
	}
	// The element itself comes along, since <mglyph> can set its own namespace.
	var chain []element
	for current := node; current != nil; current = current.Parent {
		if tag := domTagName(current); tag != "" {
			chain = append(chain, element{node: current, tag: strings.ToLower(tag)})
		}
	}
	// Outermost first, since whether an element switches depends on the namespace it is in.
	ns := nsHTML
	var parent *element
	for i := len(chain) - 1; i >= 0; i-- {
		current := chain[i]
		var outer *element
		if parent != nil && current.node.Parent == parent.node {
			outer = parent
		}
		own := ns
		if outer != nil && outer.own == nsMath && mathIntegrationPoints[outer.tag] && mathTextLeaves[current.tag] {
			own = nsMath
		}
		if current.node == node {
			return own
		}
		if current.tag == "svg" || current.tag == "math" {
			if outer == nil || startsNamespace(current.tag, own, outer.tag) {
				ns = namespace(current.tag)
			} else {
				ns = own
			}
		} else if own != nsHTML && switchesToHTML(current.node, current.tag, own) {
			ns = nsHTML
		} else {
			ns = own
		}
		current.own = own
		parent = &current
	}
	return ns
}

// startsNamespace reports whether the parser starts SVG or MathML at this
// <svg> or <math>. It does from HTML, and for <svg> in MathML's <annotation-xml>.
func startsNamespace(tag string, ns namespace, parentTag string) bool {
	return ns == nsHTML || (tag == "svg" && ns == nsMath && parentTag == "annotation-xml")
}

// switchesToHTML reports whether the parser reads this element's children as
// HTML although the element sits in SVG or MathML.
func switchesToHTML(element *ast.Node, tag string, ns namespace) bool {
	if foreignContentExits[tag] {
		return true
	}
	attributes := attributesOf(element)
	if tag == "font" {
		for _, attr := range attributes {
			if attr.Kind == ast.KindJsxAttribute && fontExitAttributes[strings.ToLower(propName(attr))] {
				return true
			}
		}
		return false
	}
	if ns == nsSVG {
		return svgIntegrationPoints[tag]
	}
	if tag == "annotation-xml" {
		// The parser lowercases attribute names and keeps the first of a repeated one.
		for _, attr := range attributes {
			if attr.Kind != ast.KindJsxAttribute || strings.ToLower(propName(attr)) != "encoding" {
				continue
			}
			value := attr.AsJsxAttribute().Initializer
			return value != nil && value.Kind == ast.KindStringLiteral &&
				htmlAnnotationEncodings[strings.ToLower(value.Text())]
		}
		return false
	}
	return mathIntegrationPoints[tag]
}
