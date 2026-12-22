package keeper

import (
	"errors"
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/lock/badge"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/internal/record"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/rule"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/scope"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/site"
	"github.com/char2cs/crowbar/extensions/git/internal/lock/veto"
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

func (s *session) presentFor(
	folder site.Folder,
	current record.Record,
) error {
	if current.Locked() {
		return s.presentLocked(folder)
	}
	return s.presentUnlocked(folder)
}

func (s *session) presentLocked(folder site.Folder) error {
	shown := []badge.Badge{{Icon: lockIcon, Lead: true}}
	err := errors.Join(
		s.badges.Set(folder.ID, shown),
		s.constrain(folder, []rule.Rule{reparentRule(), writeDenyRule()}),
	)
	if err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return nil
}

func (s *session) presentUnlocked(folder site.Folder) error {
	err := errors.Join(
		s.badges.Clear(folder.ID),
		s.constraints.Set(folder.ID, []rule.Rule{reparentRule()}),
	)
	if err != nil {
		return fmt.Errorf("lock: present %s: %w", folder.ID, err)
	}
	return nil
}

func (s *session) constrain(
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
