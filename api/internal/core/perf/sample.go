package perf

import "time"

type Sample struct {
	Name       string    `json:"name"`
	DurationMS float64   `json:"durationMs"`
	At         time.Time `json:"at"`
}
