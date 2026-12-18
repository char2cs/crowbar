package flight

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlightsSerialiseOneKey(t *testing.T) {
	tests := []struct {
		name    string
		second  Key
		blocked bool
	}{
		{"same key waits", Key{"c", "k"}, true},
		{"other key proceeds", Key{"c", "other"}, false},
		{"other client proceeds", Key{"d", "k"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := New()
			release, err := f.Enter(context.Background(), Key{"c", "k"})
			require.NoError(t, err)
			defer release()
			cancelled, cancel := context.WithCancel(context.Background())
			cancel()

			_, err = f.Enter(cancelled, tt.second)

			assert.Equal(t, tt.blocked, err != nil)
		})
	}
}

func TestFlightsReleaseFreesKey(t *testing.T) {
	f := New()
	id := Key{"c", "k"}
	release, err := f.Enter(context.Background(), id)
	require.NoError(t, err)
	release()

	again, err := f.Enter(context.Background(), id)

	require.NoError(t, err)
	again()
}
