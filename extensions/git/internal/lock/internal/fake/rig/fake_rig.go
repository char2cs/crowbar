package rig

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/fake/adapter"
)

type fakeRig struct {
	host    *fake.Host
	service lock.Service
}

func (r *fakeRig) Host() *fake.Host {
	return r.host
}

func (r *fakeRig) Service() lock.Service {
	return r.service
}

func (r *fakeRig) Badges() []decoration.Decoration {
	return r.host.Decorations.Get(adapter.FolderTarget(FolderID), adapter.BadgesSurface)
}

func (r *fakeRig) ActionIDs() (ids []string) {
	for _, shown := range r.host.Decorations.Get(adapter.FolderTarget(FolderID), adapter.ActionsSurface) {
		for _, action := range shown.Actions {
			ids = append(ids, action.ID)
		}
	}
	return ids
}

func (r *fakeRig) Rules() []constraint.Constraint {
	return r.host.Constraints.Rules(adapter.FolderTarget(FolderID))
}

func (r *fakeRig) Stored() string {
	entry, _, _ := r.host.Storage.Get("locks/" + OwnerKey)
	return string(entry.Value)
}
