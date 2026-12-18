package fault_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/internal/fixture/rootfix"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

type classifyCase struct {
	Name    string
	result  cli.Result
	WantErr error
}

func (tc classifyCase) Run(t *testing.T) {
	git := rootfix.NewScriptedGit(rootfix.Script{})
	scripted := &replyGit{ScriptedGit: git, reply: tc.result}
	service := merge.New(scripted, git, &rootfix.RecordingLogger{})
	err := service.Commit(save.CommitRequest{Dir: rootfix.ScriptDir, Subject: "s"})
	if !rootfix.SameError(err, tc.WantErr) {
		t.Fatalf("err = %v, want %v", err, tc.WantErr)
	}
}

type replyGit struct {
	*rootfix.ScriptedGit
	reply cli.Result
}

func (g *replyGit) Run(
	dir string,
	args ...string,
) (
	result cli.Result,
	err error,
) {
	return g.reply, nil
}

func TestCommitClassifiesFailures(t *testing.T) {
	cases := []classifyCase{
		{Name: "success", result: cli.Result{}},
		{Name: "nothing to commit", result: cli.Result{ExitCode: 1, Stdout: "nothing to commit, working tree clean"}, WantErr: fault.ErrNothingToCommit},
		{Name: "conflict", result: cli.Result{ExitCode: 1, Stdout: "CONFLICT (content)"}, WantErr: fault.ErrConflict},
		{Name: "not fast-forward", result: cli.Result{ExitCode: 1, Stderr: "fatal: Not possible to fast-forward, aborting."}, WantErr: fault.ErrNonFastForward},
		{Name: "unrelated histories", result: cli.Result{ExitCode: 128, Stderr: "fatal: refusing to merge unrelated histories"}, WantErr: fault.ErrNonFastForward},
		{Name: "local changes", result: cli.Result{ExitCode: 1, Stderr: "Your local changes would be overwritten"}, WantErr: fault.ErrDirtyTree},
		{Name: "fatal local changes", result: cli.Result{ExitCode: 128, Stderr: "Please commit or stash them"}, WantErr: fault.ErrDirtyTree},
	}
	for _, tc := range cases {
		t.Run(tc.Name, tc.Run)
	}
}
