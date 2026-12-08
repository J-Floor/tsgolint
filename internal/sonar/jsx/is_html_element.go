// SonarQube JavaScript Plugin
// Copyright (C) SonarSource Sàrl
// mailto:info AT sonarsource DOT com
//
// You can redistribute and/or modify this program under the terms of
// the Sonar Source-Available License Version 1, as published by SonarSource Sàrl.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
// See the Sonar Source-Available License for more details.
//
// You should have received a copy of the Sonar Source-Available License
// along with this program; if not, see https://sonarsource.com/license/ssal/
//
// Go translation of SonarJS rules/helpers/isHtmlElement.ts (master @ 7d097df4).
//
// Ported symbols: HTML_TAG_NAMES (htmlTagNames, private), isHtmlElement (IsHtmlElement).
// Consumers among S1101, S5256, S5257, S5260: IsHtmlElement is read by table.go
// (S5256, S5260).
//
// DIVERGENCES:
//   - The node is a KindJsxElement or KindJsxSelfClosingElement; ESTree
//     `openingElement.name.type === 'JSXIdentifier'` is a tag name that is a
//     typescript-go Identifier (a member, namespaced or `this` name never matches).

package jsx

import "github.com/microsoft/typescript-go/shim/ast"

// htmlTagNames is HTML_TAG_NAMES. Read only.
var htmlTagNames = map[string]struct{}{
	"a":          {},
	"abbr":       {},
	"acronym":    {},
	"address":    {},
	"applet":     {},
	"area":       {},
	"article":    {},
	"aside":      {},
	"audio":      {},
	"b":          {},
	"base":       {},
	"basefont":   {},
	"bdi":        {},
	"bdo":        {},
	"bgsound":    {},
	"big":        {},
	"blink":      {},
	"blockquote": {},
	"body":       {},
	"br":         {},
	"button":     {},
	"canvas":     {},
	"caption":    {},
	"center":     {},
	"cite":       {},
	"code":       {},
	"col":        {},
	"colgroup":   {},
	"command":    {},
	"content":    {},
	"data":       {},
	"datalist":   {},
	"dd":         {},
	"del":        {},
	"details":    {},
	"dfn":        {},
	"dialog":     {},
	"dir":        {},
	"div":        {},
	"dl":         {},
	"dt":         {},
	"element":    {},
	"em":         {},
	"embed":      {},
	"fieldset":   {},
	"figcaption": {},
	"figure":     {},
	"font":       {},
	"footer":     {},
	"form":       {},
	"frame":      {},
	"frameset":   {},
	"h1":         {},
	"h2":         {},
	"h3":         {},
	"h4":         {},
	"h5":         {},
	"h6":         {},
	"head":       {},
	"header":     {},
	"hgroup":     {},
	"hr":         {},
	"html":       {},
	"i":          {},
	"iframe":     {},
	"image":      {},
	"img":        {},
	"input":      {},
	"ins":        {},
	"isindex":    {},
	"kbd":        {},
	"keygen":     {},
	"label":      {},
	"legend":     {},
	"li":         {},
	"link":       {},
	"listing":    {},
	"main":       {},
	"map":        {},
	"mark":       {},
	"marquee":    {},
	"math":       {},
	"menu":       {},
	"menuitem":   {},
	"meta":       {},
	"meter":      {},
	"multicol":   {},
	"nav":        {},
	"nextid":     {},
	"nobr":       {},
	"noembed":    {},
	"noframes":   {},
	"noscript":   {},
	"object":     {},
	"ol":         {},
	"optgroup":   {},
	"option":     {},
	"output":     {},
	"p":          {},
	"param":      {},
	"picture":    {},
	"plaintext":  {},
	"pre":        {},
	"progress":   {},
	"q":          {},
	"rb":         {},
	"rbc":        {},
	"rp":         {},
	"rt":         {},
	"rtc":        {},
	"ruby":       {},
	"s":          {},
	"samp":       {},
	"script":     {},
	"search":     {},
	"section":    {},
	"select":     {},
	"shadow":     {},
	"slot":       {},
	"small":      {},
	"source":     {},
	"spacer":     {},
	"span":       {},
	"strike":     {},
	"strong":     {},
	"style":      {},
	"sub":        {},
	"summary":    {},
	"sup":        {},
	"svg":        {},
	"table":      {},
	"tbody":      {},
	"td":         {},
	"template":   {},
	"textarea":   {},
	"tfoot":      {},
	"th":         {},
	"thead":      {},
	"time":       {},
	"title":      {},
	"tr":         {},
	"track":      {},
	"tt":         {},
	"u":          {},
	"ul":         {},
	"var":        {},
	"video":      {},
	"wbr":        {},
	"xmp":        {},
}

// IsHtmlElement is `isHtmlElement(node)` for a JSXElement.
func IsHtmlElement(node *ast.Node) bool {
	name := OpeningElement(node).TagName()
	if name.Kind != ast.KindIdentifier {
		return false
	}
	_, ok := htmlTagNames[name.Text()]
	return ok
}
