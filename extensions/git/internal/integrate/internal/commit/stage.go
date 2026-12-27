package commit

import (
	"fmt"
)

func (s *committer) Stage(req Request) error {
	dir, adding, err := s.adding(req)
	if err != nil {
		return err
	}
	if err = s.session.Deps().Merging.Stage(dir, adding); err != nil {
		return fmt.Errorf("integrate: stage %s: %w", req.Key, err)
	}
	return nil
}
