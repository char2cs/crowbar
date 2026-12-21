package testutil

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShortSocket_IsUniquePerCall(t *testing.T) {
	seen := map[string]bool{}
	for range 3 {
		seen[ShortSocket(t)] = true
	}

	assert.Len(t, seen, 3)
}

func TestShortSocket_RemovesItsDirectoryOnCleanup(t *testing.T) {
	var sock string
	t.Run("inner", func(t *testing.T) {
		sock = ShortSocket(t)
		_, err := os.Stat(filepath.Dir(sock))
		require.NoError(t, err)
	})

	_, err := os.Stat(filepath.Dir(sock))

	assert.ErrorIs(t, err, os.ErrNotExist)
}

type unixCase struct {
	body string
}

func (c unixCase) check(
	t *testing.T,
) {
	sock := ServeUnix(t, http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = io.WriteString(w, c.body)
	}))
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://unix/", nil)
	require.NoError(t, err)

	resp, err := UnixClient(t, sock).Do(req)
	require.NoError(t, err)
	got, err := io.ReadAll(resp.Body)
	require.NoError(t, resp.Body.Close())

	require.NoError(t, err)
	assert.Equal(t, c.body, string(got))
}

func TestUnixClient_ReachesAServerOnTheSocket(t *testing.T) {
	tests := map[string]unixCase{
		"hello":   {body: "hello"},
		"crowbar": {body: "crowbar"},
	}
	for name, tc := range tests {
		t.Run(name, tc.check)
	}
}
