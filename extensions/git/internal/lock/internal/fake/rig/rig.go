package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
	keeper "github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
)

const (
	OwnerKey = "owner-1"
	FolderID = "folder-1"
)

type Rig interface {
	Host() *fake.Host
	Service() lock.Service
	Badges() []decoration.Decoration
	ActionIDs() []string
	Rules() []constraint.Constraint
	Stored() string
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
