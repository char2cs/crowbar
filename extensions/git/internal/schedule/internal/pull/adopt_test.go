package pull_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/chat"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
)

type adoptCase struct {
	name    string
	folders []row.Folder
	pull    *pr.PullRequest
	want    []reparent
}

func (tc adoptCase) run(t *testing.T) {
	w := newWorld(tc.folders...)
	w.forge.pulls[tc.folders[0].Branch] = tc.pull
	w.threads.known["t1"] = chat.Thread{ID: "t1", Owned: tc.folders[0].Key}
	if err := w.service().Events()["thread.opened"](invocation.Call{SpaceID: space, ThreadID: "t1"}, invocation.Event{Name: "thread.opened"}); err != nil {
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
			folders: []row.Folder{worktree("a", "feat-a"), worktree("base", "base")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
			want:    []reparent{{key: "a", parent: "base"}},
		},
		{
			name:    "parent repo row is not a worktree parent",
			folders: []row.Folder{under(worktree("a", "feat-a"), "repo:/repo"), worktree("base", "base")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
			want:    []reparent{{key: "a", parent: "base"}},
		},
		{
			name:    "already has a worktree parent",
			folders: []row.Folder{under(worktree("a", "feat-a"), "base"), worktree("base", "base")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "merged pull",
			folders: []row.Folder{worktree("a", "feat-a"), worktree("base", "base")},
			pull:    &pr.PullRequest{Status: "merged", Base: "base"},
		},
		{
			name:    "no base",
			folders: []row.Folder{worktree("a", "feat-a"), worktree("base", "base")},
			pull:    &pr.PullRequest{Status: "open"},
		},
		{
			name:    "base is the folder itself",
			folders: []row.Folder{worktree("a", "feat-a")},
			pull:    &pr.PullRequest{Status: "open", Base: "feat-a"},
		},
		{
			name:    "base in another repository",
			folders: []row.Folder{worktree("a", "feat-a"), other},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "base descends from the folder",
			folders: []row.Folder{worktree("a", "feat-a"), under(worktree("base", "base"), "a")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "locked folder",
			folders: []row.Folder{locked, worktree("base", "base")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "ancestor loop terminates",
			folders: []row.Folder{worktree("a", "feat-a"), under(worktree("x", "base"), "y"), under(worktree("y", "yy"), "x")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
			want:    []reparent{{key: "a", parent: "x"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestAdoptReportsAFailedReparent(t *testing.T) {
	w := newWorld(worktree("a", "feat-a"), worktree("base", "base"))
	w.forge.pulls["feat-a"] = &pr.PullRequest{Status: "open", Base: "base"}
	w.folders.moveErr = errFault
	if err := w.service().Timer(space, schedule.TimerForgePoll); !errors.Is(err, errFault) {
		t.Fatalf("err = %v", err)
	}
}

type reparent struct {
	key    string
	parent string
}

func newWorld(listed ...row.Folder) *world {
	return &world{
		folders:     &folders{listed: listed},
		threads:     &threads{inFolder: map[string][]string{}, known: map[string]chat.Thread{}},
		forge:       &forge{pulls: map[string]*pr.PullRequest{}},
		vcs:         &vcs{},
		chips:       &chips{},
		decorations: &decorations{shown: map[string][]badge.Decoration{}},
		marked:      &marked{recorded: map[string][]string{}},
		storage:     &storage{},
		logger:      &logger{},
	}
}

const space = "space-1"

func worktree(
	key string,
	branch string,
) row.Folder {
	return row.Folder{
		ID:     "id-" + key,
		Key:    key,
		Kind:   row.KindWorktree,
		Root:   "/repo",
		Path:   "/wt/" + key,
		Branch: branch,
	}
}

func under(
	folder row.Folder,
	parent string,
) row.Folder {
	folder.Parent = parent
	return folder
}

var errFault = errors.New("fault")
