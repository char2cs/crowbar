package craft

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

func (s *builder) Build(
	operation port.Operation,
	attempt trial.Attempt,
) error {
	adopted, err := s.adopted(attempt.Repo, attempt.Path(), attempt.Branch)
	if err != nil || adopted {
		return err
	}
	switch attempt.Strategy {
	case trial.StrategyExisting:
		return s.worktrees.AddExisting(attempt.Repo, attempt.Path(), attempt.Branch)
	case trial.StrategyConverge:
		return s.converge(operation, attempt)
	}
	return s.create(operation, attempt)
}

func (s *builder) create(
	operation port.Operation,
	attempt trial.Attempt,
) error {
	existing, err := s.tip(attempt.Repo, attempt.Branch)
	if err != nil {
		return err
	}
	start := s.parentStarts.ParentStart(attempt.Repo, attempt.Parent)
	sha, err := s.revision(attempt.Repo, start)
	if err != nil {
		return err
	}
	if sha == "" {
		return fmt.Errorf("provision: start point %q does not resolve", start)
	}
	if err = save(operation, trial.RetryState{Kind: trial.RetryKind, Branch: attempt.Branch, Sha: sha}); err != nil {
		return err
	}
	err = s.worktrees.Create(attempt.Repo, attempt.Path(), attempt.Branch, attempt.Parent)
	if err != nil && existing != "" {
		return &trial.BranchExistsError{Branch: attempt.Branch}
	}
	return err
}

func (s *builder) converge(
	operation port.Operation,
	attempt trial.Attempt,
) error {
	if err := save(operation, attempt.State); err != nil {
		return err
	}
	tip, err := s.tip(attempt.Repo, attempt.Branch)
	if err != nil {
		return err
	}
	switch {
	case tip != "" && tip == attempt.State.Sha:
		return s.worktrees.AddExisting(attempt.Repo, attempt.Path(), attempt.Branch)
	case tip != "":
		return &trial.BranchExistsError{Branch: attempt.Branch}
	case attempt.State.Sha != "":
		return s.worktrees.AddBranch(attempt.Repo, attempt.Path(), attempt.Branch, attempt.State.Sha)
	}
	return s.worktrees.Create(attempt.Repo, attempt.Path(), attempt.Branch, attempt.Parent)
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

type builder struct {
	git          port.Git
	worktrees    lineage.Worktrees
	parentStarts lineage.ParentStarts
}

func New(
	git port.Git,
	worktrees lineage.Worktrees,
	parentStarts lineage.ParentStarts,
) Builder {
	return &builder{git: git, worktrees: worktrees, parentStarts: parentStarts}
}
