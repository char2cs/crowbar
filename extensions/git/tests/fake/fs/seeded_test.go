package fs_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	fsfake "github.com/char2cs/crowbar/extensions/git/tests/fake/fs"
)

func TestSeededWritesTheRepoFiles(t *testing.T) {
	files, err := fsfake.Seeded()
	expect.NoError(t, err)
	cases := []struct {
		path string
		want string
	}{
		{path: "/repo/b.txt", want: "data"},
		{path: "/repo/sub/c.txt", want: "data"},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			got, err := files.Read(tc.path, 0, 16)
			expect.NoError(t, err)
			expect.Equal(t, string(got), tc.want)
		})
	}
}

func TestNewFilesStatsWhatTheSourceHolds(t *testing.T) {
	files, source, _ := fsfake.NewFiles()
	expect.NoError(t, source.Write("/r/x.txt", []byte("abc")))
	cases := []struct {
		name    string
		path    string
		wantMs  uint64
		wantErr bool
	}{
		{name: "written file", path: "/r/x.txt", wantMs: fsfake.ModifiedMs},
		{name: "missing file", path: "/r/none", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry, err := files.Stat(tc.path)
			expect.Equal(t, err != nil, tc.wantErr)
			expect.Equal(t, entry.ModifiedMs, tc.wantMs)
		})
	}
}
