package fs_test

import (
	"testing"

	fsfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/fs"
	hostfs "github.com/char2cs/crowbar/extensions/git/internal/host/fs"
)

type viewsReadThroughTheFilesCase struct {
	name string
	read func() ([]byte, error)
}

func TestViewsReadThroughTheFiles(t *testing.T) {
	files, err := fsfake.Seeded()
	if err != nil {
		t.Fatal(err)
	}
	cases := []viewsReadThroughTheFilesCase{
		{"folder", func() (
			[]byte,
			error,
		) {
			return hostfs.FolderView(files).ReadFile("/repo/b.txt")
		}},
		{"ignore", func() (
			[]byte,
			error,
		) {
			return hostfs.IgnoreView(files).ReadFile("/repo/b.txt")
		}},
		{"repo import", func() (
			[]byte,
			error,
		) {
			return hostfs.RepoImportView(files).Read("/repo/b.txt")
		}},
	}
	verify := func(
		t *testing.T,
		tc viewsReadThroughTheFilesCase,
	) {
		t.Helper()
		content, err := tc.read()
		if err != nil || string(content) != "data" {
			t.Fatalf("got %q, %v", content, err)
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}
