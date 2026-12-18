package repoimport

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/store"
)

func (s *Service) mark(
	space string,
	stored store.Stored,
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
	_, err := s.upsert(space, spec, stored.Rev)
	return err
}

func (s *Service) repoIcon(repo string) string {
	for _, source := range []imageSource{s.logo, s.deps.Avatars.OwnerImage} {
		if icon := s.storedIcon(repo, source); icon != "" {
			return icon
		}
	}
	return ""
}

func (s *Service) storedIcon(
	repo string,
	source imageSource,
) string {
	image, err := source(repo)
	if err != nil {
		s.deps.Logger.Warn(fmt.Sprintf("repoimport: icon source for %s: %v", repo, err))
		return ""
	}
	if len(image) == 0 {
		return ""
	}
	reference, err := s.deps.Icons.PutIcon(image)
	if err != nil {
		s.deps.Logger.Warn(fmt.Sprintf("repoimport: store icon for %s: %v", repo, err))
		return ""
	}
	return reference
}
