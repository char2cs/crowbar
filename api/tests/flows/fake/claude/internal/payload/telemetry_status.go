package payload

import (
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/progress"
)

func contextNames() map[string]string {
	return map[string]string{
		"capacity_tokens":   "context_window_size",
		"used_tokens":       "total_input_tokens",
		"used_percent":      "used_percentage",
		"remaining_percent": "remaining_percentage",
	}
}

func costNames() map[string]string {
	return map[string]string{"total_usd": "total_cost_usd", "api_duration_ms": "total_api_duration_ms"}
}

func windowNames() map[string]string {
	return map[string]string{"used_percent": "used_percentage", "resets_at": "resets_at"}
}

func StatusFields(
	action progress.Telemetry,
) (
	fields Payload,
) {
	window := renamed(action.Context, contextNames())
	if _, counted := window["total_input_tokens"]; !counted && action.InputTokens > 0 {
		window["total_input_tokens"] = action.InputTokens
	}
	if action.OutputTokens > 0 {
		window["total_output_tokens"] = action.OutputTokens
	}
	fields = Payload{"context_window": window, "cost": renamed(action.Cost, costNames())}
	if len(action.Model) > 0 {
		fields["model"] = Payload(action.Model)
	}
	if len(action.RateLimits) > 0 {
		fields["rate_limits"] = rateLimits(action.RateLimits)
	}
	return fields
}

func rateLimits(
	windows map[string]any,
) (
	limits Payload,
) {
	limits = Payload{}
	for name, window := range windows {
		values, _ := window.(map[string]any)
		limits[name] = renamed(values, windowNames())
	}
	return limits
}

func renamed(
	source map[string]any,
	names map[string]string,
) (
	target Payload,
) {
	target = Payload{}
	for key, value := range source {
		if name, known := names[key]; known {
			target[name] = value
		}
	}
	return target
}
