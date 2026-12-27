package drift_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/drift"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/repo"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

const (
	root       = "/work/app"
	parentPath = "/trees/dev"
	childPath  = "/trees/feat"
)

type checkout struct {
	tips     map[string]string
	asked    []string
	written  map[string]uint64
	marks    map[string]map[string]string
	saves    int
	failure  error
	tree     []owner.Member
	standing []repo.Worktree
}

func newCheckout() *checkout {
	repoKey, parentKey := owner.RepoKey(root), owner.WorktreeKey(root, parentPath)
	return &checkout{
		tips: map[string]string{
			"refs/heads/dev": "d1", "refs/remotes/origin/dev": "d1", "refs/remotes/origin/feat": "f1", "refs/heads/main": "m1",
		},
		written: map[string]uint64{parentPath: 1, childPath: 1},
		marks:   map[string]map[string]string{},
		tree: []owner.Member{
			member(parentKey, parentPath, repoKey),
			member(owner.WorktreeKey(root, childPath), childPath, parentKey),
			member(owner.BranchKey(root, "held"), "", repoKey),
		},
		standing: []repo.Worktree{
			{Path: root, Branch: "main", Head: "m1"},
			{Path: parentPath, Branch: "dev", Head: "d1"},
			{Path: childPath, Branch: "feat", Head: "f1"},
		},
	}
}

func member(
	key string,
	path string,
	parent string,
) owner.Member {
	spec := record.Spec{Key: key, Parent: &parent}
	if path != "" {
		spec.Path = &path
	}
	placed, _ := owner.ParsePlaced(key, path)
	return owner.Member{Entry: store.Entry{ID: key, Spec: spec}, Owner: placed}
}

func (c *checkout) Tips(
	_ string,
	refs []string,
) (
	commits map[string]string,
	err error,
) {
	c.asked = refs
	commits = map[string]string{}
	for _, ref := range refs {
		if commit, found := c.tips[ref]; found {
			commits[ref] = commit
		}
	}
	return commits, c.failure
}

func (c *checkout) Written(worktree string) (at uint64) {
	return c.written[worktree]
}

func (c *checkout) Load(repository string) (
	marks map[string]string,
	err error,
) {
	return maps.Clone(c.marks[repository]), nil
}

func (c *checkout) Save(
	repository string,
	marks map[string]string,
) error {
	c.saves++
	c.marks[repository] = marks
	return nil
}

func (c *checkout) moved(t *testing.T) (keys []string) {
	t.Helper()
	home := member(owner.RepoKey(root), root, "")
	keys, err := drift.New(drift.Deps{Refs: c, Indexes: c, Seen: c}).Moved(home, c.tree, c.standing)
	if err != nil {
		t.Fatalf("Moved: %v", err)
	}
	return keys
}

func TestEveryRowHasMovedUntilItWasSeenOnce(t *testing.T) {
	c := newCheckout()
	want := []string{c.tree[0].Spec.Key, c.tree[1].Spec.Key, c.tree[2].Spec.Key}
	if got := c.moved(t); !slices.Equal(got, want) {
		t.Fatalf("moved = %v, want %v", got, want)
	}
	if got := c.moved(t); len(got) != 0 || c.saves != 1 {
		t.Fatalf("moved again = %v after %d saves", got, c.saves)
	}
}

type movedCase struct {
	name   string
	change func(c *checkout)
	want   []int
}

func (tc movedCase) run(t *testing.T) {
	c := newCheckout()
	c.moved(t)
	tc.change(c)
	want := make([]string, 0, len(tc.want))
	for _, at := range tc.want {
		want = append(want, c.tree[at].Spec.Key)
	}
	if got := c.moved(t); !slices.Equal(got, want) {
		t.Fatalf("moved = %v, want %v", got, want)
	}
	if got := c.moved(t); len(got) != 0 {
		t.Fatalf("still moved = %v", got)
	}
}

func TestOnlyTheRowsAGitChangeReachesHaveMoved(t *testing.T) {
	cases := []movedCase{
		{name: "nothing", change: func(*checkout) {}},
		{name: "a commit", change: func(c *checkout) { c.standing[2].Head = "f2" }, want: []int{1}},
		{name: "a commit on the parent", change: func(c *checkout) { c.standing[1].Head, c.tips["refs/heads/dev"] = "d2", "d2" }, want: []int{0, 1}},
		{name: "a fetch of the parent", change: func(c *checkout) { c.tips["refs/remotes/origin/dev"] = "d2" }, want: []int{0, 1}},
		{name: "a fetch of the branch", change: func(c *checkout) { c.tips["refs/remotes/origin/feat"] = "f2" }, want: []int{1}},
		{name: "a staged file", change: func(c *checkout) { c.written[childPath] = 2 }, want: []int{1}},
		{name: "a renamed branch", change: func(c *checkout) { c.standing[2].Branch = "other" }, want: []int{1}},
		{name: "a deleted worktree", change: func(c *checkout) { c.standing[2].Prunable = true }, want: []int{1}},
		{name: "a held branch", change: func(c *checkout) { c.standing[0].Branch = "held" }, want: []int{0, 2}},
		{name: "a detached parent", change: func(c *checkout) { c.standing[1].Branch = "" }, want: []int{0, 1}},
		{name: "a branch nobody shows", change: func(c *checkout) { c.tips["refs/heads/other"] = "o1" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestACommitOnADetachedParentMovesItsChild(t *testing.T) {
	c := newCheckout()
	c.standing[1].Branch = ""
	c.moved(t)
	c.standing[1].Head = "d2"
	if got, want := c.moved(t), []string{c.tree[0].Spec.Key, c.tree[1].Spec.Key}; !slices.Equal(got, want) {
		t.Fatalf("moved = %v, want %v", got, want)
	}
}

func TestARemovedRowIsForgottenWithoutMovingTheOthers(t *testing.T) {
	c := newCheckout()
	c.moved(t)
	c.tree = c.tree[:2]
	if got := c.moved(t); len(got) != 0 || len(c.marks[owner.RepoKey(root)]) != 2 {
		t.Fatalf("moved = %v, marks = %v", got, c.marks)
	}
}

func TestAFailedReadMovesNothingAndKeepsWhatWasSeen(t *testing.T) {
	c := newCheckout()
	c.moved(t)
	c.failure = errors.New("boom")
	c.standing[2].Head = "f2"
	keys, err := drift.New(drift.Deps{Refs: c, Indexes: c, Seen: c}).Moved(member(owner.RepoKey(root), root, ""), c.tree, c.standing)
	if !errors.Is(err, c.failure) || len(keys) != 0 {
		t.Fatalf("moved = %v, err = %v", keys, err)
	}
	if c.saves != 1 {
		t.Fatalf("saves = %d", c.saves)
	}
}
