package outboundmap_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping/internal/outboundmap"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

func routingDescriptor() (d *descriptor.Descriptor) {
	d = &descriptor.Descriptor{
		ID: "route",
		Events: map[string]descriptor.EventSpec{
			"prompt":   {Out: descriptor.WireRef{"turn/start"}, OpensTurn: true, Transport: "api"},
			"turn_end": {In: descriptor.WireRef{"Stop"}},
		},
		Surfaces: map[string]descriptor.SurfaceSpec{
			"chat": {Channel: descriptor.ChannelAPI},
		},
	}
	d.Runtime.Transport = "hooks"
	return d
}

func TestOutboundRouting_TransportFor(t *testing.T) {
	tests := []struct {
		name  string
		event string
		want  string
	}{
		{name: "event override", event: "prompt", want: "api"},
		{name: "runtime default", event: "turn_end", want: "hooks"},
		{name: "undeclared event uses the runtime default", event: "nope", want: "hooks"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			routing := outboundmap.NewOutboundRouting(routingDescriptor())

			assert.Equal(t, test.want, routing.TransportFor(test.event))
		})
	}
}

func TestOutboundRouting_OpensTurn(t *testing.T) {
	routing := outboundmap.NewOutboundRouting(routingDescriptor())

	assert.True(t, routing.OpensTurn("prompt"))
	assert.False(t, routing.OpensTurn("turn_end"))
	assert.False(t, routing.OpensTurn("nope"))
}

func TestOutboundRouting_SurfaceChannel(t *testing.T) {
	routing := outboundmap.NewOutboundRouting(routingDescriptor())

	assert.Equal(t, "api", routing.SurfaceChannel("chat"))
	assert.Empty(t, routing.SurfaceChannel("terminal"))
}

func TestOutboundRouting_EventSurfacesMatchesTheDescriptor(t *testing.T) {
	d := routingDescriptor()

	assert.Equal(t, d.EventSurfaces("prompt"), outboundmap.NewOutboundRouting(d).EventSurfaces("prompt"))
}
