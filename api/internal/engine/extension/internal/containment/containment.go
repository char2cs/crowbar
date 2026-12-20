package containment

import (
	"context"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
)

type Containment interface {
	Run(ctx context.Context, id extension.ID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	RunPulled(ctx context.Context, id extension.ID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	Restart(id extension.ID)
	Status(id extension.ID) crash.Status
	Latency(id extension.ID) (p50 time.Duration, p95 time.Duration)
}

func New(
	now func() time.Time,
) Containment {
	return &monitor{
		now:       now,
		records:   map[extension.ID]*crash.Record{},
		latencies: map[extension.ID]*latencyRing{},
	}
}
