package adopt

import (
	"errors"

	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/guard"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/stamp"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/store"
)

func (s *completer) Finish(
	space locale.Space,
	stored domainstore.Entry,
	top string,
) error {
	stored, err := s.creator.Mint(space.ID, stored)
	if err != nil {
		return err
	}
	failures := []error{s.marker.Mark(space.ID, stored, top)}
	failures = append(failures, s.protector.Provision(space, top))
	failures = append(failures, s.reconciler.ReconcileRepo(space.ID, stored.Spec.Key))
	failures = append(failures, s.reconciler.Refresh(space.ID, stored.Spec.Key))
	return errors.Join(failures...)
}

type completer struct {
	creator    mint.Creator
	marker     stamp.Marker
	protector  guard.Protector
	reconciler store.Reconciler
}

func NewFinisher(
	creator mint.Creator,
	marker stamp.Marker,
	protector guard.Protector,
	reconciler store.Reconciler,
) Finisher {
	return &completer{creator: creator, marker: marker, protector: protector, reconciler: reconciler}
}
