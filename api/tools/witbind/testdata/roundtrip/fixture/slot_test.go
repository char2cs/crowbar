//go:build roundtrip

package fixture_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/fixture"
	"github.com/char2cs/crowbar/api/tools/witbind/testdata/roundtrip/harness"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlotRoundTrip(t *testing.T) {
	host := harness.New(t)
	items, err := host.Guest.Slot(context.Background(), "surface", fixture.AllContexts())
	require.NoError(t, err)
	assert.Equal(t, fixture.SlotItems(), items)
}
