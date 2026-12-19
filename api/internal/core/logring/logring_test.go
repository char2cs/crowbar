package logring_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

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
	require.Len(t, stream.Replay(), 1)
	assert.Equal(t, "first", stream.Replay()[0].Msg)
}

var errWrapped = errors.New("wrapped handler failed")

type failingHandler struct{}

func (failingHandler) Enabled(
	_ context.Context,
	_ slog.Level,
) bool {
	return true
}

func (failingHandler) Handle(
	_ context.Context,
	_ slog.Record,
) error {
	return errWrapped
}

func (h failingHandler) WithAttrs(
	_ []slog.Attr,
) slog.Handler {
	return h
}

func (h failingHandler) WithGroup(
	_ string,
) slog.Handler {
	return h
}

func TestRing_Wrap_Record_KeepsStructuredFieldsAndRedactsSensitiveKeys(
	t *testing.T,
) {
	ring := logring.New()
	log, next := newLogger(ring, slog.LevelInfo)
	log = log.With("component", "release", "api_key", "k").WithGroup("g")

	log.Warn("hello", "n", 3, "ok", true, "err", assert.AnError, "long", strings.Repeat("x", 3000), "token", "t",
		slog.Group("in", "a", 1, "Password", "p"), slog.Group("", "inline", 1), "", "dropped")

	stream := ring.Stream(0, slog.LevelInfo)
	defer stream.Close()
	record := stream.Replay()[0]
	assert.Equal(t, "release", record.Component)
	assert.Equal(t, "log", record.Type)
	assert.Equal(t, "warn", record.Level)
	assert.Equal(t, map[string]any{
		"api_key": "[redacted]", "g.token": "[redacted]", "g.in.Password": "[redacted]",
		"g.in.a": int64(1), "g.inline": int64(1), "g.n": int64(3), "g.ok": true, "g.err": assert.AnError.Error(),
		"g.long": strings.Repeat("x", 2048),
	}, record.Fields)
	assert.Contains(t, next.String(), "token=t", "redaction is for the ring only")
}

func TestRing_Wrap_Record_KeepsAtMost32Fields(
	t *testing.T,
) {
	ring := logring.New()
	log, _ := newLogger(ring, slog.LevelInfo)
	args := make([]any, 0, 80)
	for i := 0; i < 40; i++ {
		args = append(args, "k"+strconv.Itoa(i), i)
	}

	log.Info("many", args...)

	stream := ring.Stream(0, slog.LevelInfo)
	defer stream.Close()
	assert.Len(t, stream.Replay()[0].Fields, 32)
}

func TestRing_Wrap_Enabled_FollowsTheWrappedHandler(
	t *testing.T,
) {
	ring := logring.New()
	log, _ := newLogger(ring, slog.LevelWarn)

	log.Info("quiet")

	stream := ring.Stream(0, slog.LevelDebug)
	defer stream.Close()
	assert.False(t, log.Handler().Enabled(context.Background(), slog.LevelInfo))
	assert.Empty(t, stream.Replay())
}

func TestRing_Wrap_Handle_StoresTheRecordThenReturnsTheWrappedHandlersError(
	t *testing.T,
) {
	ring := logring.New()
	handler := ring.Wrap(failingHandler{})
	record := slog.NewRecord(time.Now(), slog.LevelError, "lost", 0)

	err := handler.Handle(context.Background(), record)

	stream := ring.Stream(0, slog.LevelDebug)
	defer stream.Close()
	require.ErrorIs(t, err, errWrapped)
	require.Len(t, stream.Replay(), 1)
	assert.Equal(t, "lost", stream.Replay()[0].Msg)
}

func assertCut(
	t *testing.T,
	text string,
	wantLen int,
) {
	t.Helper()

	ring := logring.New()
	log, _ := newLogger(ring, slog.LevelInfo)

	log.Info(text, "value", text)

	stream := ring.Stream(0, slog.LevelInfo)
	defer stream.Close()
	record := stream.Replay()[0]
	assert.Len(t, record.Msg, wantLen)
	assert.True(t, utf8.ValidString(record.Msg))
	assert.Len(t, record.Fields["value"], wantLen)
	value, isText := record.Fields["value"].(string)
	require.True(t, isText)
	assert.True(t, utf8.ValidString(value))
}

func TestRing_Wrap_OversizedMessageAndValue_AreCutAtTwoKiB(
	t *testing.T,
) {
	assertCut(t, strings.Repeat("x", 900*1024), 2048)
}

func TestRing_Wrap_OversizedMultibyteText_IsCutOnARuneBoundary(
	t *testing.T,
) {
	assertCut(t, strings.Repeat("€", 3000), 2046)
	assertCut(t, strings.Repeat("é", 3000), 2048)
	assertCut(t, strings.Repeat("😀", 3000), 2048)
	assertCut(t, strings.Repeat("a", 2047)+"é", 2047)
}

func TestRing_Wrap_TextAtTheLimit_IsKeptWhole(
	t *testing.T,
) {
	assertCut(t, strings.Repeat("x", 2048), 2048)
}

func TestRing_Stream_Live_FiltersByLevel(
	t *testing.T,
) {
	ring := logring.New()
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
	ring := logring.New()
	log, _ := newLogger(ring, slog.LevelInfo)
	stream := ring.Stream(0, slog.LevelInfo)

	stream.Close()
	stream.Close()
	log.Info("after close")

	_, open := <-stream.Live()
	assert.False(t, open)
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
	ring := logring.New()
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

func TestRing_Stream_SlowReader_IsDroppedAndTheLiveChannelCloses(
	t *testing.T,
) {
	ring := logring.New()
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
