package boundaries_shared

import (
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Origins of a dependency's target module.
const (
	OriginLocal    = "local"
	OriginExternal = "external"
	OriginCore     = "core"
)

// ElementDesc describes the element a file belongs to.
type ElementDesc struct {
	Type      string
	Captured  map[string]string
	IsUnknown bool
	// CaptureNames are the capture names of the element, in the order of its options.
	CaptureNames []string
	// Path is the folder the element was matched at. Two files of the same
	// element share it; the dependency is internal when source and target share it.
	Path string
}

// FileDesc describes a project file.
type FileDesc struct {
	Categories []string
	IsUnknown  bool
	IsIgnored  bool
}

// Entity is a file, its element and the module it belongs to. A dependency's
// target also carries the module source and the specifier that imports it.
type Entity struct {
	Element ElementDesc
	File    FileDesc
	Origin  string
	// Source is the package name of an external or core module, "" for a local one.
	Source string
	// Specifier is the import specifier of a dependency target, as written.
	Specifier string
}

// UnknownTarget is a dependency target that names no file of the project: an
// unknown local file, or a module that is not local.
func UnknownTarget(origin string, specifier string) Entity {
	return Entity{
		Origin:    origin,
		Specifier: specifier,
		Element:   ElementDesc{IsUnknown: true},
		File:      FileDesc{IsUnknown: true},
	}
}

// Verdict is the outcome of one dependency.
type Verdict struct {
	// Checked is false when the dependency is skipped before the policies run.
	Checked bool
	Allowed bool
	Message string
}

type compiledElement struct {
	element Element
	// folder matches the element's files: pattern + "/**/*".
	folder *glob
	// base matches the element's folder path itself.
	base *glob
}

type compiledFile struct {
	file File
	res  []*glob
}

// Matcher holds the compiled options and checks dependencies against them.
type Matcher struct {
	options  Options
	root     string
	elements []compiledElement
	files    []compiledFile
	ignore   []*glob
	include  []*glob
}

// Compile validates the options and compiles their patterns. The root option is
// required: the patterns are relative to it.
func Compile(options Options) (*Matcher, error) {
	if options.Root == "" {
		return nil, fmt.Errorf("the root option is required: set it to the absolute path of the project root the patterns are relative to")
	}
	if !path.IsAbs(options.Root) {
		return nil, fmt.Errorf("the root option must be an absolute path, got %q", options.Root)
	}
	matcher := &Matcher{options: options, root: path.Clean(options.Root)}
	for _, element := range options.Elements {
		if len(element.Pattern) == 0 {
			return nil, fmt.Errorf("element %q has no pattern", element.Type)
		}
		if len(element.Pattern) > 1 {
			return nil, fmt.Errorf("element %q: only one pattern is supported", element.Type)
		}
		pattern := element.Pattern[0]
		folder, err := compileGlob(pattern + "/**/*")
		if err != nil {
			return nil, err
		}
		base, err := compileGlob(pattern)
		if err != nil {
			return nil, err
		}
		matcher.elements = append(matcher.elements, compiledElement{element: element, folder: folder, base: base})
	}
	for _, file := range options.Files {
		compiled := compiledFile{file: file}
		for _, pattern := range file.Pattern {
			re, err := compileGlob(pattern)
			if err != nil {
				return nil, err
			}
			compiled.res = append(compiled.res, re)
		}
		matcher.files = append(matcher.files, compiled)
	}
	for _, pattern := range options.Ignore {
		re, err := compileGlob(pattern)
		if err != nil {
			return nil, err
		}
		matcher.ignore = append(matcher.ignore, re)
	}
	for _, pattern := range options.Include {
		re, err := compileGlob(pattern)
		if err != nil {
			return nil, err
		}
		matcher.include = append(matcher.include, re)
	}
	switch options.Default {
	case "", "disallow", "allow":
	default:
		return nil, fmt.Errorf("default must be \"allow\" or \"disallow\", got %q", options.Default)
	}
	return matcher, nil
}

// RelPath is the path of an absolute file name relative to the project root, with
// forward slashes. A file outside the root starts with "../".
func (m *Matcher) RelPath(fileName string) string {
	rel, err := filepath.Rel(m.root, filepath.Clean(fileName))
	if err != nil {
		return fileName
	}
	return rel
}

func anyMatch(res []*glob, value string) bool {
	for _, re := range res {
		if re.matches(value) {
			return true
		}
	}
	return false
}

// IsIgnored reports whether a project-relative path is outside Include or inside Ignore.
func (m *Matcher) IsIgnored(relPath string) bool {
	if len(m.include) > 0 && !anyMatch(m.include, relPath) {
		return true
	}
	return anyMatch(m.ignore, relPath)
}

// DescribeFile describes a project-relative file path.
func (m *Matcher) DescribeFile(relPath string) Entity {
	entity := Entity{Origin: OriginLocal}
	if m.IsIgnored(relPath) {
		entity.File = FileDesc{IsUnknown: true, IsIgnored: true}
		entity.Element = ElementDesc{IsUnknown: true}
		return entity
	}
	entity.Element = m.describeElement(relPath)
	entity.File = m.describeFile(relPath)
	return entity
}

// describeElement tries each suffix of the path, shortest first, the way the
// plugin walks the path up from the file name. The first element whose folder
// pattern matches the suffix wins, and its captures are the ones it reports.
func (m *Matcher) describeElement(relPath string) ElementDesc {
	segments := strings.Split(relPath, "/")
	for start := len(segments) - 1; start >= 0; start-- {
		suffix := strings.Join(segments[start:], "/")
		for _, compiled := range m.elements {
			values, ok := compiled.folder.match(suffix)
			if !ok {
				continue
			}
			return ElementDesc{
				Type:         compiled.element.Type,
				Captured:     capturedValues(compiled.element.Capture, values),
				CaptureNames: compiled.element.Capture,
				Path:         elementPath(compiled, segments, start),
			}
		}
	}
	return ElementDesc{IsUnknown: true}
}

// elementPath is the shortest prefix of the suffix that the element's base
// pattern matches. Falls back to the whole suffix.
func elementPath(compiled compiledElement, segments []string, start int) string {
	for end := start + 1; end <= len(segments); end++ {
		candidate := strings.Join(segments[start:end], "/")
		if compiled.base.matches(candidate) {
			return strings.Join(segments[:end], "/")
		}
	}
	return strings.Join(segments[start:], "/")
}

func capturedValues(names []string, values []string) map[string]string {
	captured := map[string]string{}
	for index, name := range names {
		if index < len(values) {
			captured[name] = values[index]
		}
	}
	return captured
}

func (m *Matcher) describeFile(relPath string) FileDesc {
	var desc FileDesc
	for _, compiled := range m.files {
		if anyMatch(compiled.res, relPath) {
			desc.Categories = append(desc.Categories, compiled.file.Category)
		}
	}
	desc.IsUnknown = len(desc.Categories) == 0
	return desc
}

// OriginFor returns the origin of a target that the program resolved to a file.
// Paths under node_modules are external.
func OriginFor(specifier string, resolvedInNodeModules bool) string {
	if IsBuiltin(specifier) {
		return OriginCore
	}
	if resolvedInNodeModules {
		return OriginExternal
	}
	return OriginLocal
}

var (
	externalSpecifier = regexp.MustCompile(`^\w`)
	scopedPackage     = regexp.MustCompile(`^@[^/]*/?[^/]+`)
)

// OriginUnresolved returns the origin of a target that did not resolve to a file.
// It follows the plugin: a builtin is core, a bare or scoped package name is
// external, and any other specifier (such as "./missing" or "/abs") is a local file.
func OriginUnresolved(specifier string) string {
	if IsBuiltin(specifier) {
		return OriginCore
	}
	if externalSpecifier.MatchString(specifier) || scopedPackage.MatchString(specifier) {
		return OriginExternal
	}
	return OriginLocal
}

// ModuleSource is the package a module specifier names: the scope and name of a
// scoped package, the first segment of any other. A "node:" prefix is kept.
func ModuleSource(specifier string) string {
	if scopedPackage.MatchString(specifier) {
		parts := strings.SplitN(specifier, "/", 3)
		return parts[0] + "/" + parts[1]
	}
	first, _, _ := strings.Cut(specifier, "/")
	return first
}

// nodeBuiltins is the builtin module list of Node (module.builtinModules). Node
// lists "test" only with the "node:" prefix, so it is not here.
var nodeBuiltins = map[string]bool{
	"_http_agent": true, "_http_client": true, "_http_common": true, "_http_incoming": true,
	"_http_outgoing": true, "_http_server": true, "_tls_common": true, "_tls_wrap": true,
	"assert": true, "assert/strict": true, "async_hooks": true, "buffer": true,
	"child_process": true, "cluster": true, "console": true, "constants": true,
	"crypto": true, "dgram": true, "diagnostics_channel": true, "dns": true,
	"dns/promises": true, "domain": true, "events": true, "fs": true,
	"fs/promises": true, "http": true, "http2": true, "https": true,
	"inspector": true, "inspector/promises": true, "module": true, "net": true,
	"os": true, "path": true, "path/posix": true, "path/win32": true,
	"perf_hooks": true, "process": true, "punycode": true, "querystring": true,
	"readline": true, "readline/promises": true, "repl": true, "stream": true,
	"stream/consumers": true, "stream/promises": true, "stream/web": true,
	"string_decoder": true, "sys": true, "timers": true, "timers/promises": true,
	"tls": true, "trace_events": true, "tty": true, "url": true, "util": true,
	"util/types": true, "v8": true, "vm": true, "wasi": true, "worker_threads": true,
	"zlib": true,
}

// nodeSchemeBuiltins are the builtins that Node takes only with the "node:" prefix.
var nodeSchemeBuiltins = map[string]bool{
	"ffi": true, "sea": true, "sqlite": true, "test": true, "test/reporters": true,
}

// IsBuiltin reports whether a module specifier names a Node built-in module, as
// Node's module.isBuiltin does. A bare name or subpath is builtin when Node lists
// it ("fs/promises" is, "events/x" is not). A "node:" name is builtin when Node
// lists it with or without the prefix.
func IsBuiltin(specifier string) bool {
	if name, ok := strings.CutPrefix(specifier, "node:"); ok {
		return nodeBuiltins[name] || nodeSchemeBuiltins[name]
	}
	return nodeBuiltins[specifier]
}
