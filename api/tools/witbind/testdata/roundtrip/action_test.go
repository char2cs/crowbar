//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func TestActionRoundTrip(t *testing.T) {
	host := newHost(t)
	for _, id := range ActionIDs() {
		t.Run(id, func(t *testing.T) {
			got, err := host.Guest.Action(context.Background(), id, FullContext(), `{"v":1}`)
			require.NoError(t, err)
			assert.Equal(t, bindings.Result[bindings.ActionResult, bindings.Error]{Ok: ActionResultFor(id)}, got)
		})
	}
}

func TestActionUnknownID(t *testing.T) {
	host := newHost(t)
	got, err := host.Guest.Action(context.Background(), "missing", FullContext(), `{"v":1}`)
	require.NoError(t, err)
	assert.Equal(t, bindings.Result[bindings.ActionResult, bindings.Error]{
		Err:    bindings.ErrorNotFound{Value: "missing"},
		Failed: true,
	}, got)
}
