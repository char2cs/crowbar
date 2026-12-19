package agent

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/origin"
)

type conformHooks struct {
	inbound   mapping.Inbound
	telemetry mapping.TelemetryParser
}

func newConformHooks(d *descriptor.Descriptor) conformHooks {
	return conformHooks{
		inbound:   mapping.NewInbound(d, origin.NewMatcher(d)),
		telemetry: mapping.NewTelemetryParser(d),
	}
}

func (h conformHooks) ParseHook(
	canonical string,
	payload []byte,
) error {
	if _, err := h.inbound.Parse(canonical, payload, session.ChannelHooks); err != nil {
		return fmt.Errorf("agent: conform hook %s: %w", canonical, err)
	}
	return nil
}

func (h conformHooks) ParseTelemetry(
	payload []byte,
	now time.Time,
) error {
	if _, err := h.telemetry.ParseTelemetry(payload, now, session.ChannelHooks); err != nil {
		return fmt.Errorf("agent: conform telemetry: %w", err)
	}
	return nil
}
