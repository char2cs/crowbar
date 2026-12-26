package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type idleRuntime struct{}

func (idleRuntime) Runtime(
	context.Context,
	*spec.Descriptor,
) (
	providerport.Runtime,
	error,
) {
	return providerport.Runtime{}, nil
}

func TestSession_RunCLI(t *testing.T) {
	cases := []struct {
		name    string
		cmd     string
		want    string
		wantErr bool
	}{
		{"output is returned", "echo ok", "ok\n", false},
		{"a failing CLI is an error", "exit 1", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			descriptor := &spec.Descriptor{ID: "acme"}
			descriptor.Spawn.Cmd = "sh"
			session, err := live.New(t.Context(), idleRuntime{}, descriptor, live.Options{}.WithDefaults())
			require.NoError(t, err)
			defer session.Close(t.Context())

			output, err := session.RunCLI(t.Context(), "-c", tc.cmd)

			assert.Equal(t, tc.wantErr, err != nil, "%v", err)
			assert.Equal(t, tc.want, output)
		})
	}
}
