package lockhost

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/decoration"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/keeper"
	"github.com/char2cs/crowbar/extensions/git/tests/assertion"
)

type Rig interface {
	Host() *Host
	Service() lock.Service
	Badges() []decoration.Decoration
	Rules() []constraint.Constraint
	Stored() string
}

type fakeRig struct {
	host    *Host
	service lock.Service
}

func New(t assertion.Reporter) Rig {
	t.Helper()
	host := NewHost("/lockhost")
	service := lock.New(keeper.Deps{
		Store:       NewStorage(host.Storage),
		Badges:      NewBadges(host.Decorations),
		Constraints: NewConstraints(host.Constraints),
	}, placedRows{}, placedRows{})
	return &fakeRig{host: host, service: service}
}

func (r *fakeRig) Host() *Host {
	return r.host
}

func (r *fakeRig) Service() lock.Service {
	return r.service
}

func (r *fakeRig) Badges() []decoration.Decoration {
	return r.host.Decorations.Get(FolderTarget(FolderID), BadgesSurface)
}

func (r *fakeRig) Rules() []constraint.Constraint {
	return r.host.Constraints.Rules(FolderTarget(FolderID))
}

func (r *fakeRig) Stored() string {
	entry, _, err := r.host.Storage.Get("locks/" + OwnerKey)
	if err != nil {
		return err.Error()
	}
	return string(entry.Value)
}

func Invoke(
	t assertion.Reporter,
	r Rig,
	id string,
	invoked invocation.Call,
) error {
	t.Helper()
	route, found := r.Service().Actions()[id]
	if !found {
		t.Fatalf("no route %q", id)
	}
	_, err := route(invoked, "")
	return err
}
