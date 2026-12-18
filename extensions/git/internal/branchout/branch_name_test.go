package branchout_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const exhaustedNames = 20

func TestGeneratedNamesSkipTakenBranches(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "chat-aaaa1111")
	r.repo.Git("branch", "team/chat-bbbb2222")
	r.names.queue = []string{"aaaa1111", "bbbb2222", "cccc3333"}
	if _, err := r.service.BranchOut(r.call(), `{}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("chat-cccc3333")
}

func TestGeneratedNamesGiveUpWhenEveryCandidateIsTaken(t *testing.T) {
	r := newRig(t)
	r.repo.Git("branch", "chat-same")
	r.names.queue = slices.Repeat([]string{"same"}, exhaustedNames)
	_, err := r.service.BranchOut(r.call(), `{}`)
	requireKind(t, err, problem.KindFailed)
	r.requireNothingQueued()
}

func TestGeneratedNamesReportBranchListFailures(t *testing.T) {
	r := newRig(t)
	r.git.failure = errors.New("no process")
	if _, err := r.service.BranchOut(r.call(), `{}`); err == nil {
		t.Fatal("BranchOut should report the failure")
	}
}

func TestSlashesInBranchNamesBecomeDashesInPathHints(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat/login"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.requireQueued("feat/login")
}
