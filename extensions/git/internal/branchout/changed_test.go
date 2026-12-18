package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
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
	r.fail(fake.CallThreadsGet)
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
	r.fail(fake.CallDecorationsSet)
	if err := r.service.Changed(r.call(), invocation.Event{}); err == nil {
		t.Fatal("Changed should report the failure")
	}
}
