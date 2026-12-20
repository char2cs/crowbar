package stamp

import (
	"fmt"

	domainstore "github.com/char2cs/crowbar/extensions/git/internal/folder/store"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/emblem"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/store"
)

func (s *stamper) Mark(
	space string,
	stored domainstore.Entry,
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

func (s *stamper) repoIcon(repo string) string {
	for _, source := range s.sources {
		if icon := s.storedIcon(repo, source); icon != "" {
			return icon
		}
	}
	return ""
}

func (s *stamper) storedIcon(
	repo string,
	source emblem.ImageSource,
) string {
	image, err := source(repo)
	if err != nil {
		s.logger.Warn(fmt.Sprintf("repoimport: icon source for %s: %v", repo, err))
		return ""
	}
	if len(image) == 0 {
		return ""
	}
	reference, err := s.icons.PutIcon(image)
	if err != nil {
		s.logger.Warn(fmt.Sprintf("repoimport: store icon for %s: %v", repo, err))
		return ""
	}
	return reference
}

type stamper struct {
	sources []emblem.ImageSource
	icons   emblem.Icons
	logger  store.Logger
	creator mint.Creator
}

func New(
	sources []emblem.ImageSource,
	icons emblem.Icons,
	logger store.Logger,
	creator mint.Creator,
) Marker {
	return &stamper{sources: sources, icons: icons, logger: logger, creator: creator}
}
