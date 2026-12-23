package decorationwire_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/decorationwire"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type chipCase struct {
	name  string
	given wittypes.Chip
	want  string
	fails bool
}

func (c chipCase) check(
	t *testing.T,
) {
	wired, err := decorationwire.FromChip(c.given)
	require.Equal(t, c.fails, err != nil)
	if c.fails {
		return
	}
	data, err := json.Marshal(wired)
	require.NoError(t, err)
	restored, err := wired.Wit()

	require.NoError(t, err)
	require.Equal(t, c.want, string(data))
	require.Equal(t, c.given, restored)
}

func TestChip(t *testing.T) {
	tests := []chipCase{
		{name: "segments are never null", given: wittypes.Chip{Segments: []wittypes.Segment{}}, want: `{"segments":[]}`},
		{name: "a tone without a name", given: wittypes.Chip{Segments: []wittypes.Segment{{Tone: 99}}}, fails: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
