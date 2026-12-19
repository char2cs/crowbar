package craft

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/port"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/setup"
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/trial"
)

func (s *builder) Build(
	operation port.Operation,
	a trial.Attempt,
) error {
	adopted, err := s.adopted(a.Repo, a.Path(), a.Branch)
	if err != nil || adopted {
		return err
	}
	switch a.Strategy {
	case trial.StrategyExisting:
		return s.session.Deps.Worktrees.AddExisting(a.Repo, a.Path(), a.Branch)
	case trial.StrategyConverge:
		return s.converge(operation, a)
	}
	return s.create(operation, a)
}

func (s *builder) create(
	operation port.Operation,
	a trial.Attempt,
) error {
	existing, err := s.tip(a.Repo, a.Branch)
	if err != nil {
		return err
	}
	start := s.session.Deps.ParentStarts.ParentStart(a.Repo, a.Parent)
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
	err = s.session.Deps.Worktrees.Create(a.Repo, a.Path(), a.Branch, a.Parent)
	if err != nil && existing != "" {
		return &trial.BranchExistsError{Branch: a.Branch}
	}
	return err
}

func (s *builder) converge(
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
		return s.session.Deps.Worktrees.AddExisting(a.Repo, a.Path(), a.Branch)
	case tip != "":
		return &trial.BranchExistsError{Branch: a.Branch}
	case a.State.Sha != "":
		return s.session.Deps.Worktrees.AddBranch(a.Repo, a.Path(), a.Branch, a.State.Sha)
	}
	return s.session.Deps.Worktrees.Create(a.Repo, a.Path(), a.Branch, a.Parent)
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
	session *setup.Session
}

func New(session *setup.Session) Builder {
	return &builder{session: session}
}
