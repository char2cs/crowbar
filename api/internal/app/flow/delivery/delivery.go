package delivery

import (
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/watcher"
)

const subscriber = "delivery"

func New(
	bus watcher.Bus,
	files watcher.Files,
	spaces watcher.Spaces,
	folders watcher.Folders,
	owners watcher.Owners,
) Follower {
	return newWatch(bus, files, spaces, folders, owners)
}
