package input_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
)

func TestClicksSendTheTargetAndOnlyTheOptionsSet(t *testing.T) {
	tests := []struct {
		name   string
		button string
		count  int
		want   map[string]any
	}{
		{name: "target only", want: map[string]any{"target": "projects-retry"}},
		{name: "right", button: "right", want: map[string]any{"target": "projects-retry", "button": "right"}},
		{name: "double", count: 2, want: map[string]any{"target": "projects-retry", "count": 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			driver := &double.StubCaller{}
			require.NoError(t, input.NewClicks(driver, time.Millisecond, time.Second).Click(context.Background(), "projects-retry", tc.button, tc.count))
			require.Equal(t, []double.SentCall{{Op: "click", Fields: tc.want}}, driver.Sent)
		})
	}
}

func TestClicksReportTheDriverFailure(t *testing.T) {
	driver := &double.StubCaller{Err: double.ErrDriver}
	require.ErrorIs(t, input.NewClicks(driver, time.Millisecond, time.Second).Click(context.Background(), "x", "", 0), double.ErrDriver)
}
