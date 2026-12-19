package swap

import (
	"fmt"

	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

const (
	reasonOneIcon       = "choose exactly one icon"
	reasonUnknownSource = "unknown icon source"
	reasonNoAvatar      = "no avatar found for this repository"
)

func (s *iconChanger) ChangeIcon(
	space string,
	key string,
	change emblem.IconChange,
) error {
	if change.Chosen() != 1 {
		return reject.RefusedError{Reason: reasonOneIcon}
	}
	stored, err := s.locator.RepoFolder(space, key)
	if err != nil {
		return err
	}
	icon, err := s.resolveIcon(stored, change)
	if err != nil {
		return err
	}
	spec := stored.Spec
	spec.Style.Icon = icon
	_, err = s.creator.Upsert(space, spec, stored.Rev)
	return err
}

func (s *iconChanger) resolveIcon(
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

func (s *iconChanger) forgeIcon(stored domainstore.Stored) (
	icon string,
	err error,
) {
	if stored.Spec.Path == nil {
		return "", reject.RefusedError{Reason: reasonNoAvatar}
	}
	image, err := s.avatars.OwnerImage(*stored.Spec.Path)
	if err != nil {
		return "", fmt.Errorf("repoimport: owner avatar: %w", err)
	}
	if len(image) == 0 {
		return "", reject.RefusedError{Reason: reasonNoAvatar}
	}
	return s.putImage(image)
}

func (s *iconChanger) putImage(image []byte) (
	icon string,
	err error,
) {
	icon, err = s.icons.PutIcon(image)
	if err != nil {
		return "", fmt.Errorf("repoimport: store icon: %w", err)
	}
	return icon, nil
}

type iconChanger struct {
	avatars port.Avatars
	icons   emblem.Icons
	locator locate.Locator
	creator mint.Creator
}

func New(
	avatars port.Avatars,
	icons emblem.Icons,
	locator locate.Locator,
	creator mint.Creator,
) IconChanger {
	return &iconChanger{avatars: avatars, icons: icons, locator: locator, creator: creator}
}
