package runtime

import (
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/telemetry"
)

func CheckTelemetry(d *spec.Descriptor) error {
	t := d.Telemetry
	if t == nil {
		return nil
	}
	if t.Callback == nil && t.Probe == nil {
		return text.Invalid(d.ID, "telemetry declares no transport")
	}
	if err := checkTelemetryCallback(d, t.Callback); err != nil {
		return err
	}
	return checkTelemetryProbe(d, t.Probe)
}

func checkTelemetryCallback(
	d *spec.Descriptor,
	cb *telemetry.CallbackSpec,
) error {
	if cb == nil {
		return nil
	}
	if cb.Format != "json" {
		return text.Invalid(d.ID, "telemetry.callback has unsupported format %q", cb.Format)
	}
	if err := checkTelemetryFields(d.ID, "callback", cb.Fields); err != nil {
		return err
	}
	return checkRateLimits(d.ID, cb.RateLimits)
}

func checkTelemetryProbe(
	d *spec.Descriptor,
	probe *telemetry.ProbeSpec,
) error {
	if probe == nil {
		return nil
	}
	if probe.Format != "json" {
		return text.Invalid(d.ID, "telemetry.probe has unsupported format %q", probe.Format)
	}
	if len(probe.Command) == 0 || text.HasEmptyArg(probe.Command) {
		return text.Invalid(d.ID, "telemetry.probe.command must be fixed non-empty argv")
	}
	if strings.ContainsAny(strings.Join(probe.Command, ""), "{}") {
		return text.Invalid(d.ID, "telemetry.probe.command must be fixed argv")
	}
	if flag, found := text.Forbidden(probe.Command, d.Spawn.ForbidFlags); found {
		return text.Invalid(d.ID, "telemetry.probe.command contains forbidden flag %q", flag)
	}
	return checkTelemetryFields(d.ID, "probe", probe.Fields)
}

func checkTelemetryFields(
	id string,
	transport string,
	fields map[string]string,
) error {
	if len(fields) == 0 {
		return text.Invalid(id, "telemetry.%s maps no fields", transport)
	}
	for fact, path := range fields {
		if !knownFact(fact) {
			return text.Invalid(id, "telemetry.%s maps unknown fact %q", transport, fact)
		}
		if path == "" {
			return text.Invalid(id, "telemetry.%s fact %q has an empty path", transport, fact)
		}
	}
	return nil
}

func knownFact(fact string) bool {
	switch fact {
	case telemetry.FactContextCapacityTokens, telemetry.FactContextUsedTokens,
		telemetry.FactContextUsedPercent, telemetry.FactContextRemainPercent,
		telemetry.FactCostTotalUSD, telemetry.FactCostAPIDurationMS,
		telemetry.FactModelID, telemetry.FactModelDisplayName:
		return true
	default:
		return false
	}
}

func checkRateLimits(
	id string,
	windows []telemetry.RateLimitMap,
) error {
	seen := map[string]struct{}{}
	for _, w := range windows {
		if w.ID == "" {
			return text.Invalid(id, "telemetry.callback.rate_limits entry has no id")
		}
		if _, dup := seen[w.ID]; dup {
			return text.Invalid(id, "telemetry.callback.rate_limits has duplicate id %q", w.ID)
		}
		seen[w.ID] = struct{}{}
		if w.UsedPercent == "" && w.ResetsAt == "" {
			return text.Invalid(id, "telemetry.callback.rate_limits %q maps nothing", w.ID)
		}
	}
	return nil
}
