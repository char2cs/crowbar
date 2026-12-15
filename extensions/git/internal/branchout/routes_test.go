package branchout_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/branchout"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func TestActionsAndEventsAreRouted(t *testing.T) {
	r := newRig(t)
	actions := make([]string, 0, 2)
	for id := range r.service.Actions() {
		actions = append(actions, id)
	}
	slices.Sort(actions)
	if !slices.Equal(actions, []string{"git.branch-out-cut", "git.branch-out-retry"}) {
		t.Fatalf("actions = %v", actions)
	}
	events := r.service.Events()
	requireEqual(t, len(events), 1)
	_, found := events["thread.changed"]
	requireEqual(t, found, true)
}

func TestRoutedRetryQueuesACut(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.Actions()[branchout.ActionRetry](r.call(), cutValues); err != nil {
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
	if err := r.service.Events()[branchout.EventThreadChanged](r.call(), guest.Event{}); err != nil {
		t.Fatalf("Changed: %v", err)
	}
	requireEqual(t, r.notice().Text, "Branch cancelled")
}
