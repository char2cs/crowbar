package branchout

import (
	"fmt"
	"slices"
	"strings"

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
)

func (s *Service) SetBranchName(
	call invocation.Call,
	args string,
) (
	outcome answer.ToolOutcome,
	err error,
) {
	name, err := decodeName(args)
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

func (s *Service) rename(
	target renaming,
	name string,
) error {
	current, err := s.currentBranch(target.path)
	if err != nil || current == name {
		return err
	}
	if err = s.requireFree(target.root, name); err != nil {
		return err
	}
	if err = s.moveBranch(target.root, current, name); err != nil {
		return err
	}
	spec := target.spec
	spec.Style.Label = name
	if err = s.deps.Folders.Upsert(target.space, spec); err != nil {
		return fmt.Errorf("branchout: relabel folder: %w", err)
	}
	if err = s.deps.Chips.Refresh(target.space, target.key); err != nil {
		return fmt.Errorf("branchout: refresh chips: %w", err)
	}
	return nil
}

func (s *Service) locate(call invocation.Call) (
	target renaming,
	err error,
) {
	key := ownedKey(call)
	owner, found := s.deps.Keys.Parse(key)
	if !found {
		return renaming{}, problem.Refused(notInRepository)
	}
	if err = requireWorktree(owner); err != nil {
		return renaming{}, err
	}
	locked, err := s.deps.Locks.Locked(key)
	if err != nil {
		return renaming{}, fmt.Errorf("branchout: lock state: %w", err)
	}
	if locked {
		return renaming{}, problem.Refused(lockedReason)
	}
	specs, err := s.deps.Folders.List(call.SpaceID)
	if err != nil {
		return renaming{}, fmt.Errorf("branchout: list folders: %w", err)
	}
	index := slices.IndexFunc(specs, func(spec Spec) bool {
		return spec.Key == key
	})
	if index < 0 {
		return renaming{}, problem.Error{Kind: problem.KindNotFound, Message: "no folder " + key}
	}
	return renaming{space: call.SpaceID, key: key, root: owner.Root, path: owner.Path, spec: specs[index]}, nil
}

func requireWorktree(owner Owner) error {
	switch owner.Kind {
	case KindWorktree:
		return nil
	case KindPlaceholder:
		return problem.Refused(unbornReason)
	}
	return problem.Refused(adoptedReason)
}

func (s *Service) currentBranch(path string) (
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

func (s *Service) requireFree(
	root string,
	name string,
) error {
	result, err := s.deps.Git.Run(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+name)
	if err != nil {
		return fmt.Errorf("branchout: resolve %s: %w", name, err)
	}
	if result.ExitCode == 0 {
		return problem.Refused(fmt.Sprintf(takenReason, name))
	}
	if result.ExitCode != missingExit {
		return fmt.Errorf("branchout: resolve %s: %w", name, cli.RequireSuccess("rev-parse", result))
	}
	return nil
}

func (s *Service) moveBranch(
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
