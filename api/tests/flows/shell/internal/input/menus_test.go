package input_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/double"
	"github.com/char2cs/crowbar/api/tests/flows/shell/internal/input"
)

func TestMenusSendThePath(t *testing.T) {
	driver := &double.StubCaller{}
	path := []string{"Crowbar", "Quit Crowbar"}
	require.NoError(t, input.NewMenus(driver).Activate(context.Background(), path))
	want := []double.SentCall{{Op: "menu", Fields: map[string]any{"path": path}}}
	require.Equal(t, want, driver.Sent)
}

func TestMenusReportTheDriverFailure(t *testing.T) {
	driver := &double.StubCaller{Err: double.ErrDriver}
	require.ErrorIs(t, input.NewMenus(driver).Activate(context.Background(), []string{"Edit"}), double.ErrDriver)
}
