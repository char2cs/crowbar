package durable_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/durable"
)

func TestSyncDir(t *testing.T) {
	tests := []struct {
		name    string
		dir     func(t *testing.T) string
		wantErr string
	}{
		{name: "an existing directory", dir: func(t *testing.T) string {
			t.Helper()
			return t.TempDir()
		}},
		{name: "a missing directory", dir: func(t *testing.T) string {
			t.Helper()
			return filepath.Join(t.TempDir(), "missing")
		}, wantErr: "migrate: sync"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := durable.SyncDir(tc.dir(t))

			assertErrorText(t, err, tc.wantErr)
		})
	}
}

func assertErrorText(
	t *testing.T,
	err error,
	want string,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.ErrorContains(t, err, want)
}
