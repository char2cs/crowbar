package delivery

import "github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/presence"

func NewPresence(
	bus presence.Bus,
	extensions presence.Extensions,
) Follower {
	return presence.New(bus, extensions)
}
