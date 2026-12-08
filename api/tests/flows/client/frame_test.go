package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

func TestFrame_Is(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want bool
	}{
		{name: "event field", raw: `{"event":"turn.finished"}`, want: true},
		{name: "frame type when there is no event", raw: `{"t":"turn.finished"}`, want: true},
		{name: "event wins over type", raw: `{"t":"turn.finished","event":"other"}`},
		{name: "entity kind when there is no event", raw: `{"t":"entity","kind":"turn.finished"}`, want: true},
		{name: "event wins over kind", raw: `{"event":"other","kind":"turn.finished"}`},
		{name: "other event", raw: `{"event":"tool.started"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			frame, err := client.ParseFrame([]byte(tc.raw))
			require.NoError(t, err)
			require.Equal(t, tc.want, frame.Is("turn.finished"))
			require.JSONEq(t, tc.raw, string(frame.Raw))
		})
	}
}

func TestParseFrame_RejectsGarbage(t *testing.T) {
	_, err := client.ParseFrame([]byte("nope"))
	require.Error(t, err)
}
