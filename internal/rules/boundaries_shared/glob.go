package boundaries_shared

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
)

// globCache holds the compiled patterns. The rules match the same few patterns
// for every file, so each pattern is compiled once.
var globCache sync.Map // map[string]*glob

// glob is a compiled micromatch-style pattern. Wildcards keep their pattern
// order, so the captured values come out in the order the plugin reports them.
type glob struct {
	re        *regexp.Regexp
	wildcards []wildcard
}

// wildcard is one "*", "**" or "?" of a glob, and the regexp group that matches it.
type wildcard struct {
	group int
	// capture is true for "*" and "**", whose values are captured. "?" is not.
	capture bool
	// segment is true when the wildcard starts a path segment in the pattern. The
	// dot rule applies there: such a wildcard does not match a name starting with ".".
	segment bool
	// globstar is true for "**". It may cross folders, but not into a dot folder.
	globstar bool
}

// compileGlob turns a micromatch-style glob into a glob. "*" and "**" are capture
// groups, as micromatch's capture mode makes them. "**/" matches zero or more
// folders. "?" matches one character. "{a,b}" matches either alternative (no
// nesting). Other characters match themselves. Like micromatch with dot:false,
// a wildcard at the start of a segment does not match a name starting with ".",
// unless the pattern names the dot itself.
func compileGlob(pattern string) (*glob, error) {
	if cached, ok := globCache.Load(pattern); ok {
		compiled, _ := cached.(*glob)
		return compiled, nil
	}
	builder := &globBuilder{}
	if err := builder.translate(pattern, true); err != nil {
		return nil, err
	}
	re, err := regexp.Compile("^" + builder.out.String() + "$")
	if err != nil {
		return nil, fmt.Errorf("glob %q: %w", pattern, err)
	}
	compiled := &glob{re: re, wildcards: builder.wildcards}
	globCache.Store(pattern, compiled)
	return compiled, nil
}

type globBuilder struct {
	out       strings.Builder
	wildcards []wildcard
}

// group writes a capture group for a wildcard and records it.
func (b *globBuilder) group(expression string, capture bool, segment bool, globstar bool) {
	b.wildcards = append(b.wildcards, wildcard{
		group:    len(b.wildcards) + 1,
		capture:  capture,
		segment:  segment,
		globstar: globstar,
	})
	b.out.WriteString("(" + expression + ")")
}

// translate writes the regexp of a pattern. segment tells whether the pattern
// starts at the start of a path segment, which is the case for a brace
// alternative that opens one.
func (b *globBuilder) translate(pattern string, segment bool) error {
	runes := []rune(pattern)
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '*':
			if i+1 < len(runes) && runes[i+1] == '*' {
				i++
				if i+1 < len(runes) && runes[i+1] == '/' {
					i++
					b.group("(?:[^/]*/)*", true, segment, true)
					segment = true
					continue
				}
				b.group(".*", true, segment, true)
			} else {
				b.group("[^/]*", true, segment, false)
			}
			segment = false
		case '?':
			b.group("[^/]", false, segment, false)
			segment = false
		case '/':
			b.out.WriteString("/")
			segment = true
		case '{':
			end := -1
			for j := i + 1; j < len(runes); j++ {
				if runes[j] == '}' {
					end = j
					break
				}
				if runes[j] == '{' {
					return fmt.Errorf("glob %q: nested braces are not supported", pattern)
				}
			}
			if end < 0 {
				return fmt.Errorf("glob %q: unclosed brace", pattern)
			}
			alternatives := strings.Split(string(runes[i+1:end]), ",")
			b.out.WriteString("(?:")
			for index, alternative := range alternatives {
				if index > 0 {
					b.out.WriteString("|")
				}
				if err := b.translate(alternative, segment); err != nil {
					return err
				}
			}
			b.out.WriteString(")")
			i = end
			segment = false
		default:
			b.out.WriteString(regexp.QuoteMeta(string(runes[i])))
			segment = false
		}
	}
	return nil
}

// match reports whether the value matches the glob, and returns the values of
// its captures in order.
func (g *glob) match(value string) ([]string, bool) {
	indexes := g.re.FindStringSubmatchIndex(value)
	if indexes == nil {
		return nil, false
	}
	var captures []string
	for _, w := range g.wildcards {
		start, end := indexes[2*w.group], indexes[2*w.group+1]
		if start < 0 {
			// A wildcard in a brace alternative that did not take part in the match.
			if w.capture {
				captures = append(captures, "")
			}
			continue
		}
		if w.segment && start < len(value) && value[start] == '.' {
			return nil, false
		}
		if w.globstar && strings.Contains(value[start:end], "/.") {
			return nil, false
		}
		if w.capture {
			captures = append(captures, value[start:end])
		}
	}
	return captures, true
}

// matches reports whether the value matches the glob.
func (g *glob) matches(value string) bool {
	_, ok := g.match(value)
	return ok
}

// matchValue is the captured-value test: the value matches the glob, and a
// leading "!" negates the glob. An empty value never matches, as the plugin
// treats a missing capture as no match.
func matchValue(pattern string, value string) bool {
	if value == "" || pattern == "" {
		return false
	}
	negated := strings.HasPrefix(pattern, "!")
	if negated {
		pattern = pattern[1:]
	}
	compiled, err := compileGlob(pattern)
	if err != nil {
		return false
	}
	return compiled.matches(value) != negated
}
