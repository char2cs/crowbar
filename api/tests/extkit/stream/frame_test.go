package stream_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/stream"
)

func TestFrameIs(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		is   string
		want bool
	}{
		{name: "event wins", raw: `{"event":"a","t":"b"}`, is: "a", want: true},
		{name: "event shadows t", raw: `{"event":"a","t":"b"}`, is: "b"},
		{name: "t", raw: `{"t":"b"}`, is: "b", want: true},
		{name: "kind", raw: `{"kind":"c"}`, is: "c", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			frame, err := stream.ParseFrame([]byte(tt.raw))
			require.NoError(t, err)
			require.Equal(t, tt.want, frame.Is(tt.is))
			require.JSONEq(t, tt.raw, string(frame.Raw))
		})
	}
}

func TestParseFrameRefusesGarbage(t *testing.T) {
	_, err := stream.ParseFrame([]byte("{"))
	require.Error(t, err)
}
