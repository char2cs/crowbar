package audit

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree/checkout"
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
	gitDirLabel = "gitdir: "
)

func (m auditor) WorkAtRisk(req RiskRequest) (
	risk Risk,
	err error,
) {
	if found, statErr := m.session.Found(req.Repo); statErr == nil && !found {
		return Risk{}, nil
	}
	live, err := m.checkedOut(req.Repo, req.Worktree)
	if err != nil {
		return Risk{}, fmt.Errorf("work at risk: checkout: %w", err)
	}
	if live {
		risk.UncommittedFiles, live, err = m.working(req)
	}
	if err != nil {
		return Risk{}, fmt.Errorf("work at risk: uncommitted: %w", err)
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

func (m auditor) checkedOut(
	repo string,
	worktree string,
) (
	found bool,
	err error,
) {
	if worktree == "" {
		return false, nil
	}
	found, err = m.session.Found(filepath.Join(worktree, ".git"))
	if err == nil {
		return found, nil
	}
	registered, listErr := m.registered(repo, worktree)
	if listErr != nil || registered {
		return false, errors.Join(err, listErr)
	}
	return false, nil
}

func (m auditor) working(req RiskRequest) (
	count int,
	live bool,
	err error,
) {
	count, err = m.uncommittedFiles(req.Worktree)
	if m.orphaned(req, err) {
		return 0, false, nil
	}
	return count, true, err
}

func (m auditor) orphaned(
	req RiskRequest,
	cause error,
) bool {
	var failed *cli.GitError
	if !errors.As(cause, &failed) || !m.gitDirGone(req.Worktree) {
		return false
	}
	registered, err := m.registered(req.Repo, req.Worktree)
	return err == nil && !registered
}

func (m auditor) gitDirGone(worktree string) bool {
	link, err := m.session.Text(filepath.Join(worktree, ".git"))
	if err != nil {
		return false
	}
	dir, named := strings.CutPrefix(strings.TrimSpace(link), gitDirLabel)
	if !named {
		return false
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(worktree, dir)
	}
	found, err := m.session.Found(dir)
	return err == nil && !found
}

func (m auditor) registered(
	repo string,
	worktree string,
) (
	registered bool,
	err error,
) {
	result, err := m.session.Run(repo, "worktree", "list", "--porcelain")
	if err != nil {
		return false, err
	}
	if err = cli.RequireSuccess("worktree list", result); err != nil {
		return false, err
	}
	for block := range strings.SplitSeq(result.Stdout, "\n\n") {
		first, _, _ := strings.Cut(block, "\n")
		path, named := strings.CutPrefix(first, "worktree ")
		if named && (checkout.Entry{Path: path}).At(worktree) {
			return !strings.Contains(block, "\nprunable"), nil
		}
	}
	return false, nil
}

func (m auditor) uncommittedFiles(dir string) (
	count int,
	err error,
) {
	scan := porcelain.NewWorkScan()
	result, err := m.session.Stream(dir, scan, "status", "--porcelain=v2", "-z", "--untracked-files=all")
	if err != nil {
		return 0, err
	}
	if err = cli.RequireSuccess("status", result); err != nil {
		return 0, err
	}
	return scan.Work().Uncommitted, nil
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
