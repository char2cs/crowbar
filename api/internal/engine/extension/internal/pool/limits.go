package pool

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
)

func (p *Pool) canOpen(
	lane Lane,
) (
	ok bool,
) {
	slot := len(p.lanes[Slot].members)
	user := len(p.lanes[User].members)
	background := len(p.lanes[Background].members)
	if slot+user+background >= ceiling.MaxInstances {
		return false
	}
	shared := user+background < ceiling.MaxUserAndBackground
	switch lane {
	case Slot:
		return slot < ceiling.SlotLaneInstances
	case User:
		return shared
	case Background:
		return background < ceiling.BackgroundLaneInstances && shared
	}
	return false
}
