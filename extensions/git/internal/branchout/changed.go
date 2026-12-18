package branchout

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/invocation"
)

func (s *Service) Changed(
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
	if !found || notice.Text != textBecoming {
		return nil
	}
	thread, err := s.deps.Threads.Get(call.ThreadID)
	if err != nil {
		return fmt.Errorf("branchout: read thread: %w", err)
	}
	if thread.PendingMove != "" {
		return nil
	}
	if err = s.deps.Notices.Set(call.ThreadID, settled(notice, thread)); err != nil {
		return fmt.Errorf("branchout: set notice: %w", err)
	}
	return nil
}

func settled(
	notice Notice,
	thread Thread,
) Notice {
	if thread.MoveFailed == "" {
		return cancelled(notice.TurnID)
	}
	return failed(branchOf(notice), thread.MoveFailed, notice.TurnID)
}
