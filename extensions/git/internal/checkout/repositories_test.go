package checkout_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/tests/fake/expect"
	"github.com/char2cs/crowbar/extensions/guest/problem"
)

func TestRepositoriesAreListedWithTheirMainBranch(t *testing.T) {
	r := newRig(t)
	result, err := r.serve("list-repositories", "{}")
	expect.Equal(t, err, nil)
	expect.Equal(t, result, `[{"repository":"acme/api","path":"`+r.repo.Dir()+`","branch":"main"}]`)
}

func TestWhichRepositoryKnowsItsWorktreesToo(t *testing.T) {
	r := newRig(t)
	made := r.checkOut(checkOutSeven)
	nested := filepath.Join(made.Path, "deep")
	expect.Equal(t, os.Mkdir(nested, 0o750), nil)
	want := `{"repository":"acme/api","path":"` + r.repo.Dir() + `","branch":"main"}`
	for _, path := range []string{r.repo.Dir(), made.Path, nested} {
		result, err := r.serve("which-repository", `{"path":"`+path+`"}`)
		expect.Equal(t, err, nil)
		expect.Equal(t, result, want)
	}
}

type unknownPath struct {
	name string
	path string
	kind problem.ErrorKind
}

func (tc unknownPath) run(t *testing.T) {
	_, err := newRig(t).serve("which-repository", `{"path":"`+tc.path+`"}`)
	requireKind(t, err, tc.kind)
}

func TestAPathOutsideEveryRepositoryIsNotFound(t *testing.T) {
	cases := []unknownPath{
		{"no repository there", t.TempDir(), problem.KindNotFound},
		{"relative", "here", problem.KindInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (r *rig) mainIs(branch string) {
	r.t.Helper()
	r.repo.Git("push", "--quiet", "origin", "main:"+branch)
	r.repo.Git("remote", "set-head", "origin", branch)
}

func TestAMainBranchKeepsItsWholeName(t *testing.T) {
	r := newRig(t)
	r.mainIs("release/2.0")
	result, err := r.serve("list-repositories", "{}")
	expect.Equal(t, err, nil)
	expect.Equal(t, result, `[{"repository":"acme/api","path":"`+r.repo.Dir()+`","branch":"release/2.0"}]`)
}
