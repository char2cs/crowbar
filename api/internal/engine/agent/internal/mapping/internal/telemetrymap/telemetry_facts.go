package telemetrymap

import (
	"encoding/json"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

const fullPercent = 100

func telemetryFacts(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
) (out telemetry.Telemetry) {
	out.Context = contextFacts(fields, source)
	out.Cost = costFacts(fields, source)
	out.Model = modelFacts(fields, source)
	return out
}

func contextFacts(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
) (
	usage *telemetry.ContextUsage,
) {
	capacity := factInt(fields, source, descriptor.FactContextCapacityTokens)
	used := factInt(fields, source, descriptor.FactContextUsedTokens)
	usedPercent := factFloat(fields, source, descriptor.FactContextUsedPercent)
	remainingPercent := factFloat(fields, source, descriptor.FactContextRemainPercent)
	reportsNothing := capacity == nil && used == nil && usedPercent == nil && remainingPercent == nil
	if reportsNothing {
		return nil
	}
	usage = &telemetry.ContextUsage{
		CapacityTokens:   capacity,
		UsedTokens:       used,
		UsedPercent:      usedPercent,
		RemainingPercent: remainingPercent,
	}
	deriveContextPercents(usage)
	return usage
}

func costFacts(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
) *telemetry.SessionCost {
	totalUSD := factFloat(fields, source, descriptor.FactCostTotalUSD)
	apiDuration := factInt(fields, source, descriptor.FactCostAPIDurationMS)
	if totalUSD == nil && apiDuration == nil {
		return nil
	}
	return &telemetry.SessionCost{TotalUSD: totalUSD, APIDurationMS: apiDuration}
}

func modelFacts(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
) *telemetry.Identity {
	id := factString(fields, source, descriptor.FactModelID)
	name := factString(fields, source, descriptor.FactModelDisplayName)
	if id == "" && name == "" {
		return nil
	}
	return &telemetry.Identity{ID: id, DisplayName: name}
}

func deriveContextPercents(usage *telemetry.ContextUsage) {
	canDeriveUsed := usage.UsedPercent == nil &&
		usage.CapacityTokens != nil &&
		usage.UsedTokens != nil &&
		*usage.CapacityTokens > 0
	if canDeriveUsed {
		percent := float64(*usage.UsedTokens) / float64(*usage.CapacityTokens) * fullPercent
		usage.UsedPercent = &percent
	}
	if usage.RemainingPercent == nil && usage.UsedPercent != nil {
		remaining := fullPercent - *usage.UsedPercent
		usage.RemainingPercent = &remaining
	}
}

func factInt(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
	fact string,
) *int {
	paths, mapped := fields[fact]
	if !mapped {
		return nil
	}
	value, ok := source.Int(paths)
	if !ok {
		return nil
	}
	return &value
}

func factFloat(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
	fact string,
) *float64 {
	paths, mapped := fields[fact]
	if !mapped {
		return nil
	}
	value, ok := source.Float(paths)
	if !ok {
		return nil
	}
	return &value
}

func factString(
	fields descriptor.FieldMap,
	source payload.Payload[descriptor.Expr],
	fact string,
) string {
	paths, mapped := fields[fact]
	if !mapped {
		return ""
	}
	return source.String(paths)
}

func decodeTelemetry(
	format string,
	raw []byte,
) (
	decoded map[string]any,
	err error,
) {
	if format != jsonTelemetryFormat {
		return nil, fmt.Errorf("%w %q", ErrUnsupportedFormat, format)
	}
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	if err = json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("agents: parse telemetry payload: %w", err)
	}
	return decoded, nil
}

func telemetryFieldMap(declared map[string]string) (out descriptor.FieldMap) {
	out = make(descriptor.FieldMap, len(declared))
	for fact, path := range declared {
		out[fact] = descriptor.Paths(path)
	}
	return out
}

func telemetryRateLimits(
	windows []descriptor.TelemetryRateLimitMap,
	source payload.Payload[descriptor.Expr],
) (
	out []telemetry.RateLimitWindow,
) {
	out = make([]telemetry.RateLimitWindow, 0, len(windows))
	for _, declared := range windows {
		window := rateLimitWindow(declared, source)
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
	source payload.Payload[descriptor.Expr],
) (
	window telemetry.RateLimitWindow,
) {
	window = telemetry.RateLimitWindow{ID: declared.ID, Label: declared.Label}
	percent, ok := source.Float(descriptor.Paths(declared.UsedPercent))
	if ok {
		window.UsedPercent = &percent
	}
	resetsAt, ok := source.Time(descriptor.Paths(declared.ResetsAt))
	if ok {
		window.ResetsAt = &resetsAt
	}
	return window
}
