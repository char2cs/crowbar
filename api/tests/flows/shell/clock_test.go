package shell_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestClockAdvancesByWholeMilliseconds(t *testing.T) {
	tests := []struct {
		name string
		by   time.Duration
		want int64
	}{
		{name: "half a second", by: 500 * time.Millisecond, want: 500},
		{name: "a minute", by: time.Minute, want: 60000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &stubCaller{}
			require.NoError(t, shell.NewClock(driver).Advance(context.Background(), tc.by))
			require.Equal(t, []sentCall{{op: "clock.advance", fields: map[string]any{"millis": tc.want}}}, driver.sent)
		})
	}
	require.ErrorIs(t, shell.NewClock(&stubCaller{err: errDriver}).Advance(context.Background(), time.Second), errDriver)
}
