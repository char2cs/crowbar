package telemetrymap

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type Channel struct {
	descriptor *descriptor.Descriptor
}

func NewChannel(d *descriptor.Descriptor) Channel {
	return Channel{descriptor: d}
}

func (c Channel) Carries() string {
	declared := c.descriptor.Telemetry
	if declared != nil && declared.Callback != nil {
		return string(descriptor.ChannelHooks)
	}
	if declared != nil {
		return ""
	}
	_, hooked := c.descriptor.Events[descriptor.HookTelemetry]
	if !hooked {
		return ""
	}
	return c.descriptor.TransportFor(descriptor.HookTelemetry)
}

func (c Channel) OnSurface(surface string) bool {
	carries := c.Carries()
	if carries == "" {
		return true
	}
	declared := string(c.descriptor.SurfaceChannel(surface))
	return declared == "" || declared == carries
}
