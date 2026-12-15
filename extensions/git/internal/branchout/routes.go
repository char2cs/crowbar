package branchout

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

const threadChangedEvent = "thread.changed"

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		cutAction:   s.Cut,
		retryAction: s.Retry,
	}
}

func (s *Service) Events() map[string]guest.EventFunc {
	return map[string]guest.EventFunc{
		threadChangedEvent: s.Changed,
	}
}
