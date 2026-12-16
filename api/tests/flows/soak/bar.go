package soak

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	rssAllowanceKiB     = 1024
	goroutineTolerance  = 0.05
	minimumMeasured     = 2
	allowanceFloorHours = 1.0
)

var (
	ErrBar           = errors.New("soak: bar missed")
	ErrTooFewSamples = errors.New("soak: too few samples after warm-up")
)

func Verify(
	series Series,
	window Window,
) error {
	measured := series.After(window.Warmup)
	if len(measured) < minimumMeasured {
		return fmt.Errorf("verify: %d of %d samples after warm-up: %w", len(measured), len(series), ErrTooFewSamples)
	}
	return errors.Join(
		rssGrowth(measured),
		goroutineBand(measured),
		lastCount("dead letters", series, func(s Sample) int { return s.DeadLetters }),
		lastCount("expired leases", series, func(s Sample) int { return s.ExpiredLeases }),
		restarts(series),
	)
}

func rssGrowth(
	measured Series,
) error {
	first, last := measured[0], measured[len(measured)-1]
	hours := max((last.At - first.At).Hours(), allowanceFloorHours)
	allowed := int64(float64(rssAllowanceKiB) * hours)
	growth := last.RSSKiB - first.RSSKiB
	if growth <= allowed {
		return nil
	}
	return fmt.Errorf("rss grew %d KiB over %s, allowed %d KiB: %w", growth, (last.At - first.At).Round(time.Second), allowed, ErrBar)
}

func goroutineBand(
	measured Series,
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
	return fmt.Errorf("goroutines ranged %d..%d around a median of %d, allowed ±5 %%: %w", counts[0], counts[len(counts)-1], median, ErrBar)
}

func lastCount(
	name string,
	series Series,
	pick func(Sample) int,
) error {
	count := pick(series[len(series)-1])
	if count == 0 {
		return nil
	}
	return fmt.Errorf("%d %s at the end, allowed 0: %w", count, name, ErrBar)
}

func restarts(
	series Series,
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
