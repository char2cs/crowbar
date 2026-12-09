package shell_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestDragsSendBothEnds(t *testing.T) {
	driver := &stubCaller{}
	require.NoError(t, shell.NewDrags(driver, time.Millisecond, time.Second).Drag(context.Background(), "row", "tab"))
	want := []sentCall{{op: "drag", fields: map[string]any{"from": "row", "to": "tab"}}}
	require.Equal(t, want, driver.sent)
}

func TestDragsReportTheDriverFailure(t *testing.T) {
	driver := &stubCaller{err: errDriver}
	require.ErrorIs(t, shell.NewDrags(driver, time.Millisecond, time.Second).Drag(context.Background(), "row", "tab"), errDriver)
}
