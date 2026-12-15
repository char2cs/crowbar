package lock

import (
	"errors"
	"fmt"
	"slices"
)

const (
	lockIcon       = "lock-fill"
	lockedReason   = "Read-only: this branch is locked"
	reparentAction = "git.reparent"
	ActionLock     = "git.lock"
	ActionUnlock   = "git.unlock"
)

func reparentRule() Rule {
	return Rule{On: OnMove, Effect: EffectRun, Then: reparentAction}
}

func writeDenyRule() Rule {
	return Rule{On: OnFileWrite, Effect: EffectDeny, Reason: lockedReason}
}

func (s *Service) presentFor(
	folder Folder,
	current record,
) error {
	if current.locked() {
		return s.presentLocked(folder)
	}
	return s.presentUnlocked(folder)
}

func (s *Service) presentLocked(folder Folder) error {
	badge := []Badge{{Icon: lockIcon, Lead: true}}
	err := errors.Join(
		s.badges.Set(folder.ID, badge),
		s.constrain(folder, []Rule{reparentRule(), writeDenyRule()}),
	)
	if err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return s.offer(folder, ActionUnlock)
}

func (s *Service) presentUnlocked(folder Folder) error {
	err := errors.Join(
		s.badges.Clear(folder.ID),
		s.constraints.Set(folder.ID, []Rule{reparentRule()}),
	)
	if err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return s.offer(folder, ActionLock)
}

func (s *Service) constrain(
	folder Folder,
	rules []Rule,
) error {
	err := s.constraints.Set(folder.ID, rules)
	var refused ConstraintRefusedError
	if !errors.As(err, &refused) {
		return err
	}
	return s.constraints.Set(folder.ID, []Rule{reparentRule()})
}

func (s *Service) offer(
	folder Folder,
	action string,
) error {
	if folder.Kind != KindWorktree {
		return nil
	}
	others := slices.DeleteFunc(s.actions.Get(folder.ID), isLockAction)
	offered := ActionState{ID: action, Enabled: true}
	if err := s.actions.Set(folder.ID, append(others, offered)); err != nil {
		return fmt.Errorf("lock: offer %s: %w", folder.ID, err)
	}
	return nil
}

func isLockAction(state ActionState) bool {
	return state.ID == ActionLock || state.ID == ActionUnlock
}
