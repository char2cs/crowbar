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
)

func TestContextActivateRoundTrip(t *testing.T) {
	host := harness.New(t)
	activated, err := host.Guest.Activate(context.Background(), fixture.FullContext())
	require.NoError(t, err)
	assert.Equal(t, rtabi.Result[rtabi.Unit, string]{}, activated)
}
