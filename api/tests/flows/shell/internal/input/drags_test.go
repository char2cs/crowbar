package input_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
)

func TestDragsSendBothEnds(t *testing.T) {
	driver := &double.StubCaller{}
	require.NoError(t, input.NewDrags(driver, time.Millisecond, time.Second).Drag(context.Background(), "row", "tab"))
	want := []double.SentCall{{Op: "drag", Fields: map[string]any{"from": "row", "to": "tab"}}}
	require.Equal(t, want, driver.Sent)
}

func TestDragsReportTheDriverFailure(t *testing.T) {
	driver := &double.StubCaller{Err: double.ErrDriver}
	require.ErrorIs(t, input.NewDrags(driver, time.Millisecond, time.Second).Drag(context.Background(), "row", "tab"), double.ErrDriver)
}
