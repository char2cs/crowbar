package idempotency

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFlightsSerialiseOneKey(t *testing.T) {
	tests := []struct {
		name    string
		second  flightKey
		blocked bool
	}{
		{"same key waits", flightKey{"c", "k"}, true},
		{"other key proceeds", flightKey{"c", "other"}, false},
		{"other client proceeds", flightKey{"d", "k"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFlights()
			release, err := f.enter(context.Background(), flightKey{"c", "k"})
			require.NoError(t, err)
			defer release()
			cancelled, cancel := context.WithCancel(context.Background())
			cancel()

			_, err = f.enter(cancelled, tt.second)

			assert.Equal(t, tt.blocked, err != nil)
		})
	}
}

func TestFlightsReleaseFreesKey(t *testing.T) {
	f := newFlights()
	id := flightKey{"c", "k"}
	release, err := f.enter(context.Background(), id)
	require.NoError(t, err)
	release()

	again, err := f.enter(context.Background(), id)

	require.NoError(t, err)
	again()
}
