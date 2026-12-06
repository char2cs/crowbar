package client_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func TestCapture(t *testing.T) {
	path := filepath.Join(t.TempDir(), "stream.jsonl")
	capture, err := client.OpenCapture(path)
	require.NoError(t, err)
	require.NoError(t, capture.Record([]byte(`{"a":1}`)))
	require.NoError(t, capture.Record([]byte(`{"b":2}`)))
	require.NoError(t, capture.Close())
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{\"a\":1}\n{\"b\":2}\n", string(got))
}

func TestOpenCapture_UnwritablePath(t *testing.T) {
	_, err := client.OpenCapture(filepath.Join(t.TempDir(), "missing", "x"))
	require.Error(t, err)
}
