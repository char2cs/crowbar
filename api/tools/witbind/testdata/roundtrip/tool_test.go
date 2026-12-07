//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func TestToolMcpCallRoundTrip(t *testing.T) {
	host := newHost(t)
	for _, name := range []string{"done", "pending"} {
		t.Run(name, func(t *testing.T) {
			got, err := host.Guest.McpCall(context.Background(), name, `{"a":1}`, FullContext())
			require.NoError(t, err)
			assert.Equal(t, bindings.Result[bindings.ToolOutcome, bindings.Error]{Ok: ToolOutcomeFor(name)}, got)
		})
	}
}

func TestToolMcpCallDenied(t *testing.T) {
	host := newHost(t)
	got, err := host.Guest.McpCall(context.Background(), "denied-needs-approval", `{"a":1}`, FullContext())
	require.NoError(t, err)
	failure, _ := ErrorFor("denied-needs-approval")
	assert.Equal(t, bindings.Result[bindings.ToolOutcome, bindings.Error]{Err: failure, Failed: true}, got)
}
