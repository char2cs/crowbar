package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/rig/view"
	keeper "github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

const (
	OwnerKey = "owner-1"
	FolderID = "folder-1"
)

type Rig interface {
	view.Wiring
	view.Shown
	view.Recorded
}

func New(t Reporter) Rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	service := lock.New(keeper.Deps{
		Store:       adapter.NewStorage(host.Storage),
		Badges:      adapter.NewBadges(host.Decorations),
		Actions:     adapter.NewActions(host.Decorations),
		Constraints: adapter.NewConstraints(host.Constraints),
	})
	return &fakeRig{host: host, service: service}
}

func Worktree() site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: scope.KindWorktree}
}

func OfKind(kind scope.Kind) site.Folder {
	return site.Folder{ID: FolderID, Owner: OwnerKey, Kind: kind}
}

func Protect(service lock.Service) error {
	return service.SyncProtected(Worktree())
}

func Unlock(service lock.Service) error {
	return service.Unlock(Worktree())
}

const (
	WorktreeKey   = "repo:/work/app/wt:/work/app-wt"
	RepoFolderKey = "repo:/work/app"
	BranchFolder  = "repo:/work/app/branch:feature"
)

func Invoke(
	t Reporter,
	r Rig,
	id string,
	call invocation.Call,
) error {
	t.Helper()
	route, found := r.Service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	_, err := route(call, "")
	return err
}

func ReparentRule() constraint.Constraint {
	then := "git.reparent"
	return constraint.Constraint{On: "move", Effect: "run", Then: &then}
}

func DenyRule() constraint.Constraint {
	return constraint.Constraint{On: "file-write", Effect: "deny", Reason: "Read-only: this branch is locked"}
}

func LockBadge() []decoration.Decoration {
	icon := "lock-fill"
	return []decoration.Decoration{{Badge: &decoration.Badge{Icon: &icon, Lead: true}}}
}
