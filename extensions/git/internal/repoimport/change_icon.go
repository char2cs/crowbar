package repoimport

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

const (
	reasonOneIcon       = "choose exactly one icon"
	reasonUnknownSource = "unknown icon source"
	reasonNoAvatar      = "no avatar found for this repository"
)

func (s *Service) ChangeIcon(
	space string,
	key string,
	change IconChange,
) error {
	if change.chosen() != 1 {
		return RefusedError{Reason: reasonOneIcon}
	}
	stored, err := s.repoFolder(space, key)
	if err != nil {
		return err
	}
	icon, err := s.resolveIcon(stored, change)
	if err != nil {
		return err
	}
	spec := stored.Spec
	spec.Style.Icon = icon
	_, err = s.upsert(space, spec, stored.Rev)
	return err
}

func (s *Service) resolveIcon(
	stored store.Stored,
	change IconChange,
) (
	icon string,
	err error,
) {
	switch {
	case change.Icon != nil:
		return *change.Icon, nil
	case len(change.Image) > 0:
		return s.putImage(change.Image)
	case change.Source == SourceForge:
		return s.forgeIcon(stored)
	}
	return "", RefusedError{Reason: reasonUnknownSource}
}

func (s *Service) forgeIcon(stored store.Stored) (
	icon string,
	err error,
) {
	if stored.Spec.Path == nil {
		return "", RefusedError{Reason: reasonNoAvatar}
	}
	image, err := s.deps.Avatars.OwnerImage(*stored.Spec.Path)
	if err != nil {
		return "", fmt.Errorf("repoimport: owner avatar: %w", err)
	}
	if len(image) == 0 {
		return "", RefusedError{Reason: reasonNoAvatar}
	}
	return s.putImage(image)
}

func (s *Service) putImage(image []byte) (
	icon string,
	err error,
) {
	icon, err = s.deps.Icons.PutIcon(image)
	if err != nil {
		return "", fmt.Errorf("repoimport: store icon: %w", err)
	}
	return icon, nil
}
