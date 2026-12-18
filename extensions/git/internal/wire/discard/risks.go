package discard

import (
	discardrisk "github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	"github.com/char2cs/crowbar/extensions/git/internal/merge"
)

type risks struct {
	merge Merge
}

func (r risks) Assess(query discardrisk.RiskQuery) (
	risk discardrisk.Risk,
	err error,
) {
	removal := merge.RemovalPlain
	if query.Forced {
		removal = merge.RemovalForced
	}
	found, err := r.merge.WorkAtRisk(merge.RiskRequest{
		Repo:       query.Repo,
		Worktree:   query.Worktree,
		Removal:    removal,
		DropBranch: query.DropBranch,
	})
	if err != nil {
		return discardrisk.Risk{}, err
	}
	return discardrisk.Risk{UncommittedFiles: found.UncommittedFiles, UnmergedCommits: found.UnmergedCommits}, nil
}
