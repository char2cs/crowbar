package schedule_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/tests/gitspace"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func TestAThreadOnABranchLearnsThePullRequestOfThatBranch(t *testing.T) {
	r := gitspace.New(t)
	key, _ := r.AddBranch()
	r.SeedThread(key)
	r.Answers[gitspace.Branch] = planner.Open(gitspace.Branch, gitspace.Main)
	if err := schedule.New(r.Deps()).Events()["thread.opened"](threadCall(), opened()); err != nil {
		t.Fatalf("opened: %v", err)
	}
	if want := (pr.Record{Branch: gitspace.Branch, Status: pr.PullOpen}); r.Kept[key] != want {
		t.Fatalf("kept = %+v, want %+v", r.Kept[key], want)
	}
}

func TestCatchingUpFastForwardsAnIdleLockedRoot(t *testing.T) {
	r := gitspace.New(t)
	key, path := r.AddBranch()
	r.Locks.Refused[key] = true
	r.Repo.Git("-C", path, "commit", "--quiet", "--allow-empty", "-m", "ahead")
	r.Repo.Git("-C", path, "push", "--quiet", "origin", gitspace.Branch)
	ahead := r.Repo.Git("-C", path, "rev-parse", "HEAD")
	r.Repo.Git("-C", path, "reset", "--quiet", "--hard", "HEAD~1")
	if err := schedule.New(r.Deps()).Events()["timer:origin-sync"](folderCall(key), opened()); err != nil {
		t.Fatalf("catch up: %v", err)
	}
	if head := r.Repo.Git("-C", path, "rev-parse", "HEAD"); head != ahead {
		t.Fatalf("head = %s, want %s", head, ahead)
	}
}

func TestOpeningASpaceRunsNoGit(t *testing.T) {
	r := gitspace.New(t)
	r.AddBranch()
	before := len(r.Repo.Process().Commands())
	if err := schedule.New(r.Deps()).SpaceOpened(planner.Space); err != nil {
		t.Fatalf("opened: %v", err)
	}
	if ran := r.Repo.Process().Commands()[before:]; len(ran) != 0 {
		t.Fatalf("ran = %v", ran)
	}
}

func threadCall() invocation.Call {
	return invocation.Call{SpaceID: planner.Space, ThreadID: gitspace.Thread}
}

func folderCall(key string) invocation.Call {
	return invocation.Call{SpaceID: planner.Space, FolderKey: key}
}

func opened() invocation.Event {
	return invocation.Event{}
}
