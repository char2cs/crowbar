package containment

import (
	"context"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/crash"
)

type Containment interface {
	Run(ctx context.Context, id domain.ExtensionID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	RunPulled(ctx context.Context, id domain.ExtensionID, invoke func(ctx context.Context) ([]any, error)) (results []any, err error)
	Restart(id domain.ExtensionID)
	Status(id domain.ExtensionID) crash.Status
	Latency(id domain.ExtensionID) (p50 time.Duration, p95 time.Duration)
}

func New(
	now func() time.Time,
) Containment {
	return &monitor{
		now:       now,
		records:   map[domain.ExtensionID]*crash.Record{},
		latencies: map[domain.ExtensionID]*latencyRing{},
	}
}
