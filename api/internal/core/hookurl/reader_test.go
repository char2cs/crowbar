package hookurl_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/hookurl"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/hook"
)

var _ hook.URL = hookurl.NewReader()

func TestReader_Read(t *testing.T) {
	published := t.TempDir()
	require.NoError(t, hookurl.Publish(published, "http://127.0.0.1:1"))
	tests := []struct {
		name    string
		home    string
		want    string
		wantErr bool
	}{
		{"published endpoint", published, "http://127.0.0.1:1", false},
		{"nothing published", t.TempDir(), "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := hookurl.NewReader().Read(tc.home)
			assert.Equal(t, tc.wantErr, err != nil)
			assert.Equal(t, tc.want, got)
		})
	}
}
