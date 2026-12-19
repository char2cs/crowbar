package rig

import (
	"path/filepath"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/slot"
	"github.com/char2cs/crowbar/extensions/git/internal/provision"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/spec"
)

const (
	spaceID      = "space-1"
	ThreadID     = "thread-1"
	gitTemplate  = "git"
	MainBranch   = "main"
	RepoPrefix   = "repo:"
	WorktreeMark = "/wt:"
	BranchMark   = "/branch:"
)

type Rig struct {
	t         Failer
	root      string
	Repo      *fake.Repo
	Host      *fake.Host
	Git       *ExecGit
	Worktrees *gitWorktrees
	Folders   *hostFolders
	Importer  *recordingImporter
	Names     *sequenceNames
	Log       *recorder
	Service   provision.Service
}

func NewRig(
	t Failer,
	repo *fake.Repo,
	root string,
) (r *Rig) {
	t.Helper()
	host := fake.NewHost(root)
	git := &ExecGit{Exec: repo.Process()}
	r = &Rig{
		t:         t,
		root:      root,
		Repo:      repo,
		Host:      host,
		Git:       git,
		Worktrees: &gitWorktrees{Git: git},
		Folders:   &hostFolders{Host: host, Pinned: map[string]string{}},
		Importer:  &recordingImporter{Key: "imported"},
		Names:     &sequenceNames{Queue: []string{"aaaa1111", "bbbb2222"}},
		Log:       &recorder{},
	}
	r.Service = provision.New(setup.Deps{
		Git:          git,
		Worktrees:    r.Worktrees,
		ParentStarts: headStarts{},
		Keys:         TestKeys{},
		Listing:      r.Folders,
		Upserts:      r.Folders,
		Allocator:    r.Folders,
		Operations:   hostOperations{Host: host},
		Importer:     r.Importer,
		Names:        r.Names,
		Logger:       r.Log,
	})
	return r
}

func (r *Rig) RepoKey() string {
	return RepoPrefix + r.Repo.Dir()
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
	return r.Service.Actions()[provision.ActionNewThread](call, raw)
}

func (r *Rig) Slot(call invocation.Call) (
	items []slot.Item,
	err error,
) {
	return r.Service.Slots()[provision.SlotNewThread](call)
}
