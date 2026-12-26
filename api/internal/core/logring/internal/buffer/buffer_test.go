package buffer_test

import (
	"bytes"
	"log/slog"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/logring/internal/buffer"
)

func newLogger(
	ring *buffer.Buffer,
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

type replayCase struct {
	total     int
	since     uint64
	level     slog.Level
	wantFirst uint64
	wantLen   int
	wantReset bool
}

func TestRing_Stream_Replay(
	t *testing.T,
) {
	cases := map[string]replayCase{
		"since zero replays the last 500":         {total: 5100, level: slog.LevelInfo, wantFirst: 4601, wantLen: 500},
		"since zero below the cap replays all":    {total: 300, level: slog.LevelInfo, wantFirst: 1, wantLen: 300},
		"empty ring":                              {level: slog.LevelInfo},
		"since set replays the rest":              {total: 10, since: 3, level: slog.LevelInfo, wantFirst: 4, wantLen: 7},
		"since the second to last":                {total: 10, since: 9, level: slog.LevelInfo, wantFirst: 10, wantLen: 1},
		"since set bounded by the ring":           {total: 5100, since: 100, level: slog.LevelInfo, wantFirst: 101, wantLen: 5000},
		"since set inside the ring":               {total: 5100, since: 4000, level: slog.LevelInfo, wantFirst: 4001, wantLen: 1100},
		"since current replays nothing":           {total: 10, since: 10, level: slog.LevelInfo},
		"since newer resets and replays last 500": {total: 5100, since: 9999, level: slog.LevelInfo, wantFirst: 4601, wantLen: 500, wantReset: true},
		"since newer on a small ring resets":      {total: 10, since: 11, level: slog.LevelInfo, wantFirst: 1, wantLen: 10, wantReset: true},
		"level filters the replay":                {total: 10, level: slog.LevelWarn, wantFirst: 2, wantLen: 5},
		"level filters with since":                {total: 10, since: 5, level: slog.LevelWarn, wantFirst: 6, wantLen: 3},
		"level above every record":                {total: 10, level: slog.LevelError},
		"level filters a wrapped ring":            {total: 5100, level: slog.LevelWarn, wantFirst: 4602, wantLen: 250},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assertReplay(t, tc)
		})
	}
}

func assertReplay(
	t *testing.T,
	tc replayCase,
) {
	t.Helper()
	ring := buffer.New()
	log, _ := newLogger(ring, slog.LevelDebug)
	logAlternating(log, tc.total)
	label := strconv.Itoa(tc.total) + " since " + strconv.FormatUint(tc.since, 10)

	stream := ring.Stream(tc.since, tc.level)
	defer stream.Close()

	require.Len(t, stream.Replay(), tc.wantLen, label)
	assert.Equal(t, tc.wantReset, stream.Reset(), label)
	assert.Equal(t, uint64(tc.total), stream.Seq(), label)
	if tc.wantLen > 0 {
		assert.Equal(t, tc.wantFirst, stream.Replay()[0].Seq, label)
	}
}
