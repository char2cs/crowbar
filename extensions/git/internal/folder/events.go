package folder

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const (
	eventSpaceOpened       = "space.opened"
	eventExtensionActive   = "extension.activated"
	eventPermissionGranted = "permission.granted"
	eventFsChanged         = "fs.changed"
	eventSettingChanged    = "setting.changed"
)

func (s *reconciliation) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		eventSpaceOpened:       s.reopened,
		eventExtensionActive:   s.reopened,
		eventPermissionGranted: s.reopened,
		eventFsChanged:         s.signalled,
		eventSettingChanged:    s.configured,
	}
}

func (s *reconciliation) reopened(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" {
		return problem.Invalid("event carries no space")
	}
	return errors.Join(s.Reconcile(call.SpaceID), s.refreshRepos(call.SpaceID))
}

func (s *reconciliation) configured(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" {
		return problem.Invalid("event carries no space")
	}
	return s.refreshRepos(call.SpaceID)
}

func (s *reconciliation) signalled(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.SpaceID == "" || call.FolderKey == "" {
		return problem.Invalid("event carries no space or folder")
	}
	return s.Refresh(call.SpaceID, call.FolderKey)
}

func (s *reconciliation) refreshRepos(space string) error {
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
