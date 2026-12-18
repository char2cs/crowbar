package discard

import (
	"github.com/char2cs/crowbar/extensions/git/internal/discard"
	"github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
)

type risks struct {
	merge Merge
}

func (r risks) Assess(query discard.RiskQuery) (
	risk discard.Risk,
	err error,
) {
	removal := audit.RemovalPlain
	if query.Forced {
		removal = audit.RemovalForced
	}
	found, err := r.merge.WorkAtRisk(audit.RiskRequest{
		Repo:       query.Repo,
		Worktree:   query.Worktree,
		Removal:    removal,
		DropBranch: query.DropBranch,
	})
	if err != nil {
		return discard.Risk{}, err
	}
	return discard.Risk{UncommittedFiles: found.UncommittedFiles, UnmergedCommits: found.UnmergedCommits}, nil
}
