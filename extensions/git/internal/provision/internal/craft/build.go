package craft

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/extensions/git/internal/cli"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

const missingExitCode = 1

func (s *Builder) Build(
	operation port.Operation,
	a trial.Attempt,
) error {
	adopted, err := s.adopted(a.Repo, a.Path(), a.Branch)
	if err != nil || adopted {
		return err
	}
	switch a.Strategy {
	case trial.StrategyExisting:
		return s.Deps.Worktrees.AddExisting(a.Repo, a.Path(), a.Branch)
	case trial.StrategyConverge:
		return s.converge(operation, a)
	}
	return s.create(operation, a)
}

func (s *Builder) create(
	operation port.Operation,
	a trial.Attempt,
) error {
	existing, err := s.tip(a.Repo, a.Branch)
	if err != nil {
		return err
	}
	start := s.Deps.ParentStarts.ParentStart(a.Repo, a.Parent)
	sha, err := s.revision(a.Repo, start)
	if err != nil {
		return err
	}
	if sha == "" {
		return fmt.Errorf("provision: start point %q does not resolve", start)
	}
	if err = save(operation, trial.RetryState{Kind: trial.RetryKind, Branch: a.Branch, Sha: sha}); err != nil {
		return err
	}
	err = s.Deps.Worktrees.Create(a.Repo, a.Path(), a.Branch, a.Parent)
	if err != nil && existing != "" {
		return &trial.BranchExistsError{Branch: a.Branch}
	}
	return err
}

func (s *Builder) converge(
	operation port.Operation,
	a trial.Attempt,
) error {
	if err := save(operation, a.State); err != nil {
		return err
	}
	tip, err := s.tip(a.Repo, a.Branch)
	if err != nil {
		return err
	}
	switch {
	case tip != "" && tip == a.State.Sha:
		return s.Deps.Worktrees.AddExisting(a.Repo, a.Path(), a.Branch)
	case tip != "":
		return &trial.BranchExistsError{Branch: a.Branch}
	case a.State.Sha != "":
		return s.Deps.Worktrees.AddBranch(a.Repo, a.Path(), a.Branch, a.State.Sha)
	}
	return s.Deps.Worktrees.Create(a.Repo, a.Path(), a.Branch, a.Parent)
}

func save(
	operation port.Operation,
	state trial.RetryState,
) error {
	encoded, err := state.Encode()
	if err != nil {
		return err
	}
	operation.SaveState(encoded)
	return nil
}

func (s *Builder) BranchAt(dir string) (
	branch string,
	err error,
) {
	result, err := s.Deps.Git.Run(dir, "symbolic-ref", "--quiet", "--short", "HEAD")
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

func (s *Builder) revision(
	repo string,
	rev string,
) (
	sha string,
	err error,
) {
	result, err := s.Deps.Git.Run(repo, "rev-parse", "--verify", "--quiet", rev)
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

func (s *Builder) tip(
	repo string,
	branch string,
) (
	sha string,
	err error,
) {
	return s.revision(repo, "refs/heads/"+branch)
}

func (s *Builder) adopted(
	repo string,
	path string,
	branch string,
) (
	adopted bool,
	err error,
) {
	result, err := s.Deps.Git.Run(repo, "-C", path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return false, fmt.Errorf("provision: inspect %s: %w", path, err)
	}
	return result.ExitCode == 0 && strings.TrimSpace(result.Stdout) == branch, nil
}
