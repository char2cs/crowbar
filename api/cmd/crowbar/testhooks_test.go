//go:build testhooks

package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAnnounceReady(
	t *testing.T,
) {
	tests := []struct {
		name    string
		address string
		want    string
	}{
		{name: "unix socket", address: "unix:///tmp/crowbar.sock", want: "crowbar: ready address=unix:///tmp/crowbar.sock\n"},
		{name: "tcp", address: "tcp://127.0.0.1:3737", want: "crowbar: ready address=tcp://127.0.0.1:3737\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, announceReady(&out, tt.address))
			assert.Equal(t, tt.want, out.String())
		})
	}
}
