package craft

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
)

func (s *Builder) ParentAt(dir string) (
	parent lineage.Parent,
	err error,
) {
	branch, err := s.BranchAt(dir)
	if err != nil {
		return lineage.Parent{}, err
	}
	return lineage.Parent{Branch: branch, Worktree: dir}, nil
}
