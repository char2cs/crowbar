package provision

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
)

const missingExitCode = 1

func (s *Service) build(
	operation Operation,
	a attempt,
) error {
	adopted, err := s.adopted(a.repo, a.path(), a.branch)
	if err != nil || adopted {
		return err
	}
	switch a.strategy {
	case strategyExisting:
		return s.deps.Worktrees.AddExisting(a.repo, a.path(), a.branch)
	case strategyConverge:
		return s.converge(operation, a)
	}
	return s.create(operation, a)
}

func (s *Service) create(
	operation Operation,
	a attempt,
) error {
	existing, err := s.tip(a.repo, a.branch)
	if err != nil {
		return err
	}
	start := s.deps.ParentStarts.ParentStart(a.repo, a.parent)
	sha, err := s.revision(a.repo, start)
	if err != nil {
		return err
	}
	if sha == "" {
		return fmt.Errorf("provision: start point %q does not resolve", start)
	}
	if err = save(operation, RetryState{Kind: RetryKind, Branch: a.branch, Sha: sha}); err != nil {
		return err
	}
	err = s.deps.Worktrees.Create(a.repo, a.path(), a.branch, a.parent)
	if err != nil && existing != "" {
		return &BranchExistsError{Branch: a.branch}
	}
	return err
}

func (s *Service) converge(
	operation Operation,
	a attempt,
) error {
	if err := save(operation, a.state); err != nil {
		return err
	}
	tip, err := s.tip(a.repo, a.branch)
	if err != nil {
		return err
	}
	switch {
	case tip != "" && tip == a.state.Sha:
		return s.deps.Worktrees.AddExisting(a.repo, a.path(), a.branch)
	case tip != "":
		return &BranchExistsError{Branch: a.branch}
	case a.state.Sha != "":
		return s.deps.Worktrees.AddBranch(a.repo, a.path(), a.branch, a.state.Sha)
	}
	return s.deps.Worktrees.Create(a.repo, a.path(), a.branch, a.parent)
}

func save(
	operation Operation,
	state RetryState,
) error {
	encoded, err := state.encode()
	if err != nil {
		return err
	}
	operation.SaveState(encoded)
	return nil
}

func (s *Service) branchAt(dir string) (
	branch string,
	err error,
) {
	result, err := s.deps.Git.Run(dir, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("provision: current branch: %w", err)
	}
	if result.ExitCode == missingExitCode {
		return "", nil
	}
	if err = cli.RequireSuccess("symbolic-ref", result); err != nil {
		return "", fmt.Errorf("provision: current branch: %w", err)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (s *Service) revision(
	repo string,
	rev string,
) (
	sha string,
	err error,
) {
	result, err := s.deps.Git.Run(repo, "rev-parse", "--verify", "--quiet", rev)
	if err != nil {
		return "", fmt.Errorf("provision: resolve %s: %w", rev, err)
	}
	if result.ExitCode == missingExitCode {
		return "", nil
	}
	if err = cli.RequireSuccess("rev-parse", result); err != nil {
		return "", fmt.Errorf("provision: resolve %s: %w", rev, err)
	}
	return strings.TrimSpace(result.Stdout), nil
}

func (s *Service) tip(
	repo string,
	branch string,
) (
	sha string,
	err error,
) {
	return s.revision(repo, "refs/heads/"+branch)
}

func (s *Service) adopted(
	repo string,
	path string,
	branch string,
) (
	adopted bool,
	err error,
) {
	result, err := s.deps.Git.Run(repo, "-C", path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return false, fmt.Errorf("provision: inspect %s: %w", path, err)
	}
	return result.ExitCode == 0 && strings.TrimSpace(result.Stdout) == branch, nil
}
