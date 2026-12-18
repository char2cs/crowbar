package contract_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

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

			require.Equal(t, tt.dropped, log.Dropped())
			require.Equal(t, tt.written, strings.Count(out.String(), `"msg"`))
		})
	}
}
