package runner_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/testutil"
)

func TestSessionGitDirResolvesPerCheckout(t *testing.T) {
	f := testutil.NewFixture(t)
	cases := []struct {
		name string
		dir  string
		want string
	}{
		{name: "main checkout", dir: f.Parent(), want: filepath.Join(f.Parent(), ".git")},
		{name: "plain directory", dir: t.TempDir(), want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := f.Service.Leaver.GitDir(tc.dir)
			if tc.want == "" {
				tc.want = filepath.Join(tc.dir, ".git")
			}
			if got != tc.want {
				t.Fatalf("GitDir = %q, want %q", got, tc.want)
			}
		})
	}
}
