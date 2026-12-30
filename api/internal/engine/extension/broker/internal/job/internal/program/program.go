package program

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/identity"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

func New(
	records orphan.Store,
	members func(leader identity.Process, known ...identity.Process) (found []identity.Process, err error),
	timer clock.Source,
	grace time.Duration,
) (
	runner Runner,
) {
	return &spawner{records: records, members: members, timer: timer, grace: grace}
}
