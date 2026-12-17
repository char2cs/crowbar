package logring_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/logring"
)

func newLogger(
	ring logring.Ring,
	level slog.Level,
) (
	*slog.Logger,
	*bytes.Buffer,
) {
	var next bytes.Buffer
	return slog.New(ring.Wrap(slog.NewTextHandler(&next, &slog.HandlerOptions{Level: level}))), &next
}

func logAlternating(
	log *slog.Logger,
	count int,
) {
	for i := 1; i <= count; i++ {
		logOne(log, i)
	}
}

func logOne(
	log *slog.Logger,
	seq int,
) {
	if seq%2 == 0 {
		log.Warn("even")
		return
	}
	log.Info("odd")
}

func TestNew_RecordsThroughWrappedHandlers(
	t *testing.T,
) {
	ring := logring.New()
	log, _ := newLogger(ring, slog.LevelInfo)

	log.Info("first")

	stream := ring.Stream(0, slog.LevelInfo)
	defer stream.Close()
	require.Len(t, stream.Snapshot().Records, 1)
	assert.Equal(t, "first", stream.Snapshot().Records[0].Msg)
}
