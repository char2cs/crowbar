package branchout_test

import (
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestBecomingNoticeCarriesTheBranchAndTurn(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	notice := r.notice()
	requireEqual(t, notice.Text, "Becoming a branch after this turn")
	requireEqual(t, *notice.TurnID, turnID)
	requireEqual(t, notice.Action == nil, true)
	requireEqual(t, notice.Params[0].Key, "branch")
	requireEqual(t, notice.Params[0].Value, cutBranch)
}

func TestArrivedNoticeNamesTheBranchAndPath(t *testing.T) {
	r := newRig(t)
	_, path := r.queue()
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	notice := r.notice()
	requireEqual(t, notice.Text, "Now on branch feat — working in "+path)
	requireEqual(t, *notice.TurnID, turnID)
	requireEqual(t, notice.Action == nil, true)
}

func TestFailedNoticeOffersRetryWithTheBranch(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.repo.Git("branch", cutBranch)
	_, err := r.service.Cut(r.call(), cutValues)
	requireKind(t, err, problem.KindFailed)
	notice := r.notice()
	if !strings.HasPrefix(notice.Text, "Making a branch failed: ") {
		t.Fatalf("notice = %q", notice.Text)
	}
	requireEqual(t, *notice.Action, retryAction)
	requireEqual(t, notice.Params[0].Value, cutBranch)
	requireEqual(t, *notice.TurnID, turnID)
}

func TestCancelledNoticeHasNoRetry(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	delete(r.threads.pending, threadID)
	if err := r.service.Changed(r.call(), invocation.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	notice := r.notice()
	requireEqual(t, notice.Text, "Branch cancelled")
	requireEqual(t, notice.Action == nil, true)
	requireEqual(t, *notice.TurnID, turnID)
}
