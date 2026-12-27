package commit

import (
	"fmt"

	save "github.com/char2cs/crowbar/extensions/git/internal/merge/save"

	"github.com/char2cs/crowbar/extensions/git/internal/integrate/internal/selection"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/refuse"
	"github.com/char2cs/crowbar/extensions/git/internal/integrate/run"
)

const (
	Kind                = "git.commit"
	StageKind           = "git.stage"
	commitLockedRefusal = "workspace locked"
)

func (s *committer) Commit(req Request) error {
	dir, adding, leaving, err := s.selected(req)
	if err != nil {
		return err
	}
	err = s.session.Deps().Merging.Commit(save.CommitRequest{
		Dir:     dir,
		Chosen:  adding,
		Leaving: leaving,
		Subject: req.Subject,
		Body:    req.Body,
	})
	if err != nil {
		return fmt.Errorf("integrate: commit %s: %w", req.Key, err)
	}
	return nil
}

func (s *committer) selected(req Request) (
	dir string,
	adding []string,
	leaving []string,
	err error,
) {
	all, err := s.session.Tree(req.Space)
	if err != nil {
		return "", nil, nil, err
	}
	folder, found := all.Find(req.Key)
	if !found || folder.Path == "" {
		return "", nil, nil, refuse.Error{Reason: refuse.NoBranchRefusal}
	}
	if folder.Locked {
		return "", nil, nil, refuse.LockedError{Reason: commitLockedRefusal}
	}
	adding, err = selection.Adding(s.session.Deps().Git, folder.Path, req.Chosen)
	if err != nil {
		return "", nil, nil, fmt.Errorf("integrate: stage %s: %w", req.Key, err)
	}
	leaving, err = selection.Leaving(s.session.Deps().Git, folder.Path, req.Skipped)
	if err != nil {
		return "", nil, nil, fmt.Errorf("integrate: leave out of %s: %w", req.Key, err)
	}
	return folder.Path, adding, leaving, nil
}

func New(session run.Session) Runner {
	return &committer{session: session}
}
