package branchout_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func TestRetryQueuesAFreshCutOnANewPath(t *testing.T) {
	r := newRig(t)
	_, first := r.queue()
	r.repo.Git("branch", cutBranch)
	if _, err := r.service.Cut(r.call(), cutValues); err == nil {
		t.Fatal("cut should have failed")
	}
	delete(r.threads.pending, threadID)
	if _, err := r.service.Retry(r.call(), cutValues); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	moves := r.host.Threads.Moves()
	requireEqual(t, len(moves), 1)
	requireEqual(t, *moves[0].Prepare, cutAction)
	requireEqual(t, *moves[0].PrepareValues, cutValues)
	allocations := r.host.Folders.Allocations()
	requireEqual(t, len(allocations), 1)
	requireEqual(t, moves[0].Folder, r.repoKey()+worktreeMark+allocations[0].Path)
	requireEqual(t, allocations[0].Path == first, false)
	requireEqual(t, r.notice().Text, "Becoming a branch after this turn")
}

func TestRetryRefusesOutsideARepository(t *testing.T) {
	r := newRig(t)
	_, err := r.service.Retry(r.callAt("folder-1"), cutValues)
	requireKind(t, err, problem.KindRefused)
	r.requireNothingQueued()
}
