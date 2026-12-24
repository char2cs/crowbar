package status

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

const (
	mergedRefFormat = "refs/worktree/crowbar/merged/%s/tip"
	updateRefOp     = "update-ref"
)

func (r *Reader) MarkMerged(
	dir string,
	parent string,
	commit string,
) error {
	out, err := r.git.Run(dir, updateRefOp, fmt.Sprintf(mergedRefFormat, parent), commit)
	if err != nil {
		return fmt.Errorf("status: mark merged into %s: %w", parent, err)
	}
	if err = cli.RequireSuccess(updateRefOp, out); err != nil {
		return fmt.Errorf("status: mark merged into %s: %w", parent, err)
	}
	return nil
}

func (r *Reader) advanced(
	dir string,
	parent string,
	point porcelain.ForkPoint,
) (
	porcelain.ForkPoint,
	error,
) {
	merged, err := r.mergedSince(dir, parent, point.Commit)
	if err != nil {
		return porcelain.ForkPoint{}, fmt.Errorf("status: merged point of %s: %w", parent, err)
	}
	if merged == "" {
		return point, nil
	}
	out, err := r.git.Run(dir, revListOp, "--count", merged+"..HEAD")
	if err != nil {
		return porcelain.ForkPoint{}, fmt.Errorf("status: commits since %s: %w", merged, err)
	}
	ahead, ok := parseCount(out)
	return porcelain.ForkPoint{Commit: merged, HasCommits: ok && ahead > 0}, nil
}

func (r *Reader) mergedSince(
	dir string,
	parent string,
	fork string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, revParseOp, "--verify", "--quiet", fmt.Sprintf(mergedRefFormat, parent))
	if err != nil {
		return "", err
	}
	if out.ExitCode != 0 {
		return "", nil
	}
	merged := strings.TrimSpace(out.Stdout)
	between, err := r.between(dir, fork, merged)
	if err != nil {
		return "", err
	}
	if !between {
		return "", nil
	}
	return merged, nil
}

func (r *Reader) between(
	dir string,
	fork string,
	commit string,
) (
	ok bool,
	err error,
) {
	after, err := r.descends(dir, fork, commit)
	if err != nil {
		return false, err
	}
	if !after {
		return false, nil
	}
	return r.descends(dir, commit, "HEAD")
}

func (r *Reader) descends(
	dir string,
	ancestor string,
	commit string,
) (
	ok bool,
	err error,
) {
	out, err := r.git.Run(dir, mergeBaseOp, "--is-ancestor", ancestor, commit)
	if err != nil {
		return false, err
	}
	return out.ExitCode == 0, nil
}
