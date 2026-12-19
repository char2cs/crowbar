package logring_test

import (
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/logring"
)

func TestNew_RecordsThroughWrappedHandlers(
	t *testing.T,
) {
	ring := logring.New()
	log := slog.New(ring.Wrap(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})))

	log.Info("first")

	stream := ring.Stream(0, slog.LevelInfo)
	defer stream.Close()
	require.Len(t, stream.Replay(), 1)
	assert.Equal(t, "first", stream.Replay()[0].Msg)
}
