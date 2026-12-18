package folder

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	eventSpaceOpened       = "space.opened"
	eventExtensionActive   = "extension.activated"
	eventPermissionGranted = "permission.granted"
	eventFsChanged         = "fs.changed"
)

func (s *Service) Events() map[string]guest.EventFunc {
	return map[string]guest.EventFunc{
		eventSpaceOpened:       s.reopened,
		eventExtensionActive:   s.reopened,
		eventPermissionGranted: s.reopened,
		eventFsChanged:         s.signalled,
	}
}

func (s *Service) reopened(
	call guest.Call,
	_ guest.Event,
) error {
	if call.SpaceID == "" {
		return guest.Invalid("event carries no space")
	}
	return errors.Join(s.Reconcile(call.SpaceID), s.refreshRepos(call.SpaceID))
}

func (s *Service) signalled(
	call guest.Call,
	_ guest.Event,
) error {
	if call.SpaceID == "" || call.FolderKey == "" {
		return guest.Invalid("event carries no space or folder")
	}
	return s.Refresh(call.SpaceID, call.FolderKey)
}

func (s *Service) refreshRepos(space string) error {
	members, err := s.members(space)
	if err != nil {
		return err
	}
	var failures []error
	for _, repo := range membersOf(members, owner.KindRepo) {
		failures = append(failures, s.Refresh(space, repo.Spec.Key))
	}
	return errors.Join(failures...)
}
