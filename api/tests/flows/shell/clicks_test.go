package shell_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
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
			driver := &stubCaller{}
			require.NoError(t, shell.NewClicks(driver, time.Millisecond, time.Second).Click(context.Background(), "projects-retry", tc.button, tc.count))
			require.Equal(t, []sentCall{{op: "click", fields: tc.want}}, driver.sent)
		})
	}
}

func TestClicksReportTheDriverFailure(t *testing.T) {
	driver := &stubCaller{err: errDriver}
	require.ErrorIs(t, shell.NewClicks(driver, time.Millisecond, time.Second).Click(context.Background(), "x", "", 0), errDriver)
}
