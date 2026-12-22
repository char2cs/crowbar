package telemetryview

import "time"

type View struct {
	ObservedAt time.Time          `json:"observedAt"`
	Source     string             `json:"source"`
	Context    *ContextUsageView  `json:"context,omitempty"`
	RateLimits []RateLimitView    `json:"rateLimits,omitempty"`
	Cost       *SessionCostView   `json:"cost,omitempty"`
	Model      *ModelIdentityView `json:"model,omitempty"`
}
