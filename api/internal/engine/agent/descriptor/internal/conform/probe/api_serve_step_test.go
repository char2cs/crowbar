package probe_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/step"
)

func TestServeAPI(t *testing.T) {
	api := spawning("cli")
	api.descriptor.Runtime.Transport = "api"
	dialed := api
	dialed.dialed = true
	refused := dialed
	refused.endpoint = errors.New("refused")
	cases := []struct {
		name string
		host fakeHost
		want step.Status
	}{
		{"not an api provider", spawning("cli"), step.StatusSkip},
		{"no serve declared", api, step.StatusSkip},
		{"dialed endpoint answers", dialed, step.StatusPass},
		{"dialed endpoint refuses", refused, step.StatusFail},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := probe.ServeAPI(t.Context(), tc.host)

			assert.Equal(t, tc.want, got.Status, got.Detail)
		})
	}
}
