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

func TestActionRoundTrip(t *testing.T) {
	host := harness.New(t)
	for _, id := range fixture.ActionIDs() {
		t.Run(id, func(t *testing.T) {
			got, err := host.Guest.Action(context.Background(), id, fixture.FullContext(), `{"v":1}`)
			require.NoError(t, err)
			assert.Equal(t, rtabi.Result[rttypes.ActionResult, rttypes.Error]{Ok: fixture.ActionResultFor(id)}, got)
		})
	}
}

func TestActionUnknownID(t *testing.T) {
	host := harness.New(t)
	got, err := host.Guest.Action(context.Background(), "missing", fixture.FullContext(), `{"v":1}`)
	require.NoError(t, err)
	assert.Equal(t, rtabi.Result[rttypes.ActionResult, rttypes.Error]{
		Err:    rttypes.ErrorNotFound{Value: "missing"},
		Failed: true,
	}, got)
}
