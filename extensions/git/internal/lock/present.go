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
	lockAction     = "git.lock"
	unlockAction   = "git.unlock"
)

func reparentRule() Rule {
	return Rule{On: OnMove, Effect: EffectRun, Then: reparentAction}
}

func writeDenyRule() Rule {
	return Rule{On: OnFileWrite, Effect: EffectDeny, Reason: lockedReason}
}

func (s *Service) present(
	folder Folder,
	locked bool,
) error {
	if err := s.mark(folder, locked); err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return s.offer(folder, locked)
}

func (s *Service) mark(
	folder Folder,
	locked bool,
) error {
	if !locked {
		return errors.Join(
			s.badges.Clear(folder.ID),
			s.constraints.Set(folder.ID, []Rule{reparentRule()}),
		)
	}
	badge := []Badge{{Icon: lockIcon, Lead: true}}
	return errors.Join(
		s.badges.Set(folder.ID, badge),
		s.constrain(folder, []Rule{reparentRule(), writeDenyRule()}),
	)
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
	locked bool,
) error {
	if folder.Kind != KindWorktree {
		return nil
	}
	others := slices.DeleteFunc(s.actions.Get(folder.ID), isLockAction)
	offered := ActionState{ID: lockAction, Enabled: true}
	if locked {
		offered.ID = unlockAction
	}
	if err := s.actions.Set(folder.ID, append(others, offered)); err != nil {
		return fmt.Errorf("lock: offer %s: %w", folder.ID, err)
	}
	return nil
}

func isLockAction(state ActionState) bool {
	return state.ID == lockAction || state.ID == unlockAction
}
