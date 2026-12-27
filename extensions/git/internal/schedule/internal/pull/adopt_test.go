package pull_test

import (
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/schedule/pr"
	"github.com/char2cs/crowbar/extensions/git/internal/schedule/row"
	"github.com/char2cs/crowbar/extensions/git/tests/planner"
)

func named(
	key string,
	branch string,
	parent string,
) row.Folder {
	folder := planner.Worktree(key, parent)
	folder.Branch = branch
	return folder
}

type adoptCase struct {
	name    string
	folders []row.Folder
	pull    *pr.PullRequest
	want    string
}

func (tc adoptCase) run(t *testing.T) {
	w := planner.New(tc.folders...)
	w.Answers[tc.folders[0].Branch] = pr.Answer{Pull: tc.pull}
	if err := poll(w, tc.folders[0].Key); err != nil {
		t.Fatalf("poll = %v", err)
	}
	want := []string{"poll " + tc.folders[0].Branch}
	if tc.want != "" {
		want = append(want, tc.want, "spread fs.changed "+tc.folders[0].Key)
	}
	if !slices.Equal(w.Did, want) {
		t.Fatalf("did = %v, want %v", w.Did, want)
	}
}

func TestAdoptReparentsUnderTheBranchAnOpenPullTargets(t *testing.T) {
	locked := named("lock", "feat-lock", planner.Repo)
	locked.Locked = true
	other := named("far", "base", planner.Repo)
	other.Root = "/elsewhere"
	cases := []adoptCase{
		{
			name:    "open pull onto a sibling worktree",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), named("base", "base", planner.Repo)},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
			want:    "reparent a base",
		},
		{
			name:    "parent repo row is not a worktree parent",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), named("base", "base", planner.Repo)},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
			want:    "reparent a base",
		},
		{
			name:    "already has a worktree parent",
			folders: []row.Folder{named("a", "feat-a", "base"), named("base", "base", planner.Repo)},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "merged pull",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), named("base", "base", planner.Repo)},
			pull:    &pr.PullRequest{Status: "merged", Base: "base"},
		},
		{
			name:    "no base",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), named("base", "base", planner.Repo)},
			pull:    &pr.PullRequest{Status: "open"},
		},
		{
			name:    "base is the folder itself",
			folders: []row.Folder{named("a", "feat-a", planner.Repo)},
			pull:    &pr.PullRequest{Status: "open", Base: "feat-a"},
		},
		{
			name:    "base in another repository",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), other},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "base descends from the folder",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), named("base", "base", "a")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "locked folder",
			folders: []row.Folder{locked, named("base", "base", planner.Repo)},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
		},
		{
			name:    "ancestor loop terminates",
			folders: []row.Folder{named("a", "feat-a", planner.Repo), named("x", "base", "y"), named("y", "yy", "x")},
			pull:    &pr.PullRequest{Status: "open", Base: "base"},
			want:    "reparent a x",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
