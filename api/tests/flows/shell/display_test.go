package shell_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/shell"
)

func TestDisplayReportsTheNumberTheServerChose(t *testing.T) {
	t.Setenv(stubEnv, stubXvfb)
	display, err := shell.StartDisplay(context.Background(), os.Args[0], "800x600x24")
	require.NoError(t, err)
	require.Equal(t, ":"+stubDisplay, display.Name())
	require.NoError(t, display.Stop())
}

type displayRefusal struct {
	name   string
	binary string
	want   error
}

func checkDisplayRefusal(
	t *testing.T,
	tc displayRefusal,
) {
	t.Helper()
	_, err := shell.StartDisplay(context.Background(), tc.binary, "800x600x24")
	require.Error(t, err)
	if tc.want != nil {
		require.ErrorIs(t, err, tc.want)
	}
}

func TestDisplayRefusals(t *testing.T) {
	tests := []displayRefusal{
		{name: "exits without a number", binary: "/bin/true", want: shell.ErrDisplayExited},
		{name: "binary is missing", binary: filepath.Join(t.TempDir(), "missing")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkDisplayRefusal(t, tc)
		})
	}
}

func TestDisplayGivesUpWhenItsContextEnds(t *testing.T) {
	t.Setenv(stubEnv, stubHang)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := shell.StartDisplay(ctx, os.Args[0], "800x600x24")
	require.ErrorIs(t, err, context.Canceled)
}
