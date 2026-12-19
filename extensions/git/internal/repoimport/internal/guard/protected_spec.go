package guard

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/repoimport/internal/locale"
	"github.com/char2cs/crowbar/extensions/git/internal/worktree"
)

const (
	reasonHeldOutside = "held outside this Space"
	reasonHeldManaged = "branch is checked out in another Crowbar workspace"
)

func (s *protector) protectedSpec(
	space locale.Space,
	top string,
	branch string,
	holder worktree.Holder,
) (
	spec folder.Spec,
	kind scope.Kind,
	err error,
) {
	parent := folder.RepoKey(top)
	spec = folder.Spec{Parent: &parent, Style: lockedStyle(branch)}
	if holder.Kind != worktree.Free {
		spec.Key = folder.BranchKey(top, branch)
		spec.State = heldState(space, holder)
		return spec, scope.KindPlaceholder, nil
	}
	path, err := s.checkout(space.ID, top, branch)
	if err != nil {
		return folder.Spec{}, "", err
	}
	spec.Key = folder.WorktreeKey(top, path)
	spec.Path = &path
	spec.State = folder.State{Phase: folder.PhaseReady}
	return spec, scope.KindWorktree, nil
}

func (s *protector) checkout(
	space string,
	top string,
	branch string,
) (
	path string,
	err error,
) {
	path, err = s.session.Deps.Allocator.AllocatePath(space, hintOf(branch))
	if err != nil {
		return "", fmt.Errorf("allocate path: %w", err)
	}
	if _, err = s.session.Deps.Checkouts.AddExisting(top, path, branch); err != nil {
		return "", fmt.Errorf("add worktree: %w", err)
	}
	return path, nil
}

func heldState(
	space locale.Space,
	holder worktree.Holder,
) folder.State {
	switch {
	case holder.Kind == worktree.HeldByManaged:
		return folder.State{Phase: folder.PhaseFailed, Detail: reasonHeldManaged}
	case !folder.Inside(space.Root, holder.Path):
		return folder.State{Phase: folder.PhaseFailed, Detail: reasonHeldOutside}
	}
	return folder.State{Phase: folder.PhaseReady}
}
