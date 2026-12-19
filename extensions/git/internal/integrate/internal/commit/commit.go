package commit

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/combine"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/save"
)

const commitLockedRefusal = "workspace locked"

func (s *Committer) Commit(req Request) error {
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return err
	}
	folder, found := all.Find(req.Key)
	if !found || folder.Path == "" {
		return refuse.RefusedError{Reason: combine.NoBranchRefusal}
	}
	if folder.Locked {
		return refuse.LockedError{Reason: commitLockedRefusal}
	}
	err = s.session.Deps().Merging.Commit(save.CommitRequest{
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
