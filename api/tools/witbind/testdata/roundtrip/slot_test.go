//go:build roundtrip

package roundtrip

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlotRoundTrip(t *testing.T) {
	host := newHost(t)
	items, err := host.Guest.Slot(context.Background(), "surface", AllContexts())
	require.NoError(t, err)
	assert.Equal(t, SlotItems(), items)
}
