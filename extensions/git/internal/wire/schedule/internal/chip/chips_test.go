package chip_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

func TestChipsSetPlacesTheRouteChipOnTheGivenThreads(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	if err := r.Deps().Chips.Set(rig.SpaceID, key, []string{rig.ThreadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	chips := r.Chips()
	rig.RequireEqual(t, len(chips), 1)
	rig.RequireEqual(t, chips[0].Segments[0].Text, "repo/main/feat")
}

func TestChipsSetShowsTheForgePullAndTheDiffCounts(t *testing.T) {
	r := rig.New(t)
	key, path := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	if err := os.WriteFile(filepath.Join(path, "a.txt"), []byte("changed\nmore\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	r.Forge.Pulls[rig.FeatBranch] = &schedule.PullRequest{Status: "closed", Base: rig.MainBranch}
	if err := r.Deps().Chips.Set(rig.SpaceID, key, []string{rig.ThreadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	rig.RequireEqual(t, r.ReviewIcon(), "git-fork")
	rig.RequireEqual(t, r.Chips()[1].Segments[0].Text, "+2")
}

func TestChipsSetIgnoresAForgeFailureAndAnUnplacedFolder(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	r.Forge.Err = errors.New("offline")
	if err := r.Deps().Chips.Set(rig.SpaceID, key, []string{rig.ThreadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	rig.RequireEqual(t, len(r.Chips()), 1)
	if err := r.Deps().Chips.Set(rig.SpaceID, "user:none", []string{rig.ThreadID}); err != nil {
		t.Fatalf("Set on an unowned folder: %v", err)
	}
}

type pullCase struct {
	pull schedule.Pull
	want string
}

func (tc pullCase) run(
	r *rig.Rig,
	key string,
) func(t *testing.T) {
	return func(t *testing.T) {
		if err := r.Deps().Chips.Pull(rig.SpaceID, key, tc.pull); err != nil {
			t.Fatalf("Pull: %v", err)
		}
		rig.RequireEqual(t, r.ReviewIcon(), tc.want)
	}
}

func TestChipsPullPushesTheStateToEveryThreadUnderTheFolder(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Seed("user:1", key, "/u1", "")
	r.Host.Threads.Seed(thread.ThreadInfo{ID: rig.ThreadID, SpaceID: rig.SpaceID}, "user:1")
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
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	for _, call := range []fault.CallName{fault.CallFoldersList, fault.CallThreadsList, fault.CallDecorationsSet} {
		r.Host.Faults.Inject(call, fault.NewError(fault.KindFailed, "boom"), 1)
		if err := r.Deps().Chips.Pull(rig.SpaceID, key, schedule.PullOpen); err == nil {
			t.Fatalf("Pull ignored a %s failure", call)
		}
	}
	r.Host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindFailed, "boom"), 1)
	if err := r.Deps().Chips.Set(rig.SpaceID, key, nil); err == nil {
		t.Fatal("Set ignored a folder listing failure")
	}
}

func TestChipsPullReportsAStatusFailure(t *testing.T) {
	r := rig.New(t)
	key, path := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Repo.Git("worktree", "remove", "--force", path)
	if err := r.Deps().Chips.Pull(rig.SpaceID, key, schedule.PullOpen); err == nil {
		t.Fatal("Pull ignored a status failure")
	}
}

func TestChipsReleaseClearsTheThreadsChips(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	if err := r.Deps().Chips.Set(rig.SpaceID, key, []string{rig.ThreadID}); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := r.Deps().Chips.Release(rig.ThreadID); err != nil {
		t.Fatalf("Release: %v", err)
	}
	rig.RequireEqual(t, len(r.Chips()), 0)
}
