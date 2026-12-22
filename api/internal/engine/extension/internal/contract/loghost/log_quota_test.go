package loghost_test

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/bound"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
)

func TestLogQuotaWindowRenewsEachMinute(t *testing.T) {
	tests := []struct {
		name    string
		advance time.Duration
		dropped uint64
		written int
	}{
		{name: "within the minute the excess is dropped", advance: 59 * time.Second, dropped: 1, written: 2},
		{name: "a new minute admits again", advance: time.Minute, dropped: 0, written: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			clock := &steppingClock{now: epoch()}
			log := newLog(&out, clock, &recordedStatus{})
			chunk := strings.Repeat("x", 1<<19)

			require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))
			require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))
			clock.now = clock.now.Add(tt.advance)
			require.NoError(t, log.Write(callContext(), witlog.LevelInfo, chunk))

			require.Equal(t, tt.dropped, droppedOf(t, log))
			require.Equal(t, tt.written, strings.Count(out.String(), `"msg"`))
		})
	}
}

type steppingClock struct{ now time.Time }

func (c *steppingClock) Now() time.Time { return c.now }

func epoch() time.Time {
	return time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
}

func callContext() context.Context {
	return bound.Bind(context.Background(), model.Context{SpaceID: "space-1", SpaceRoot: "/work", TraceID: "trace-1"})
}

const owner extension.ID = "git"

func droppedOf(
	t *testing.T,
	log witlog.Host,
) (
	dropped uint64,
) {
	t.Helper()
	counter, ok := log.(interface{ Dropped() uint64 })
	require.True(t, ok)
	return counter.Dropped()
}
