package view_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/view"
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
			driver := &double.StubCaller{}
			require.NoError(t, view.NewClock(driver).Advance(context.Background(), tc.by))
			require.Equal(t, []double.SentCall{{Op: "clock.advance", Fields: map[string]any{"millis": tc.want}}}, driver.Sent)
		})
	}
	require.ErrorIs(t, view.NewClock(&double.StubCaller{Err: double.ErrDriver}).Advance(context.Background(), time.Second), double.ErrDriver)
}
