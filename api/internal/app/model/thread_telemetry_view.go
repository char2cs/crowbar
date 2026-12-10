package model

import "time"

type ThreadTelemetryView struct {
	ObservedAt time.Time                `json:"observedAt"`
	Source     string                   `json:"source"`
	Context    *ThreadContextUsageView  `json:"context,omitempty"`
	RateLimits []ThreadRateLimitView    `json:"rateLimits,omitempty"`
	Cost       *ThreadSessionCostView   `json:"cost,omitempty"`
	Model      *ThreadModelIdentityView `json:"model,omitempty"`
}
