package sampler

import "time"

const (
	fullWarmup      = time.Hour
	WarmupThreshold = 2 * time.Hour
	samplesPerRun   = 240
	shortestSample  = time.Second
	longestSample   = time.Minute
	shortWarmupDiv  = 2
)

type Window struct {
	Warmup   time.Duration
	Duration time.Duration
}

func PlanWindow(
	duration time.Duration,
) Window {
	if duration >= WarmupThreshold {
		return Window{Warmup: fullWarmup, Duration: duration}
	}
	return Window{Warmup: duration / shortWarmupDiv, Duration: duration}
}

func (w Window) Interval() time.Duration {
	return min(max(w.Duration/samplesPerRun, shortestSample), longestSample)
}
