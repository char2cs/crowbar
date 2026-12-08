package shell_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestMenusSendThePath(t *testing.T) {
	driver := &stubCaller{}
	path := []string{"Crowbar", "Quit Crowbar"}
	require.NoError(t, shell.NewMenus(driver).Activate(context.Background(), path))
	want := []sentCall{{op: "menu", fields: map[string]any{"path": path}}}
	require.Equal(t, want, driver.sent)
}

func TestMenusReportTheDriverFailure(t *testing.T) {
	driver := &stubCaller{err: errDriver}
	require.ErrorIs(t, shell.NewMenus(driver).Activate(context.Background(), []string{"Edit"}), errDriver)
}
