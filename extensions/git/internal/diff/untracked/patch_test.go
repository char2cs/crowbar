package untracked_test

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/diff/untracked"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/gitport"
)

const (
	listOp    = "ls-files"
	contentOp = "--eol"
	linesOp   = "grep"
	newPath   = "new.txt"
	patchText = "diff --git a/new.txt b/new.txt\n"
)

type reply struct {
	result cli.Result
	err    error
}

type scriptedGit struct {
	list    reply
	content reply
	lines   reply
	diff    reply
}

func (g scriptedGit) Run(
	_ string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	if slices.Contains(args, contentOp) {
		return g.content.result, g.content.err
	}
	if args[0] == linesOp {
		return g.lines.result, g.lines.err
	}
	if args[0] == listOp {
		return g.list.result, g.list.err
	}
	return g.diff.result, g.diff.err
}

func (g scriptedGit) Stream(
	dir string,
	out io.Writer,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	result, err = g.Run(dir, args...)
	return gitport.Replay(out, result, err)
}

func out(text string) reply {
	return reply{result: cli.Result{Stdout: text}}
}

func exit(
	code int,
	text string,
	reason string,
) reply {
	return reply{result: cli.Result{ExitCode: code, Stdout: text, Stderr: reason}}
}

type target struct {
	strings.Builder
}

func (t *target) Started() bool {
	return t.Len() > 0
}

type patchCase struct {
	name string
	git  scriptedGit
	want string
	fail string
}

func (tc patchCase) run(t *testing.T) {
	patch := &target{}
	err := untracked.Patch(tc.git, patch, "/r", newPath)
	if patch.String() != tc.want {
		t.Fatalf("patch = %q, want %q", patch.String(), tc.want)
	}
	requireFailure(t, err, tc.fail)
}

func requireFailure(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		if err != nil {
			t.Fatalf("error = %v", err)
		}
		return
	}
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func TestPatch(t *testing.T) {
	cases := []patchCase{
		{name: "a new file differs from nothing", git: scriptedGit{list: out(newPath + "\x00"), diff: exit(1, patchText, "")}, want: patchText},
		{name: "a tracked file has none"},
		{name: "git does not start", git: scriptedGit{list: reply{err: errors.New("spawn")}}, fail: "spawn"},
		{name: "git cannot list", git: scriptedGit{list: exit(128, "", "fatal: list")}, fail: "fatal: list"},
		{name: "git does not start the diff", git: scriptedGit{list: out(newPath), diff: reply{err: errors.New("spawn")}}, fail: "spawn"},
		{name: "the file is unreadable", git: scriptedGit{list: out(newPath), diff: exit(128, "", "fatal: read")}, fail: "fatal: read"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
