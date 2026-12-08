// Package thin_view_scope is what the thin-view rules share: the `root` option
// and the globs that pick the files a rule applies to. Port of
// packages/eslint-plugin-thin-view/rules/scope.js. Globs match the file's path
// relative to `root`, with forward slashes, and follow minimatch with dot:true.
package thin_view_scope

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Scope matches file names against globs relative to one root folder.
type Scope struct {
	root string
}

// MustScope returns the scope for an absolute root folder. It panics on an
// empty or relative root, as a rule option error does in the other rules.
func MustScope(root string) Scope {
	if root == "" || !filepath.IsAbs(root) {
		panic(fmt.Sprintf("the root option must be an absolute path, got %q", root))
	}
	return Scope{root: filepath.Clean(root)}
}

// Relative is the file's path relative to the root, with forward slashes.
func (s Scope) Relative(fileName string) string {
	rel, err := filepath.Rel(s.root, filepath.Clean(fileName))
	if err != nil {
		return fileName
	}
	return filepath.ToSlash(rel)
}

// Matches reports whether the file matches one of the globs.
func (s Scope) Matches(fileName string, globs []string) bool {
	relative := s.Relative(fileName)
	for _, glob := range globs {
		if globRegexp(glob).MatchString(relative) {
			return true
		}
	}
	return false
}

// globRegexp compiles a glob: `**` crosses folders (`**/` matches zero or
// more), `*` stays in one folder, `?` is one character, `{a,b}` is either
// alternative. Other characters match themselves. Names starting with a dot
// match wildcards, as dot:true makes them.
func globRegexp(glob string) *regexp.Regexp {
	return regexp.MustCompile("^" + globBody(glob) + "$")
}

func globBody(glob string) string {
	var out strings.Builder
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; c {
		case '*':
			if i+1 < len(glob) && glob[i+1] == '*' {
				if i+2 < len(glob) && glob[i+2] == '/' {
					out.WriteString("(?:.*/)?")
					i += 2
				} else {
					out.WriteString(".*")
					i++
				}
			} else {
				out.WriteString("[^/]*")
			}
		case '?':
			out.WriteString("[^/]")
		case '{':
			end := strings.IndexByte(glob[i:], '}')
			if end < 0 {
				out.WriteString(regexp.QuoteMeta(glob[i:]))
				return out.String()
			}
			alternatives := strings.Split(glob[i+1:i+end], ",")
			parts := make([]string, len(alternatives))
			for j, alternative := range alternatives {
				parts[j] = globBody(alternative)
			}
			out.WriteString("(?:" + strings.Join(parts, "|") + ")")
			i += end
		default:
			out.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	return out.String()
}
