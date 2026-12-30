package program

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/orphan"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
)

func New(
	records orphan.Store,
	timer clock.Source,
	grace time.Duration,
) (
	runner Runner,
) {
	return &spawner{records: records, timer: timer, grace: grace}
}
