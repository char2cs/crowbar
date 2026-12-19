package pool

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

func (p *Pool) canOpen(
	lane Lane,
) (
	ok bool,
) {
	slot := len(p.lanes[Slot].members)
	user := len(p.lanes[User].members)
	background := len(p.lanes[Background].members)
	if slot+user+background >= model.MaxInstances {
		return false
	}
	shared := user+background < model.MaxUserAndBackground
	switch lane {
	case Slot:
		return slot < model.SlotLaneInstances
	case User:
		return shared
	case Background:
		return background < model.BackgroundLaneInstances && shared
	}
	return false
}
