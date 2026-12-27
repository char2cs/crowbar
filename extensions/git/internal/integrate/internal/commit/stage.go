package commit

import (
	"fmt"
)

func (s *committer) Stage(req Request) error {
	dir, adding, leaving, err := s.selected(req)
	if err != nil {
		return err
	}
	if err = s.session.Deps().Merging.Stage(dir, adding, leaving); err != nil {
		return fmt.Errorf("integrate: stage %s: %w", req.Key, err)
	}
	return nil
}
