package telemetry

import "time"

type RateLimitWindow struct {
	ID          string
	Label       string
	UsedPercent *float64
	ResetsAt    *time.Time
}
