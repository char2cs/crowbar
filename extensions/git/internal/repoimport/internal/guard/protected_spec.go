package guard

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/folder/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/folder/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	reasonHeldOutside = "held outside this Space"
	reasonHeldManaged = "branch is checked out in another Crowbar workspace"
)

func (s *specs) Spec(
	space locale.Space,
	top string,
	branch string,
) (
	spec record.Spec,
	kind lock.Kind,
	err error,
) {
	holder, err := s.checkouts.ResolveHolder(top, branch)
	if err != nil {
		return record.Spec{}, "", fmt.Errorf("resolve holder: %w", err)
	}
	parent := owner.RepoKey(top)
	spec = record.Spec{Parent: &parent, Style: lockedStyle(branch)}
	if holder.Kind != worktree.Free {
		spec.Key = owner.BranchKey(top, branch)
		spec.State = heldState(space, holder)
		return spec, lock.KindPlaceholder, nil
	}
	path, err := s.checkout(space.ID, top, branch)
	if err != nil {
		return record.Spec{}, "", err
	}
	spec.Key = owner.WorktreeKey(top, path)
	spec.Path = &path
	spec.State = record.State{Phase: record.PhaseReady}
	return spec, lock.KindWorktree, nil
}

func (s *specs) checkout(
	space string,
	top string,
	branch string,
) (
	path string,
	err error,
) {
	path, err = s.allocator.AllocatePath(space, hintOf(branch))
	if err != nil {
		return "", fmt.Errorf("allocate path: %w", err)
	}
	if _, err = s.checkouts.AddExisting(top, path, branch); err != nil {
		return "", fmt.Errorf("add worktree: %w", err)
	}
	return path, nil
}

func heldState(
	space locale.Space,
	holder worktree.Holder,
) record.State {
	switch {
	case holder.Kind == worktree.HeldByManaged:
		return record.State{Phase: record.PhaseFailed, Detail: reasonHeldManaged}
	case !owner.Inside(space.Root, holder.Path):
		return record.State{Phase: record.PhaseFailed, Detail: reasonHeldOutside}
	}
	return record.State{Phase: record.PhaseReady}
}

func hintOf(branch string) string {
	return strings.ReplaceAll(branch, "/", "-")
}

type specs struct {
	allocator port.Allocator
	checkouts port.Checkouts
}

func NewSpecs(
	allocator port.Allocator,
	checkouts port.Checkouts,
) Specs {
	return &specs{allocator: allocator, checkouts: checkouts}
}
