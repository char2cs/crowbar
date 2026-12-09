package worktree

import (
	"errors"
	"fmt"
)

func (s *Service) AddBranch(
	repo string,
	path string,
	branch string,
	start string,
) (
	added Added,
	err error,
) {
	sha, err := s.revParse(repo, start)
	if err != nil {
		return Added{}, fmt.Errorf("worktree: add branch: resolve start: %w", err)
	}
	_, err = s.require("worktree add branch", repo, 0, "worktree", "add", path, "-b", branch, sha)
	if err != nil {
		return Added{}, classifyTaken(branch, err)
	}
	return Added{StartSha: sha, CreatedBranch: true}, nil
}

func classifyTaken(
	branch string,
	err error,
) error {
	var gitErr *GitError
	if errors.As(err, &gitErr) && gitErr.isBranchTaken() {
		return &BranchExistsError{Branch: branch, Cause: err}
	}
	return err
}
