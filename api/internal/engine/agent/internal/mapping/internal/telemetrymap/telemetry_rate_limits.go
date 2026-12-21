package telemetrymap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

func telemetryRateLimits(
	windows []descriptor.TelemetryRateLimitMap,
	decoded map[string]any,
) (
	out []telemetry.RateLimitWindow,
) {
	out = make([]telemetry.RateLimitWindow, 0, len(windows))
	for _, declared := range windows {
		window := rateLimitWindow(declared, decoded)
		if window.UsedPercent != nil || window.ResetsAt != nil {
			out = append(out, window)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func rateLimitWindow(
	declared descriptor.TelemetryRateLimitMap,
	decoded map[string]any,
) (
	window telemetry.RateLimitWindow,
) {
	window = telemetry.RateLimitWindow{ID: declared.ID, Label: declared.Label}
	percent, ok := mapvalue.Float(decoded, descriptor.Paths(declared.UsedPercent))
	if ok {
		window.UsedPercent = &percent
	}
	resetsAt, ok := mapvalue.Time(decoded, descriptor.Paths(declared.ResetsAt))
	if ok {
		window.ResetsAt = &resetsAt
	}
	return window
}
