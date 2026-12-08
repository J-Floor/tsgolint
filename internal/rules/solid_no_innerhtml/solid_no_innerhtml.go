// Go port of eslint-plugin-solid's no-innerhtml (MIT, Copyright (c) 2021 Josh Wilson).
// Disallow the innerHTML attribute, and the dangerouslySetInnerHTML prop, which
// can lead to security vulnerabilities. Static HTML strings pass unless
// allowStatic is false.
package solid_no_innerhtml

import (
	"regexp"
	"strings"

	"github.com/microsoft/typescript-go/shim/ast"
	"github.com/microsoft/typescript-go/shim/core"
	"github.com/typescript-eslint/tsgolint/internal/rule"
	"github.com/typescript-eslint/tsgolint/internal/rules/solid_shared"
	"github.com/typescript-eslint/tsgolint/internal/utils"
)

const (
	dangerousMessage               = "The innerHTML attribute is dangerous; passing unsanitized input can lead to security vulnerabilities."
	conflictMessage                = "The innerHTML attribute should not be used on an element with child elements; they will be overwritten."
	notHtmlMessage                 = "The string passed to innerHTML does not appear to be valid HTML."
	useInnerTextMessage            = "For text content, using innerText is clearer and safer."
	dangerouslySetInnerHTMLMessage = "The dangerouslySetInnerHTML prop is not supported; use innerHTML instead."
)

// htmlTags is the list the is-html package (2.0.0) matches against, from html-tags 3.3.1.
var htmlTags = []string{"a", "abbr", "address", "area", "article", "aside", "audio", "b", "base", "bdi", "bdo", "blockquote", "body", "br", "button", "canvas", "caption", "cite", "code", "col", "colgroup", "data", "datalist", "dd", "del", "details", "dfn", "dialog", "div", "dl", "dt", "em", "embed", "fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "head", "header", "hgroup", "hr", "html", "i", "iframe", "img", "input", "ins", "kbd", "label", "legend", "li", "link", "main", "map", "mark", "math", "menu", "menuitem", "meta", "meter", "nav", "noscript", "object", "ol", "optgroup", "option", "output", "p", "param", "picture", "pre", "progress", "q", "rb", "rp", "rt", "rtc", "ruby", "s", "samp", "script", "search", "section", "select", "slot", "small", "source", "span", "strong", "style", "sub", "summary", "sup", "svg", "table", "tbody", "td", "template", "textarea", "tfoot", "th", "thead", "time", "title", "tr", "track", "u", "ul", "var", "video", "wbr"}

// basicHTML and fullHTML are is-html's two patterns, in RE2 syntax.
var (
	basicHTML = regexp.MustCompile(`(?i)\s?<!doctype html>|(<html\b[^>]*>|<body\b[^>]*>|<x-[^>]+>)+`)
	fullHTML  = regexp.MustCompile(buildFullPattern())
)

func buildFullPattern() string {
	parts := make([]string, 0, len(htmlTags))
	for _, tag := range htmlTags {
		parts = append(parts, "<"+tag+`\b[^>]*>`)
	}
	return "(?i)" + strings.Join(parts, "|")
}

// isHTML is is-html: the string contains a doctype, a known tag or an x- element.
func isHTML(value string) bool {
	return basicHTML.MatchString(value) || fullHTML.MatchString(value)
}

// SolidNoInnerhtmlOptions mirrors schema.json.
type SolidNoInnerhtmlOptions struct {
	// AllowStatic accepts a constant HTML string (default true).
	AllowStatic *bool `json:"allowStatic,omitempty"`
}

var SolidNoInnerhtmlRule = rule.Rule{
	Name: "solid-no-innerhtml",
	Run: func(ctx rule.RuleContext, options any) rule.RuleListeners {
		opts := utils.UnmarshalOptions[SolidNoInnerhtmlOptions](options, "solid-no-innerhtml")
		allowStatic := opts.AllowStatic == nil || *opts.AllowStatic
		file := ctx.SourceFile

		report := func(node *ast.Node, id string, message string) {
			ctx.ReportNode(node, rule.RuleMessage{Id: id, Description: message})
		}

		checkDangerouslySet := func(attr *ast.Node) {
			jsxAttr := attr.AsJsxAttribute()
			if jsxAttr.Initializer == nil || jsxAttr.Initializer.Kind != ast.KindJsxExpression {
				report(attr, "dangerouslySetInnerHTML", dangerouslySetInnerHTMLMessage)
				return
			}
			object := solid_shared.Unparen(jsxAttr.Initializer.AsJsxExpression().Expression)
			if object == nil || object.Kind != ast.KindObjectLiteralExpression ||
				len(object.AsObjectLiteralExpression().Properties.Nodes) != 1 {
				report(attr, "dangerouslySetInnerHTML", dangerouslySetInnerHTMLMessage)
				return
			}
			value := htmlValue(object.AsObjectLiteralExpression().Properties.Nodes[0])
			if value == nil {
				report(attr, "dangerouslySetInnerHTML", dangerouslySetInnerHTMLMessage)
				return
			}
			ctx.ReportNodeWithFixes(attr, rule.RuleMessage{Id: "dangerouslySetInnerHTML", Description: dangerouslySetInnerHTMLMessage}, func() []rule.RuleFix {
				attrRange := solid_shared.Range(file, attr)
				// ESTree's value range leaves out parentheses.
				valueRange := solid_shared.Range(file, solid_shared.Unparen(value))
				return []rule.RuleFix{
					rule.RuleFixReplaceRange(core.NewTextRange(attrRange.Pos(), valueRange.Pos()), "innerHTML={"),
					rule.RuleFixReplaceRange(core.NewTextRange(valueRange.End(), attrRange.End()), "}"),
				}
			})
		}

		checkInnerHTML := func(attr *ast.Node) {
			jsxAttr := attr.AsJsxAttribute()
			if !allowStatic {
				report(attr, "dangerous", dangerousMessage)
				return
			}
			valueNode := jsxAttr.Initializer
			if valueNode != nil && valueNode.Kind == ast.KindJsxExpression {
				valueNode = valueNode.AsJsxExpression().Expression
			}
			html, ok := solid_shared.StaticString(valueNode)
			if !ok {
				report(attr, "dangerous", dangerousMessage)
				return
			}
			if !isHTML(html) {
				ctx.ReportNodeWithSuggestions(attr, rule.RuleMessage{Id: "notHtml", Description: notHtmlMessage}, func() []rule.RuleSuggestion {
					return []rule.RuleSuggestion{{
						Message:  rule.RuleMessage{Id: "useInnerText", Description: useInnerTextMessage},
						FixesArr: []rule.RuleFix{rule.RuleFixReplace(file, jsxAttr.Name(), "innerText")},
					}}
				})
				return
			}
			// ESTree's JSXElement: the parent of an opening element. A self-closing
			// element has no children, so it never conflicts.
			opening := attr.Parent.Parent
			if opening.Kind != ast.KindJsxOpeningElement {
				return
			}
			if element := opening.Parent; element.Kind == ast.KindJsxElement &&
				len(element.AsJsxElement().Children.Nodes) > 0 {
				report(element, "conflict", conflictMessage)
			}
		}

		return rule.RuleListeners{
			ast.KindJsxAttribute: func(attr *ast.Node) {
				switch propName(attr) {
				case "dangerouslySetInnerHTML":
					checkDangerouslySet(attr)
				case "innerHTML":
					checkInnerHTML(attr)
				}
			},
		}
	},
}

// propName is jsxPropName from eslint-plugin-solid: the attribute name, with a namespace as "ns:name".
func propName(attr *ast.Node) string {
	name := attr.AsJsxAttribute().Name()
	if name.Kind == ast.KindJsxNamespacedName {
		namespaced := name.AsJsxNamespacedName()
		return namespaced.Namespace.AsIdentifier().Text + ":" + namespaced.Name().AsIdentifier().Text
	}
	return name.AsIdentifier().Text
}

// htmlValue is the expression of a `__html` property, or nil when the property
// is not one: the shape the dangerouslySetInnerHTML fix can rewrite.
func htmlValue(property *ast.Node) *ast.Node {
	switch property.Kind {
	case ast.KindPropertyAssignment:
		assignment := property.AsPropertyAssignment()
		if isHTMLKey(assignment.Name()) {
			return assignment.Initializer
		}
	case ast.KindShorthandPropertyAssignment:
		if isHTMLKey(property.Name()) {
			return property.Name()
		}
	}
	return nil
}

func isHTMLKey(name *ast.Node) bool {
	return name != nil && name.Kind == ast.KindIdentifier && name.AsIdentifier().Text == "__html"
}
