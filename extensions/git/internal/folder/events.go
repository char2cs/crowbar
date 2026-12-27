package folder

import (
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/errand"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	eventSpaceOpened       = "space.opened"
	eventExtensionActive   = "extension.activated"
	eventPermissionGranted = "permission.granted"
	eventSettingChanged    = "setting.changed"
)

func (s *reconciliation) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		eventSpaceOpened:       s.everyRow,
		eventExtensionActive:   s.everyRow,
		eventPermissionGranted: s.everyRow,
		eventSettingChanged:    s.everyRow,
		errand.Look:            s.signalled,
	}
}

func (s *reconciliation) everyRow(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" {
		return problem.Invalid("event carries no space")
	}
	members, err := s.members(call.SpaceID)
	if err != nil {
		return err
	}
	return s.handOver(call.SpaceID, members)
}

func (s *reconciliation) signalled(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" || call.FolderKey == "" {
		return problem.Invalid("event carries no space or folder")
	}
	return s.look(call.SpaceID, call.FolderKey)
}

func (s *reconciliation) Revisit(
	space string,
	key string,
) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	source, found := find(members, key)
	if !found {
		return nil
	}
	return s.handOver(space, append(treeOf(members, source), source))
}

func (s *reconciliation) handOver(
	space string,
	members []owner.Member,
) error {
	keys := make([]string, 0, len(members))
	for _, repository := range membersOf(members, owner.KindRepo) {
		keys = append(keys, repository.Spec.Key)
	}
	for _, m := range members {
		if !slices.Contains(keys, m.Spec.Key) {
			keys = append(keys, m.Spec.Key)
		}
	}
	return s.spread(space, keys)
}

func (s *reconciliation) spread(
	space string,
	keys []string,
) error {
	if err := s.deps.Errands.Spread(errand.Look, space, keys); err != nil {
		return fmt.Errorf("folder: hand over the rows of %s: %w", space, err)
	}
	return nil
}
