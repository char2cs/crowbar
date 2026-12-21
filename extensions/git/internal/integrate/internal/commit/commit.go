package commit

import (
	"fmt"

	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/lifecycle"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
)

const (
	Kind                = "git.commit"
	commitLockedRefusal = "workspace locked"
)

func (s *committer) Commit(req Request) error {
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return err
	}
	folder, found := all.Find(req.Key)
	if !found || folder.Path == "" {
		return refuse.Error{Reason: refuse.NoBranchRefusal}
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

func New(session *lifecycle.Session) Runner {
	return &committer{session: session}
}
