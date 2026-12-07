//go:build testhooks

package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnnounceReady(
	t *testing.T,
) {
	socket := filepath.Join(t.TempDir(), "e.sock")
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{name: "unix socket is announced behind the fault proxy", address: "unix://" + socket, want: "crowbar: ready address=unix://" + socket + ".hooks\n"},
		{name: "tcp is announced as is", address: "tcp://127.0.0.1:3737", want: "crowbar: ready address=tcp://127.0.0.1:3737\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, announceReady(&out, tt.address))
			assert.Equal(t, tt.want, out.String())
		})
	}
}

func TestAnnounceReady_UnbindableSocket(
	t *testing.T,
) {
	var out bytes.Buffer
	require.Error(t, announceReady(&out, "unix://"+filepath.Join(t.TempDir(), "absent", "e.sock")))
	assert.Empty(t, out.String())
}
