//go:build darwin && cgo

package fsevent

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/stream"
)

func TestOuterRoots(t *testing.T) {
	roots := []streamRoot{
		{spelled: "/a", real: "/a"},
		{spelled: "/a/b", real: "/a/b"},
		{spelled: "/c", real: "/c"},
		{spelled: "/c-link", real: "/c"},
	}

	assert.Equal(t, []string{"/a", "/c"}, outerRoots(roots))
}

func TestFseventsBackendSpelled(t *testing.T) {
	be := &backend{roots: []streamRoot{{spelled: "/link", real: "/real"}}}
	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "a path under a resolved root", path: "/real/x", want: "/link/x"},
		{name: "a trailing slash is dropped", path: "/real/x/", want: "/link/x"},
		{name: "a path outside every root", path: "/elsewhere/x", want: "/elsewhere/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, be.spelled(tt.path))
		})
	}
}

func TestFseventsBackendWanted(t *testing.T) {
	spec := stream.Spec{
		Tree:    "/t",
		Anchors: []string{"/anchor"},
		Skip:    func(dir string) bool { return dir == "/t/skipped" },
	}
	tests := []struct {
		name string
		path string
		want bool
	}{
		{name: "the tree root", path: "/t", want: true},
		{name: "a file in the tree", path: "/t/a", want: true},
		{name: "a file under a skipped directory", path: "/t/skipped/a", want: false},
		{name: "an anchor outside the tree", path: "/anchor", want: true},
		{name: "a path outside the tree", path: "/other/a", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			be := &backend{
				spec:    spec,
				skipped: make(map[string]bool),
			}
			assert.Equal(t, tt.want, be.wanted(tt.path))
		})
	}
}

func TestLinkDirs(t *testing.T) {
	dir := t.TempDir()
	link := filepath.Join(dir, "link")
	require.NoError(t, os.Symlink(dir, link))
	tests := []struct {
		name   string
		anchor string
		want   []string
	}{
		{name: "the folder that holds a link", anchor: link, want: []string{dir}},
		{name: "a folder needs no stream", anchor: dir},
		{name: "a missing entry needs none", anchor: filepath.Join(dir, "missing")},
		{name: "a link of the system root needs none", anchor: "/var"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, linkDirs([]string{tt.anchor}))
		})
	}
}

func TestFseventsBackendOpFor_ARootThatMovedIsARename(t *testing.T) {
	be := &backend{inodes: make(map[string]inode)}

	assert.Equal(t, stream.OpRename, be.opFor(t.TempDir(), flagRoot))
}

func TestGoneOp(t *testing.T) {
	tests := []struct {
		name  string
		flags uint32
		want  stream.Op
	}{
		{name: "renamed away", flags: flagRenamed, want: stream.OpRename},
		{name: "renamed and removed", flags: flagRenamed | flagRemoved, want: stream.OpRemove},
		{name: "removed", flags: flagRemoved, want: stream.OpRemove},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, goneOp(tt.flags))
		})
	}
}

func TestNew_AFreshFolderReportsNothingBeforeItsFirstChange(t *testing.T) {
	root := t.TempDir()
	be, err := New(t.Context(), stream.Spec{Tree: root, Skip: func(string) bool { return false }})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, be.Close()) })
	written := filepath.Join(root, "a.txt")

	require.NoError(t, os.WriteFile(written, []byte("x"), 0o600))

	select {
	case evt := <-be.Events():
		assert.Equal(t, written, evt.Name)
	case <-time.After(10 * time.Second):
		t.Fatal("no change reported")
	}
}
