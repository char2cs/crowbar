package feed_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/feed"
)

type chatSurface string

func (c chatSurface) TelemetryOnChatSurface(
	_ context.Context,
	threadID string,
) bool {
	return threadID == string(c)
}

func TestFeeding_TelemetryOnSurfaceFollowsTheThreadsSurface(t *testing.T) {
	built := feed.New(feed.Deps{Surface: chatSurface("t1")})

	assert.True(t, built.TelemetryOnSurface(t.Context(), "t1"))
	assert.False(t, built.TelemetryOnSurface(t.Context(), "t2"))
}
