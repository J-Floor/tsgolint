package utils

import (
	"testing"

<<<<<<< HEAD
	"github.com/microsoft/typescript-go/shim/vfs"
=======
	"github.com/microsoft/TypeScript/tsc/shim/tspath"
	"github.com/microsoft/TypeScript/tsc/shim/vfs"
>>>>>>> v7.1.2000
	"gotest.tools/v3/assert"
)

type sharedEntriesFS struct {
	vfs.FS
	entries vfs.Entries
}

<<<<<<< HEAD
func (fs sharedEntriesFS) GetAccessibleEntries(string) vfs.Entries {
=======
func (fs sharedEntriesFS) GetAccessibleEntries(tspath.RootedDirectoryPath) vfs.Entries {
>>>>>>> v7.1.2000
	return fs.entries
}

func TestOverlayVFSGetAccessibleEntriesKeepsOverlaysIsolated(t *testing.T) {
	base := sharedEntriesFS{entries: vfs.Entries{
		Files:       []string{"base.ts", ""}[:1],
		Directories: []string{"base-dir", ""}[:1],
	}}
	first := NewOverlayVFS(base, map[string]string{
		"/root/first.ts":         "",
		"/root/first-dir/mod.ts": "",
	})
	second := NewOverlayVFS(base, map[string]string{
		"/root/second.ts":         "",
		"/root/second-dir/mod.ts": "",
	})

	firstEntries := first.GetAccessibleEntries("/root")
	secondEntries := second.GetAccessibleEntries("/root")
	assert.DeepEqual(t, firstEntries, vfs.Entries{
		Files:       []string{"base.ts", "first.ts"},
		Directories: []string{"base-dir", "first-dir"},
	})
	assert.DeepEqual(t, secondEntries, vfs.Entries{
		Files:       []string{"base.ts", "second.ts"},
		Directories: []string{"base-dir", "second-dir"},
	})
}
