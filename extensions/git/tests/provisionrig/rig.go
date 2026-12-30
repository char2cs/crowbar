package provisionrig

import (
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/style"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/tests/provisiongit"
	"github.com/char2cs/crowbar/extensions/git/tests/provisionhost"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/slot"
)

const (
	NewBranchValues = `{"where":"new-branch","name":"feat/x"}`
	FeatBranch      = "feat/x"
)

type Rig struct {
	t         assertion.Reporter
	root      string
	Repo      *fake.Repo
	Host      *fake.Host
	Git       *provisiongit.Exec
	Worktrees *provisiongit.Worktrees
	Folders   *provisionhost.Folders
	Importer  *provisionhost.Importer
	Names     *provisionhost.Names
	Log       *provisionhost.Recorder
	Service   provision.Service
	Deps      setup.Deps
}

func NewRig(
	t assertion.Reporter,
	repo *fake.Repo,
	root string,
) (r *Rig) {
	t.Helper()
	world := fake.NewHost(root)
	git := &provisiongit.Exec{Exec: repo.Process()}
	r = &Rig{
		t:         t,
		root:      root,
		Repo:      repo,
		Host:      world,
		Git:       git,
		Worktrees: &provisiongit.Worktrees{Git: git},
		Folders:   &provisionhost.Folders{Host: world, Pinned: map[string]string{}},
		Importer:  &provisionhost.Importer{Key: "imported"},
		Names:     &provisionhost.Names{Queue: []string{"aaaa1111", "bbbb2222"}},
		Log:       &provisionhost.Recorder{},
	}
	r.Deps = setup.Deps{
		Git:          git,
		Worktrees:    r.Worktrees,
		ParentStarts: provisiongit.NewHeadStarts(),
		Keys:         provisiongit.NewKeys(),
		Listing:      r.Folders,
		Upserts:      r.Folders,
		Allocator:    r.Folders,
		Operations:   provisionhost.Operations{Host: world},
		Importer:     r.Importer,
		Names:        r.Names,
		Logger:       r.Log,
	}
	r.Service = provision.New(r.Deps)
	return r
}

func (r *Rig) RepoKey() string {
	return provisiongit.RepoPrefix + r.Repo.Dir()
}

func (r *Rig) Call() invocation.Call {
	return invocation.Call{SpaceID: spaceID, FolderKey: r.RepoKey(), PendingThreadID: ThreadID}
}

func (r *Rig) Folder(key string) domainfolder.Folder {
	r.t.Helper()
	folder, found := r.Host.Folders.Find(spaceID, key)
	if !found {
		r.t.Fatalf("no folder %s", key)
	}
	return folder
}

func (r *Rig) Seed(folderSpec spec.Spec) {
	r.t.Helper()
	if err := r.Folders.Upsert(spaceID, folderSpec); err != nil {
		r.t.Fatalf("seed %s: %v", folderSpec.Key, err)
	}
}

func (r *Rig) PlacedBranch() (
	key string,
	path string,
) {
	r.t.Helper()
	path = r.Path("placed.1")
	r.Repo.Git("worktree", "add", "--quiet", "-b", FeatBranch, path)
	key = r.RepoKey() + provisiongit.BranchMark + FeatBranch
	parent := r.RepoKey()
	r.Seed(spec.Spec{
		Key:    key,
		Parent: &parent,
		Path:   &path,
		Style:  style.Style{Font: style.FontText, Label: FeatBranch, TitleFrom: style.TitleFromThread},
		State:  spec.State{Phase: spec.PhaseReady},
	})
	return key, path
}

func (r *Rig) Path(name string) string {
	return filepath.Join(r.root, name)
}

func (r *Rig) Head() string {
	return r.Repo.Git("rev-parse", MainBranch)
}

func (r *Rig) AddCalls() int {
	return len(r.Worktrees.Calls)
}

func (r *Rig) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	return r.Service.Slots()[provision.SlotNewThread](call)
}
