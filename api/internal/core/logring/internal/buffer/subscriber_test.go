package buffer_test

import (
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/logring/internal/buffer"
)

func TestRing_Stream_SlowReader_IsDroppedAndTheLiveChannelCloses(
	t *testing.T,
) {
	ring := buffer.New()
	log, _ := newLogger(ring, slog.LevelInfo)
	slow := ring.Stream(0, slog.LevelInfo)
	logAlternating(log, 300)

	delivered := 0
	for range slow.Live() {
		delivered++
	}

	assert.Equal(t, 256, delivered)
	slow.Close()
}
