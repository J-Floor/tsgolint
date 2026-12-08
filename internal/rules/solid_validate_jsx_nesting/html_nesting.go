// Nesting tables and the parser model behind validate-jsx-nesting.
//
// isValidHTMLNesting is a port of validate-html-nesting 1.2.4 (ISC License,
// Copyright (c) Manan Tank; https://github.com/MananTank/validate-html-nesting).
// Its tables are the cheap pre-filter: a pair they accept is never reported.
// The table's `basefront` entry is kept as upstream spells it.
//
// parserRewrites answers the question eslint-plugin-solid asks of parse5 (MIT):
// would the HTML parser move or drop the child under that parent? parse5 is
// not ported. It is replaced by tree construction rules written out by hand
// from the HTML spec's insertion modes. Checked against parse5 itself: for
// every pair that validate-html-nesting rejects, over parse5's full 123-tag
// TAG_NAMES table in the HTML, SVG and MathML namespaces, the answers agree.
// Attributes that
// switch namespace (font color, annotation-xml encoding) are read from the
// element here; parse5 never saw them, so the two differ there. That is the
// one place this port reports more than upstream, and it matches the browser.
// It is not a general HTML parser.
package solid_validate_jsx_nesting

type nameSet map[string]bool

func set(names ...string) nameSet {
	result := nameSet{}
	for _, name := range names {
		result[name] = true
	}
	return result
}

var headings = set("h1", "h2", "h3", "h4", "h5", "h6")

// onlyValidChildren maps an element to the only children it accepts.
var onlyValidChildren = map[string]nameSet{
	"head":            set("base", "basefront", "bgsound", "link", "meta", "title", "noscript", "noframes", "style", "script", "template"),
	"option":          set("div", "a", "abbr", "area", "audio", "b", "bdi", "bdo", "br", "canvas", "cite", "code", "data", "del", "dfn", "em", "i", "img", "input", "ins", "kbd", "link", "map", "mark", "math", "meta", "meter", "noscript", "output", "picture", "progress", "q", "ruby", "s", "samp", "script", "slot", "small", "span", "strong", "sub", "sup", "svg", "template", "time", "u", "var", "video", "wbr"),
	"optgroup":        set("option", "legend", "script", "template", "noscript", "div"),
	"select":          set("optgroup", "option", "hr", "button", "script", "template", "noscript", "div"),
	"math":            set("mrow"),
	"table":           set("caption", "colgroup", "tbody", "tfoot", "thead"),
	"tr":              set("td", "th"),
	"colgroup":        set("col"),
	"tbody":           set("tr"),
	"thead":           set("tr"),
	"tfoot":           set("tr"),
	"script":          set(),
	"iframe":          set(),
	"textarea":        set(),
	"style":           set(),
	"title":           set(),
	"selectedcontent": set(),
}

// onlyValidParents maps an element to the only parents it accepts.
var onlyValidParents = map[string]nameSet{
	"html":            set(),
	"body":            set("html"),
	"head":            set("html"),
	"td":              set("tr"),
	"colgroup":        set("table"),
	"caption":         set("table"),
	"tbody":           set("table"),
	"tfoot":           set("table"),
	"col":             set("colgroup"),
	"th":              set("tr"),
	"thead":           set("table"),
	"tr":              set("tbody", "thead", "tfoot"),
	"dd":              set("dl", "div"),
	"dt":              set("dl", "div"),
	"figcaption":      set("figure"),
	"summary":         set("details"),
	"area":            set("map"),
	"selectedcontent": set("button"),
}

// knownInvalidChildren maps an element to children it never accepts; other children are fine.
var knownInvalidChildren = map[string]nameSet{
	"p":   set("address", "article", "aside", "blockquote", "center", "details", "dialog", "dir", "div", "dl", "fieldset", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hgroup", "hr", "li", "main", "nav", "menu", "ol", "p", "pre", "section", "table", "ul"),
	"svg": set("b", "blockquote", "br", "code", "dd", "div", "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5", "h6", "hr", "i", "img", "li", "menu", "meta", "ol", "p", "pre", "ruby", "s", "small", "span", "strong", "sub", "sup", "table", "u", "ul", "var"),
}

// knownInvalidParents maps an element to parents it never accepts.
var knownInvalidParents = map[string]nameSet{
	"a":      set("a"),
	"button": set("button"),
	"dd":     set("dd", "dt"),
	"dt":     set("dd", "dt"),
	"form":   set("form"),
	"li":     set("li"),
	"h1":     headings,
	"h2":     headings,
	"h3":     headings,
	"h4":     headings,
	"h5":     headings,
	"h6":     headings,
}

// isValidHTMLNesting is validate-html-nesting's isValidHTMLNesting(parent, child).
func isValidHTMLNesting(parent, child string) bool {
	if allowed, ok := onlyValidChildren[parent]; ok {
		return allowed[child]
	}
	if allowed, ok := onlyValidParents[child]; ok {
		return allowed[parent]
	}
	if invalid, ok := knownInvalidChildren[parent]; ok && invalid[child] {
		return false
	}
	if invalid, ok := knownInvalidParents[child]; ok && invalid[parent] {
		return false
	}
	return true
}

// Namespaces the parser can be in. A tag is looked up lowercase, as the tokenizer does.
type namespace string

const (
	nsHTML namespace = "html"
	nsSVG  namespace = "svg"
	nsMath namespace = "math"
)

// foreignContentExits are the start tags that leave SVG and MathML: the parser
// closes foreign content and reads them as HTML. `font` is left out, since it
// only leaves with color, face or size, and the child markup has no attributes.
var foreignContentExits = set("b", "big", "blockquote", "body", "br", "center", "code", "dd", "div", "dl", "dt", "em", "embed", "h1", "h2", "h3", "h4", "h5", "h6", "head", "hr", "i", "img", "li", "listing", "menu", "meta", "nobr", "ol", "p", "pre", "ruby", "s", "small", "span", "strong", "strike", "sub", "sup", "table", "tt", "u", "ul", "var")

// rawTextElements take text only, so any element child is read as text.
var rawTextElements = set("textarea", "title", "style", "script", "xmp", "iframe", "noembed", "noframes", "noscript")

// childless elements take no children: the parser moves whatever is written inside them.
var childless = set("area", "base", "basefont", "bgsound", "br", "col", "embed", "hr", "img", "input", "keygen", "link", "meta", "param", "source", "track", "wbr", "frame", "frameset", "image", "plaintext")

// ignoredInBody are the start tags the "in body" mode drops, outside a table.
var ignoredInBody = set("caption", "col", "colgroup", "frame", "frameset", "image", "head", "tbody", "td", "tfoot", "th", "thead", "tr", "html", "body")

// pClosers are the start tags that close an open p element first.
var pClosers = set("address", "article", "aside", "blockquote", "center", "details", "dialog", "dir", "div", "dl", "fieldset", "figcaption", "figure", "footer", "form", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hgroup", "hr", "li", "listing", "main", "menu", "nav", "ol", "p", "plaintext", "pre", "search", "section", "summary", "table", "ul", "xmp", "dd", "dt")

// Children a table-family element keeps. Anything else is moved out or dropped.
var (
	tableChildren   = set("caption", "colgroup", "tbody", "thead", "tfoot", "script", "style", "template", "form")
	sectionChildren = set("tr", "script", "style", "template", "form")
	rowChildren     = set("td", "th", "template", "script", "style", "form")
	colgroupKids    = set("col", "template")
	headChildren    = set("base", "basefont", "bgsound", "link", "meta", "title", "noscript", "noframes", "script", "style", "template")
	selectChildren  = set("option", "optgroup", "hr", "script", "template")
	// cellClosers are the start tags that end a table cell or caption.
	cellClosers = set("caption", "col", "colgroup", "tbody", "td", "tfoot", "th", "thead", "tr")
)

// breaksOut reports whether the child leaves SVG or MathML when it sits directly in them.
func breaksOut(child string) bool {
	return foreignContentExits[child]
}

// htmlRewrites reports whether the HTML parser moves or drops a child that sits
// directly in an HTML parent. rawText says the parent is a raw-text element
// there (`<title>` in HTML, not in SVG).
func htmlRewrites(parent, child string, rawText bool) bool {
	if childless[parent] {
		return true
	}
	if rawText && rawTextElements[parent] {
		return true
	}
	switch parent {
	case "svg", "math":
		return breaksOut(child)
	case "table":
		return !tableChildren[child]
	case "tbody", "thead", "tfoot":
		return !sectionChildren[child]
	case "tr":
		return !rowChildren[child]
	case "colgroup":
		return !colgroupKids[child]
	case "caption":
		return cellClosers[child] || ignoredInBody[child]
	case "html":
		// The parser drops the html start tag's children: the document has no such slot.
		return true
	case "template":
		// Table elements stay inside a template; the body-level tags are dropped.
		return child == "body" || child == "head" || child == "html"
	case "td", "th":
		return cellClosers[child] || ignoredInBody[child]
	case "head":
		return !headChildren[child]
	case "select":
		return !selectChildren[child]
	case "option":
		return child == "option" || child == "optgroup" || ignoredInBody[child]
	case "optgroup":
		return ignoredInBody[child]
	case "li":
		return child == "li" || ignoredInBody[child]
	case "dd", "dt":
		return child == "dd" || child == "dt" || ignoredInBody[child]
	case "p":
		return pClosers[child] || ignoredInBody[child]
	case "a", "button", "form", "nobr":
		return child == parent || ignoredInBody[child]
	case "h1", "h2", "h3", "h4", "h5", "h6":
		return headings[child] || ignoredInBody[child]
	}
	return ignoredInBody[child]
}

// parserRewrites is the parser model: whether the HTML parser keeps child as a
// direct child of parent. parentNS is the namespace the parent's start tag is
// parsed in; childrenHTML says the parent hands its children back to HTML
// (an integration point such as SVG's foreignObject).
func parserRewrites(parent, child string, parentNS namespace, childrenHTML bool) bool {
	switch {
	case parentNS == nsHTML:
		return htmlRewrites(parent, child, true)
	case childrenHTML:
		return htmlRewrites(parent, child, false)
	default:
		// Foreign content can only clear a report the HTML reading makes: the
		// child must break out of the foreign element and the HTML reading must
		// move it too.
		return breaksOut(child) && htmlRewrites(parent, child, true)
	}
}
