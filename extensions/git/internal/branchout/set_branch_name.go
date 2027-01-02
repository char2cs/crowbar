package branchout

import (
	"fmt"
	"slices"
	"strings"

	branchoutowner "github.com/char2cs/crowbar/extensions/git/internal/branchout/owner"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/record"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/rename"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/repository"
	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/answer"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

const (
	renamedText   = "Branch renamed to: "
	emptyName     = "name must not be empty"
	adoptedReason = "cannot rename the branch of an adopted checkout"
	unbornReason  = "this branch has no worktree yet"
	lockedReason  = "this worktree is locked"
	detachedHead  = "this worktree is not on a branch"
	takenReason   = "a branch named %q already exists"
	missingExit   = 1
	busyReason    = "Something in here is busy; try again when it is done"
)

func (s *branchOut) SetBranchName(
	call invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	name, err := rename.DecodeName(args)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	if name == "" {
		return answer.ToolOutcome{}, problem.Invalid(emptyName)
	}
	target, err := s.locate(call)
	if err != nil {
		return answer.ToolOutcome{}, err
	}
	if err = s.rename(target, name); err != nil {
		return answer.ToolOutcome{}, err
	}
	return answer.ToolOutcome{Result: answer.ToolResult{Text: renamedText + name}}, nil
}

func (s *branchOut) rename(
	target rename.Renaming,
	name string,
) error {
	current, err := s.currentBranch(target.Path)
	if err != nil || current == name {
		return err
	}
	if err = s.requireFree(target.Root, current, name); err != nil {
		return err
	}
	if err = s.moveBranch(target.Root, current, name); err != nil {
		return err
	}
	if err = s.deps.Folders.Relabel(target.Space, target.Key, name); err != nil {
		return fmt.Errorf("branchout: relabel folder: %w", err)
	}
	if err = s.deps.Chips.Refresh(target.Space, target.Key); err != nil {
		return fmt.Errorf("branchout: refresh chips: %w", err)
	}
	return nil
}

func (s *branchOut) locate(call invocation.Call) (
	target rename.Renaming,
	err error,
) {
	key := ownedKey(call)
	owner, specs, err := s.ownerAt(call)
	if err != nil {
		return rename.Renaming{}, err
	}
	if err = requireWorktree(owner); err != nil {
		return rename.Renaming{}, err
	}
	locked, err := s.deps.Locks.Locked(key)
	if err != nil {
		return rename.Renaming{}, fmt.Errorf("branchout: lock state: %w", err)
	}
	if locked {
		return rename.Renaming{}, problem.Refused(lockedReason)
	}
	index := slices.IndexFunc(specs, func(spec record.Spec) bool {
		return spec.Key == key
	})
	if index < 0 {
		return rename.Renaming{}, problem.Error{Kind: problem.KindNotFound, Message: "no folder " + key}
	}
	if specs[index].State.Phase == record.PhaseBusy {
		return rename.Renaming{}, problem.Refused(busyReason)
	}
	return rename.Renaming{Space: call.SpaceID, Key: key, Root: owner.Root, Path: owner.Path}, nil
}

func requireWorktree(owner branchoutowner.Owner) error {
	switch owner.Kind {
	case branchoutowner.KindWorktree:
		return nil
	case branchoutowner.KindPlaceholder:
		return problem.Refused(unbornReason)
	case branchoutowner.KindRepo:
		return problem.Refused(adoptedReason)
	}
	return problem.Refused(repository.NotInRepository)
}

func (s *branchOut) currentBranch(path string) (
	branch string,
	err error,
) {
	result, err := s.deps.Git.Run(path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("branchout: current branch: %w", err)
	}
	if result.ExitCode == missingExit {
		return "", problem.Refused(detachedHead)
	}
	if err = cli.RequireSuccess("symbolic-ref", result); err != nil {
		return "", fmt.Errorf("branchout: current branch: %w", err)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (s *branchOut) requireFree(
	root string,
	current string,
	name string,
) error {
	taken, err := s.taken(root, current, name)
	if err != nil {
		return err
	}
	if taken {
		return problem.Refused(fmt.Sprintf(takenReason, name))
	}
	return nil
}

func (s *branchOut) taken(
	root string,
	current string,
	name string,
) (
	taken bool,
	err error,
) {
	result, err := s.deps.Git.Run(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	if err != nil {
		return false, fmt.Errorf("branchout: resolve %s: %w", name, err)
	}
	if result.ExitCode == 0 {
		return true, nil
	}
	if result.ExitCode != missingExit {
		return false, fmt.Errorf("branchout: resolve %s: %w", name, cli.RequireSuccess("rev-parse", result))
	}
	twin, err := s.deps.Worktrees.CaseTwin(root, name)
	if err != nil {
		return false, fmt.Errorf("branchout: resolve %s: %w", name, err)
	}
	return twin != "" && twin != current, nil
}

func (s *branchOut) moveBranch(
	root string,
	current string,
	name string,
) error {
	result, err := s.deps.Git.Run(root, "branch", "-m", current, name)
	if err != nil {
		return fmt.Errorf("branchout: rename branch: %w", err)
	}
	if err = cli.RequireSuccess("branch", result); err != nil {
		return fmt.Errorf("branchout: rename branch: %w", err)
	}
	return nil
}
