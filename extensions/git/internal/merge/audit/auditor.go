package audit

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

type auditor struct {
	session Session
}

func New(session Session) Probe {
	return auditor{session: session}
}

const (
	headRef     = "HEAD"
	localPrefix = "refs/heads/"
	excludeFlag = "--exclude="
)

func (m auditor) WorkAtRisk(req RiskRequest) (
	risk Risk,
	err error,
) {
	live, err := m.checkedOut(req.Worktree)
	if err != nil {
		return Risk{}, fmt.Errorf("work at risk: checkout: %w", err)
	}
	if live && req.Removal == RemovalForced {
		risk.UncommittedFiles, err = m.uncommittedFiles(req.Worktree)
		if err != nil {
			return Risk{}, fmt.Errorf("work at risk: uncommitted: %w", err)
		}
	}
	dir, tips := req.Repo, []string(nil)
	if live {
		dir, tips = req.Worktree, append(tips, headRef)
	}
	if req.DropBranch != "" {
		tips = append(tips, localPrefix+req.DropBranch)
	}
	if len(tips) == 0 {
		return risk, nil
	}
	risk.UnmergedCommits, err = m.unmergedCommits(dir, tips, req.DropBranch)
	if err != nil {
		return Risk{}, fmt.Errorf("work at risk: unmerged commits: %w", err)
	}
	return risk, nil
}

func (m auditor) checkedOut(worktree string) (
	found bool,
	err error,
) {
	if worktree == "" {
		return false, nil
	}
	return m.session.Found(filepath.Join(worktree, ".git"))
}

func (m auditor) uncommittedFiles(dir string) (
	count int,
	err error,
) {
	result, err := m.session.Run(dir, "status", "--porcelain", "--untracked-files=all")
	if err != nil {
		return 0, err
	}
	if err = cli.RequireSuccess("status", result); err != nil {
		return 0, err
	}
	for line := range strings.SplitSeq(result.Stdout, "\n") {
		if line != "" {
			count++
		}
	}
	return count, nil
}

func (m auditor) unmergedCommits(
	dir string,
	tips []string,
	dropBranch string,
) (
	count int,
	err error,
) {
	args := append([]string{"rev-list", "--count", "--ignore-missing"}, tips...)
	args = append(args, "--not")
	if dropBranch != "" {
		args = append(args, excludeFlag+dropBranch)
	}
	args = append(args, "--branches", "--remotes", "--tags")
	result, err := m.session.Run(dir, args...)
	if err != nil {
		return 0, err
	}
	if err = cli.RequireSuccess("rev-list --count", result); err != nil {
		return 0, err
	}
	count, err = strconv.Atoi(strings.TrimSpace(result.Stdout))
	if err != nil {
		return 0, fmt.Errorf("rev-list --count: unreadable count %q: %w", result.Stdout, err)
	}
	return count, nil
}
