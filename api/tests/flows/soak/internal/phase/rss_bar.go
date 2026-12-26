package phase

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/sampler"
)

const (
	rssAllowanceKiB     = 1024
	goroutineTolerance  = 0.05
	minimumMeasured     = 2
	allowanceFloorHours = 1.0
	quarterDivisor      = 4
	percent             = 100
)

var (
	ErrBar           = errors.New("soak: bar missed")
	ErrTooFewSamples = errors.New("soak: too few samples after warm-up")
)

func Verify(
	series sampler.Series,
	window sampler.Window,
) error {
	measured := series.After(window.Warmup)
	if len(measured) < minimumMeasured {
		return fmt.Errorf("verify: %d of %d samples after warm-up: %w", len(measured), len(series), ErrTooFewSamples)
	}
	return errors.Join(
		rssBar(measured, window),
		goroutineBand(measured),
		lastCount("dead letters", series, func(s sampler.Sample) int { return s.DeadLetters }),
		lastCount("expired leases", series, func(s sampler.Sample) int { return s.ExpiredLeases }),
		restarts(series),
	)
}

func rssBar(
	measured sampler.Series,
	window sampler.Window,
) error {
	if window.Duration < sampler.WarmupThreshold {
		return nil
	}
	return rssGrowth(measured)
}

func rssGrowth(
	measured sampler.Series,
) error {
	quarter := max(len(measured)/quarterDivisor, 1)
	head := medianRSS(measured[:quarter])
	tail := medianRSS(measured[len(measured)-quarter:])
	span := measured[len(measured)-1].At - measured[0].At
	allowed := int64(float64(rssAllowanceKiB) * max(span.Hours(), allowanceFloorHours))
	growth := tail - head
	if growth <= allowed {
		return nil
	}
	return fmt.Errorf("rss median grew %d KiB over %s, allowed %d KiB: %w", growth, span.Round(time.Second), allowed, ErrBar)
}

func medianRSS(
	samples sampler.Series,
) int64 {
	values := make([]int64, len(samples))
	for index, sample := range samples {
		values[index] = sample.RSSKiB
	}
	slices.Sort(values)
	return values[len(values)/2]
}

func goroutineBand(
	measured sampler.Series,
) error {
	counts := make([]int, len(measured))
	for index, sample := range measured {
		counts[index] = sample.Goroutines
	}
	slices.Sort(counts)
	median := counts[len(counts)/2]
	slack := float64(median) * goroutineTolerance
	if float64(counts[0]) >= float64(median)-slack && float64(counts[len(counts)-1]) <= float64(median)+slack {
		return nil
	}
	return fmt.Errorf("goroutines ranged %d..%d around a median of %d, allowed ±%.0f %%: %w", counts[0], counts[len(counts)-1], median, goroutineTolerance*percent, ErrBar)
}

func lastCount(
	name string,
	series sampler.Series,
	pick func(sampler.Sample) int,
) error {
	count := pick(series[len(series)-1])
	if count == 0 {
		return nil
	}
	return fmt.Errorf("%d %s at the end, allowed 0: %w", count, name, ErrBar)
}

func restarts(
	series sampler.Series,
) error {
	seen := map[int]struct{}{}
	for _, sample := range series {
		seen[sample.PID] = struct{}{}
	}
	if len(seen) <= 1 {
		return nil
	}
	return fmt.Errorf("%d engine restarts, allowed 0: %w", len(seen)-1, ErrBar)
}
