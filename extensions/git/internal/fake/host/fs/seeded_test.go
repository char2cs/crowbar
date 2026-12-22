package fsfake_test

import (
	"testing"

	fsfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/fs"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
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
