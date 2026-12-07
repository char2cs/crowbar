package model

import "time"

const (
	TelemetrySourceCallback = "callback"
	TelemetrySourceProbe    = "probe"
)

type Telemetry struct {
	ObservedAt time.Time
	Source     string

	Context    *ContextUsage
	RateLimits []RateLimitWindow
	Cost       *SessionCost
	Model      *Identity
}

func (t Telemetry) Empty() bool {
	return t.Context == nil && len(t.RateLimits) == 0 && t.Cost == nil && t.Model == nil
}
