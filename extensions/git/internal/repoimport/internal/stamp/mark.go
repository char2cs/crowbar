package stamp

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/setup"
)

func (s *marker) Mark(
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
	_, err := s.creator.Upsert(space, spec, stored.Rev)
	return err
}

func (s *marker) repoIcon(repo string) string {
	for _, source := range []emblem.ImageSource{s.session.Logo, s.session.Deps.Avatars.OwnerImage} {
		if icon := s.storedIcon(repo, source); icon != "" {
			return icon
		}
	}
	return ""
}

func (s *marker) storedIcon(
	repo string,
	source emblem.ImageSource,
) string {
	image, err := source(repo)
	if err != nil {
		s.session.Deps.Logger.Warn(fmt.Sprintf("repoimport: icon source for %s: %v", repo, err))
		return ""
	}
	if len(image) == 0 {
		return ""
	}
	reference, err := s.session.Deps.Icons.PutIcon(image)
	if err != nil {
		s.session.Deps.Logger.Warn(fmt.Sprintf("repoimport: store icon for %s: %v", repo, err))
		return ""
	}
	return reference
}

type marker struct {
	session *setup.Session
	creator mint.Creator
}

func New(
	session *setup.Session,
	creator mint.Creator,
) Marker {
	return &marker{session: session, creator: creator}
}
