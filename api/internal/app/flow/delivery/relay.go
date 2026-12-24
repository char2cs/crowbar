package delivery

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/relay"
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/relay/port"
)

func NewRelay(
	bus port.DeliverBus,
	roster port.DeliverRoster,
	extensions port.DeliverExtensions,
	spaces port.DeliverSpaces,
	folders port.DeliverFolders,
	threads port.DeliverThreads,
	exists func(path string) (bool, error),
) Follower {
	return relay.New(bus, roster, extensions, spaces, folders, threads, exists)
}
