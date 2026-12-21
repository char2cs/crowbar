package store

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/snapshot"
)

type Announcer interface {
	Announce(
		announcement snapshot.Announcement,
	)
}
