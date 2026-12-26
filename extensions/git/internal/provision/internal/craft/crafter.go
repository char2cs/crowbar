package craft

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/lineage"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/trial"
)

const noStartReason = "%s has no commit to branch from. Commit there first, then try again."

func (s *crafter) Build(
	operation port.Operation,
	attempt trial.Attempt,
) error {
	adopted, err := s.adopted(attempt.Repo, attempt.Path(), attempt.Branch)
	if err != nil || adopted {
		return err
	}
	switch attempt.Strategy {
	case trial.StrategyCreate:
	case trial.StrategyExisting:
		return s.worktrees.AddExisting(attempt.Repo, attempt.Path(), attempt.Branch)
	case trial.StrategyConverge:
		return s.converge(operation, attempt)
	}
	return s.create(operation, attempt)
}

func (s *crafter) create(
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
		return problem.Failed(fmt.Sprintf(noStartReason, start))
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

func (s *crafter) converge(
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

type crafter struct {
	git          port.Git
	worktrees    lineage.Worktrees
	parentStarts lineage.ParentStarts
}

func New(
	git port.Git,
	worktrees lineage.Worktrees,
	parentStarts lineage.ParentStarts,
) Builder {
	return &crafter{git: git, worktrees: worktrees, parentStarts: parentStarts}
}
