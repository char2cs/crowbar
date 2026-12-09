package schedule_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
)

type adoptCase struct {
	name    string
	folders []schedule.Folder
	pull    *schedule.PullRequest
	want    []reparent
}

func (tc adoptCase) run(t *testing.T) {
	w := newWorld(tc.folders...)
	w.forge.pulls[tc.folders[0].Branch] = tc.pull
	w.threads.known["t1"] = schedule.Thread{ID: "t1", Owned: tc.folders[0].Key}
	if err := w.service().ThreadOpened(space, "t1"); err != nil {
		t.Fatalf("opened = %v", err)
	}
	if !slices.Equal(w.folders.reparented, tc.want) {
		t.Fatalf("reparented = %v, want %v", w.folders.reparented, tc.want)
	}
}

func TestAdoptReparentsUnderTheBranchAnOpenPullTargets(t *testing.T) {
	locked := worktree("lock", "feat-lock")
	locked.Locked = true
	other := worktree("far", "base")
	other.Root = "/elsewhere"
	cases := []adoptCase{
		{
			name:    "open pull onto a sibling worktree",
			folders: []schedule.Folder{worktree("a", "feat-a"), worktree("base", "base")},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
			want:    []reparent{{key: "a", parent: "base"}},
		},
		{
			name:    "parent repo row is not a worktree parent",
			folders: []schedule.Folder{under(worktree("a", "feat-a"), "repo:/repo"), worktree("base", "base")},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
			want:    []reparent{{key: "a", parent: "base"}},
		},
		{
			name:    "already has a worktree parent",
			folders: []schedule.Folder{under(worktree("a", "feat-a"), "base"), worktree("base", "base")},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "merged pull",
			folders: []schedule.Folder{worktree("a", "feat-a"), worktree("base", "base")},
			pull:    &schedule.PullRequest{Status: "merged", Base: "base"},
		},
		{
			name:    "no base",
			folders: []schedule.Folder{worktree("a", "feat-a"), worktree("base", "base")},
			pull:    &schedule.PullRequest{Status: "open"},
		},
		{
			name:    "base is the folder itself",
			folders: []schedule.Folder{worktree("a", "feat-a")},
			pull:    &schedule.PullRequest{Status: "open", Base: "feat-a"},
		},
		{
			name:    "base in another repository",
			folders: []schedule.Folder{worktree("a", "feat-a"), other},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "base descends from the folder",
			folders: []schedule.Folder{worktree("a", "feat-a"), under(worktree("base", "base"), "a")},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "locked folder",
			folders: []schedule.Folder{locked, worktree("base", "base")},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "ancestor loop terminates",
			folders: []schedule.Folder{worktree("a", "feat-a"), under(worktree("x", "base"), "y"), under(worktree("y", "yy"), "x")},
			pull:    &schedule.PullRequest{Status: "open", Base: "base"},
			want:    []reparent{{key: "a", parent: "x"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAdoptReportsAFailedReparent(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"), worktree("base", "base"))
	w.forge.pulls["feat-a"] = &schedule.PullRequest{Status: "open", Base: "base"}
	w.folders.moveErr = errFault
	if err := w.service().Timer(space, schedule.TimerForgePoll); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}
