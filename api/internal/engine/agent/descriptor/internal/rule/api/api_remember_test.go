package api_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/api"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

func TestAPITransport_RememberNeedsAFramePickedAndAValueNamed(t *testing.T) {
	step := func(mutate func(*api.FrameCapture)) *spec.Descriptor {
		d := withWebsocket(valid())
		c := api.FrameCapture{In: wire.Ref{"event"}, When: wire.WhenMap{"type": {"agent.step"}}, Capture: map[string]string{"step": "payload.iteration"}}
		mutate(&c)
		d.Runtime.API.Remember = []api.FrameCapture{c}
		return d
	}
	require.NoError(t, rule.Apply(step(func(*api.FrameCapture) {})))

	for name, tc := range map[string]struct {
		mutate  func(*api.FrameCapture)
		wantMsg string
	}{
		"no frame":      {func(c *api.FrameCapture) { c.In = nil }, "remember[0].in"},
		"no capture":    {func(c *api.FrameCapture) { c.Capture = nil }, "remember[0].capture"},
		"a blank name":  {func(c *api.FrameCapture) { c.Capture = map[string]string{" ": "payload.n"} }, "remember[0].capture"},
		"a blank path":  {func(c *api.FrameCapture) { c.Capture = map[string]string{"step": ""} }, "remember[0].capture"},
		"a bad path":    {func(c *api.FrameCapture) { c.Capture = map[string]string{"step": "payload n"} }, "remember[0].capture"},
		"a dotted name": {func(c *api.FrameCapture) { c.Capture = map[string]string{"a.b": "payload.n"} }, "remember[0].capture"},
	} {
		t.Run(name, func(t *testing.T) {
			err := rule.Apply(step(tc.mutate))

			require.ErrorIs(t, err, text.ErrInvalidDescriptor)
			assert.Contains(t, err.Error(), tc.wantMsg)
		})
	}
}
