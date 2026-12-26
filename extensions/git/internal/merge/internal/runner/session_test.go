package runner_test

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/runner"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/mergedisk"
)

type sessionGitDirResolvesPerCheckoutCase struct {
	name string
	dir  string
	want string
}

func TestSessionGitDirResolvesPerCheckout(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	cases := []sessionGitDirResolvesPerCheckoutCase{
		{name: "main checkout", dir: f.Parent(), want: filepath.Join(f.Parent(), ".git")},
		{name: "plain directory", dir: t.TempDir(), want: ""},
	}
	verify := func(
		t *testing.T,
		tc sessionGitDirResolvesPerCheckoutCase,
	) {
		t.Helper()
		got := runner.New(f.Git(), f.Files()).GitDir(tc.dir)
		if tc.want == "" {
			tc.want = filepath.Join(tc.dir, ".git")
		}
		if got != tc.want {
			t.Fatalf("GitDir = %q, want %q", got, tc.want)
		}
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

func TestSessionTextReturnsTheFileContent(t *testing.T) {
	f := mergedisk.NewFixture(t, fake.NewRepo(t))
	session := runner.New(f.Git(), f.Files())
	content, err := session.Text(filepath.Join(f.Child(), ".git"))
	if err != nil || !strings.HasPrefix(content, "gitdir: ") {
		t.Fatalf("content = %q, err = %v", content, err)
	}
	if _, err = session.Text(filepath.Join(f.Child(), "never-made")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("err = %v, want %v", err, fs.ErrNotExist)
	}
}
