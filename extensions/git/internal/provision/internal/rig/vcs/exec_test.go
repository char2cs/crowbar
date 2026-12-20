package vcs_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"
)

type execCase struct {
	name        string
	failure     error
	wantErr     bool
	wantVersion bool
}

func (tc execCase) run(t *testing.T) {
	repo := fake.NewRepo(t)
	git := &vcs.Exec{Exec: repo.Process(), Failure: tc.failure}
	result, err := git.Run(repo.Dir(), "--version")
	if (err != nil) != tc.wantErr {
		t.Fatalf("err = %v", err)
	}
	if (result.ExitCode == 0 && result.Stdout != "") != tc.wantVersion {
		t.Fatalf("result = %+v", result)
	}
}

func TestExecRunsGitUnlessAFailureIsScripted(t *testing.T) {
	cases := []execCase{
		{name: "runs", wantVersion: true},
		{name: "scripted failure", failure: errors.New("boom"), wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
