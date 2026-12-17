package logring_test

import (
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
	record := stream.Snapshot().Records[0]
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
	assert.Len(t, stream.Snapshot().Records[0].Fields, 32)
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
	assert.Empty(t, stream.Snapshot().Records)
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
	require.Len(t, stream.Snapshot().Records, 1)
	assert.Equal(t, "lost", stream.Snapshot().Records[0].Msg)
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
	record := stream.Snapshot().Records[0]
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
