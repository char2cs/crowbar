package repoimport

import "strings"

const (
	reasonEmptyName = "a repository needs a name"
	reasonNoRepo    = "no such repository in this Space"
)

func (s *Service) Rename(
	space string,
	key string,
	name string,
) error {
	label := strings.TrimSpace(name)
	if label == "" {
		return RefusedError{Reason: reasonEmptyName}
	}
	stored, err := s.repoFolder(space, key)
	if err != nil {
		return err
	}
	spec := stored.Spec
	spec.Style.Label = label
	_, err = s.upsert(space, spec, stored.Rev)
	return err
}
