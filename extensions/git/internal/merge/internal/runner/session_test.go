package runner_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fake/fixture"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
)

func TestSessionGitDirResolvesPerCheckout(t *testing.T) {
	f := fixture.New(t, fake.NewRepo(t))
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
			got := runner.New(f.Git(), f.Files()).GitDir(tc.dir)
			if tc.want == "" {
				tc.want = filepath.Join(tc.dir, ".git")
			}
			if got != tc.want {
				t.Fatalf("GitDir = %q, want %q", got, tc.want)
			}
		})
	}
}
