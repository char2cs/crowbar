package risk

import (
	domainrisk "github.com/char2cs/crowbar/extensions/git/internal/discard/risk"
	audit "github.com/char2cs/crowbar/extensions/git/internal/merge/audit"
)

type Adapter struct {
	Merge Merge
}

func (r Adapter) Assess(query domainrisk.Query) (
	risk domainrisk.Risk,
	err error,
) {
	removal := audit.RemovalPlain
	if query.Forced {
		removal = audit.RemovalForced
	}
	found, err := r.Merge.WorkAtRisk(audit.RiskRequest{
		Repo:       query.Repo,
		Worktree:   query.Worktree,
		Removal:    removal,
		DropBranch: query.DropBranch,
	})
	if err != nil {
		return domainrisk.Risk{}, err
	}
	return domainrisk.Risk{UncommittedFiles: found.UncommittedFiles, UnmergedCommits: found.UnmergedCommits}, nil
}
