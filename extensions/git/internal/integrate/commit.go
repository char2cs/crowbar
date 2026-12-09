package integrate

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

const commitLockedRefusal = "workspace locked"

func (s *Service) Commit(req CommitRequest) error {
	all, err := s.tree(req.Space)
	if err != nil {
		return err
	}
	folder, found := all.find(req.Key)
	if !found || folder.Path == "" {
		return RefusedError{Reason: noBranchRefusal}
	}
	if folder.Locked {
		return RefusedError{Reason: commitLockedRefusal}
	}
	err = s.deps.Merging.Commit(merge.CommitRequest{
		Dir:     folder.Path,
		Chosen:  req.Chosen,
		Staged:  req.Staged,
		Subject: req.Subject,
		Body:    req.Body,
	})
	if err != nil {
		return fmt.Errorf("integrate: commit %s: %w", req.Key, err)
	}
	return nil
}
