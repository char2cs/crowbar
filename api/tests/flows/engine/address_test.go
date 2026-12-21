package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

const scriptMode = 0o700

func pathsBinary(
	t *testing.T,
	body string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), scriptMode))
	return path
}

func TestDevelop(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		wantErr string
	}{
		{name: "reports the socket", body: `echo '{"socket":"/run/engine.sock"}'`, want: "unix:///run/engine.sock"},
		{name: "exits non-zero", body: "exit 3", wantErr: "develop address"},
		{name: "prints invalid json", body: "echo nope", wantErr: "develop address: decode"},
		{name: "reports an empty socket", body: `echo '{"socket":""}'`, wantErr: engine.ErrNoSocket.Error()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home, err := sandbox.NewHome(t.Context(), t.TempDir(), testkit.PathsBinary(t))
			require.NoError(t, err)

			got, err := engine.Develop(t.Context(), pathsBinary(t, tc.body), home, nil)

			requireDevelop(t, got, err, tc.want, tc.wantErr)
		})
	}
}

func requireDevelop(
	t *testing.T,
	got string,
	err error,
	want string,
	wantErr string,
) {
	t.Helper()
	if wantErr != "" {
		require.ErrorContains(t, err, wantErr)
		return
	}
	require.NoError(t, err)
	require.Equal(t, want, got)
}
