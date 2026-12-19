package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	ActionNewThread = submitAction
	SlotNewThread   = "new-thread.footer"
)

func (s *Service) Actions() map[string]guest.ActionFunc {
	return map[string]guest.ActionFunc{
		ActionNewThread: s.NewThread,
	}
}

func (s *Service) Slots() map[string]guest.SlotFunc {
	return map[string]guest.SlotFunc{
		SlotNewThread: s.Slot,
	}
}
