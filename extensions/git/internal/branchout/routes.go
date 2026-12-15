package branchout

import "github.com/char2cs/crowbar/extensions/git/internal/guest"

const (
	ActionCut          = cutAction
	ActionRetry        = retryAction
	EventThreadChanged = "thread.changed"
)

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		ActionCut:   s.Cut,
		ActionRetry: s.Retry,
	}
}

func (s *Service) Events() map[string]guest.EventFunc {
	return map[string]guest.EventFunc{
		EventThreadChanged: s.Changed,
	}
}
