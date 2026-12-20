package schedule_test

import (
	"slices"
	"strings"
	"testing"

	pr "github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	row "github.com/char2cs/crowbar/extensions/git/internal/schedule/row"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/schedule/internal/rig"
)

func TestForgePollTimerPutsTheOpenPullOnTheThreadsChips(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	r.Forge.Pulls[rig.FeatBranch] = &pr.PullRequest{Status: "open", Base: rig.MainBranch}
	if err := r.Service().Timer(rig.SpaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	rig.RequireEqual(t, len(r.Chips()), 2)
	rig.RequireEqual(t, r.ReviewIcon(), "git-pull-request")
}

func TestForgePollTimerAdoptsTheBaseBranchAsParent(t *testing.T) {
	r := rig.New(t)
	baseKey, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	childKey, _ := r.Branch("child", r.RepoKey())
	r.Forge.Pulls["child"] = &pr.PullRequest{Status: "open", Base: rig.FeatBranch}
	if err := r.Service().Timer(rig.SpaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	moved, _ := r.Host.Folders.Find(rig.SpaceID, childKey)
	rig.RequireEqual(t, *moved.Spec.Parent, baseKey)
}

func TestPRSweepTimerRepollsFoldersWhoseChipShowsAnOpenPull(t *testing.T) {
	r := rig.New(t)
	key, _ := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Thread(key)
	r.Forge.Pulls[rig.FeatBranch] = &pr.PullRequest{Status: "open", Base: rig.MainBranch}
	service := r.Service()
	if err := service.Timer(rig.SpaceID, schedule.TimerForgePoll); err != nil {
		t.Fatalf("poll: %v", err)
	}
	r.Forge.Pulls[rig.FeatBranch] = &pr.PullRequest{Status: "merged", Base: rig.MainBranch}
	if err := service.Timer(rig.SpaceID, schedule.TimerPRSweep); err != nil {
		t.Fatalf("sweep: %v", err)
	}
	rig.RequireEqual(t, r.ReviewIcon(), "git-merge")
}

func TestOriginSyncTimerFetchesTheBranchOfEachRootWorktree(t *testing.T) {
	r := rig.New(t)
	_, path := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	r.Repo.Git("-C", path, "push", "--quiet", "origin", rig.FeatBranch)
	r.Repo.Git("-C", path, "update-ref", "-d", "refs/remotes/origin/"+rig.FeatBranch)
	if err := r.Service().Timer(rig.SpaceID, schedule.TimerOriginSync); err != nil {
		t.Fatalf("Timer: %v", err)
	}
	rig.RequireEqual(t, r.Repo.Git("-C", path, "rev-parse", "origin/"+rig.FeatBranch), r.Repo.Git("-C", path, "rev-parse", "HEAD"))
	rig.RequireEqual(t, slices.ContainsFunc(r.Repo.Process().Commands(), func(command process.Command) bool {
		return strings.Join(command.Args, " ") == "fetch origin "+rig.FeatBranch
	}), true)
}

func TestSpaceOpenedFastForwardsAnIdleLockedRoot(t *testing.T) {
	r := rig.New(t)
	key, path := r.Branch(rig.FeatBranch, r.RepoKey())
	r.Locks.Refused[key] = true
	r.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	r.Repo.Git("-C", path, "push", "--quiet", "origin", rig.FeatBranch)
	ahead := r.Repo.Git("-C", path, "rev-parse", "HEAD")
	r.Repo.Git("-C", path, "reset", "--quiet", "--hard", "HEAD~1")
	if err := r.Service().SpaceOpened(rig.SpaceID); err != nil {
		t.Fatalf("SpaceOpened: %v", err)
	}
	rig.RequireEqual(t, r.Repo.Git("-C", path, "rev-parse", "HEAD"), ahead)
}

func TestUnknownTimerIsRefused(t *testing.T) {
	if err := rig.New(t).Service().Timer(rig.SpaceID, "nope"); err == nil {
		t.Fatal("an unknown timer succeeded")
	}
}

func branchOf(
	listed []row.Folder,
	key string,
) string {
	for _, entry := range listed {
		if entry.Key == key {
			return entry.Branch
		}
	}
	return "<missing>"
}
