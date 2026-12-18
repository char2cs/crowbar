package rig

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestExecGitRunsGitInTheDirectory(t *testing.T) {
	repo := fake.NewRepo(t)
	result, err := execGit{exec: repo.Process()}.Run(repo.Dir(), "rev-parse", "--show-toplevel")
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("Run = %+v, %v", result, err)
	}
	failed, err := execGit{exec: repo.Process()}.Run(repo.Dir(), "no-such-subcommand")
	if err != nil || failed.ExitCode == 0 {
		t.Fatalf("Run of a bad subcommand = %+v, %v, want a non-zero exit", failed, err)
	}
}
