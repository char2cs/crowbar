package announce_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/announce"
)

func TestNew_HasNothingToDeliverBeforeAnAnnouncement(t *testing.T) {
	announcer := announce.New(&counted{})

	errands, err := announcer.Undelivered(t.Context(), demoID)

	require.NoError(t, err)
	assert.Empty(t, errands)
}
