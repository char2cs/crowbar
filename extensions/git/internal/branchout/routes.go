package branchout

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/route"
)

const threadChangedEvent = "thread.changed"

func (s *Service) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		cutAction:   s.Cut,
		retryAction: s.Retry,
	}
}

func (s *Service) Events() map[string]route.EventFunc {
	return map[string]route.EventFunc{
		threadChangedEvent: s.Changed,
	}
}
