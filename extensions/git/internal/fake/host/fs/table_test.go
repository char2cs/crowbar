package fsfake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"
	fsfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/fs"
)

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
