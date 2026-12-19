package branchout_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	namedText = `Scheduled: when this turn ends, this conversation continues on a new branch "fix-login".`
	generated = "Scheduled: when this turn ends, this conversation continues on a new branch with a " +
		"generated name. Rename it with set_branch_name to a short descriptive one."
)

type scheduling struct {
	name     string
	args     string
	branch   string
	wantText string
}

func TestBranchOutSchedulesTheCut(t *testing.T) {
	tests := []scheduling{
		{name: "named", args: `{"name":"fix-login"}`, branch: "fix-login", wantText: namedText},
		{name: "generated", args: `{}`, branch: "chat-aaaa1111", wantText: generated},
		{name: "no arguments at all", args: "", branch: "chat-aaaa1111", wantText: generated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireScheduled(t, tt)
		})
	}
}

func requireScheduled(
	t *testing.T,
	tt scheduling,
) {
	t.Helper()
	r := newRig(t)
	outcome, err := r.service.BranchOut(r.call(), tt.args)
	if err != nil {
		t.Fatalf("BranchOut: %v", err)
	}
	requireEqual(t, outcome.Result.Text, tt.wantText)
	requireEqual(t, outcome.Result.IsError, false)
	r.requireQueued(tt.branch)
}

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

const (
	notInRepository = "this thread is not in a repository"
	ownsBranch      = "This conversation already has its own branch; rename it with set_branch_name instead"
)

type refusal struct {
	name      string
	folderKey func(r *rig) string
	setup     func(r *rig)
	want      string
}

func TestScheduleRefusals(t *testing.T) {
	tests := []refusal{
		{
			name:      "outside a repository",
			folderKey: func(_ *rig) string { return "folder-1" },
			want:      notInRepository,
		},
		{
			name:      "a branch with no worktree yet",
			folderKey: func(r *rig) string { return r.repoKey() + branchMark + "feat" },
			want:      notInRepository,
		},
		{
			name:  "a thread that already owns a folder",
			setup: (*rig).drawThreadAsFolder,
			want:  ownsBranch,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireRefused(t, tt)
		})
	}
}

func requireRefused(
	t *testing.T,
	tt refusal,
) {
	t.Helper()
	r := newRig(t)
	call := r.call()
	if tt.folderKey != nil {
		call = r.callAt(tt.folderKey(r))
	}
	if tt.setup != nil {
		tt.setup(r)
	}
	_, err := r.service.BranchOut(call, `{"name":"x"}`)
	requireKind(t, err, problem.KindRefused)
	if !strings.Contains(err.Error(), tt.want) {
		t.Fatalf("err = %v, want %q", err, tt.want)
	}
	r.requireNothingQueued()
}

func TestScheduleRepeatWhilePendingAllocatesNothing(t *testing.T) {
	r := newRig(t)
	if _, err := r.service.BranchOut(r.call(), `{"name":"fix-login"}`); err != nil {
		t.Fatalf("first call: %v", err)
	}
	outcome, err := r.service.BranchOut(r.call(), `{"name":"fix-login"}`)
	if err != nil {
		t.Fatalf("repeat: %v", err)
	}
	requireEqual(t, outcome.Result.Text, namedText)
	requireEqual(t, len(r.host.Threads.Moves()), 1)
	requireEqual(t, len(r.host.Folders.Allocations()), 1)
}

func TestScheduleRetryWhilePendingQueuesNothing(t *testing.T) {
	r := newRig(t)
	r.queue()
	if _, err := r.service.Retry(r.call(), cutValues); err != nil {
		t.Fatalf("Retry: %v", err)
	}
	r.requireNothingQueued()
}

func TestScheduleReportsFailures(t *testing.T) {
	tests := []fault.CallName{
		fault.CallFoldersAllocate,
		fault.CallThreadsMove,
		fault.CallDecorationsSet,
		fault.CallThreadsGet,
		fault.CallFoldersList,
	}
	for _, fault := range tests {
		t.Run(string(fault), func(t *testing.T) {
			r := newRig(t)
			r.fail(fault)
			_, err := r.service.BranchOut(r.call(), `{"name":"x"}`)
			requireKind(t, problem.AsError(err), problem.KindFailed)
		})
	}
}

func TestScheduleNeedsAThread(t *testing.T) {
	r := newRig(t)
	call := r.call()
	call.ThreadID = ""
	_, err := r.service.BranchOut(call, `{}`)
	requireKind(t, err, problem.KindInvalid)
}
