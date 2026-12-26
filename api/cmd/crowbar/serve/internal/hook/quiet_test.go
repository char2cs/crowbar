//go:build !testhooks

package hook

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_AnnouncesNothingWithoutTheTag(
	t *testing.T,
) {
	tests := []struct {
		name    string
		address string
	}{
		{name: "unix socket", address: "unix:///tmp/crowbar.sock"},
		{name: "tcp", address: "tcp://127.0.0.1:3737"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, New().AnnounceReady(t.Context(), &out, tt.address))
			assert.Empty(t, out.String())
		})
	}
}

func TestNew_InstallsNoOptionsWithoutTheTag(
	t *testing.T,
) {
	assert.Empty(t, New().Options())
}
