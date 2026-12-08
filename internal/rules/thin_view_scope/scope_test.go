package thin_view_scope

import "testing"

// The globs match the file's path relative to the root, with minimatch's
// dot:true: a wildcard also matches a name that starts with a dot.
func TestMatchesAnyGlobs(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		file  string
		globs []string
		want  bool
	}{
		{"double star matches nested files", "/pkg/src/a/b/c.tsx", []string{"src/**/*.{ts,tsx}"}, true},
		{"double star matches zero folders", "/pkg/src/c.ts", []string{"src/**/*.{ts,tsx}"}, true},
		{"brace alternative rejects other extensions", "/pkg/src/c.js", []string{"src/**/*.{ts,tsx}"}, false},
		{"folder glob matches everything under it", "/pkg/convex/x/y.ts", []string{"convex/**"}, true},
		{"single star stays in one folder", "/pkg/convex/x/y.ts", []string{"convex/*.ts"}, false},
		{"question mark matches one character", "/pkg/convex/a.ts", []string{"convex/?.ts"}, true},
		{"dot names are matched", "/pkg/convex/.hidden/a.ts", []string{"convex/**/*.ts"}, true},
		{"a file outside the root never matches", "/other/src/a.ts", []string{"src/**"}, false},
		{"any glob in the list may match", "/pkg/view/a.tsx", []string{"domain/**", "view/**"}, true},
		{"an empty list matches nothing", "/pkg/view/a.tsx", nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			scope := MustScope("/pkg")
			if got := scope.Matches(tc.file, tc.globs); got != tc.want {
				t.Errorf("Matches(%q, %v) = %v, want %v", tc.file, tc.globs, got, tc.want)
			}
		})
	}
}

func TestScopeRequiresAbsoluteRoot(t *testing.T) {
	t.Parallel()
	for _, root := range []string{"", "pkg"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("root %q must be rejected", root)
				}
			}()
			MustScope(root)
		}()
	}
}
