package swap

import (
	"fmt"

	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/reject"
)

const (
	reasonOneIcon       = "choose exactly one icon"
	reasonUnknownSource = "unknown icon source"
	reasonNoAvatar      = "no avatar found for this repository"
)

func (s *IconChanger) ChangeIcon(
	space string,
	key string,
	change emblem.IconChange,
) error {
	if change.Chosen() != 1 {
		return reject.RefusedError{Reason: reasonOneIcon}
	}
	stored, err := s.RepoFolder(space, key)
	if err != nil {
		return err
	}
	icon, err := s.resolveIcon(stored, change)
	if err != nil {
		return err
	}
	spec := stored.Spec
	spec.Style.Icon = icon
	_, err = s.Upsert(space, spec, stored.Rev)
	return err
}

func (s *IconChanger) resolveIcon(
	stored domainstore.Stored,
	change emblem.IconChange,
) (
	icon string,
	err error,
) {
	switch {
	case change.Icon != nil:
		return *change.Icon, nil
	case len(change.Image) > 0:
		return s.putImage(change.Image)
	case change.Source == emblem.SourceForge:
		return s.forgeIcon(stored)
	}
	return "", reject.RefusedError{Reason: reasonUnknownSource}
}

func (s *IconChanger) forgeIcon(stored domainstore.Stored) (
	icon string,
	err error,
) {
	if stored.Spec.Path == nil {
		return "", reject.RefusedError{Reason: reasonNoAvatar}
	}
	image, err := s.Deps.Avatars.OwnerImage(*stored.Spec.Path)
	if err != nil {
		return "", fmt.Errorf("repoimport: owner avatar: %w", err)
	}
	if len(image) == 0 {
		return "", reject.RefusedError{Reason: reasonNoAvatar}
	}
	return s.putImage(image)
}

func (s *IconChanger) putImage(image []byte) (
	icon string,
	err error,
) {
	icon, err = s.Deps.Icons.PutIcon(image)
	if err != nil {
		return "", fmt.Errorf("repoimport: store icon: %w", err)
	}
	return icon, nil
}
