package store

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/snapshot/state"
)

type Announcer interface {
	Announce(
		announcement state.Announcement,
	)
}
