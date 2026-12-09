package lock

import "fmt"

const (
	homeRefusal        = "The project's home checkout has no branch to lock."
	placeholderRefusal = "This branch has no worktree of its own, so it can't be locked or unlocked."
)

type Service struct {
	records     records
	badges      Badges
	actions     Actions
	constraints Constraints
}

func New(deps Deps) *Service {
	return &Service{
		records:     records{store: deps.Store},
		badges:      deps.Badges,
		actions:     deps.Actions,
		constraints: deps.Constraints,
	}
}

func (s *Service) SyncProtected(folder Folder) error {
	if folder.Kind == KindRepo {
		return nil
	}
	current, err := s.records.load(folder.Owner)
	if err != nil {
		return err
	}
	if current.LockOverride == nil {
		current, err = s.records.update(folder.Owner, forceLocked)
	}
	if err != nil {
		return err
	}
	return s.presentFor(folder, current)
}

func (s *Service) SyncUnprotected(folder Folder) error {
	if folder.Kind == KindRepo {
		return nil
	}
	current, err := s.records.load(folder.Owner)
	if err != nil {
		return err
	}
	return s.presentFor(folder, current)
}

func (s *Service) Lock(folder Folder) error {
	return s.override(folder, forceLocked)
}

func (s *Service) Unlock(folder Folder) error {
	return s.override(folder, forceUnlocked)
}

func (s *Service) override(
	folder Folder,
	choose func(record) record,
) error {
	if err := refuseUnlockable(folder); err != nil {
		return err
	}
	next, err := s.records.update(folder.Owner, choose)
	if err != nil {
		return err
	}
	return s.presentFor(folder, next)
}

func (s *Service) Strategy(owner string) (
	strategy Strategy,
	err error,
) {
	current, err := s.records.load(owner)
	if err != nil {
		return "", err
	}
	return current.strategy(), nil
}

func (s *Service) SetStrategy(
	owner string,
	strategy Strategy,
) error {
	if !strategy.valid() {
		return InvalidStrategyError{Value: string(strategy)}
	}
	if _, err := s.records.update(owner, withStrategy(strategy)); err != nil {
		return fmt.Errorf("lock: set strategy: %w", err)
	}
	return nil
}

func refuseUnlockable(folder Folder) error {
	switch folder.Kind {
	case KindRepo:
		return RefusedError{Reason: homeRefusal}
	case KindPlaceholder:
		return RefusedError{Reason: placeholderRefusal}
	}
	return nil
}
