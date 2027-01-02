package branchout_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
)

type settling struct {
	name    string
	pending string
	failed  string
	want    string
}

func TestChangedSettlesAnUnansweredNotice(t *testing.T) {
	tests := []settling{
		{name: "the move was withdrawn", want: "Branch cancelled"},
		{name: "the engine ended the move failed", failed: "lease lapsed", want: "Making a branch failed: lease lapsed"},
		{name: "the move is still waiting", pending: "key", want: "Becoming a branch after this turn"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireSettled(t, tt)
		})
	}
}

func requireSettled(
	t *testing.T,
	tt settling,
) {
	t.Helper()
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.threads.pending[threadID] = tt.pending
	r.threads.failed[threadID] = tt.failed
	if err := r.service.Changed(r.call(), invocation.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	requireEqual(t, r.notice().Text, tt.want)
}

func TestChangedOffersRetryWhenTheEngineEndedTheMove(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	delete(r.threads.pending, threadID)
	r.threads.failed[threadID] = "restart"
	if err := r.service.Changed(r.call(), invocation.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	notice := r.notice()
	requireEqual(t, *notice.Action, retryAction)
	requireEqual(t, notice.Params[0].Value, cutBranch)
}

func TestChangedLeavesAnAnsweredNoticeAlone(t *testing.T) {
	r := newRig(t)
	r.queue()
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	delete(r.threads.pending, threadID)
	before := r.notice().Text
	if err := r.service.Changed(r.call(), invocation.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	requireEqual(t, r.notice().Text, before)
}

func TestChangedIgnoresThreadsWithoutNotices(t *testing.T) {
	tests := []func(r *rig) invocation.Call{(*rig).call, withoutThread}
	for _, call := range tests {
		r := newRig(t)
		if err := r.service.Changed(call(r), invocation.Event{}); err != nil {
			t.Fatalf("Changed: %v", err)
		}
		requireEqual(t, len(r.host.Decorations.Get(noticeTarget(threadID), noticeSurface)), 0)
	}
}

func withoutThread(r *rig) invocation.Call {
	call := r.call()
	call.ThreadID = ""
	return call
}

func TestChangedReportsUnreadableThreads(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.fail(fault.CallThreadsGet)
	if err := r.service.Changed(r.call(), invocation.Event{}); err == nil {
		t.Fatal("Changed should report the failure")
	}
}

func TestChangedReportsUnwritableNotices(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	delete(r.threads.pending, threadID)
	r.fail(fault.CallDecorationsSet)
	if err := r.service.Changed(r.call(), invocation.Event{}); err == nil {
		t.Fatal("Changed should report the failure")
	}
}

func TestActionsAndEventsAreRouted(t *testing.T) {
	r := newRig(t)
	actions := make([]string, 0, 5)
	for id := range r.service.Actions() {
		actions = append(actions, id)
	}
	slices.Sort(actions)
	if !slices.Equal(actions, []string{"git.branch-out-cut", "git.branch-out-retry", moveAction, checkAction, optionsAction}) {
		t.Fatalf("actions = %v", actions)
	}
	events := r.service.Events()
	requireEqual(t, len(events), 1)
	_, found := events["thread.changed"]
	requireEqual(t, found, true)
}

func TestRoutedRetryQueuesACut(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.Actions()["git.branch-out-retry"](r.call(), cutValues); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	requireEqual(t, len(r.host.Threads.Moves()), 1)
}

func TestRoutedThreadChangedSettlesTheNotice(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"feat"}`); err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	r.threads.pending[threadID] = ""
	if err := r.service.Events()["thread.changed"](r.call(), invocation.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	requireEqual(t, r.notice().Text, "Branch cancelled")
}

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
