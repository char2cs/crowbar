package branchout_test

import (
	"os"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const operationKind = "git.worktree-add"

func TestCutMakesTheBranchInANewWorktree(t *testing.T) {
	r := newRig(t)
	_, path := r.queue()
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, r.repo.Git("-C", path, "symbolic-ref", "--short", "HEAD"), cutBranch)
	requireEqual(t, r.repo.Git("-C", path, "rev-parse", "HEAD"), r.head())
	operation, outcome := r.operation()
	requireEqual(t, operation.Kind(), operationKind)
	requireEqual(t, *operation.Thread(), threadID)
	requireEqual(t, outcome.Succeeded, true)
}

type breakage struct {
	name  string
	setup func(r *rig)
	fault fault.CallName
	want  guest.ErrorKind
}

func TestCutFailureLeavesNothingBehind(t *testing.T) {
	tests := []breakage{
		{name: "branch already exists", setup: takeBranch, want: guest.KindFailed},
		{name: "notice cannot be set", fault: fault.CallDecorationsSet, want: guest.KindFailed},
		{name: "folder cannot be upserted", fault: fault.CallFoldersUpsert, want: guest.KindFailed},
		{name: "the grant is not approved", setup: denyProcess, want: guest.KindNeedsApproval},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireClean(t, tt)
		})
	}
}

func takeBranch(r *rig) {
	r.repo.Git("branch", cutBranch)
}

func denyProcess(r *rig) {
	r.worktrees.failure = guest.NeedsApproval("process:git")
}

func requireClean(
	t *testing.T,
	tt breakage,
) {
	t.Helper()
	r := newRig(t)
	key, path := r.queue()
	if tt.setup != nil {
		tt.setup(r)
	}
	if tt.fault != "" {
		r.fail(tt.fault)
	}
	_, err := r.service.Cut(r.call(), cutValues)
	requireKind(t, err, tt.want)
	if _, found := r.folder(key); found {
		t.Fatalf("folder %s left behind", key)
	}
	if _, statErr := os.Stat(path); statErr == nil {
		t.Fatalf("worktree %s left behind", path)
	}
	_, outcome := r.operation()
	requireEqual(t, outcome.Succeeded, false)
}

func TestCutReportsAnOperationThatCannotStart(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.fail(fault.CallOperationsStart)
	_, err := r.service.Cut(r.call(), cutValues)
	requireKind(t, err, guest.KindFailed)
	requireEqual(t, len(r.host.Operations.Started()), 0)
}

func TestCutWarnsWhenTheOperationCannotFinish(t *testing.T) {
	r := newRig(t)
	r.queue()
	r.fail(fault.CallOperationFinish)
	if _, err := r.service.Cut(r.call(), cutValues); err != nil {
		t.Fatalf("Cut: %v", err)
	}
	requireEqual(t, len(r.log.messages), 1)
}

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
	requireKind(t, err, guest.KindRefused)
	r.requireNothingQueued()
}
