package compat

// CompatOptions mirrors schema.json.
type CompatOptions struct {
	// Targets maps a browser to its version, e.g. {"chrome": 76}. Only "chrome" is supported.
	Targets map[string]any `json:"targets,omitempty"`

	// Polyfills names the APIs the build provides. An API is skipped when its
	// full name, its protoChainId, or its first protoChain part is listed.
	Polyfills []string `json:"polyfills,omitempty"`

	// IgnoreConditionalChecks reports uses inside an if statement too.
	IgnoreConditionalChecks bool `json:"ignoreConditionalChecks,omitempty"`

	// LintAllEsApis includes ECMAScript built-ins. Unset means on, unless
	// Polyfills contains "es:all".
	LintAllEsApis *bool `json:"lintAllEsApis,omitempty"`
}
