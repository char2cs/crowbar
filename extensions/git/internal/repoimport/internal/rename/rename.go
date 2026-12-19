package rename

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locate"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/mint"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

const (
	reasonEmptyName = "a repository needs a name"
)

func (s *renamer) Rename(
	space string,
	key string,
	name string,
) error {
	label := strings.TrimSpace(name)
	if label == "" {
		return reject.RefusedError{Reason: reasonEmptyName}
	}
	stored, err := s.locator.RepoFolder(space, key)
	if err != nil {
		return err
	}
	spec := stored.Spec
	spec.Style.Label = label
	_, err = s.creator.Upsert(space, spec, stored.Rev)
	return err
}

type renamer struct {
	locator locate.Locator
	creator mint.Creator
}

func New(
	locator locate.Locator,
	creator mint.Creator,
) Renamer {
	return &renamer{locator: locator, creator: creator}
}
