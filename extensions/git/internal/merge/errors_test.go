package merge_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type classifyCase struct {
	name    string
	result  cli.Result
	wantErr error
}

func (tc classifyCase) run(t *testing.T) {
	git := newScriptedGit(script{})
	scripted := &replyGit{scriptedGit: git, reply: tc.result}
	service := merge.New(scripted, git, &recordingLogger{})
	err := service.Commit(merge.CommitRequest{Dir: scriptDir, Subject: "s"})
	if !sameError(err, tc.wantErr) {
		t.Fatalf("err = %v, want %v", err, tc.wantErr)
	}
}

type replyGit struct {
	*scriptedGit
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
		{name: "success", result: cli.Result{}},
		{name: "nothing to commit", result: cli.Result{ExitCode: 1, Stdout: "nothing to commit, working tree clean"}, wantErr: merge.ErrNothingToCommit},
		{name: "conflict", result: cli.Result{ExitCode: 1, Stdout: "CONFLICT (content)"}, wantErr: merge.ErrConflict},
		{name: "not fast-forward", result: cli.Result{ExitCode: 1, Stderr: "fatal: Not possible to fast-forward, aborting."}, wantErr: merge.ErrNonFastForward},
		{name: "unrelated histories", result: cli.Result{ExitCode: 128, Stderr: "fatal: refusing to merge unrelated histories"}, wantErr: merge.ErrNonFastForward},
		{name: "local changes", result: cli.Result{ExitCode: 1, Stderr: "Your local changes would be overwritten"}, wantErr: merge.ErrDirtyTree},
		{name: "fatal local changes", result: cli.Result{ExitCode: 128, Stderr: "Please commit or stash them"}, wantErr: merge.ErrDirtyTree},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
