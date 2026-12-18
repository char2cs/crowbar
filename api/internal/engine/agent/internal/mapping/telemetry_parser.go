package mapping

import (
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"
)

var (
	ErrTelemetryUnsupported = errors.New("agents: provider declares no telemetry")

	ErrUnsupportedTelemetryFormat = errors.New("agents: unsupported telemetry format")
)

const jsonTelemetryFormat = "json"

type TelemetryParser struct {
	descriptor *descriptor.Descriptor
}

func NewTelemetryParser(d *descriptor.Descriptor) TelemetryParser {
	return TelemetryParser{descriptor: d}
}

func (p TelemetryParser) ParseTelemetry(
	raw []byte,
	now time.Time,
	channel session.Channel,
) (
	telemetry.Telemetry,
	error,
) {
	if p.descriptor == nil {
		return telemetry.Telemetry{}, ErrTelemetryUnsupported
	}
	format, fields, windows, ok := p.callbackMapping(channel)
	if !ok {
		return telemetry.Telemetry{}, ErrTelemetryUnsupported
	}
	decoded, err := decodeTelemetry(format, raw)
	if err != nil {
		return telemetry.Telemetry{}, err
	}
	out := telemetryFacts(fields, decoded)
	out.RateLimits = telemetryRateLimits(windows, decoded)
	out.ObservedAt = now
	out.Source = telemetry.SourceCallback
	return out, nil
}

func (p TelemetryParser) ParseProbe(
	raw []byte,
	now time.Time,
) (
	telemetry.Telemetry,
	error,
) {
	probe := p.probeSpec()
	if probe == nil {
		return telemetry.Telemetry{}, ErrTelemetryUnsupported
	}
	decoded, err := decodeTelemetry(probe.Format, raw)
	if err != nil {
		return telemetry.Telemetry{}, err
	}
	out := telemetryFacts(telemetryFieldMap(probe.Fields), decoded)
	out.ObservedAt = now
	out.Source = telemetry.SourceProbe
	return out, nil
}

func (p TelemetryParser) probeSpec() *descriptor.TelemetryProbeSpec {
	if p.descriptor == nil || p.descriptor.Telemetry == nil {
		return nil
	}
	return p.descriptor.Telemetry.Probe
}

func (p TelemetryParser) callbackMapping(channel session.Channel) (
	format string,
	fields descriptor.FieldMap,
	windows []descriptor.TelemetryRateLimitMap,
	ok bool,
) {
	callback := p.descriptor.Telemetry
	if callback != nil && callback.Callback != nil {
		declared := callback.Callback
		return declared.Format, telemetryFieldMap(declared.Fields), declared.RateLimits, true
	}
	fields, declared := p.descriptor.EventFieldsFor(descriptor.HookTelemetry, channel)
	if !declared || len(fields) == 0 {
		return "", nil, nil, false
	}
	return jsonTelemetryFormat, fields, p.eventRateLimits(), true
}

func (p TelemetryParser) eventRateLimits() (windows []descriptor.TelemetryRateLimitMap) {
	for _, window := range p.descriptor.Events[descriptor.HookTelemetry].RateLimits {
		windows = append(windows, descriptor.TelemetryRateLimitMap(window))
	}
	return windows
}
