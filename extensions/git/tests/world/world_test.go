package world_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	fakefolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	fakemigration "github.com/char2cs/crowbar/extensions/git/tests/fake/migration"
	"github.com/char2cs/crowbar/extensions/git/tests/world"
)

type seedCase struct {
	name   string
	branch string
}

func (tc seedCase) run(t *testing.T) {
	w := world.New(t)
	w.SeedRepo(t)
	key, id := w.SeedWorktree(t, tc.branch)
	if id == "" || world.WorktreePath(key) == "" {
		t.Fatalf("key = %q, id = %q", key, id)
	}
	if filepath.Base(world.WorktreePath(key)) != tc.branch {
		t.Fatalf("worktree path = %q", world.WorktreePath(key))
	}
	if _, found := w.Host.Folders.Find(world.Space, key); !found {
		t.Fatalf("folder %q not seeded", key)
	}
}

func TestWorldSeedsRepoAndWorktreeFolders(t *testing.T) {
	cases := []seedCase{
		{name: "feature branch", branch: "feat"},
		{name: "fix branch", branch: "fix"},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWorldBuildsARouter(t *testing.T) {
	w := world.New(t)
	if w.Router == nil || w.RepoKey() != "repo:"+w.Repo.Dir() {
		t.Fatal("world not wired")
	}
}

func withBranches(
	t *testing.T,
	branches ...string,
) (
	w *world.World,
	last invocation.Call,
) {
	t.Helper()
	w = world.New(t)
	w.SeedRepo(t)
	for _, branch := range branches {
		key, id := w.SeedWorktree(t, branch)
		last = invocation.Call{SpaceID: world.Space, FolderKey: key, FolderID: id}
	}
	return w, last
}

func TestOpeningASpaceHandsEveryRowOverWithoutAskingGitAboutIt(t *testing.T) {
	w, last := withBranches(t, "one", "two", "three")
	before := len(w.Repo.Process().Commands())

	err := w.Guest.Event(invocation.Call{SpaceID: world.Space}, invocation.Event{Name: "space.opened"})

	var looked []string
	for _, handed := range w.Host.Events.TakeSpread() {
		if handed.Name == "fs.changed" {
			looked = append(looked, handed.Folders...)
		}
	}
	complete := len(looked) == 4 && looked[0] == w.RepoKey()
	if !complete || !slices.Contains(looked, last.FolderKey) {
		t.Fatalf("handed over %v: %v", looked, err)
	}
	for _, command := range w.Repo.Process().Commands()[before:] {
		if command.Cwd != "" {
			t.Fatalf("opening the Space ran %v in %s", command.Args, command.Cwd)
		}
	}
}

func listingsOfALook(
	t *testing.T,
	branches ...string,
) int {
	t.Helper()
	w, last := withBranches(t, branches...)
	if err := w.Guest.Event(last, invocation.Event{Name: "fs.changed"}); err != nil {
		t.Fatalf("fs.changed: %v", err)
	}
	return w.Listed
}

func TestALookAtOneRowCostsTheSameHoweverManyRowsThereAre(t *testing.T) {
	alone, crowded := listingsOfALook(t, "one"), listingsOfALook(t, "one", "two", "three")
	if alone == 0 || alone != crowded {
		t.Fatalf("listed the folders %d times alone and %d times among others", alone, crowded)
	}
}

type upgraded struct {
	w       *world.World
	sideKey string
	side    string
}

func newUpgraded(
	t *testing.T,
	lock string,
) (
	home upgraded,
) {
	t.Helper()
	w := world.NewBehindALink(t)
	w.SeedRepo(t)
	key, _ := w.SeedWorktree(t, "side")
	home = upgraded{w: w, sideKey: key, side: world.WorktreePath(key)}
	w.Repo.Git("-C", home.side, "rm", "--quiet", "a.txt")
	w.Repo.Git("-C", home.side, "commit", "--quiet", "-m", "side work")
	w.Host.Migration.Provide(
		fakemigration.HandoffEntry{Name: "locks/" + w.RepoKey(), Data: []byte(lock)},
		fakemigration.HandoffEntry{Name: "locks/" + key, Data: []byte(`{"mergeStrategy":"squash"}`)},
		fakemigration.HandoffEntry{Name: "review/" + key, Data: []byte(`{"a.txt":"sig"}`)},
	)
	if err := w.Router.Migrate(0); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := w.Router.Event(invocation.Call{SpaceID: world.Space}, invocation.Event{Name: "space.opened"}); err != nil {
		t.Fatalf("open the Space: %v", err)
	}
	return home
}

func (u upgraded) onSide() invocation.Call {
	return invocation.Call{SpaceID: world.Space, FolderKey: u.sideKey, OwnedFolder: u.sideKey}
}

func (u upgraded) act(
	t *testing.T,
	action string,
	call invocation.Call,
	values string,
) string {
	t.Helper()
	result, err := u.w.Router.Action(action, call, values)
	if err != nil {
		t.Fatalf("%s: %v", action, err)
	}
	return result.Value
}

func requireHolds(
	t *testing.T,
	text string,
	wanted ...string,
) {
	t.Helper()
	for _, part := range wanted {
		if !strings.Contains(text, part) {
			t.Fatalf("%q is missing from %s", part, text)
		}
	}
}

type lockedCheckoutCase struct {
	name    string
	lock    string
	blocked string
}

func (tc lockedCheckoutCase) run(t *testing.T) {
	home := newUpgraded(t, tc.lock)

	status := home.act(t, "git.status", home.onSide(), "{}")

	requireHolds(t, status, `"parent":"main"`, `"merge":{"parent":"main"`, `"strategy":"squash"`, `"blocked":`+tc.blocked)
}

func TestAnUpgradedLinkedHomeOffersTheMergeItsLockAllows(t *testing.T) {
	cases := []lockedCheckoutCase{
		{name: "default checkout unlocked", lock: `{"lockOverride":false}`, blocked: "null"},
		{name: "default checkout locked", lock: `{"lockOverride":true}`, blocked: `"main is protected`},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestMergingAnUpgradedWorktreeBringsItsWorkIntoTheMainCheckout(t *testing.T) {
	home := newUpgraded(t, `{"lockOverride":false}`)

	home.act(t, "git.merge", home.onSide(), "{}")

	if _, err := os.Stat(filepath.Join(home.w.Repo.Dir(), "a.txt")); !os.IsNotExist(err) {
		t.Fatalf("the change of side is not in the main checkout: %v", err)
	}
}

func TestAnUpgradedLinkedHomeKeepsTheReviewBaseAndTheViewedMarks(t *testing.T) {
	home := newUpgraded(t, `{"lockOverride":false}`)
	base := home.w.Repo.Git("merge-base", "main", "side")

	scope := home.act(t, "git.review-scope", home.onSide(), "{}")
	viewed := home.act(t, "git.viewed", home.onSide(), `{"marks":[]}`)

	requireHolds(t, scope, `"base":"`+base+`"`)
	requireHolds(t, viewed, `"a.txt":"sig"`)
}

func TestANewBranchFromAnUpgradedWorktreeGetsItAsParent(t *testing.T) {
	home := newUpgraded(t, `{"lockOverride":false}`)
	call := home.onSide()
	call.PendingThreadID = "t1"

	home.act(t, "git.new-thread", call, `{"where":"new-branch","name":"child"}`)

	listed, err := home.w.Host.Folders.List(world.Space)
	nested := slices.ContainsFunc(listed, func(folder fakefolder.Folder) bool {
		under := folder.Spec.Parent != nil && *folder.Spec.Parent == home.sideKey
		return under && folder.Spec.Style.Label == "child"
	})
	if err != nil || !nested {
		t.Fatalf("child is not under side: %+v %v", listed, err)
	}
}

type secondRepoCase struct {
	name   string
	byReal bool
}

func (tc secondRepoCase) run(t *testing.T) {
	home := newUpgraded(t, `{"lockOverride":false}`)
	second := fake.NewRepo(t)
	linked := filepath.Join(home.w.Root, filepath.Base(second.Dir()))
	picked := map[bool]string{false: linked, true: second.Dir()}
	for _, dir := range picked {
		if err := home.w.Host.Fs.Mkdir(dir); err != nil {
			t.Fatalf("mirror %s: %v", dir, err)
		}
	}

	home.act(t, "git.add-repo", invocation.Call{SpaceID: world.Space}, `{"path":"`+picked[tc.byReal]+`"}`)

	if _, found := home.w.Host.Folders.Find(world.Space, "repo:"+linked); !found {
		t.Fatalf("no folder repo:%s", linked)
	}
}

func TestASecondRepositoryIsImportedByTheLinkAndByTheRealPath(t *testing.T) {
	cases := []secondRepoCase{
		{name: "by the link"},
		{name: "by the real path", byReal: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestRemovingAnUpgradedWorktreeLeavesTheMainCheckoutAlone(t *testing.T) {
	home := newUpgraded(t, `{"lockOverride":false}`)
	head := home.w.Repo.Git("rev-parse", "main")

	home.act(t, "git.discard-done", home.onSide(), "{}")

	left := home.w.Repo.Git("worktree", "list", "--porcelain")
	moved := home.w.Repo.Git("rev-parse", "HEAD") != head
	others := strings.Count(left, "worktree ") != 1
	if others || moved {
		t.Fatalf("worktrees left: %s", left)
	}
	if _, err := os.Stat(filepath.Join(home.w.Repo.Dir(), "a.txt")); err != nil {
		t.Fatalf("main checkout: %v", err)
	}
	if _, found := home.w.Host.Folders.Find(world.Space, home.sideKey); found {
		t.Fatal("the folder of side is still there")
	}
}
