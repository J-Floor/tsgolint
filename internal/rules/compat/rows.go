package compat

// row is one rule of eslint-plugin-compat: a member, call, new or literal lookup
// key. It is either an MDN record (added or never) or a caniuse record (caniuse).
type row struct {
	typ      string // "Call", "New", "Member" or "Literal", as the plugin's astNodeType
	id       string // protoChainId, or the caniuse key
	name     string // the name the message shows
	object   string // protoChain[0]
	property string // protoChain[1], if any
	es       bool   // an ECMAScript built-in (plugin kind "es")
	never    bool   // MDN: unsupported in every version of the browser, or version_added has no digits
	added    [3]int // MDN: first version that supports it, as major.minor.patch
	caniuse  []string
	syntaxes []string // literal rows: the regexp syntax that triggers the rule
}
