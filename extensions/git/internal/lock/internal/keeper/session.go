package keeper

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

const (
	homeRefusal        = "The project's home checkout has no branch to lock."
	placeholderRefusal = "This branch has no worktree of its own, so it can't be locked or unlocked."
)

type Session struct {
	Records     record.Records
	Badges      badge.Badges
	actions     action.Actions
	constraints rule.Constraints
}

func NewSession(deps Deps) *Session {
	return &Session{
		Records:     record.Records{Store: deps.Store},
		Badges:      deps.Badges,
		actions:     deps.Actions,
		constraints: deps.Constraints,
	}
}

func (s *Session) SyncProtected(folder site.Folder) error {
	if folder.Kind == scope.KindRepo {
		return nil
	}
	current, err := s.Records.Load(folder.Owner)
	if err != nil {
		return err
	}
	if current.LockOverride == nil {
		current, err = s.Records.Update(folder.Owner, record.ForceLocked)
	}
	if err != nil {
		return err
	}
	return s.presentFor(folder, current)
}

func (s *Session) SyncUnprotected(folder site.Folder) error {
	if folder.Kind == scope.KindRepo {
		return nil
	}
	current, err := s.Records.Load(folder.Owner)
	if err != nil {
		return err
	}
	return s.presentFor(folder, current)
}

func (s *Session) Lock(folder site.Folder) error {
	return s.override(folder, record.ForceLocked)
}

func (s *Session) Unlock(folder site.Folder) error {
	return s.override(folder, record.ForceUnlocked)
}

func (s *Session) override(
	folder site.Folder,
	choose func(record.Record) record.Record,
) error {
	if err := refuseUnlockable(folder); err != nil {
		return err
	}
	next, err := s.Records.Update(folder.Owner, choose)
	if err != nil {
		return err
	}
	return s.presentFor(folder, next)
}

func (s *Session) Strategy(owner string) (
	strategy scope.Strategy,
	err error,
) {
	current, err := s.Records.Load(owner)
	if err != nil {
		return "", err
	}
	return current.Strategy(), nil
}

func (s *Session) SetStrategy(
	owner string,
	strategy scope.Strategy,
) error {
	if !strategy.Valid() {
		return veto.InvalidStrategyError{Value: string(strategy)}
	}
	if _, err := s.Records.Update(owner, record.WithStrategy(strategy)); err != nil {
		return fmt.Errorf("lock: set strategy: %w", err)
	}
	return nil
}

func refuseUnlockable(folder site.Folder) error {
	switch folder.Kind {
	case scope.KindRepo:
		return veto.RefusedError{Reason: homeRefusal}
	case scope.KindPlaceholder:
		return veto.RefusedError{Reason: placeholderRefusal}
	}
	return nil
}
