package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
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

type rig struct {
	host    *fake.Host
	service lock.Service
}

func New(t Reporter) Rig {
	t.Helper()
	host := fake.NewHost(t.TempDir())
	service := lock.New(lock.Deps{
		Store:       adapter.NewStorage(host.Storage),
		Badges:      adapter.NewBadges(host.Decorations),
		Actions:     adapter.NewActions(host.Decorations),
		Constraints: adapter.NewConstraints(host.Constraints),
	})
	return &rig{host: host, service: service}
}

func (r *rig) Host() *fake.Host {
	return r.host
}

func (r *rig) Service() lock.Service {
	return r.service
}

func (r *rig) Badges() []decoration.Decoration {
	return r.host.Decorations.Get(adapter.FolderTarget(FolderID), adapter.BadgesSurface)
}

func (r *rig) ActionIDs() (ids []string) {
	for _, shown := range r.host.Decorations.Get(adapter.FolderTarget(FolderID), adapter.ActionsSurface) {
		for _, action := range shown.Actions {
			ids = append(ids, action.ID)
		}
	}
	return ids
}

func (r *rig) Rules() []constraint.Constraint {
	return r.host.Constraints.Rules(adapter.FolderTarget(FolderID))
}

func (r *rig) Stored() string {
	entry, _, _ := r.host.Storage.Get("locks/" + OwnerKey)
	return string(entry.Value)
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
