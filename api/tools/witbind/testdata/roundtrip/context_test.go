//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/bindings"
)

func TestContextActivateRoundTrip(t *testing.T) {
	host := newHost(t)
	activated, err := host.Guest.Activate(context.Background(), FullContext())
	require.NoError(t, err)
	assert.Equal(t, bindings.Result[bindings.Unit, string]{}, activated)
}
