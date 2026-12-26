package telemetrymap

import (
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/payload"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/telemetry"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

var (
	ErrUnsupported = errors.New("agents: provider declares no telemetry")

	ErrUnsupportedFormat = errors.New("agents: unsupported telemetry format")
)

const jsonTelemetryFormat = "json"

type parsing struct {
	descriptor *descriptor.Descriptor
	reader     payload.Payload[descriptor.Expr]
}

func NewParser(
	d *descriptor.Descriptor,
	resolve payload.Resolver[descriptor.Expr],
) Parser {
	return &parsing{descriptor: d, reader: payload.Payload[descriptor.Expr]{Resolve: resolve}}
}

func (p *parsing) ParseTelemetry(
	raw []byte,
	now time.Time,
	channel model.Channel,
) (
	telemetry.Telemetry,
	error,
) {
	if p.descriptor == nil {
		return telemetry.Telemetry{}, ErrUnsupported
	}
	format, fields, windows, ok := p.callbackMapping(channel)
	if !ok {
		return telemetry.Telemetry{}, ErrUnsupported
	}
	decoded, err := decodeTelemetry(format, raw)
	if err != nil {
		return telemetry.Telemetry{}, err
	}
	out := telemetryFacts(fields, p.reader.Over(decoded))
	out.RateLimits = telemetryRateLimits(windows, p.reader.Over(decoded))
	out.ObservedAt = now
	out.Source = telemetry.SourceCallback
	return out, nil
}

func (p *parsing) ParseProbe(
	raw []byte,
	now time.Time,
) (
	telemetry.Telemetry,
	error,
) {
	probe := p.probeSpec()
	if probe == nil {
		return telemetry.Telemetry{}, ErrUnsupported
	}
	decoded, err := decodeTelemetry(probe.Format, raw)
	if err != nil {
		return telemetry.Telemetry{}, err
	}
	out := telemetryFacts(telemetryFieldMap(probe.Fields), p.reader.Over(decoded))
	out.ObservedAt = now
	out.Source = telemetry.SourceProbe
	return out, nil
}

func (p *parsing) probeSpec() *descriptor.TelemetryProbeSpec {
	if p.descriptor == nil || p.descriptor.Telemetry == nil {
		return nil
	}
	return p.descriptor.Telemetry.Probe
}

func (p *parsing) callbackMapping(channel model.Channel) (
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

func (p *parsing) eventRateLimits() (windows []descriptor.TelemetryRateLimitMap) {
	for _, window := range p.descriptor.Events[descriptor.HookTelemetry].RateLimits {
		windows = append(windows, descriptor.TelemetryRateLimitMap(window))
	}
	return windows
}
