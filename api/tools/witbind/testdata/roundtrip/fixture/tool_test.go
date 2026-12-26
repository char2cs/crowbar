//go:build roundtrip

package fixture_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
	rttypes "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/types"
)

func TestToolMcpCallRoundTrip(t *testing.T) {
	host := harness.New(t)
	for _, name := range []string{"done", "pending"} {
		t.Run(name, func(t *testing.T) {
			got, err := host.Guest.McpCall(context.Background(), name, `{"a":1}`, fixture.FullContext())
			require.NoError(t, err)
			assert.Equal(t, rtabi.Result[rttypes.ToolOutcome, rttypes.Error]{Ok: fixture.ToolOutcomeFor(name)}, got)
		})
	}
}

func TestToolMcpCallDenied(t *testing.T) {
	host := harness.New(t)
	got, err := host.Guest.McpCall(context.Background(), "denied-needs-approval", `{"a":1}`, fixture.FullContext())
	require.NoError(t, err)
	failure, _ := fixture.ErrorFor("denied-needs-approval")
	assert.Equal(t, rtabi.Result[rttypes.ToolOutcome, rttypes.Error]{Err: failure, Failed: true}, got)
}
