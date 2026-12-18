package rig

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func TestExecRunnerForwardsTheRequestToGit(t *testing.T) {
	repo := fake.NewRepo(t)
	result, err := execRunner{git: execGit{exec: repo.Process()}}.Run(cli.Request{Cwd: repo.Dir(), Args: []string{"branch", "--show-current"}})
	if err != nil || result.ExitCode != 0 {
		t.Fatalf("Run = %+v, %v", result, err)
	}
}
