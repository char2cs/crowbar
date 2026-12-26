package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/stream"
)

func TestRegistry_AnnouncesToTheServersListenersUntilTheyLeave(t *testing.T) {
	registry := stream.NewRegistry()
	notices, leave := registry.Join("crw_git")
	other, leaveOther := registry.Join("crw_other")
	defer leaveOther()

	registry.Announce("crw_git", []byte("one"))
	registry.Announce("crw_git", []byte("dropped while the first is unread"))

	require.Equal(t, []byte("one"), <-notices)
	assert.Empty(t, other)
	leave()
	leave()
	_, open := <-notices
	assert.False(t, open)
}
