package stamp

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
)

func (s *Marker) Mark(
	space string,
	stored folder.Stored,
	top string,
) error {
	if stored.Spec.Style.Icon != "" {
		return nil
	}
	icon := s.repoIcon(top)
	if icon == "" {
		return nil
	}
	spec := stored.Spec
	spec.Style.Icon = icon
	_, err := s.Upsert(space, spec, stored.Rev)
	return err
}

func (s *Marker) repoIcon(repo string) string {
	for _, source := range []emblem.ImageSource{s.Logo, s.Deps.Avatars.OwnerImage} {
		if icon := s.storedIcon(repo, source); icon != "" {
			return icon
		}
	}
	return ""
}

func (s *Marker) storedIcon(
	repo string,
	source emblem.ImageSource,
) string {
	image, err := source(repo)
	if err != nil {
		s.Deps.Logger.Warn(fmt.Sprintf("repoimport: icon source for %s: %v", repo, err))
		return ""
	}
	if len(image) == 0 {
		return ""
	}
	reference, err := s.Deps.Icons.PutIcon(image)
	if err != nil {
		s.Deps.Logger.Warn(fmt.Sprintf("repoimport: store icon for %s: %v", repo, err))
		return ""
	}
	return reference
}
