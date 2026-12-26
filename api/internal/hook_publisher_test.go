package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/hookurl"
)

func TestHookPublisher_Publish(t *testing.T) {
	tests := map[string]string{
		"loopback url": "http://127.0.0.1:4444",
		"other url":    "http://127.0.0.1:1",
	}
	for name, url := range tests {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()

			require.NoError(t, hookPublisher{home: home}.Publish(url))

			got, err := hookurl.Read(home)
			require.NoError(t, err)
			assert.Equal(t, url, got)
		})
	}
}
