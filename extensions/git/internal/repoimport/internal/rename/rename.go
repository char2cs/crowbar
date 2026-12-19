package rename

import (
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/reject"
)

const (
	reasonEmptyName = "a repository needs a name"
)

func (s *Renamer) Rename(
	space string,
	key string,
	name string,
) error {
	label := strings.TrimSpace(name)
	if label == "" {
		return reject.RefusedError{Reason: reasonEmptyName}
	}
	stored, err := s.RepoFolder(space, key)
	if err != nil {
		return err
	}
	spec := stored.Spec
	spec.Style.Label = label
	_, err = s.Upsert(space, spec, stored.Rev)
	return err
}
