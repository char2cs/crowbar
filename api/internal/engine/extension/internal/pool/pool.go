package pool

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/clock"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/instance"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/usage"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/report"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/trace"
)

type Pool struct {
	Caller    usage.Caller
	Excluder  usage.Excluder
	Lifecycle usage.Lifecycle
}

func New(
	opener instance.Opener,
	sleeper clock.Sleeper,
	reporter report.Reporter,
) (
	pool Pool,
) {
	opened := &instances{opener: opener, clock: sleeper, reporter: reporter, jobs: map[string]*seat.Job{}, cancels: trace.NewCancels()}
	return Pool{Caller: opened, Excluder: opened, Lifecycle: opened}
}
