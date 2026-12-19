package keeper

import (
	"errors"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/action"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/veto"
)

const (
	lockIcon       = "lock-fill"
	lockedReason   = "Read-only: this branch is locked"
	reparentAction = "git.reparent"
	ActionLock     = "git.lock"
	ActionUnlock   = "git.unlock"
)

func reparentRule() rule.Rule {
	return rule.Rule{On: scope.OnMove, Effect: scope.EffectRun, Then: reparentAction}
}

func writeDenyRule() rule.Rule {
	return rule.Rule{On: scope.OnFileWrite, Effect: scope.EffectDeny, Reason: lockedReason}
}

func (s *Session) presentFor(
	folder site.Folder,
	current record.Record,
) error {
	if current.Locked() {
		return s.presentLocked(folder)
	}
	return s.presentUnlocked(folder)
}

func (s *Session) presentLocked(folder site.Folder) error {
	badge := []badge.Badge{{Icon: lockIcon, Lead: true}}
	err := errors.Join(
		s.Badges.Set(folder.ID, badge),
		s.constrain(folder, []rule.Rule{reparentRule(), writeDenyRule()}),
	)
	if err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return s.offer(folder, ActionUnlock)
}

func (s *Session) presentUnlocked(folder site.Folder) error {
	err := errors.Join(
		s.Badges.Clear(folder.ID),
		s.constraints.Set(folder.ID, []rule.Rule{reparentRule()}),
	)
	if err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return s.offer(folder, ActionLock)
}

func (s *Session) constrain(
	folder site.Folder,
	rules []rule.Rule,
) error {
	err := s.constraints.Set(folder.ID, rules)
	var refused veto.ConstraintRefusedError
	if !errors.As(err, &refused) {
		return err
	}
	return s.constraints.Set(folder.ID, []rule.Rule{reparentRule()})
}

func (s *Session) offer(
	folder site.Folder,
	actionValue string,
) error {
	if folder.Kind != scope.KindWorktree {
		return nil
	}
	others := slices.DeleteFunc(s.actions.Get(folder.ID), isLockAction)
	offered := action.State{ID: actionValue, Enabled: true}
	if err := s.actions.Set(folder.ID, append(others, offered)); err != nil {
		return fmt.Errorf("lock: offer %s: %w", folder.ID, err)
	}
	return nil
}

func isLockAction(state action.State) bool {
	return state.ID == ActionLock || state.ID == ActionUnlock
}
