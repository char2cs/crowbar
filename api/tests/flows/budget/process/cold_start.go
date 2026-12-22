package process

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"
	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/session"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

const (
	starts     = 20
	coldDir    = "c"
	healthPoll = 2 * time.Millisecond
)

func (p *probe) coldStarts(
	ctx context.Context,
) (
	samples limit.Samples,
	err error,
) {
	spec, _, err := session.NewSpec(ctx, p.config.Binary, p.config.Fakes, filepath.Join(p.root, coldDir))
	if err != nil {
		return nil, fmt.Errorf("cold start: %w", err)
	}
	spec.Timeouts.Poll = healthPoll
	if _, err = startOnce(ctx, spec); err != nil {
		return nil, fmt.Errorf("cold start: first boot: %w", err)
	}
	for range starts {
		elapsed, startErr := startOnce(ctx, spec)
		if startErr != nil {
			return samples, fmt.Errorf("cold start: %w", startErr)
		}
		samples = append(samples, elapsed)
	}
	return samples, nil
}

func startOnce(
	ctx context.Context,
	spec engine.Spec,
) (
	elapsed time.Duration,
	err error,
) {
	start := time.Now()
	open, err := session.OpenSession(ctx, spec)
	if err != nil {
		return 0, err
	}
	elapsed = time.Since(start)
	return elapsed, open.Close(ctx)
}
