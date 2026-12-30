package provision

import (
	"github.com/char2cs/crowbar/extensions/git/internal/provision/internal/preview"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

const (
	SlotNewThread = "new-thread.footer"
)

func (s *provisionService) Actions() map[string]route.ActionFunc {
	return map[string]route.ActionFunc{
		preview.SubmitAction: s.creator.NewThread,
	}
}

func (s *provisionService) Slots() map[string]route.SlotFunc {
	return map[string]route.SlotFunc{
		SlotNewThread: s.slotter.Slot,
	}
}
