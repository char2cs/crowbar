package status

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/status/porcelain"
)

const (
	mergedRefFormat = "refs/worktree/crowbar/merged/%s/tip"
	landedRefFormat = "refs/worktree/crowbar/merged/%s/landed"
	updateRefOp     = "update-ref"
	mergeTreeOp     = "merge-tree"
	writeTreeFlag   = "--write-tree"
	treeSuffix      = "^{tree}"
	revertOfFormat  = "--grep=This reverts commit %s"
)

func (r *Reader) MarkMerged(
	dir string,
	parent string,
	landing Landing,
) error {
	if err := r.point(dir, fmt.Sprintf(landedRefFormat, parent), landing.Parent); err != nil {
		return fmt.Errorf("status: mark merged into %s: %w", parent, err)
	}
	if err := r.point(dir, fmt.Sprintf(mergedRefFormat, parent), landing.Tip); err != nil {
		return fmt.Errorf("status: mark merged into %s: %w", parent, err)
	}
	return nil
}

func (r *Reader) point(
	dir string,
	ref string,
	commit string,
) error {
	out, err := r.git.Run(dir, updateRefOp, ref, commit)
	if err != nil {
		return err
	}
	return cli.RequireSuccess(updateRefOp, out)
}

func (r *Reader) resolved(
	dir string,
	ref string,
) (
	commit string,
	err error,
) {
	out, err := r.git.Run(dir, revParseOp, "--verify", "--quiet", ref)
	if err != nil {
		return "", err
	}
	if out.ExitCode != 0 {
		return "", nil
	}
	return strings.TrimSpace(out.Stdout), nil
}

func (r *Reader) stillLanded(
	dir string,
	parent string,
) (
	held bool,
	err error,
) {
	landed, err := r.resolved(dir, fmt.Sprintf(landedRefFormat, parent))
	if err != nil {
		return false, err
	}
	if landed == "" {
		return false, nil
	}
	return r.descends(dir, landed, parent)
}

func (r *Reader) landingReverted(
	dir string,
	parent string,
) (
	found bool,
	err error,
) {
	landed, err := r.resolved(dir, fmt.Sprintf(landedRefFormat, parent))
	if err != nil {
		return false, err
	}
	return r.reverted(dir, parent, landed)
}

func (r *Reader) reverted(
	dir string,
	parent string,
	commit string,
) (
	found bool,
	err error,
) {
	grep := fmt.Sprintf(revertOfFormat, commit)
	out, err := r.git.Run(dir, revListOp, "--max-count=1", grep, commit+".."+parent)
	if err != nil {
		return false, err
	}
	revert := strings.TrimSpace(out.Stdout)
	if out.ExitCode != 0 || revert == "" {
		return false, nil
	}
	takenBack, err := r.reverted(dir, parent, revert)
	if err != nil {
		return false, err
	}
	return !takenBack, nil
}

func (r *Reader) addsNothing(
	dir string,
	parent string,
	merged string,
) (
	nothing bool,
	err error,
) {
	out, err := r.git.Run(dir, mergeTreeOp, writeTreeFlag, parent, merged)
	if err != nil {
		return false, err
	}
	if out.ExitCode != 0 {
		reverted, err := r.landingReverted(dir, parent)
		return !reverted, err
	}
	tree, err := r.resolved(dir, parent+treeSuffix)
	if err != nil {
		return false, err
	}
	result, _, _ := strings.Cut(out.Stdout, "\n")
	return result == tree, nil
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
	merged, err := r.resolved(dir, fmt.Sprintf(mergedRefFormat, parent))
	if err != nil {
		return "", err
	}
	if merged == "" {
		return "", nil
	}
	held, err := r.stillLanded(dir, parent)
	if err != nil {
		return "", err
	}
	if !held {
		return "", nil
	}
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
