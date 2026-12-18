package schedule_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestChipsSetPlacesTheRouteChipOnTheGivenThreads(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	chips := r.chips()
	requireEqual(t, len(chips), 1)
	requireEqual(t, chips[0].Segments[0].Text, "repo/main/feat")
}

func TestChipsSetShowsTheForgePullAndTheDiffCounts(t *testing.T) {
	r := newRig(t)
	key, path := r.branch(featBranch, r.repoKey())
	r.thread(key)
	if err := os.WriteFile(filepath.Join(path, "a.txt"), []byte("changed\nmore\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	r.forge.pulls[featBranch] = &schedule.PullRequest{Status: "closed", Base: mainBranch}
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	requireEqual(t, r.reviewIcon(), "git-fork")
	requireEqual(t, r.chips()[1].Segments[0].Text, "+2")
}

func TestChipsSetIgnoresAForgeFailureAndAnUnplacedFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	r.forge.err = errors.New("offline")
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	requireEqual(t, len(r.chips()), 1)
	if err := r.deps().Chips.Set(spaceID, "user:none", []string{threadID}); err != nil {
		t.Fatalf("Set on an unowned folder: %v", err)
	}
}

type pullCase struct {
	pull schedule.Pull
	want string
}

func (tc pullCase) run(
	r *rig,
	key string,
) func(t *testing.T) {
	return func(t *testing.T) {
		if err := r.deps().Chips.Pull(spaceID, key, tc.pull); err != nil {
			t.Fatalf("Pull: %v", err)
		}
		requireEqual(t, r.reviewIcon(), tc.want)
	}
}

func TestChipsPullPushesTheStateToEveryThreadUnderTheFolder(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.seed("user:1", key, "/u1", "")
	r.host.Threads.Seed(thread.ThreadInfo{ID: threadID, SpaceID: spaceID}, "user:1")
	cases := []pullCase{
		{schedule.PullOpen, "git-pull-request"},
		{schedule.PullMerged, "git-merge"},
		{schedule.PullClosed, "git-fork"},
	}
	for _, tc := range cases {
		t.Run(string(tc.pull), tc.run(r, key))
	}
}

func TestChipsPullReportsHostFailures(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	for _, call := range []fault.CallName{fault.CallFoldersList, fault.CallThreadsList, fault.CallDecorationsSet} {
		r.host.Faults.Inject(call, fault.NewError(fault.KindFailed, "boom"), 1)
		if err := r.deps().Chips.Pull(spaceID, key, schedule.PullOpen); err == nil {
			t.Fatalf("Pull ignored a %s failure", call)
		}
	}
	r.host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.deps().Chips.Set(spaceID, key, nil); err == nil {
		t.Fatal("Set ignored a folder listing failure")
	}
}

func TestChipsPullReportsAStatusFailure(t *testing.T) {
	r := newRig(t)
	key, path := r.branch(featBranch, r.repoKey())
	r.repo.Git("worktree", "remove", "--force", path)
	if err := r.deps().Chips.Pull(spaceID, key, schedule.PullOpen); err == nil {
		t.Fatal("Pull ignored a status failure")
	}
}

func TestChipsReleaseClearsTheThreadsChips(t *testing.T) {
	r := newRig(t)
	key, _ := r.branch(featBranch, r.repoKey())
	r.thread(key)
	if err := r.deps().Chips.Set(spaceID, key, []string{threadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := r.deps().Chips.Release(threadID); err != nil {
		t.Fatalf("Release: %v", err)
	}
	requireEqual(t, len(r.chips()), 0)
}
