package agent

import (
	"fmt"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type conformHooks struct {
	inbound   mapping.Inbound
	telemetry mapping.TelemetryParser
}

func newConformHooks(d *descriptor.Descriptor) conformHooks {
	return conformHooks{
		inbound:   mapping.NewInbound(d, injection.NewOrigin(d)),
		telemetry: mapping.NewTelemetryParser(d),
	}
}

func (h conformHooks) ParseHook(
	canonical string,
	payload []byte,
) error {
	if _, err := h.inbound.Parse(canonical, payload, model.ChannelHooks); err != nil {
		return fmt.Errorf("agent: conform hook %s: %w", canonical, err)
	}
	return nil
}

func (h conformHooks) ParseTelemetry(
	payload []byte,
	now time.Time,
) error {
	if _, err := h.telemetry.ParseTelemetry(payload, now, model.ChannelHooks); err != nil {
		return fmt.Errorf("agent: conform telemetry: %w", err)
	}
	return nil
}
