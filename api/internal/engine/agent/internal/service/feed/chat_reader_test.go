package feed_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"
)

var (
	_ mcp.CoreThreads  = feed.ChatReader(nil)
	_ mcp.CoreChatLogs = feed.ChatReader(nil)
)

func TestNewChatReader_AThreadThatIsGoneIsRefused(t *testing.T) {
	_, err := feed.NewChatReader(listed{}, nil).ReadChatLog(t.Context(), "nope")

	require.Error(t, err)
}
