package branchout

import (
	"fmt"

	branchoutnotice "github.com/char2cs/crowbar/extensions/git/internal/branchout/notice"
	"github.com/char2cs/crowbar/extensions/git/internal/branchout/thread"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

func (s *branchOut) Changed(
	call invocation.Call,
	_ invocation.Event,
) error {
	if call.ThreadID == "" {
		return nil
	}
	notice, found, err := s.deps.Notices.Get(call.ThreadID)
	if err != nil {
		return fmt.Errorf("branchout: read notice: %w", err)
	}
	if !found || notice.Text != branchoutnotice.TextBecoming {
		return nil
	}
	branchThread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return fmt.Errorf("branchout: read thread: %w", err)
	}
	if branchThread.PendingMove != "" {
		return nil
	}
	if err = s.deps.Notices.Set(call.ThreadID, settled(notice, branchThread).In(notice.Space)); err != nil {
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func settled(
	notice branchoutnotice.Notice,
	branchThread thread.Thread,
) branchoutnotice.Notice {
	if branchThread.MoveFailed == "" {
		return branchoutnotice.Cancelled(notice.TurnID)
	}
	return branchoutnotice.Failed(branchoutnotice.WantedBy(notice), branchThread.MoveFailed, notice.TurnID)
}

const threadChangedEvent = "thread.changed"

func (s *branchOut) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		branchoutnotice.CutAction:   s.Cut,
		branchoutnotice.RetryAction: s.Retry,
		optionsAction:               s.options,
		checkAction:                 s.check,
		moveAction:                  s.move,
	}
}

func (s *branchOut) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		threadChangedEvent: s.Changed,
	}
}
