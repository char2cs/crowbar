package buffer_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/logring/internal/buffer"
)

func TestRing_Stream_Live_FiltersByLevel(
	t *testing.T,
) {
	ring := buffer.New()
	log, _ := newLogger(ring, slog.LevelDebug)
	stream := ring.Stream(0, slog.LevelWarn)
	defer stream.Close()

	log.Info("i")
	log.Error("e")

	assert.Equal(t, "e", (<-stream.Live()).Msg)
}

func TestRing_Stream_Close_IsIdempotentAndEndsTheLiveChannel(
	t *testing.T,
) {
	ring := buffer.New()
	log, _ := newLogger(ring, slog.LevelInfo)
	stream := ring.Stream(0, slog.LevelInfo)

	stream.Close()
	stream.Close()
	log.Info("after close")

	_, open := <-stream.Live()
	assert.False(t, open)
}
