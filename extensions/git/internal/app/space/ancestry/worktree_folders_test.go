package ancestry_test

import (
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"

	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	wirefolder "github.com/char2cs/crowbar/extensions/git/internal/wire/folder"
	wirelock "github.com/char2cs/crowbar/extensions/git/internal/wire/lock"

	"github.com/char2cs/crowbar/extensions/git/internal/app/flow"
	"github.com/char2cs/crowbar/extensions/git/internal/app/port"
	appsession "github.com/char2cs/crowbar/extensions/git/internal/app/session"
	"github.com/char2cs/crowbar/extensions/git/internal/app/space/ancestry"
	changefolder "github.com/char2cs/crowbar/extensions/git/internal/change/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/wire/refusal"
	"github.com/char2cs/crowbar/extensions/git/tests/world"
)

type changeStack struct {
	world   *world.World
	calls   appsession.Session
	folders ancestry.ChangeFolders
	status  ancestry.BaseRefs
}

func newChangeStack(t *testing.T) changeStack {
	t.Helper()
	w := world.New(t)
	p := port.New(world.ImportsOver(w.Host, w.Repo))
	calls := appsession.New()
	calls.Enter(invocation.Call{SpaceID: world.Space})
	core := flow.NewCore(p, calls)
	locks := lock.New(wirelock.NewDeps(wirelock.Ports{Store: p.LockStore, Badges: p.Badges, Constraints: p.Constraints}), wirefolder.NewListing(p.FolderReader), unoffered{})
	folders := ancestry.NewChangeFolders(p.FolderReader, core.Worktrees, refusal.NewLocks(locks))
	return changeStack{
		world:   w,
		calls:   calls,
		folders: folders,
		status:  ancestry.NewBaseRefs(calls, folders, core.Status),
	}
}

type changeFoldersFindCase struct {
	name   string
	key    string
	wantOK bool
	want   changefolder.Folder
}

func TestChangeFoldersFind(t *testing.T) {
	stack := newChangeStack(t)
	stack.world.SeedRepo(t)
	key, _ := stack.world.SeedWorktree(t, "feat")
	own := filepath.Join(t.TempDir(), "dev")
	stack.world.Repo.Git("worktree", "add", own, "-b", "dev")
	placed := stack.world.RepoKey() + "/branch:dev"
	stack.world.SeedFolder(t, placed, own, nil)
	head := stack.world.Repo.Git("rev-parse", "HEAD")
	tests := []changeFoldersFindCase{
		{
			name:   "a branch row with a path is a worktree",
			key:    placed,
			wantOK: true,
			want:   changefolder.Folder{Key: placed, Kind: changefolder.KindWorktree, Path: own, Branch: "dev", Head: head},
		},
		{
			name:   "worktree folder carries its path and branch",
			key:    key,
			wantOK: true,
			want: changefolder.Folder{
				Key:    key,
				Kind:   changefolder.KindWorktree,
				Path:   world.WorktreePath(key),
				Branch: "feat",
				Head:   head,
			},
		},
		{name: "unknown key", key: "repo:/missing"},
		{name: "key owned by nobody", key: "plain"},
	}
	verify := func(
		t *testing.T,
		tc changeFoldersFindCase,
	) {
		t.Helper()
		got, ok, err := stack.folders.Find(world.Space, tc.key)
		if err != nil {
			t.Fatal(err)
		}
		if ok != tc.wantOK || got != tc.want {
			t.Fatalf("Find = %+v %v, want %+v %v", got, ok, tc.want, tc.wantOK)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

type changeFoldersOwnedParentCase struct {
	name    string
	key     string
	wantOK  bool
	wantKey string
}

func TestChangeFoldersOwnedParent(t *testing.T) {
	stack := newChangeStack(t)
	repoKey := stack.world.RepoKey()
	stack.world.SeedRepo(t)
	key, _ := stack.world.SeedWorktree(t, "feat")
	tests := []changeFoldersOwnedParentCase{
		{name: "worktree resolves to its repo", key: key, wantOK: true, wantKey: repoKey},
		{name: "root repo has no owned parent", key: repoKey},
		{name: "unknown key has no parent", key: "repo:/missing"},
	}
	verify := func(
		t *testing.T,
		tc changeFoldersOwnedParentCase,
	) {
		t.Helper()
		parent, ok, err := stack.folders.OwnedParent(world.Space, tc.key)
		if err != nil {
			t.Fatal(err)
		}
		if ok != tc.wantOK || parent.Key != tc.wantKey {
			t.Fatalf("OwnedParent = %+v %v, want key %q %v", parent, ok, tc.wantKey, tc.wantOK)
		}
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			verify(t, tc)
		})
	}
}

type unoffered struct{}

func (unoffered) Offer(
	string,
	store.Entry,
) {
}
