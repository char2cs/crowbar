package rig

import (
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/host"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/rig/vcs"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/spec"
)

const (
	spaceID    = "space-1"
	ThreadID   = "thread-1"
	MainBranch = "main"
)

type Rig struct {
	t         Failer
	root      string
	Repo      *fake.Repo
	Host      *fake.Host
	Git       *vcs.Exec
	Worktrees *vcs.Worktrees
	Folders   *host.Folders
	Importer  *host.Importer
	Names     *host.Names
	Log       *host.Recorder
	Service   provision.Service
}

func NewRig(
	t Failer,
	repo *fake.Repo,
	root string,
) (r *Rig) {
	t.Helper()
	world := fake.NewHost(root)
	git := &vcs.Exec{Exec: repo.Process()}
	r = &Rig{
		t:         t,
		root:      root,
		Repo:      repo,
		Host:      world,
		Git:       git,
		Worktrees: &vcs.Worktrees{Git: git},
		Folders:   &host.Folders{Host: world, Pinned: map[string]string{}},
		Importer:  &host.Importer{Key: "imported"},
		Names:     &host.Names{Queue: []string{"aaaa1111", "bbbb2222"}},
		Log:       &host.Recorder{},
	}
	r.Service = provision.New(setup.Deps{
		Git:          git,
		Worktrees:    r.Worktrees,
		ParentStarts: vcs.NewHeadStarts(),
		Keys:         vcs.NewKeys(),
		Listing:      r.Folders,
		Upserts:      r.Folders,
		Allocator:    r.Folders,
		Operations:   host.Operations{Host: world},
		Importer:     r.Importer,
		Names:        r.Names,
		Logger:       r.Log,
	})
	return r
}

func (r *Rig) RepoKey() string {
	return vcs.RepoPrefix + r.Repo.Dir()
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

func (r *Rig) Seed(spec spec.Spec) {
	r.t.Helper()
	if err := r.Folders.Upsert(spaceID, spec); err != nil {
		r.t.Fatalf("seed %s: %v", spec.Key, err)
	}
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

const (
	NewBranchValues = `{"where":"new-branch","name":"feat/x"}`
	FeatBranch      = "feat/x"
)

func (r *Rig) NewThread(
	call invocation.Call,
	raw string,
) (
	result answer.ActionResult,
	err error,
) {
	return r.Service.Actions()[preview.SubmitAction](call, raw)
}

func (r *Rig) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	return r.Service.Slots()[provision.SlotNewThread](call)
}
