package repo_test

import (
	"errors"
	"reflect"
	"testing"

	checkout "github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	wire "github.com/char2cs/crowbar/extensions/git/internal/wire/repoimport"
)

var errBoom = errors.New("boom")

type runner struct {
	result cli.Result
	err    error
	calls  [][]string
}

func (r *runner) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	r.calls = append(r.calls, append([]string{dir}, args...))
	return r.result, r.err
}

type lister struct {
	entries []checkout.Entry
	err     error
}

func (l lister) List(repo string) (
	entries []checkout.Entry,
	err error,
) {
	return l.entries, l.err
}

func depsOf(
	git *runner,
	worktrees lister,
) wire.Ports {
	return wire.Ports{Git: git, Worktrees: worktrees}
}

type topLevelCase struct {
	name      string
	result    cli.Result
	err       error
	wantTop   string
	wantFound bool
	wantErr   error
}

func checkTopLevel(
	t *testing.T,
	tc topLevelCase,
) {
	t.Helper()
	git := &runner{result: tc.result, err: tc.err}
	deps := wire.NewDeps(depsOf(git, lister{}))
	top, found, err := deps.Repos.TopLevel("/work/app/sub")
	if top != tc.wantTop || found != tc.wantFound {
		t.Fatalf("got (%q, %v), want (%q, %v)", top, found, tc.wantTop, tc.wantFound)
	}
	if !errors.Is(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
	want := [][]string{{"/work/app/sub", "rev-parse", "--show-toplevel"}}
	if !reflect.DeepEqual(git.calls, want) {
		t.Fatalf("calls = %v, want %v", git.calls, want)
	}
}

func TestTopLevel(t *testing.T) {
	cases := []topLevelCase{
		{"repository", cli.Result{Stdout: "/work/app\n"}, nil, "/work/app", true, nil},
		{"not a repository", cli.Result{ExitCode: 128}, nil, "", false, nil},
		{"runner failure", cli.Result{}, errBoom, "", false, errBoom},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkTopLevel(t, tc) })
	}
}

type verifyCase struct {
	name   string
	result cli.Result
	err    error
	want   bool
}

func checkVerify(
	t *testing.T,
	tc verifyCase,
) {
	t.Helper()
	git := &runner{result: tc.result, err: tc.err}
	deps := wire.NewDeps(depsOf(git, lister{}))
	if got := deps.Repos.Verify("/work/app", "main"); got != tc.want {
		t.Fatalf("verify = %v, want %v", got, tc.want)
	}
	want := [][]string{{"/work/app", "rev-parse", "--verify", "--quiet", "main"}}
	if !reflect.DeepEqual(git.calls, want) {
		t.Fatalf("calls = %v, want %v", git.calls, want)
	}
}

func TestVerify(t *testing.T) {
	cases := []verifyCase{
		{"known", cli.Result{}, nil, true},
		{"unknown", cli.Result{ExitCode: 1}, nil, false},
		{"runner failure", cli.Result{}, errBoom, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkVerify(t, tc) })
	}
}

type headRefCase struct {
	name      string
	worktrees lister
	wantRef   string
	wantFound bool
}

func checkHeadRef(
	t *testing.T,
	tc headRefCase,
) {
	t.Helper()
	deps := wire.NewDeps(depsOf(&runner{}, tc.worktrees))
	ref, found := deps.Repos.HeadRef("/work/app")
	if ref != tc.wantRef || found != tc.wantFound {
		t.Fatalf("got (%q, %v), want (%q, %v)", ref, found, tc.wantRef, tc.wantFound)
	}
}

func TestHeadRef(t *testing.T) {
	cases := []headRefCase{
		{"main checkout branch", lister{entries: []checkout.Entry{{Path: "/work/app", Branch: "trunk"}}}, "trunk", true},
		{"detached main checkout", lister{entries: []checkout.Entry{{Path: "/work/app"}}}, "", false},
		{"no entries", lister{}, "", false},
		{"list failure", lister{err: errBoom}, "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { checkHeadRef(t, tc) })
	}
}

func TestBareIsWhatGitSaysItIs(t *testing.T) {
	for output, want := range map[string]bool{"true\n": true, "false\n": false, "": false} {
		deps := wire.NewDeps(depsOf(&runner{result: cli.Result{Stdout: output}}, lister{}))
		if got := deps.Repos.Bare("/work/app"); got != want {
			t.Fatalf("Bare with %q = %v, want %v", output, got, want)
		}
	}
}

func (l lister) Spelled(
	_ string,
	_ string,
	path string,
) (
	spelled string,
	err error,
) {
	return path, nil
}
