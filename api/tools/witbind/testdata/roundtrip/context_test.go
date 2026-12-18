//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rtabi "github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings/abi"
)

func TestContextActivateRoundTrip(t *testing.T) {
	host := newHost(t)
	activated, err := host.Guest.Activate(context.Background(), FullContext())
	require.NoError(t, err)
	assert.Equal(t, rtabi.Result[rtabi.Unit, string]{}, activated)
}
