package telemetrymap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapfield"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/mapvalue"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

const fullPercent = 100

func telemetryFacts(
	fields descriptor.FieldMap,
	decoded map[string]any,
) (out telemetry.Telemetry) {
	out.Context = contextFacts(fields, decoded)
	out.Cost = costFacts(fields, decoded)
	out.Model = modelFacts(fields, decoded)
	return out
}

func contextFacts(
	fields descriptor.FieldMap,
	decoded map[string]any,
) (
	usage *telemetry.ContextUsage,
) {
	capacity := factInt(fields, decoded, descriptor.FactContextCapacityTokens)
	used := factInt(fields, decoded, descriptor.FactContextUsedTokens)
	usedPercent := factFloat(fields, decoded, descriptor.FactContextUsedPercent)
	remainingPercent := factFloat(fields, decoded, descriptor.FactContextRemainPercent)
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
	decoded map[string]any,
) *telemetry.SessionCost {
	totalUSD := factFloat(fields, decoded, descriptor.FactCostTotalUSD)
	apiDuration := factInt(fields, decoded, descriptor.FactCostAPIDurationMS)
	if totalUSD == nil && apiDuration == nil {
		return nil
	}
	return &telemetry.SessionCost{TotalUSD: totalUSD, APIDurationMS: apiDuration}
}

func modelFacts(
	fields descriptor.FieldMap,
	decoded map[string]any,
) *telemetry.Identity {
	id := factString(fields, decoded, descriptor.FactModelID)
	name := factString(fields, decoded, descriptor.FactModelDisplayName)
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
	decoded map[string]any,
	fact string,
) *int {
	paths, mapped := fields[fact]
	if !mapped {
		return nil
	}
	value, ok := mapvalue.Int(decoded, paths)
	if !ok {
		return nil
	}
	return &value
}

func factFloat(
	fields descriptor.FieldMap,
	decoded map[string]any,
	fact string,
) *float64 {
	paths, mapped := fields[fact]
	if !mapped {
		return nil
	}
	value, ok := mapvalue.Float(decoded, paths)
	if !ok {
		return nil
	}
	return &value
}

func factString(
	fields descriptor.FieldMap,
	decoded map[string]any,
	fact string,
) string {
	paths, mapped := fields[fact]
	if !mapped {
		return ""
	}
	return mapfield.String(decoded, paths)
}
