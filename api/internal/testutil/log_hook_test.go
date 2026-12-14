package testutil

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
)

func drainMessages(
	records <-chan slog.Record,
	count int,
) (messages []string) {
	for range count {
		messages = append(messages, (<-records).Message)
	}
	return messages
}

func TestCaptureLog(t *testing.T) {
	tests := []struct {
		name  string
		match func(slog.Record) bool
		want  []string
	}{
		{"message matcher keeps its message", Message("keep"), []string{"keep"}},
		{"level matcher keeps warnings and above", AtLeast(slog.LevelWarn), []string{"warned"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			records := CaptureLog(t, tt.match)

			slog.Info("keep")
			slog.Info("drop")
			slog.Warn("warned")

			assert.Equal(t, tt.want, drainMessages(records, len(tt.want)))
			assert.Empty(t, records)
		})
	}
}

func TestOnLog_RunsForMatchingMessageOnly(t *testing.T) {
	var seen []string
	handler := OnLog("hit", func(r slog.Record) { seen = append(seen, r.Message) })

	assert.True(t, handler.Enabled(context.Background(), slog.LevelDebug))
	slog.New(handler).With("k", "v").WithGroup("g").Info("hit")
	slog.New(handler).Info("miss")

	assert.Equal(t, []string{"hit"}, seen)
}

func TestAttrs_CollectsRecordAttributes(t *testing.T) {
	records := CaptureLog(t, Message("attrs"))

	slog.Info("attrs", "a", 1, "b", "two")

	got := Attrs(<-records)
	assert.Equal(t, int64(1), got["a"].Int64())
	assert.Equal(t, "two", got["b"].String())
}
